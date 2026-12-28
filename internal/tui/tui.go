package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/yutat23/lsoff/internal/listen"
)

const autoInterval = 2 * time.Second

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
	gen int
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

type model struct {
	all         []listen.Entry
	rows        []viewRow
	cursor      int
	offset      int
	width       int
	height      int
	addrExtra   int
	filter      textinput.Model
	filtering   bool
	confirm     bool
	status      string
	statusGen   int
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

	// Capture all details together so an in-flight reload cannot retarget
	// either the confirmation or the action.
	confirmEntry  listen.Entry
	confirmOthers []string
	killing       bool
	quitPending   bool
	help          bool
	helpOffset    int
}

// Options holds the initial CLI filters.
type Options struct {
	TCP, UDP             bool
	OnlyPID, NonLoopback bool
	Query                string
}

// Run starts the interactive TUI.
func Run(opts Options) error {
	m := newModel(opts)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func newModel(opts Options) model {
	ti := textinput.New()
	ti.Placeholder = "/ to search"
	ti.Prompt = "Search: "
	ti.SetValue(opts.Query)
	m := model{
		filter:      ti,
		loading:     true,
		loadGen:     1,
		wantTCP:     opts.TCP,
		wantUDP:     opts.UDP,
		onlyPID:     opts.OnlyPID,
		nonLoopback: opts.NonLoopback,
		expanded:    make(map[groupKey]bool),
	}
	if opts.Query != "" {
		m.filtering = true
		m.filter.Focus()
	}
	return m
}

func (m model) Init() tea.Cmd {
	return m.loadCmd(m.loadGen)
}

func (m model) loadCmd(gen int) tea.Cmd {
	return func() tea.Msg {
		entries, err := listen.List()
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
	m.statusGen++
	m.err = nil
	m.status = s
}

func (m *model) setActionError(err error) {
	m.statusGen++
	m.status = ""
	m.err = err
}

func (m model) autoTick() tea.Cmd {
	if !m.auto {
		return nil
	}
	gen := m.autoGen
	return tea.Tick(autoInterval, func(t time.Time) tea.Msg { return tickMsg{t: t, gen: gen} })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.fitFilter()
		m.fitAddress()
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
		m.killing = false
		quit := m.quitPending
		m.quitPending = false
		if msg.err != nil {
			m.setActionError(msg.err)
			return m, nil
		}
		if quit {
			return m, tea.Quit
		}
		m.setStatus(fmt.Sprintf("killed pid %d", msg.pid))
		return m.beginLoad()

	case openedMsg:
		// A delayed browser failure must not replace newer action feedback.
		if msg.err != nil && msg.gen == m.statusGen {
			m.setActionError(fmt.Errorf("open %s: %w", msg.url, msg.err))
		}
		return m, nil

	case tickMsg:
		// A tick from a chain armed before the last auto-refresh toggle is
		// stale: dropping it (without re-arming) keeps exactly one chain alive.
		if !m.auto || msg.gen != m.autoGen {
			return m, nil
		}
		if m.confirm || m.killing {
			return m, m.autoTick()
		}
		if m.loading {
			return m, m.autoTick()
		}
		m, cmd := m.beginLoad()
		return m, tea.Batch(cmd, m.autoTick())

	case tea.MouseMsg:
		if m.killing || m.help {
			return m, nil
		}
		return m.updateMouse(msg)

	case tea.KeyMsg:
		if m.killing {
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				m.quitPending = true
				m.setStatus("waiting for kill before quitting...")
			}
			return m, nil
		}
		if m.help {
			return m.updateHelp(msg)
		}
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
