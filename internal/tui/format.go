package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// formatStartDetail formats the UP detail value as uptime plus local start
// time. A zero start time becomes "-"; a future start time (after a clock
// step) omits the duration rather than showing a negative one.
func formatStartDetail(start, current time.Time) string {
	if start.IsZero() {
		return "-"
	}
	since := start.In(time.Local).Format("2006-01-02 15:04")
	d := current.Sub(start)
	if d < 0 {
		return "since " + since
	}
	return fmt.Sprintf("%s  (since %s)", formatUptime(d), since)
}

// formatUptime formats a non-negative duration using at most two units,
// dropping a zero minor unit (e.g. "45s", "12m", "3h", "3h12m", "2d", "2d4h").
func formatUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	const day = 24 * time.Hour
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int64(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int64(d/time.Minute))
	case d < day:
		h := int64(d / time.Hour)
		m := int64((d % time.Hour) / time.Minute)
		if m == 0 {
			return fmt.Sprintf("%dh", h)
		}
		return fmt.Sprintf("%dh%dm", h, m)
	default:
		days := int64(d / day)
		h := int64((d % day) / time.Hour)
		if h == 0 {
			return fmt.Sprintf("%dd", days)
		}
		return fmt.Sprintf("%dd%dh", days, h)
	}
}

// truncate cuts s to at most n terminal cells, appending "…" (one cell) when
// something was dropped. Width is measured in cells, not runes, so a full-width
// string is never rendered wider than its column.
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > n-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	return b.String() + "…"
}

func padRight(s string, n int) string {
	plain := lipgloss.Width(s)
	if plain >= n {
		return s
	}
	return s + strings.Repeat(" ", n-plain)
}
