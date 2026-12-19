package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/yutat23/lsoff/internal/listen"
)

// now returns the current time for uptime formatting. Tests replace it for
// deterministic rendering.
var now = time.Now

func (m model) View() string {
	if m.width == 0 {
		return "loading..."
	}

	if m.help {
		return m.helpView()
	}
	var b strings.Builder
	title := titleStyle.Render("lsoff")
	arrow := "↑"
	if m.sortDesc {
		arrow = "↓"
	}
	flags := protoLabel(m.wantTCP, m.wantUDP)
	if m.onlyPID {
		flags += "  pid"
	}
	if m.nonLoopback {
		flags += "  non-loopback"
	}
	meta := []string{fmt.Sprintf("  %d/%d%s%s  %s%s", len(m.rows), len(m.all), flags, ipFamilyLabel(m.ipFamily), m.sortKey.String(), arrow)}
	if m.auto {
		meta = append(meta, "  auto")
	}
	if m.loading {
		meta = append(meta, "  loading")
	}
	b.WriteString(title + renderParts(meta, m.width-lipgloss.Width("lsoff"), helpStyle) + "\n")

	b.WriteString(lipgloss.NewStyle().MaxWidth(m.width).Render(m.filter.View()) + "\n")

	b.WriteString(headerRow.Render(m.formatHeader()) + "\n")

	ps := m.pageSize()
	end := min(m.offset+ps, len(m.rows))
	if len(m.rows) == 0 {
		b.WriteString(helpStyle.Render(truncate("  no matching listeners", m.width)) + "\n")
	} else {
		for i := m.offset; i < end; i++ {
			b.WriteString(m.formatRow(m.rows[i], i == m.cursor) + "\n")
		}
	}

	// The confirm box is three lines where the status line is one. A normal
	// view is height-1 lines, so dropping this spacer while it is open makes
	// the view exactly height lines without scrolling or shrinking the rows.
	if !m.confirm {
		b.WriteString("\n")
	}
	if m.confirm {
		b.WriteString(m.confirmDetails())
	} else if r, ok := m.selectedRow(); ok {
		e := r.e
		svc := listen.ServiceName(e.Proto, e.Port)
		if svc == "" {
			svc = strings.Join(listen.SearchTerms(e.Proto, e.Port), ", ")
		}
		// Every detail line is prefixed with a 6-cell label, so its value gets
		// width-6 cells. Without this a long macOS bundle path wraps in the
		// terminal and pushes the footer off screen.
		detail := max(1, m.width-6)
		b.WriteString(pathStyle.Render("BIND  "+truncate(bindDetail(r), detail)) + "\n")
		b.WriteString(pathStyle.Render("SVC   "+dash(truncate(svc, detail))) + "\n")
		if e.Source == listen.SourceDocker {
			// The container fields come from the Docker Engine API. Sanitize
			// them here like the process fields rather than relying on
			// internal/docker's validation to keep escapes off the terminal.
			b.WriteString(pathStyle.Render("SRC   docker") + "\n")
			b.WriteString(pathStyle.Render("PORT  "+truncate(listen.SanitizeDisplay(fmt.Sprintf("%d/%s", e.ContainerPort, e.ContainerProtocol)), detail)) + "\n")
			b.WriteString(pathStyle.Render("ID    "+dash(truncate(listen.SanitizeDisplay(e.ContainerID), detail))) + "\n")
			b.WriteString(pathStyle.Render("UP    -") + "\n")
		} else {
			b.WriteString(pathStyle.Render("PATH  "+dash(truncate(listen.SanitizeDisplay(e.Path), detail))) + "\n")
			b.WriteString(pathStyle.Render("CMD   "+dash(truncate(listen.SanitizeDisplay(e.Cmdline), detail))) + "\n")
			b.WriteString(pathStyle.Render("CWD   "+dash(truncate(listen.SanitizeDisplay(listen.ShortCwd(e.Cwd)), detail))) + "\n")
			b.WriteString(pathStyle.Render("UP    "+truncate(formatStartDetail(e.StartTime, now()), detail)) + "\n")
		}
	} else {
		b.WriteString(strings.Repeat("\n", detailLines))
	}

	switch {
	case m.confirm:
		b.WriteString(confirmBox.Render(m.confirmPrompt()) + "\n")
	case m.killing:
		b.WriteString(helpStyle.Render(truncate(m.status, m.width)) + "\n")
	case m.err != nil:
		// The action error comes first: it is what the user is waiting to
		// read, and once their next action replaces it a failing load shows.
		b.WriteString(errStyle.Render(truncate(listen.SanitizeDisplay(m.err.Error()), m.width)) + "\n")
	case m.loadErr != nil:
		b.WriteString(errStyle.Render(truncate(listen.SanitizeDisplay(m.loadErr.Error()), m.width)) + "\n")
	case m.status != "":
		b.WriteString(okStyle.Render(truncate(listen.SanitizeDisplay(m.status), m.width)) + "\n")
	default:
		b.WriteString("\n")
	}

	b.WriteString(renderFooterRule(m.width) + "\n")
	b.WriteString(m.footer())
	return b.String()
}

func protoLabel(tcp, udp bool) string {
	switch {
	case tcp && !udp:
		return "  tcp"
	case udp && !tcp:
		return "  udp"
	default:
		return ""
	}
}

// formatHeader and formatRow keep the column grid at every width, so header
// clicks and the fold hit-test stay valid; a terminal too narrow for the grid
// cuts the line at its edge instead of wrapping it onto the next row.
func (m model) formatHeader() string {
	return truncate(fmt.Sprintf("%s%-5s  %5s  %-21s  %7s  %-14s  %s",
		strings.Repeat(" ", colProtoX), "PROTO", "PORT", "ADDRESS", "PID", "PROJECT", "PROCESS"), m.width)
}

func (m model) formatRow(r viewRow, selected bool) string {
	e := r.e
	name := listen.SanitizeDisplay(e.Name)
	if name == "" {
		name = "-"
	}
	if r.hidden > 0 {
		name = fmt.Sprintf("%s  +%d", name, r.hidden)
	}
	proj := listen.SanitizeDisplay(e.Project)
	if proj == "" {
		proj = "-"
	}
	maxName := max(8, m.width-colProcessX)
	// Text columns are truncated and padded by display width: CJK characters
	// take two cells, so %-21s / %-14s would shift every column after them.
	// ADDRESS keeps its 21-cell column width: 19 cells for the address, one
	// space, and a 1-cell ASCII "!" marker for non-loopback rows (ambiguous-
	// width symbols would shift columns on CJK terminals).
	name = truncate(name, maxName)
	addr := padRight(truncate(listen.SanitizeDisplay(e.Addr), 19), 19)
	scopeMark := " "
	if r.nonLoopback {
		scopeMark = "!"
	}
	proto := fmt.Sprintf("%-5s", e.ProtoLabel())
	portAndAddr := fmt.Sprintf("  %5d  %s ", e.Port, addr)
	tail := fmt.Sprintf("  %7s  %s  %s", pidCell(e.PID), padRight(truncate(proj, 14), 14), name)
	mark := " " + r.markCell() + " "
	// Cut the plain line before styling it: cutting styled text by cells could
	// split an escape sequence or drop the reset.
	line := truncate(mark+proto+portAndAddr+scopeMark+tail, m.width)
	if selected {
		return selStyle.Render(padRight(line, m.width))
	}
	afterProto, ok := strings.CutPrefix(line, mark+proto)
	if !ok {
		// The cut went into PROTO itself; too narrow to color it.
		return line
	}
	coloredProto := protoCell(e.Proto)
	if e.UDPUnverified {
		coloredProto = udpStyle.Render(proto)
	}
	if r.nonLoopback {
		if afterScope, ok := strings.CutPrefix(afterProto, portAndAddr+scopeMark); ok {
			return mark + coloredProto + portAndAddr + scopeStyle.Render(scopeMark) + afterScope
		}
	}
	return mark + coloredProto + afterProto
}

func protoCell(p listen.Proto) string {
	s := fmt.Sprintf("%-5s", p.String())
	if p == listen.UDP {
		return udpStyle.Render(s)
	}
	return tcpStyle.Render(s)
}

func pidCell(pid int) string {
	if pid <= 0 {
		return "-"
	}
	return fmt.Sprintf("%d", pid)
}

// renderParts renders each part with style, cut together to at most width
// cells. The cut is made on the plain text, so no escape sequence is split, and
// the parts before it are rendered exactly as they would be uncut.
func renderParts(parts []string, width int, style lipgloss.Style) string {
	rest := truncate(strings.Join(parts, ""), width)
	var b strings.Builder
	for _, p := range parts {
		if !strings.HasPrefix(rest, p) {
			break
		}
		b.WriteString(style.Render(p))
		rest = rest[len(p):]
	}
	if rest != "" {
		// What is left is the part the cut went through, ending in "…".
		b.WriteString(style.Render(rest))
	}
	return b.String()
}
