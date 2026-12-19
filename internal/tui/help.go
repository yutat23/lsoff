package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// KeyHelp is shared by --help and the interactive help screen.
const KeyHelp = `  ?                      show or close help
  / or click Search      filter as you type
  ctrl+f                 same as /
  enter while searching  keep the filter, return to the list
  ↑/↓ / j/k / wheel      move (arrows or wheel in search)
  ctrl+p / ctrl+n        move up / down
  ctrl+u / ctrl+d        page up / down
  pgup / pgdn            page up / down
  g / G / home / end     first / last row
  click a row            select it
  click header           sort by column
  p                      hide rows with an unknown PID
  4 / 6                  IPv4 / IPv6 only (same key again shows both)
  e                      only non-loopback binds (! does not imply reachability)
  y                      copy addr:port
  o                      open http(s)://addr:port in a browser (TCP)
  a                      auto-refresh every 2s
  s / S                  sort / reverse
  enter / space          expand or collapse a group
  click ▸                expand or collapse a group
  h / l / ← / →          collapse / expand
  esc / ctrl+c           clear search
  r / ctrl+r             reload now
  x                      kill selected process (asks for confirmation)
  y / n / esc            confirm / cancel kill
  q / ctrl+c             quit (outside search)
`

func (m model) helpLines() []string {
	return strings.Split(strings.TrimSuffix(KeyHelp, "\n"), "\n")
}

func (m model) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	step := max(1, m.height-2)
	switch msg.String() {
	case "?", "esc", "q", "ctrl+c", "enter":
		m.help = false
	case "j", "down", "ctrl+n":
		m.helpOffset++
	case "k", "up", "ctrl+p":
		m.helpOffset--
	case "pgdown", "ctrl+d", " ":
		m.helpOffset += step
	case "pgup", "ctrl+u":
		m.helpOffset -= step
	case "home", "g":
		m.helpOffset = 0
	case "end", "G":
		m.helpOffset = len(m.helpLines())
	}
	m.helpOffset = max(0, min(m.helpOffset, len(m.helpLines())-step))
	return m, nil
}

func (m model) helpView() string {
	lines := m.helpLines()
	n := max(0, m.height-2)
	start := max(0, min(m.helpOffset, len(lines)-n))
	end := min(start+n, len(lines))
	title := fmt.Sprintf("lsoff help  %d-%d/%d", start+1, end, len(lines))
	out := []string{titleStyle.Render(truncate(title, m.width))}
	for _, line := range lines[start:end] {
		out = append(out, truncate(line, m.width))
	}
	if m.height > 1 {
		out = append(out, helpStyle.Render(truncate("Esc close   ↑/↓ scroll   PgUp/PgDn page", m.width)))
	}
	return strings.Join(out, "\n")
}
