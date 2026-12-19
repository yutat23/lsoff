package tui

import (
	"errors"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/yutat23/lsoff/internal/listen"
)

func killTestModel() model {
	m := newModel(Options{TCP: true})
	m.loading = false
	m.width, m.height = 40, 24
	m.fitFilter()
	pid := os.Getpid() + 100
	m.all = []listen.Entry{
		{PID: pid, Start: 100, Name: strings.Repeat("長", 50), Port: 3000, Addr: "127.0.0.1"},
		{PID: pid, Start: 100, Proto: listen.UDP, Port: 5000, Addr: "::1"},
	}
	m.applyFilter()
	return m
}

func press(m *model, key string) tea.Cmd {
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	*m = next.(model)
	return cmd
}

func TestConfirmationPreservesPIDAndHiddenListeners(t *testing.T) {
	m := killTestModel()
	press(&m, "x")
	v := listen.SanitizeDisplay(m.View())
	if !strings.Contains(v, m.shortPrompt()) || !strings.Contains(v, "udp [::1]:5000") {
		t.Fatal(v)
	}
	m.width = 16
	if cmd := press(&m, "y"); cmd != nil || !m.confirm {
		t.Fatal("confirmed without room for PID")
	}
	press(&m, "n")
	if m.confirm || len(m.confirmOthers) > 0 {
		t.Fatal("cancel did not clear snapshot")
	}
}

func TestQuitWaitsForKill(t *testing.T) {
	for _, err := range []error{nil, errors.New("failed")} {
		m := killTestModel()
		press(&m, "x")
		if cmd := press(&m, "y"); cmd == nil || !m.killing {
			t.Fatal("kill not started")
		}
		for _, k := range []string{"x", "y", "q"} {
			if cmd := press(&m, k); cmd != nil || m.confirm {
				t.Fatal("action during kill", k)
			}
		}
		if !m.quitPending {
			t.Fatal("quit not queued")
		}
		next, cmd := m.Update(killedMsg{err: err})
		m = next.(model)
		if m.killing || m.quitPending {
			t.Fatal("stuck in kill")
		}
		if err == nil {
			if cmd == nil {
				t.Fatal("quit not resumed")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("expected quit")
			}
		} else if cmd != nil || m.err != err {
			t.Fatal("quit hid failure")
		}
	}
}

func TestTUIRejectsUnsafeTarget(t *testing.T) {
	for _, bad := range []string{"backend", "udp", "conflict"} {
		m := killTestModel()
		switch bad {
		case "backend":
			m.all[0].Name = "com.docker.backend"
		case "udp":
			m.wantTCP = false
			m.all[0].Proto = listen.UDP
			m.all[0].UDPUnverified = true
		case "conflict":
			m.all[1].Start++
		}
		m.applyFilter()
		press(&m, "x")
		if m.confirm || m.err == nil {
			t.Fatal(bad, "target was not rejected")
		}
	}
}

func TestQueryIsNotClippedToViewport(t *testing.T) {
	prefix := strings.Repeat("x", 90)
	m := newModel(Options{Query: prefix + "B"})
	m.width = 40
	m.fitFilter()
	m.all = []listen.Entry{{Name: prefix + "B"}, {Name: prefix + "C"}}
	m.applyFilter()
	if len(m.rows) != 1 || m.rows[0].e.Name != prefix+"B" || lipgloss.Width(m.filter.View()) > 40 {
		t.Fatal("search truncated or wrapped")
	}
}

func TestHelpAndBind(t *testing.T) {
	m := killTestModel()
	m.width = 80
	m.height = 18
	m.all[0].Addr = "2001:db8:1234:1234:1234:1234:1234:1234"
	m.applyFilter()
	if !strings.Contains(m.View(), "["+m.all[0].Addr+"]:3000  Specific address") {
		t.Fatal(m.View())
	}
	press(&m, "?")
	press(&m, "x")
	if !m.help || m.confirm || !strings.Contains(m.View(), "non-loopback") {
		t.Fatal(m.View())
	}
	press(&m, "G")
	if !strings.Contains(m.View(), "quit (outside search)") || lipgloss.Height(m.View()) > m.height {
		t.Fatal(m.View())
	}
	press(&m, "?")
	if m.help {
		t.Fatal("help remained open")
	}
}

func TestConfirmationFooterAndDelayedErrors(t *testing.T) {
	m := killTestModel()
	m.width = 160
	m.fitFilter()
	press(&m, "x")
	v := listen.SanitizeDisplay(m.View())
	if strings.Contains(v, "y copy") || !strings.Contains(v, "y kill") {
		t.Fatal(v)
	}
	press(&m, "y")
	m.loadErr = errors.New("old load")
	next, _ := m.Update(openedMsg{err: errors.New("old browser error")})
	m = next.(model)
	if !strings.Contains(m.View(), "killing pid") {
		t.Fatal(m.View())
	}
	press(&m, "q")
	if !strings.Contains(m.View(), "waiting for kill before quitting") {
		t.Fatal(m.View())
	}
}

func TestMixedScopeGroupDetails(t *testing.T) {
	m := killTestModel()
	m.width = 120
	m.all[1] = m.all[0]
	m.all[1].Addr = "::"
	m.applyFilter()
	if !strings.Contains(m.View(), "Group includes non-loopback") || strings.Contains(m.View(), "Loopback only") {
		t.Fatal(m.View())
	}
	press(&m, "l")
	if !strings.Contains(m.View(), "Loopback only") {
		t.Fatal(m.View())
	}
}

func TestWideEditAfterHome(t *testing.T) {
	for _, width := range []int{40, 80} {
		m := newModel(Options{Query: strings.Repeat("a", 100)})
		m.width, m.height = width, 24
		m.fitFilter()
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyHome})
		m = next.(model)
		press(&m, "日")
		line := strings.Split(m.View(), "\n")[viewFilterY]
		if lipgloss.Width(line) > width || !strings.HasPrefix(m.filter.Value(), "日") {
			t.Fatalf("query wrapped or lost: %q", line)
		}
	}
}

func TestLateOpenerDoesNotHideKillError(t *testing.T) {
	m := killTestModel()
	stubOpen(t, errors.New("old browser failure"))
	open := press(&m, "o")
	press(&m, "x")
	press(&m, "y")
	failed := errors.New("kill rejected")
	next, _ := m.Update(killedMsg{err: failed})
	next, _ = next.Update(open())
	if next.(model).err != failed {
		t.Fatal("late opener overwrote kill failure")
	}
}
