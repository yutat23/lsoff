package listen

import "errors"

// Ident is a process identity captured at list time. PID alone is not enough
// because the kernel can reuse PIDs.
type Ident struct {
	PID   int
	Start uint64
}

// Ident returns the kill identity captured for this row.
func (e Entry) Ident() Ident {
	return Ident{PID: e.PID, Start: e.Start}
}

var (
	errNoIdentity       = errors.New("missing process identity; refusing to kill")
	errIdentityMismatch = errors.New("process identity changed (pid reused?)")
)

// KillTargets returns distinct positive PIDs in first-seen order.
//
// If rows for the same PID carry different non-zero Start tokens, that PID was
// likely reused between reads; it is reported in conflicts (in first-seen
// order) and excluded from targets. If some rows carry Start 0 and others a
// non-zero Start, the row with a known identity is used. Prefer a verified socket.
func KillTargets(entries []Entry) (targets []Entry, conflicts []int) {
	type state struct {
		entry    Entry
		conflict bool
	}
	order := make([]int, 0, len(entries))
	byPID := make(map[int]*state, len(entries))
	for _, e := range entries {
		if e.PID <= 0 {
			continue
		}
		st, ok := byPID[e.PID]
		if !ok {
			byPID[e.PID] = &state{entry: e}
			order = append(order, e.PID)
			continue
		}
		if e.Start == 0 {
			continue
		}
		if st.entry.Start != 0 && st.entry.Start != e.Start {
			st.conflict = true
		} else if st.entry.Start == 0 || (st.entry.UDPUnverified && !e.UDPUnverified) {
			st.entry = e
		}
	}
	for _, pid := range order {
		st := byPID[pid]
		if st.conflict {
			conflicts = append(conflicts, pid)
			continue
		}
		targets = append(targets, st.entry)
	}
	return targets, conflicts
}
