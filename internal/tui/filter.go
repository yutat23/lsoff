package tui

import (
	"net"

	"github.com/yutat23/lsoff/internal/listen"
)

// IPFamilyFilter is the mutually exclusive address-family view filter.
type IPFamilyFilter uint8

const (
	IPFamilyAll IPFamilyFilter = iota
	IPFamilyV4
	IPFamilyV6
)

func (m *model) toggleIPFamily(family IPFamilyFilter) {
	if m.ipFamily == family {
		m.ipFamily = IPFamilyAll
	} else {
		m.ipFamily = family
	}
	m.applyFilter()
}

func (m *model) cycleSort() {
	order := []listen.SortKey{listen.SortPort, listen.SortName, listen.SortProject, listen.SortPID, listen.SortProto, listen.SortAddr}
	for i, k := range order {
		if m.sortKey == k {
			m.sortKey = order[(i+1)%len(order)]
			m.sortDesc = false
			return
		}
	}
	m.sortKey = listen.SortPort
}

func (m *model) toggleFold() {
	r, ok := m.selectedRow()
	if !ok || !r.grouped {
		return
	}
	if r.fold != foldCollapsed && r.fold != foldExpanded && r.fold != foldChild {
		return
	}
	m.expanded[r.group] = !m.expanded[r.group]
	m.applyFilter()
}

func (m *model) setFold(open bool) {
	r, ok := m.selectedRow()
	if !ok || !r.grouped {
		return
	}
	if r.fold == foldNone {
		return
	}
	m.expanded[r.group] = open
	m.applyFilter()
}

func (m *model) applyFilter() {
	keep := make([]string, 0, 3)
	if r, ok := m.selectedRow(); ok {
		keep = append(keep, r.id(), r.e.Key())
		if r.grouped {
			// A selected child disappears when its group is collapsed. Keep the
			// group ID as a fallback so selection remains on the collapsed group.
			keep = append(keep, "g/"+r.group.String())
		}
	}
	entries := listen.FilterProto(m.all, m.wantTCP, m.wantUDP)
	if m.onlyPID {
		entries = listen.FilterHasPID(entries)
	}
	if m.nonLoopback {
		entries = listen.FilterNonLoopback(entries)
	}
	if m.ipFamily != IPFamilyAll {
		familyEntries := make([]listen.Entry, 0, len(entries))
		for _, e := range entries {
			if addressFamily(e.Addr) == m.ipFamily {
				familyEntries = append(familyEntries, e)
			}
		}
		entries = familyEntries
	}
	filtered := listen.FilterQuery(entries, m.filter.Value())
	m.rows = flattenGroups(filtered, m.sortKey, m.sortDesc, m.expanded)
	m.fitAddress()
	for _, id := range keep {
		for i, r := range m.rows {
			if r.id() == id || r.e.Key() == id {
				m.cursor = i
				m.clamp()
				return
			}
		}
	}
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.clamp()
}

func addressFamily(addr string) IPFamilyFilter {
	ip := net.ParseIP(addr)
	if ip == nil {
		return IPFamilyAll
	}
	if ip.To4() != nil {
		return IPFamilyV4
	}
	return IPFamilyV6
}

func ipFamilyLabel(family IPFamilyFilter) string {
	switch family {
	case IPFamilyV4:
		return "  ipv4"
	case IPFamilyV6:
		return "  ipv6"
	default:
		return ""
	}
}

func (m model) selectedRow() (viewRow, bool) {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return viewRow{}, false
	}
	return m.rows[m.cursor], true
}

func (m model) selected() (listen.Entry, bool) {
	r, ok := m.selectedRow()
	if !ok {
		return listen.Entry{}, false
	}
	return r.e, true
}
