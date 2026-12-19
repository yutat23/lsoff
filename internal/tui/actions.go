package tui

import (
	"fmt"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/yutat23/lsoff/internal/browser"
	"github.com/yutat23/lsoff/internal/listen"
)

// killOne terminates one process. Tests replace it so no real process dies.
var killOne = listen.KillListener

// writeClipboard copies text for y. Tests replace it so they never touch the
// real clipboard.
var writeClipboard = clipboard.WriteAll

// openURL opens a URL in the default browser for o. Tests replace it so they
// never launch a real browser.
var openURL = browser.Open

func killCmd(target listen.Entry) tea.Cmd {
	return func() tea.Msg {
		return killedMsg{pid: target.PID, err: killOne(target)}
	}
}

func openCmd(u string, gen int) tea.Cmd {
	return func() tea.Msg {
		return openedMsg{gen: gen, url: u, err: openURL(u)}
	}
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		if !m.canShowConfirmation() {
			return m, nil
		}
		target := m.confirmEntry
		m.closeConfirm()
		m.killing = true
		m.setStatus(fmt.Sprintf("killing pid %d...", target.PID))
		return m, killCmd(target)
	case "n", "N", "esc", "q", "ctrl+c":
		m.closeConfirm()
		m.setStatus("cancelled")
		return m, nil
	}
	return m, nil
}

// closeConfirm closes the kill dialog and drops its captured target, so a
// stale target can never leak into a later confirmation.
func (m *model) closeConfirm() {
	m.confirm = false
	m.confirmEntry = listen.Entry{}
	m.confirmOthers = nil
}
