package tui

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/yutat23/lsoff/internal/browser"
	"github.com/yutat23/lsoff/internal/listen"
)

const (
	viewFilterY  = 1
	viewHeaderY  = 2
	viewRowsY    = 3
	detailLines  = 5
	autoInterval = 2 * time.Second
)

// Table grid, in terminal cells. The tree connectors (├─ / └─) are two cells
// wide, so the mark column is markWidth wide and narrower marks (▸ / ▾ / none)
// are padded to it. That keeps PROTO and every column after it on the header's
// grid for parent and child rows alike. formatHeader and formatRow must use the
// widths these offsets are built from; TestRowsAlignWithHeader checks that.
const (
	markWidth   = 2
	colProtoX   = 1 + markWidth + 1 // leading space, mark, space
	colPortX    = colProtoX + 5 + 2 // PROTO is 5 cells ("PROTO"), then a 2-cell gap
	colAddrX    = colPortX + 5 + 2
	colPIDX     = colAddrX + 21 + 2
	colProjectX = colPIDX + 7 + 2
	colProcessX = colProjectX + 14 + 2
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	pathStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	headerRow  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("249"))
	tcpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	udpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	scopeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	selStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("63"))
	confirmBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("203")).
			Padding(0, 1)
	shortcutKey    = lipgloss.NewStyle()
	shortcutDanger = lipgloss.NewStyle().Foreground(lipgloss.Color("168"))
	shortcutQuit   = lipgloss.NewStyle()
	shortcutLabel  = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	shortcutSep    = lipgloss.NewStyle().Foreground(lipgloss.Color("239"))
	shortcutBar    = lipgloss.NewStyle()
)

type loadedMsg struct {
	gen     int
	entries []listen.Entry
	err     error
}

type killedMsg struct {
	pid int
	err error
}

type openedMsg struct {
	url string
	err error
}

// tickMsg carries the generation of the auto-refresh chain that scheduled it.
// Toggling auto-refresh bumps model.autoGen, so ticks from a chain armed by an
// earlier toggle are recognised as stale and dropped instead of re-arming a
// second chain.
type tickMsg struct {
	t   time.Time
	gen int
}

// IPFamilyFilter is the mutually exclusive address-family view filter.
type IPFamilyFilter uint8

const (
	IPFamilyAll IPFamilyFilter = iota
	IPFamilyV4
	IPFamilyV6
)

type model struct {
	all         []listen.Entry
	rows        []viewRow
	cursor      int
	offset      int
	width       int
	height      int
	filter      textinput.Model
	filtering   bool
	confirm     bool
	status      string
	loading     bool
	loadGen     int
	wantTCP     bool
	wantUDP     bool
	onlyPID     bool
	nonLoopback bool
	ipFamily    IPFamilyFilter
	auto        bool
	autoGen     int
	sortKey     listen.SortKey
	sortDesc    bool
	expanded    map[groupKey]bool

	// err is the failure of the last user action (a kill, copy, or open) and
	// loadErr that of the last load. They are kept apart so a successful
	// reload can clear its own earlier failure without erasing an action
	// error the user has not read yet; that one stays until the next action
	// that reports something (see setStatus) or r.
	err     error
	loadErr error

	// countStatus is the socket-count message the last reload produced. A
	// reload may replace the status only while it still shows its own output
	// (or nothing, or the refresh placeholder), so it never erases feedback
	// about a user action such as "killed pid N".
	countStatus string

	// confirmID and confirmName are the kill target captured when x opened the
	// confirmation. A reload already in flight can land while the dialog is
	// open and move the cursor onto a different process, so the box and y use
	// this snapshot rather than whatever row is selected at that moment.
	confirmID   listen.Ident
	confirmName string
}

// Run starts the interactive TUI.
func Run(tcp, udp, onlyPID, nonLoopback bool, query string) error {
	m := newModel(tcp, udp, onlyPID, nonLoopback, query)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func newModel(tcp, udp, onlyPID, nonLoopback bool, query string) model {
	ti := textinput.New()
	ti.Placeholder = "/ to search"
	ti.CharLimit = 80
	ti.Prompt = "Search: "
	ti.SetValue(query)
	m := model{
		filter:      ti,
		loading:     true,
		loadGen:     1,
		wantTCP:     tcp,
		wantUDP:     udp,
		onlyPID:     onlyPID,
		nonLoopback: nonLoopback,
		expanded:    make(map[groupKey]bool),
	}
	if query != "" {
		m.filtering = true
		m.filter.Focus()
	}
	return m
}

func (m model) Init() tea.Cmd {
	return m.loadCmd(m.loadGen)
}

func (m model) loadCmd(gen int) tea.Cmd {
	tcp, udp := m.wantTCP, m.wantUDP
	return func() tea.Msg {
		entries, err := listen.List()
		if err == nil {
			entries = listen.FilterProto(entries, tcp, udp)
		}
		return loadedMsg{gen: gen, entries: entries, err: err}
	}
}

// refreshingStatus is the placeholder r shows until its reload lands.
const refreshingStatus = "refreshing..."

func (m model) beginLoad() (model, tea.Cmd) {
	m.loadGen++
	m.loading = true
	return m, m.loadCmd(m.loadGen)
}

// setStatus reports the outcome of a user action. The new feedback replaces
// an earlier action error: View shows an error in preference to the status,
// so a stale kill, copy, or open failure would otherwise hide it. Reloads never call
// this, which is what lets an action error survive auto-refresh.
func (m *model) setStatus(s string) {
	m.err = nil
	m.status = s
}

func (m model) autoTick() tea.Cmd {
	if !m.auto {
		return nil
	}
	gen := m.autoGen
	return tea.Tick(autoInterval, func(t time.Time) tea.Msg { return tickMsg{t: t, gen: gen} })
}

// killOne terminates one process. Tests replace it so no real process dies.
var killOne = listen.Kill

// writeClipboard copies text for y. Tests replace it so they never touch the
// real clipboard.
var writeClipboard = clipboard.WriteAll

// openURL opens a URL in the default browser for o. Tests replace it so they
// never launch a real browser.
var openURL = browser.Open

// now returns the current time for uptime formatting. Tests replace it for
// deterministic rendering.
var now = time.Now

func killCmd(id listen.Ident) tea.Cmd {
	return func() tea.Msg {
		return killedMsg{pid: id.PID, err: killOne(id)}
	}
}

func openCmd(u string) tea.Cmd {
	return func() tea.Msg {
		return openedMsg{url: u, err: openURL(u)}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.fitFilter()
		m.clamp()
		return m, nil

	case loadedMsg:
		if msg.gen != m.loadGen {
			return m, nil
		}
		m.loading = false
		m.loadErr = msg.err
		if msg.err == nil {
			m.all = msg.entries
			m.applyFilter()
			count := fmt.Sprintf("%d listening sockets", len(m.all))
			if m.status == "" || m.status == refreshingStatus || m.status == m.countStatus {
				m.status = count
			}
			m.countStatus = count
		}
		return m, nil

	case killedMsg:
		if msg.err != nil {
			m.status = ""
			m.err = msg.err
			return m, nil
		}
		m.setStatus(fmt.Sprintf("killed pid %d", msg.pid))
		return m.beginLoad()

	case openedMsg:
		if msg.err != nil {
			m.status = ""
			m.err = fmt.Errorf("open %s: %w", msg.url, msg.err)
		}
		return m, nil

	case tickMsg:
		// A tick from a chain armed before the last auto-refresh toggle is
		// stale: dropping it (without re-arming) keeps exactly one chain alive.
		if !m.auto || msg.gen != m.autoGen {
			return m, nil
		}
		if m.confirm {
			return m, m.autoTick()
		}
		if m.loading {
			return m, m.autoTick()
		}
		m, cmd := m.beginLoad()
		return m, tea.Batch(cmd, m.autoTick())

	case tea.MouseMsg:
		return m.updateMouse(msg)

	case tea.KeyMsg:
		if m.confirm {
			return m.updateConfirm(msg)
		}
		if m.filtering {
			return m.updateFilter(msg)
		}
		return m.updateTable(msg)
	}
	return m, nil
}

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
			key := sortKeyAtX(msg.X)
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

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		// Kill what the user confirmed, not the row under the cursor now: a
		// reload during the dialog may have retargeted the cursor. If the
		// confirmed process is already gone, listen.Kill reports that itself.
		id := m.confirmID
		m.closeConfirm()
		if id.PID <= 0 {
			m.setStatus("no process to kill")
			return m, nil
		}
		if id.Start == 0 {
			m.setStatus("process identity unknown (refusing to kill)")
			return m, nil
		}
		return m, killCmd(id)
	case "n", "N", "esc", "q":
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
	m.confirmID = listen.Ident{}
	m.confirmName = ""
}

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
			m.status = ""
			m.err = fmt.Errorf("copy: %w", err)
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
			m.status = ""
			m.err = fmt.Errorf("open: %w", err)
			return m, nil
		}
		m.setStatus("opening " + u)
		return m, openCmd(u)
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
		if e.Start == 0 {
			m.setStatus("process identity unknown (refusing to kill)")
			return m, nil
		}
		m.confirm = true
		m.confirmID = e.Ident()
		m.confirmName = dash(listen.SanitizeDisplay(e.Name))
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

// sortKeyAtX maps a header click to a column. The gap before a column belongs
// to the column on its left.
func sortKeyAtX(x int) listen.SortKey {
	switch {
	case x < colPortX:
		return listen.SortProto
	case x < colAddrX:
		return listen.SortPort
	case x < colPIDX:
		return listen.SortAddr
	case x < colProjectX:
		return listen.SortPID
	case x < colProcessX:
		return listen.SortProject
	default:
		return listen.SortName
	}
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
	entries := m.all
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
// lines (rule and shortcuts): 8 + detailLines = 13 lines total.
func (m model) pageSize() int {
	h := m.height - (8 + detailLines)
	if h < 1 {
		return 1
	}
	return h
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

func (m model) View() string {
	if m.width == 0 {
		return "loading..."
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

	b.WriteString(m.filter.View() + "\n")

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
	if e, ok := m.selected(); ok {
		svc := listen.ServiceName(e.Proto, e.Port)
		if svc == "" {
			svc = strings.Join(listen.SearchTerms(e.Proto, e.Port), ", ")
		}
		// Every detail line is prefixed with a 6-cell label, so its value gets
		// width-6 cells. Without this a long macOS bundle path wraps in the
		// terminal and pushes the footer off screen.
		detail := max(1, m.width-6)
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
		// Render the captured target so the box always names exactly what y
		// will kill, even if a reload has since moved the cursor.
		msg := fmt.Sprintf("Kill %s (pid %d)?  y / n", m.confirmName, m.confirmID.PID)
		// The box adds a border and one cell of padding on each side.
		b.WriteString(confirmBox.Render(truncate(msg, max(8, m.width-4))) + "\n")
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
	b.WriteString(renderShortcuts(m.width))
	return b.String()
}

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

	all := []shortcutItem{
		{"/", "search", shortcutKey},
		{"j/k", "move", shortcutKey},
		{enter, "expand", shortcutKey},
		{"p", "pid", shortcutKey},
		{"y", "copy", shortcutKey},
		{"a", "auto-refresh", shortcutKey},
		{"r", "reload", shortcutKey},
		{"s", "sort", shortcutKey},
		{"x", "kill", shortcutDanger},
		{"q", "quit", shortcutQuit},
		{"4/6", "ip", shortcutKey},
	}
	variants := [][]shortcutItem{
		all,
		{all[0], all[1], all[2], all[3], all[4], all[5], all[6], all[8], all[9], all[10]},
		{all[0], all[1], all[2], all[3], all[4], all[5], all[8], all[9], all[10]},
		{all[0], all[1], all[2], all[3], all[4], all[8], all[9], all[10]},
		{all[0], all[1], all[2], all[3], all[8], all[9], all[10]},
		{all[0], all[1], all[2], all[8], all[9], all[10]},
		{all[0], all[1], all[8], all[9], all[10]},
		{all[0], all[8], all[9]},
		{all[0], all[9]},
		{all[9]},
	}
	line := joinShortcuts(variants[len(variants)-1])
	for _, items := range variants {
		candidate := joinShortcuts(items)
		if width <= 0 || lipgloss.Width(candidate)+2 <= width {
			line = candidate
			break
		}
	}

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
	proto := fmt.Sprintf("%-5s", e.Proto.String())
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
	if r.nonLoopback {
		if afterScope, ok := strings.CutPrefix(afterProto, portAndAddr+scopeMark); ok {
			return mark + protoCell(e.Proto) + portAndAddr + scopeStyle.Render(scopeMark) + afterScope
		}
	}
	return mark + protoCell(e.Proto) + afterProto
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
