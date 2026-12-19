package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/yutat23/lsoff/internal/listen"
)

func bindDetail(r viewRow) string {
	e := r.e
	label := "Unknown address"
	switch listen.ScopeOf(e.Addr) {
	case listen.ScopeAny:
		label = "All interfaces"
	case listen.ScopeLoopback:
		label = "Loopback only"
		if r.fold == foldCollapsed && r.nonLoopback {
			label = "Group includes non-loopback binds"
		}
	case listen.ScopeSpecific:
		label = "Specific address"
	}
	if e.UDPUnverified {
		label = "UDP peer unknown, kill disabled"
	}
	return listen.SanitizeDisplay(listen.Endpoint(e)) + "  " + label
}

// Keep the target, including sockets outside the current filters, visible
// throughout confirmation even if the underlying table changes.
func (m model) confirmDetails() string {
	e := m.confirmEntry
	lines := []string{
		fmt.Sprintf("PID   %d  %s", e.PID, dash(e.Name)),
		"BIND  " + e.ProtoLabel() + " " + listen.Endpoint(e),
		"PROJ  " + dash(e.Project),
		"CWD   " + dash(listen.ShortCwd(e.Cwd)),
		"UP    " + formatStartDetail(e.StartTime, now()),
		"1 listed socket",
	}
	if len(m.confirmOthers) > 0 {
		label := "other socket"
		if len(m.confirmOthers) > 1 {
			label += "s"
		}
		lines[5] = fmt.Sprintf("+%d %s: %s", len(m.confirmOthers), label, strings.Join(m.confirmOthers, ", "))
	}
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(pathStyle.Render(truncate(listen.SanitizeDisplay(line), m.width)) + "\n")
	}
	return b.String()
}

func (m model) shortPrompt() string {
	return fmt.Sprintf("Kill PID %d? [y/N]", m.confirmEntry.PID)
}

func (m model) canShowConfirmation() bool {
	return m.width >= lipgloss.Width(m.shortPrompt())+4 && m.height >= 9+detailLines
}

func (m model) confirmPrompt() string {
	if !m.canShowConfirmation() {
		return truncate("Resize to confirm or Esc to cancel", max(1, m.width-4))
	}
	e := m.confirmEntry
	long := fmt.Sprintf("Kill %s (pid %d)?  y / n", dash(listen.SanitizeDisplay(e.Name)), e.PID)
	if lipgloss.Width(long) <= m.width-4 {
		return long
	}
	return m.shortPrompt()
}
