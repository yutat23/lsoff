package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/yutat23/lsoff/internal/listen"
)

func (m model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.filtering = false
		m.filter.Blur()
		m.filter.SetValue("")
		m.applyFilter()
		return m, nil
	case "enter":
		m.filtering = false
		m.filter.Blur()
		return m, nil
	case "up", "ctrl+p":
		if m.cursor > 0 {
			m.cursor--
			m.clamp()
		}
		return m, nil
	case "down", "ctrl+n":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
			m.clamp()
		}
		return m, nil
	case "pgup", "ctrl+u":
		m.cursor -= m.pageSize()
		m.clamp()
		return m, nil
	case "pgdown", "ctrl+d":
		m.cursor += m.pageSize()
		m.clamp()
		return m, nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m model) updateTable(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "?":
		m.help = true
		m.helpOffset = 0
		return m, nil
	case "q", "ctrl+c":
		return m, tea.Quit
	case "/", "ctrl+f":
		m.filtering = true
		m.filter.Focus()
		return m, textinput.Blink
	case "esc":
		if m.filter.Value() != "" {
			m.filter.SetValue("")
			m.applyFilter()
		}
		return m, nil
	case "r", "ctrl+r":
		// r is the explicit retry, so it also drops the last load's error;
		// the reload it starts reports a fresh one if the listing still fails.
		m.loadErr = nil
		m.setStatus(refreshingStatus)
		return m.beginLoad()
	case "a":
		m.auto = !m.auto
		m.autoGen++
		if m.auto {
			m.setStatus("auto-refresh on")
			if m.loading {
				return m, m.autoTick()
			}
			m, cmd := m.beginLoad()
			return m, tea.Batch(cmd, m.autoTick())
		}
		m.setStatus("auto-refresh off")
		return m, nil
	case "s":
		m.cycleSort()
		m.applyFilter()
		m.setStatus("sort " + m.sortKey.String())
		return m, nil
	case "S":
		m.sortDesc = !m.sortDesc
		m.applyFilter()
		m.setStatus("sort " + m.sortKey.String())
	case "p", "P":
		m.onlyPID = !m.onlyPID
		if m.onlyPID {
			m.setStatus("hiding rows with an unknown pid")
		} else {
			m.setStatus("showing all listeners")
		}
		m.applyFilter()
		return m, nil
	case "e", "E":
		m.nonLoopback = !m.nonLoopback
		if m.nonLoopback {
			m.setStatus("showing non-loopback listeners only")
		} else {
			m.setStatus("showing all listeners")
		}
		m.applyFilter()
		return m, nil
	case "4":
		m.toggleIPFamily(IPFamilyV4)
		return m, nil
	case "6":
		m.toggleIPFamily(IPFamilyV6)
		return m, nil
	case "y":
		e, ok := m.selected()
		if !ok {
			m.setStatus("nothing selected")
			return m, nil
		}
		ep := listen.Endpoint(e)
		if err := writeClipboard(ep); err != nil {
			m.setActionError(fmt.Errorf("copy: %w", err))
			return m, nil
		}
		m.setStatus("copied " + ep)
		return m, nil
	case "o":
		e, ok := m.selected()
		if !ok {
			m.setStatus("nothing selected")
			return m, nil
		}
		u, err := listen.BrowserURL(e)
		if err != nil {
			m.setActionError(fmt.Errorf("open: %w", err))
			return m, nil
		}
		m.setStatus("opening " + u)
		return m, openCmd(u, m.statusGen)
	case "x":
		e, ok := m.selected()
		if !ok {
			m.setStatus("nothing selected")
			return m, nil
		}
		// A Docker row never has a PID, so root would not help; point at the
		// tool that can stop it instead.
		if e.Source == listen.SourceDocker {
			m.setStatus("Docker container: lsoff cannot stop it (docker stop " + listen.SanitizeDisplay(listen.ContainerName(e)) + ")")
			return m, nil
		}
		if e.PID <= 0 {
			m.setStatus("pid unknown (try as root)")
			return m, nil
		}
		if err := listen.KillRestriction(e, m.all); err != nil {
			m.setActionError(err)
			return m, nil
		}
		m.confirm = true
		m.confirmEntry = e
		for _, other := range m.all {
			if other.Ident() == e.Ident() && other.Key() != e.Key() {
				m.confirmOthers = append(m.confirmOthers, other.ProtoLabel()+" "+listen.Endpoint(other))
			}
		}
		return m, nil
	case "enter", " ":
		m.toggleFold()
		return m, nil
	case "right", "l":
		m.setFold(true)
		return m, nil
	case "left", "h":
		m.setFold(false)
		return m, nil
	case "up", "k", "ctrl+p":
		if m.cursor > 0 {
			m.cursor--
			m.clamp()
		}
	case "down", "j", "ctrl+n":
		if m.cursor < len(m.rows)-1 {
			m.cursor++
			m.clamp()
		}
	case "pgup", "ctrl+u":
		m.cursor -= m.pageSize()
		m.clamp()
	case "pgdown", "ctrl+d":
		m.cursor += m.pageSize()
		m.clamp()
	case "home", "g":
		m.cursor = 0
		m.clamp()
	case "end", "G":
		m.cursor = len(m.rows) - 1
		m.clamp()
	}
	return m, nil
}
