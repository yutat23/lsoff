package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderFooterRule(width int) string {
	n := width
	if n < 1 {
		n = 1
	}
	return shortcutSep.Render(strings.Repeat("─", n))
}

type shortcutItem struct {
	key   string
	label string
	style lipgloss.Style
}

func renderShortcuts(width int) string {
	enter := "enter"
	if width > 0 && width < 100 {
		enter = "↵"
	}

	// Higher-priority actions survive when the terminal shrinks.
	items := []shortcutItem{
		{"q", "quit", shortcutQuit},
		{"?", "help", shortcutKey},
		{"/", "search", shortcutKey},
		{"x", "kill", shortcutDanger},
		{"o", "open", shortcutKey},
		{"e", "scope", shortcutKey},
		{"j/k", "move", shortcutKey},
		{enter, "expand", shortcutKey},
		{"y", "copy", shortcutKey},
		{"p", "pid", shortcutKey},
		{"a", "auto-refresh", shortcutKey},
		{"r", "reload", shortcutKey},
		{"s", "sort", shortcutKey},
		{"4/6", "ip", shortcutKey},
	}
	n, used := 0, 2
	for _, item := range items {
		if n > 0 {
			used += 3
		}
		used += lipgloss.Width(item.key) + 1 + lipgloss.Width(item.label)
		if width > 0 && used > width {
			break
		}
		n++
	}
	line := joinShortcuts(items[:max(1, n)])

	style := shortcutBar
	if width > 0 {
		// Width pads the bar to the terminal but wraps a longer line onto
		// extra lines, which would grow the view; MaxWidth alone cuts it.
		if lipgloss.Width(" "+line) <= width {
			style = style.Width(width)
		}
		style = style.MaxWidth(width)
	}
	return style.Render(" " + line)
}

func joinShortcuts(items []shortcutItem) string {
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = it.style.Render(it.key) + shortcutLabel.Render(" "+it.label)
	}
	return strings.Join(parts, shortcutSep.Render(" · "))
}

func (m model) footer() string {
	var text string
	switch {
	case m.confirm:
		text = "Esc cancel"
		if m.canShowConfirmation() {
			text = "n cancel · y kill · Esc cancel"
		}
	case m.killing:
		text = "Waiting for kill · q quit when done"
	case m.filtering:
		text = "Enter apply · Esc clear · ↑/↓ move"
	default:
		return renderShortcuts(m.width)
	}
	return shortcutBar.Render(truncate(text, m.width))
}
