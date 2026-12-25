package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/yutat23/lsoff/internal/listen"
)

const (
	viewFilterY = 1
	viewHeaderY = 2
	viewRowsY   = 3
	detailLines = 6
)

// Table grid, in terminal cells. The tree connectors (├─ / └─) are two cells
// wide, so the mark column is markWidth wide and narrower marks (▸ / ▾ / none)
// are padded to it. That keeps PROTO and every column after it on the header's
// grid for parent and child rows alike. Columns after ADDRESS shift right by
// m.addrExtra cells together.
const (
	markWidth   = 2
	addrWidth   = 19
	addrColumn  = addrWidth + 2     // space and non-loopback marker
	colProtoX   = 1 + markWidth + 1 // leading space, mark, space
	colPortX    = colProtoX + 5 + 2 // PROTO is 5 cells ("PROTO"), then a 2-cell gap
	colAddrX    = colPortX + 5 + 2
	colPIDX     = colAddrX + addrColumn + 2
	colProjectX = colPIDX + 7 + 2
	colProcessX = colProjectX + 14 + 2
)

// fitAddress uses only space left after the header and every unpadded row.
// Measure the whole filtered table so scrolling doesn't move the columns.
func (m *model) fitAddress() {
	longestAddr := addrWidth
	longestLine := colProcessX + len("PROCESS")
	for i := range m.rows {
		r := &m.rows[i]
		longestAddr = max(longestAddr, lipgloss.Width(listen.SanitizeDisplay(r.e.Addr)))
		pidOverflow := max(0, len(pidCell(r.e.PID))-7)
		longestLine = max(longestLine, colProcessX+pidOverflow+lipgloss.Width(r.processLabel()))
	}
	m.addrExtra = max(0, min(longestAddr-addrWidth, m.width-longestLine))
}

// fitFilter sizes the search input to the terminal width. textinput renders
// the prompt, Width cells of the query and one more cell for the cursor (past
// the end, or overlapping the scrolled window), so Width is what is left after
// the prompt and that cell. A wrapped search line would shift every row below
// it off the fixed mouse Y offsets. Terminals narrower than the prompt plus
// two cells cannot fit the line at all.
func (m *model) fitFilter() {
	m.filter.Width = max(1, m.width-lipgloss.Width(m.filter.Prompt)-1)
	// textinput recomputes its scroll window only when the cursor moves, so a
	// query set before the first resize (or a shrink) would keep its old,
	// wider window. Jumping to the end and back rebuilds it for the new Width.
	pos := m.filter.Position()
	m.filter.CursorEnd()
	m.filter.SetCursor(pos)
}

func (m model) rowIndexAt(y int) (int, bool) {
	if y < viewRowsY || len(m.rows) == 0 {
		return 0, false
	}
	i := m.offset + (y - viewRowsY)
	if i < 0 || i >= len(m.rows) {
		return 0, false
	}
	if y-viewRowsY >= m.pageSize() {
		return 0, false
	}
	return i, true
}

// sortKeyAtX maps a header click to a column. The gap before a column belongs
// to the column on its left.
func (m model) sortKeyAtX(x int) listen.SortKey {
	switch {
	case x < colPortX:
		return listen.SortProto
	case x < colAddrX:
		return listen.SortPort
	case x < colPIDX+m.addrExtra:
		return listen.SortAddr
	case x < colProjectX+m.addrExtra:
		return listen.SortPID
	case x < colProcessX+m.addrExtra:
		return listen.SortProject
	default:
		return listen.SortName
	}
}

func (m *model) clamp() {
	if m.cursor < 0 {
		m.cursor = 0
	}
	if n := len(m.rows); n == 0 {
		m.cursor = 0
		m.offset = 0
		return
	} else if m.cursor >= n {
		m.cursor = n - 1
	}
	ps := m.pageSize()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+ps {
		m.offset = m.cursor - ps + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

// pageSize returns how many table rows fit in the terminal height. The fixed
// chrome is 3 header lines (title, search, column header), detailLines detail
// lines, 3 lines for the kill confirmation box (which drops the 1-line spacer
// above the detail pane, so a normal view is one line shorter), and 2 footer
// lines (rule and shortcuts): 8 + detailLines = 14 lines total.
func (m model) pageSize() int {
	h := m.height - (8 + detailLines)
	if h < 1 {
		return 1
	}
	return h
}
