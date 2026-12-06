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
// order) and excluded from ids. If some rows carry Start 0 and others a
// non-zero Start, the non-zero token is used.
func KillTargets(entries []Entry) (ids []Ident, conflicts []int) {
	type state struct {
		start    uint64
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
			byPID[e.PID] = &state{start: e.Start}
			order = append(order, e.PID)
			continue
		}
		if e.Start == 0 {
			continue
		}
		if st.start == 0 {
			st.start = e.Start
		} else if st.start != e.Start {
			st.conflict = true
		}
	}
	for _, pid := range order {
		st := byPID[pid]
		if st.conflict {
			conflicts = append(conflicts, pid)
			continue
		}
		ids = append(ids, Ident{PID: pid, Start: st.start})
	}
	return ids, conflicts
}
