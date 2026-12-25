package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) updateMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.confirm {
		return m, nil
	}
	switch {
	case msg.Button == tea.MouseButtonWheelUp && msg.Action == tea.MouseActionPress:
		if m.cursor > 0 {
			m.cursor--
			m.clamp()
		}
	case msg.Button == tea.MouseButtonWheelDown && msg.Action == tea.MouseActionPress:
		if m.cursor < len(m.rows)-1 {
			m.cursor++
			m.clamp()
		}
	case msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress:
		if msg.Y == viewFilterY {
			m.filtering = true
			m.filter.Focus()
			return m, textinput.Blink
		}
		if msg.Y == viewHeaderY {
			key := m.sortKeyAtX(msg.X)
			if key == m.sortKey {
				m.sortDesc = !m.sortDesc
			} else {
				m.sortKey = key
				m.sortDesc = false
			}
			m.applyFilter()
			return m, nil
		}
		if i, ok := m.rowIndexAt(msg.Y); ok {
			if m.filtering {
				m.filtering = false
				m.filter.Blur()
			}
			m.cursor = i
			m.clamp()
			if msg.X < colProtoX {
				m.toggleFold()
			}
		}
	}
	return m, nil
}
