package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yutat23/lsoff/internal/listen"
)

func TestParseArgsEmpty(t *testing.T) {
	cfg, err := parseArgs(nil)
	if err != nil || cfg.ports != nil || cfg.json || cfg.kill {
		t.Fatalf("%+v err=%v", cfg, err)
	}
}

func TestParseArgsPortAndFlags(t *testing.T) {
	cfg, err := parseArgs([]string{"-t", "--json", "8080"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.ports, []listen.PortRange{{Lo: 8080, Hi: 8080}}) {
		t.Fatalf("ports=%v", cfg.ports)
	}
	if !cfg.tcp || cfg.udp || !cfg.json {
		t.Fatalf("%+v", cfg)
	}
}

func TestParseArgsPID(t *testing.T) {
	cfg, err := parseArgs([]string{"-p"})
	if err != nil || !cfg.pid {
		t.Fatalf("-p: %+v err=%v", cfg, err)
	}
	cfg, err = parseArgs([]string{"--pid"})
	if err != nil || !cfg.pid {
		t.Fatalf("--pid: %+v err=%v", cfg, err)
	}
	if _, err := parseArgs([]string{"--process"}); err == nil {
		t.Fatal("expected error: --process is not a flag")
	}
}

// stubEntries replaces the socket source so CLI behaviour is testable without
// depending on what the machine happens to be listening on.
func stubEntries(t *testing.T, entries []listen.Entry) {
	t.Helper()
	prev := listAll
	listAll = func() ([]listen.Entry, error) { return entries, nil }
	t.Cleanup(func() { listAll = prev })
}

func pidFixture() []listen.Entry {
	return []listen.Entry{
		{Proto: listen.TCP, Port: 2222, Addr: "0.0.0.0", PID: 0, Name: ""},
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 41233, Name: "node", Project: "lsoff"},
	}
}

func TestRunPIDFiltersTable(t *testing.T) {
	stubEntries(t, pidFixture())
	var out, errw bytes.Buffer
	if err := run([]string{"-p"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-p: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("want header + 1 row, got %d lines:\n%s", len(lines), out.String())
	}
	if !strings.Contains(lines[1], "41233") || !strings.Contains(lines[1], "node") {
		t.Fatalf("pid row missing: %q", lines[1])
	}
	if strings.Contains(out.String(), "2222") {
		t.Fatalf("unknown-PID row not filtered:\n%s", out.String())
	}
}

func TestRunPIDFiltersJSON(t *testing.T) {
	stubEntries(t, pidFixture())
	var out, errw bytes.Buffer
	if err := run([]string{"-p", "-j"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-p -j: %v", err)
	}
	var got []map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if len(got) != 1 {
		t.Fatalf("want 1 entry, got %d: %s", len(got), out.String())
	}
	if got[0]["pid"].(float64) != 41233 || got[0]["port"].(float64) != 8080 {
		t.Fatalf("wrong entry kept: %s", out.String())
	}
}

// -p is a view filter, so an empty result is an empty view, not an error.
func TestRunPIDEmptyExitsZero(t *testing.T) {
	stubEntries(t, []listen.Entry{{Proto: listen.TCP, Port: 2222, Addr: "0.0.0.0", PID: 0}})

	var out, errw bytes.Buffer
	if err := run([]string{"-p"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-p with no PID rows should exit 0: %v", err)
	}
	if !strings.Contains(out.String(), "PROTO") || strings.Contains(out.String(), "2222") {
		t.Fatalf("want an empty table:\n%s", out.String())
	}

	out.Reset()
	if err := run([]string{"-p", "-j"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-p -j with no PID rows should exit 0: %v", err)
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("want []: %q", out.String())
	}
}

// A port or query is a lookup, so no match still exits 1 even with -p.
func TestRunPIDWithLookupStillExitsOne(t *testing.T) {
	stubEntries(t, pidFixture())
	for _, args := range [][]string{{"-p", "8081"}, {"-p", "-j", "8081"}, {"-p", "redis"}} {
		var out, errw bytes.Buffer
		err := run(args, strings.NewReader(""), &out, &errw)
		var ee *exitError
		if !errors.As(err, &ee) || ee.code != 1 {
			t.Fatalf("%v: err=%v, want exit 1", args, err)
		}
	}
}

func TestParseArgsNonLoopback(t *testing.T) {
	cfg, err := parseArgs([]string{"-e"})
	if err != nil || !cfg.nonLoopback {
		t.Fatalf("-e: %+v err=%v", cfg, err)
	}
	cfg, err = parseArgs([]string{"--non-loopback"})
	if err != nil || !cfg.nonLoopback {
		t.Fatalf("--non-loopback: %+v err=%v", cfg, err)
	}
}

func scopeFixture() []listen.Entry {
	return []listen.Entry{
		{Proto: listen.TCP, Port: 2222, Addr: "0.0.0.0", PID: 10, Name: "sshd"},
		{Proto: listen.TCP, Port: 5432, Addr: "192.168.1.10", PID: 20, Name: "postgres"},
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 30, Name: "node"},
		{Proto: listen.TCP, Port: 8081, Addr: "::1", PID: 31, Name: "vite"},
		{Proto: listen.TCP, Port: 9000, Addr: "", PID: 40, Name: "mystery"},
	}
}

func TestRunNonLoopbackFiltersTable(t *testing.T) {
	stubEntries(t, scopeFixture())
	var out, errw bytes.Buffer
	if err := run([]string{"-e"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-e: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header + 2 rows, got %d lines:\n%s", len(lines), out.String())
	}
	if !strings.Contains(out.String(), "sshd") || !strings.Contains(out.String(), "postgres") {
		t.Fatalf("non-loopback rows missing:\n%s", out.String())
	}
	for _, hidden := range []string{"8080", "8081", "9000"} {
		if strings.Contains(out.String(), hidden) {
			t.Fatalf("loopback or unknown row %s not filtered:\n%s", hidden, out.String())
		}
	}
}

func TestRunNonLoopbackFiltersJSON(t *testing.T) {
	stubEntries(t, scopeFixture())
	var out, errw bytes.Buffer
	if err := run([]string{"-e", "-j"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-e -j: %v", err)
	}
	var got []map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %d: %s", len(got), out.String())
	}
	if got[0]["port"].(float64) != 2222 || got[0]["bind_scope"] != "any" {
		t.Fatalf("wrong first entry: %s", out.String())
	}
	if got[1]["port"].(float64) != 5432 || got[1]["bind_scope"] != "specific" {
		t.Fatalf("wrong second entry: %s", out.String())
	}
}

// -e is a view filter, so an empty result is an empty view, not an error.
func TestRunNonLoopbackEmptyExitsZero(t *testing.T) {
	stubEntries(t, []listen.Entry{{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 30, Name: "node"}})

	var out, errw bytes.Buffer
	if err := run([]string{"-e"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-e with only loopback rows should exit 0: %v", err)
	}
	if !strings.Contains(out.String(), "PROTO") || strings.Contains(out.String(), "8080") {
		t.Fatalf("want an empty table:\n%s", out.String())
	}

	out.Reset()
	if err := run([]string{"-e", "-j"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-e -j with only loopback rows should exit 0: %v", err)
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("want []: %q", out.String())
	}
}

// A port or query is a lookup, so no match still exits 1 even with -e.
func TestRunNonLoopbackWithLookupStillExitsOne(t *testing.T) {
	stubEntries(t, scopeFixture())
	for _, args := range [][]string{{"-e", "8080"}, {"-e", "-j", "8080"}, {"-e", "node"}} {
		var out, errw bytes.Buffer
		err := run(args, strings.NewReader(""), &out, &errw)
		var ee *exitError
		if !errors.As(err, &ee) || ee.code != 1 {
			t.Fatalf("%v: err=%v, want exit 1", args, err)
		}
	}
}

func TestRunKillNonLoopbackNarrowsTarget(t *testing.T) {
	stubEntries(t, []listen.Entry{
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 11, Start: 1, Name: "node"},
		{Proto: listen.TCP, Port: 8080, Addr: "0.0.0.0", PID: 22, Start: 2, Name: "node"},
	})
	var killed []int
	stubKill(t, func(id listen.Ident) error {
		killed = append(killed, id.PID)
		return nil
	})
	var out, errw bytes.Buffer
	if err := run([]string{"-k", "-y", "-e", "8080"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("err=%v", err)
	}
	if len(killed) != 1 || killed[0] != 22 {
		t.Fatalf("killed=%v, want [22]", killed)
	}
}

func TestParseArgsKill(t *testing.T) {
	cfg, err := parseArgs([]string{"-k", "-y", "80"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.kill || !cfg.yes || !slices.Equal(cfg.ports, []listen.PortRange{{Lo: 80, Hi: 80}}) {
		t.Fatalf("%+v", cfg)
	}
	cfg, err = parseArgs([]string{"-k", "3000-3001"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.kill || !slices.Equal(cfg.ports, []listen.PortRange{{Lo: 3000, Hi: 3001}}) {
		t.Fatalf("%+v", cfg)
	}
	for _, args := range [][]string{{"-k"}, {"-k", "node"}} {
		_, err := parseArgs(args)
		if err == nil || !strings.Contains(err.Error(), "-k requires a port or port list") {
			t.Fatalf("%v: got err=%v, want -k requires a port or port list", args, err)
		}
	}
	if _, err := parseArgs([]string{"-k", "--json", "80"}); err == nil {
		t.Fatal("expected error: -k with --json")
	}
	if _, err := parseArgs([]string{"-y"}); err == nil {
		t.Fatal("expected error: -y without -k")
	}
}

func TestParseArgsPortLists(t *testing.T) {
	valid := []struct {
		arg  string
		want []listen.PortRange
	}{
		{"3000-3010", []listen.PortRange{{Lo: 3000, Hi: 3010}}},
		{"3000,5173", []listen.PortRange{{Lo: 3000, Hi: 3000}, {Lo: 5173, Hi: 5173}}},
		{"3000,8000-8010", []listen.PortRange{{Lo: 3000, Hi: 3000}, {Lo: 8000, Hi: 8010}}},
	}
	for _, tc := range valid {
		cfg, err := parseArgs([]string{tc.arg})
		if err != nil {
			t.Fatalf("%s: unexpected err=%v", tc.arg, err)
		}
		if !slices.Equal(cfg.ports, tc.want) || cfg.query != "" {
			t.Fatalf("%s: ports=%v query=%q, want %v", tc.arg, cfg.ports, cfg.query, tc.want)
		}
	}

	for _, bad := range []string{"3000,,3001", "3010-3000", "3000-70000"} {
		if _, err := parseArgs([]string{bad}); err == nil {
			t.Fatalf("%s: expected error", bad)
		}
		// Malformed port lists exit 2 (plain error, not exitError).
		var out, errw bytes.Buffer
		err := run([]string{bad}, strings.NewReader(""), &out, &errw)
		if err == nil {
			t.Fatalf("run(%s): expected error", bad)
		}
		var ee *exitError
		if errors.As(err, &ee) {
			t.Fatalf("run(%s): want plain error (exit 2), got exitError %d", bad, ee.code)
		}
	}

	for _, q := range []string{"foo-bar", "3000,abc"} {
		cfg, err := parseArgs([]string{q})
		if err != nil || cfg.query != q || cfg.ports != nil {
			t.Fatalf("%s: %+v err=%v", q, cfg, err)
		}
	}

	// Literal search for text that looks like a port range uses -q.
	cfg, err := parseArgs([]string{"-q", "3000-3010"})
	if err != nil || cfg.query != "3000-3010" || cfg.ports != nil {
		t.Fatalf("-q 3000-3010: %+v err=%v", cfg, err)
	}

	// Leading '-' stays an unknown flag.
	if _, err := parseArgs([]string{"-3000"}); err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("-3000: got err=%v, want unknown flag", err)
	}
}

func TestParseArgsInvalid(t *testing.T) {
	if _, err := parseArgs([]string{"8080", "80"}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := parseArgs([]string{"--nope"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseArgsQuery(t *testing.T) {
	cfg, err := parseArgs([]string{"nginx"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.query != "nginx" || cfg.ports != nil {
		t.Fatalf("%+v", cfg)
	}
	cfg, err = parseArgs([]string{"-q", "node 8080", "-t"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.query != "node 8080" || !cfg.tcp {
		t.Fatalf("%+v", cfg)
	}
	cfg, err = parseArgs([]string{"--query=Chrome"})
	if err != nil || cfg.query != "Chrome" {
		t.Fatalf("%+v %v", cfg, err)
	}
}

func TestRunJSONNoMatch(t *testing.T) {
	var out, errw bytes.Buffer
	err := run([]string{"--json", "1"}, strings.NewReader(""), &out, &errw)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != 1 {
		t.Fatalf("err=%v", err)
	}
}

func TestRunJSONShape(t *testing.T) {
	var buf bytes.Buffer
	entries := []listen.Entry{
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 9, Name: "node", Path: "/bin/node"},
	}
	if err := listen.FormatJSON(&buf, entries); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["proto"] != "tcp" || got[0]["port"].(float64) != 8080 {
		t.Fatalf("%s", buf.String())
	}
}

func TestConfirmKillYesNo(t *testing.T) {
	var errw bytes.Buffer
	ok, err := confirmKill(strings.NewReader("y\n"), &errw, []int{12})
	if err != nil || !ok {
		t.Fatalf("yes: ok=%v err=%v", ok, err)
	}
	ok, err = confirmKill(strings.NewReader("n\n"), &errw, []int{12})
	if err != nil || ok {
		t.Fatalf("no: ok=%v err=%v", ok, err)
	}
}

func TestRunHelpVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-h"}, strings.NewReader(""), &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage:") {
		t.Fatalf("help: %s", out.String())
	}
	out.Reset()
	if err := run([]string{"-v"}, strings.NewReader(""), &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "lsoff ") {
		t.Fatalf("version: %s", out.String())
	}
}

// TestUsageListsTUIKeys: the TUI: section of -h fell behind the key handlers
// in internal/tui. Pin the keys it used to miss, and the two-column layout.
func TestUsageListsTUIKeys(t *testing.T) {
	_, section, ok := strings.Cut(usage(), "\nTUI:\n")
	if !ok {
		t.Fatalf("no TUI: section:\n%s", usage())
	}
	var keys []string
	for _, line := range strings.Split(strings.TrimRight(section, "\n"), "\n") {
		// Two-space indent, a 23-cell key column, then the description.
		r := []rune(line)
		if len(r) < 26 || string(r[:2]) != "  " || r[24] != ' ' || r[25] == ' ' {
			t.Fatalf("misaligned TUI line: %q", line)
		}
		keys = append(keys, string(r[2:25]))
	}
	col := strings.Join(keys, "\n")
	for _, want := range []string{
		"ctrl+f", "enter while searching", "ctrl+p", "ctrl+n", "ctrl+u", "ctrl+d",
		"pgup", "pgdn", "g / G", "home", "end", "click a row", "4 / 6", "click ▸",
		"← / →", "ctrl+r", "q / ctrl+c",
	} {
		if !strings.Contains(col, want) {
			t.Fatalf("usage TUI: section does not list %q:\n%s", want, section)
		}
	}
	// Single-letter keys like "e" would match inside "enter" or "home" under
	// substring search, so check the trimmed key column directly.
	keySet := make(map[string]bool, len(keys))
	for _, k := range keys {
		keySet[strings.TrimSpace(k)] = true
	}
	for _, want := range []string{"p", "e", "o"} {
		if !keySet[want] {
			t.Fatalf("usage TUI: section does not list %q:\n%s", want, section)
		}
	}
}

// A bare number that cannot be a port is a typo, not a search term.
func TestParseArgsOutOfRangePort(t *testing.T) {
	for _, arg := range []string{"65536", "99999999999"} {
		cfg, err := parseArgs([]string{arg})
		if err == nil {
			t.Fatalf("%s: want error, got %+v", arg, cfg)
		}
		want := "invalid port \"" + arg + "\" (must be 0-65535)"
		if err.Error() != want {
			t.Fatalf("%s: got %q, want %q", arg, err.Error(), want)
		}
	}
	// Not all digits, so still a search term.
	cfg, err := parseArgs([]string{"8080a"})
	if err != nil || cfg.query != "8080a" || cfg.ports != nil {
		t.Fatalf("8080a: %+v err=%v", cfg, err)
	}
	// The boundary values are still ports.
	for _, arg := range []string{"0", "65535"} {
		cfg, err := parseArgs([]string{arg})
		if err != nil || len(cfg.ports) != 1 {
			t.Fatalf("%s: %+v err=%v", arg, cfg, err)
		}
	}
}

// An out-of-range port exits 2 (the generic error path), not 1.
func TestRunOutOfRangePortExitsTwo(t *testing.T) {
	stubEntries(t, pidFixture())
	var out, errw bytes.Buffer
	err := run([]string{"65536"}, strings.NewReader(""), &out, &errw)
	if err == nil {
		t.Fatal("want error")
	}
	var ee *exitError
	if errors.As(err, &ee) {
		t.Fatalf("want a plain error (exit 2), got exitError code %d", ee.code)
	}
	if !strings.Contains(err.Error(), "invalid port") {
		t.Fatalf("got %v", err)
	}
}

func stubKill(t *testing.T, fn func(listen.Ident) error) {
	t.Helper()
	prev := killOne
	killOne = func(e listen.Entry) error { return fn(e.Ident()) }
	t.Cleanup(func() { killOne = prev })
}

func killFixture() []listen.Entry {
	return []listen.Entry{
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 11, Start: 1, Name: "node"},
		{Proto: listen.TCP, Port: 8080, Addr: "::1", PID: 22, Start: 2, Name: "node"},
	}
}

// A failure on one PID must not hide the ones that were killed.
func TestRunKillReportsEachPID(t *testing.T) {
	stubEntries(t, killFixture())
	stubKill(t, func(id listen.Ident) error {
		if id.PID == 11 {
			return errors.New("operation not permitted")
		}
		return nil
	})
	var out, errw bytes.Buffer
	err := run([]string{"-k", "-y", "8080"}, strings.NewReader(""), &out, &errw)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != 1 {
		t.Fatalf("err=%v, want exit 1", err)
	}
	if ee.msg != "" {
		t.Fatalf("msg should be empty (already printed), got %q", ee.msg)
	}
	got := errw.String()
	if !strings.Contains(got, "pid 11: operation not permitted\n") {
		t.Fatalf("missing failure line:\n%s", got)
	}
	if !strings.Contains(got, "killed pid 22\n") {
		t.Fatalf("missing success line:\n%s", got)
	}
	if i, j := strings.Index(got, "pid 11:"), strings.Index(got, "killed pid 22"); i > j {
		t.Fatalf("results out of order:\n%s", got)
	}
}

func TestRunKillAllSucceed(t *testing.T) {
	stubEntries(t, killFixture())
	var killed []int
	stubKill(t, func(id listen.Ident) error {
		killed = append(killed, id.PID)
		return nil
	})
	var out, errw bytes.Buffer
	if err := run([]string{"-k", "-y", "8080"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("err=%v", err)
	}
	if len(killed) != 2 || killed[0] != 11 || killed[1] != 22 {
		t.Fatalf("killed=%v", killed)
	}
	if !strings.Contains(errw.String(), "killed pid 11\n") || !strings.Contains(errw.String(), "killed pid 22\n") {
		t.Fatalf("%s", errw.String())
	}
}

// Without -y the prompt still gates the kill.
func TestRunKillConfirmation(t *testing.T) {
	stubEntries(t, killFixture())
	var killed []int
	stubKill(t, func(id listen.Ident) error {
		killed = append(killed, id.PID)
		return nil
	})
	var out, errw bytes.Buffer
	if err := run([]string{"-k", "8080"}, strings.NewReader("y\n"), &out, &errw); err != nil {
		t.Fatalf("confirmed kill: %v", err)
	}
	if len(killed) != 2 {
		t.Fatalf("killed=%v", killed)
	}
	if !strings.Contains(errw.String(), "Kill 2 processes") {
		t.Fatalf("no prompt:\n%s", errw.String())
	}

	killed = nil
	out.Reset()
	errw.Reset()
	err := run([]string{"-k", "8080"}, strings.NewReader("n\n"), &out, &errw)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != 1 {
		t.Fatalf("declined: err=%v", err)
	}
	if len(killed) != 0 {
		t.Fatalf("declined but killed %v", killed)
	}
	if !strings.Contains(errw.String(), "cancelled") {
		t.Fatalf("%s", errw.String())
	}
}

func dockerEntry(port uint16, addr, name string) listen.Entry {
	return listen.Entry{
		Proto: listen.TCP, Port: port, Addr: addr, Name: "docker:" + name,
		Source: listen.SourceDocker, ContainerID: name + "-id",
	}
}

// Docker rows have no PID by design, so "try as root" would send the user the
// wrong way: the message must name the container and docker stop instead.
func TestRunKillDockerOnlyPointsAtDockerStop(t *testing.T) {
	stubKill(t, func(id listen.Ident) error {
		t.Fatalf("killed %+v for a Docker-only port", id)
		return nil
	})
	cases := []struct {
		name    string
		entries []listen.Entry
		want    string
	}{
		{
			"one container on v4 and v6",
			[]listen.Entry{dockerEntry(8080, "0.0.0.0", "web"), dockerEntry(8080, "::", "web")},
			"no process ids to kill: published by Docker container web; lsoff cannot stop containers (use docker stop web)",
		},
		{
			"two containers, escape sanitized",
			[]listen.Entry{dockerEntry(8080, "0.0.0.0", "web"), dockerEntry(8080, "127.0.0.1", "d\x1b[31mb")},
			"no process ids to kill: published by Docker containers web, db; lsoff cannot stop containers (use docker stop web db)",
		},
		{
			"container beside an unknown pid",
			[]listen.Entry{dockerEntry(8080, "0.0.0.0", "web"), {Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1"}},
			"no process ids to kill: published by Docker container web; lsoff cannot stop containers (use docker stop web); other listeners have an unknown pid (try as root)",
		},
	}
	for _, c := range cases {
		stubEntries(t, c.entries)
		var out, errw bytes.Buffer
		err := run([]string{"-k", "-y", "8080"}, strings.NewReader(""), &out, &errw)
		var ee *exitError
		if !errors.As(err, &ee) || ee.code != 1 {
			t.Fatalf("%s: err=%v, want exit 1", c.name, err)
		}
		if ee.msg != c.want {
			t.Fatalf("%s:\ngot  %q\nwant %q", c.name, ee.msg, c.want)
		}
	}
}

func TestRunKillUnknownPIDSuggestsRoot(t *testing.T) {
	stubEntries(t, []listen.Entry{{Proto: listen.TCP, Port: 2222, Addr: "0.0.0.0"}})
	var out, errw bytes.Buffer
	err := run([]string{"-k", "-y", "2222"}, strings.NewReader(""), &out, &errw)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != 1 || ee.msg != "no process ids to kill (try as root)" {
		t.Fatalf("err=%v", err)
	}
}

// A Docker row on the same port must not get in the way of killing a real
// process there.
func TestRunKillRealProcessBesideDocker(t *testing.T) {
	stubEntries(t, []listen.Entry{
		dockerEntry(8080, "0.0.0.0", "web"),
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 11, Start: 1, Name: "node"},
	})
	var killed []int
	stubKill(t, func(id listen.Ident) error {
		killed = append(killed, id.PID)
		return nil
	})
	var out, errw bytes.Buffer
	if err := run([]string{"-k", "-y", "8080"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("err=%v", err)
	}
	if len(killed) != 1 || killed[0] != 11 {
		t.Fatalf("killed=%v", killed)
	}
	if errw.String() != "skipping 1 listener with no pid (Docker or unknown owner)\nkilled pid 11\n" {
		t.Fatalf("%q", errw.String())
	}
}

func TestRunPortListPartialMatchAndNoMatch(t *testing.T) {
	stubEntries(t, []listen.Entry{
		{Proto: listen.TCP, Port: 3000, Addr: "127.0.0.1", PID: 10, Name: "web"},
		{Proto: listen.TCP, Port: 5432, Addr: "127.0.0.1", PID: 20, Name: "postgres"},
		{Proto: listen.TCP, Port: 8080, Addr: "127.0.0.1", PID: 30, Name: "api"},
	})

	// Partial match exits 0 and prints only the matching rows.
	var out, errw bytes.Buffer
	if err := run([]string{"3000,3001,8080"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("partial match: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header + 2 rows, got %d:\n%s", len(lines), out.String())
	}
	if !strings.Contains(out.String(), "3000") || !strings.Contains(out.String(), "8080") {
		t.Fatalf("missing expected rows:\n%s", out.String())
	}
	if strings.Contains(out.String(), "5432") || strings.Contains(out.String(), "3001") {
		t.Fatalf("unexpected row or not-found line:\n%s", out.String())
	}
	if errw.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", errw.String())
	}

	// JSON output with a port list.
	out.Reset()
	if err := run([]string{"-j", "3000,8080"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("json port list: %v", err)
	}
	var got []map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if len(got) != 2 || got[0]["port"].(float64) != 3000 || got[1]["port"].(float64) != 8080 {
		t.Fatalf("json=%s", out.String())
	}

	// No match on a port list / range exits 1 with "no listeners on ports ...".
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"8081"}, "no listeners on port 8081"},
		{[]string{"-q", "redis", "8080"}, `no listeners on port 8080 matching "redis"`},
		{[]string{"8081,3001-3010"}, "no listeners on ports 3001-3010,8081"},
		{[]string{"-q", "redis", "3000-3010,8080"}, `no listeners on ports 3000-3010,8080 matching "redis"`},
	}
	for _, tc := range cases {
		out.Reset()
		errw.Reset()
		err := run(tc.args, strings.NewReader(""), &out, &errw)
		var ee *exitError
		if !errors.As(err, &ee) || ee.code != 1 || ee.msg != tc.want {
			t.Fatalf("%v: got err=%v, want exit 1 %q", tc.args, err, tc.want)
		}
	}
}

func TestRunKillSamePIDAcrossPortsKilledOnce(t *testing.T) {
	stubEntries(t, []listen.Entry{
		{Proto: listen.TCP, Port: 3000, Addr: "127.0.0.1", PID: 42, Start: 10, Name: "node"},
		{Proto: listen.TCP, Port: 3000, Addr: "::1", PID: 42, Start: 10, Name: "node"},
		{Proto: listen.TCP, Port: 3001, Addr: "127.0.0.1", PID: 42, Start: 10, Name: "node"},
		{Proto: listen.TCP, Port: 3001, Addr: "::1", PID: 42, Start: 10, Name: "node"},
	})
	var killed []listen.Ident
	stubKill(t, func(id listen.Ident) error {
		killed = append(killed, id)
		return nil
	})
	var out, errw bytes.Buffer
	if err := run([]string{"-k", "-y", "3000-3001"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("err=%v", err)
	}
	if !slices.Equal(killed, []listen.Ident{{PID: 42, Start: 10}}) {
		t.Fatalf("killed=%v, want [{42 10}]", killed)
	}
	if errw.String() != "killed pid 42\n" {
		t.Fatalf("errw=%q", errw.String())
	}
}

func TestRunKillPIDConflict(t *testing.T) {
	// PID 10 has conflicting Start tokens across matched rows; PID 20 is clean.
	stubEntries(t, []listen.Entry{
		{Proto: listen.TCP, Port: 3000, Addr: "127.0.0.1", PID: 10, Start: 100, Name: "old"},
		{Proto: listen.TCP, Port: 3001, Addr: "127.0.0.1", PID: 10, Start: 101, Name: "new"},
		{Proto: listen.TCP, Port: 3002, Addr: "127.0.0.1", PID: 20, Start: 200, Name: "ok"},
	})
	var killed []listen.Ident
	stubKill(t, func(id listen.Ident) error {
		killed = append(killed, id)
		return nil
	})
	var out, errw bytes.Buffer
	err := run([]string{"-k", "-y", "3000-3002"}, strings.NewReader(""), &out, &errw)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != 1 {
		t.Fatalf("err=%v, want exit 1", err)
	}
	if !slices.Equal(killed, []listen.Ident{{PID: 20, Start: 200}}) {
		t.Fatalf("killed=%v, want [{20 200}]", killed)
	}
	wantConflict := "pid 10: process identity differs between rows (pid reused?); not killing\n"
	if !strings.Contains(errw.String(), wantConflict) {
		t.Fatalf("missing conflict line:\n%s", errw.String())
	}
	if !strings.Contains(errw.String(), "killed pid 20\n") {
		t.Fatalf("missing kill of clean pid:\n%s", errw.String())
	}

	// Conflicts with no other targets exit 1 without asking for confirmation.
	stubEntries(t, []listen.Entry{
		{Proto: listen.TCP, Port: 3000, Addr: "127.0.0.1", PID: 10, Start: 100, Name: "old"},
		{Proto: listen.TCP, Port: 3001, Addr: "127.0.0.1", PID: 10, Start: 101, Name: "new"},
	})
	killed = nil
	out.Reset()
	errw.Reset()
	err = run([]string{"-k", "3000-3001"}, strings.NewReader("y\n"), &out, &errw)
	if !errors.As(err, &ee) || ee.code != 1 {
		t.Fatalf("conflict-only: err=%v, want exit 1", err)
	}
	if len(killed) != 0 {
		t.Fatalf("conflict-only killed %v", killed)
	}
	if strings.Contains(errw.String(), "Kill ") {
		t.Fatalf("should not prompt when only conflicts exist:\n%s", errw.String())
	}
	if !strings.Contains(errw.String(), wantConflict) {
		t.Fatalf("missing conflict line:\n%s", errw.String())
	}
}

func TestRunKillAlsoListensNotice(t *testing.T) {
	stubEntries(t, []listen.Entry{
		// Matched rows (port 3000-3001, TCP).
		{Proto: listen.TCP, Port: 3000, Addr: "127.0.0.1", PID: 123, Start: 50, Name: "no\x1b[31mde"},
		{Proto: listen.TCP, Port: 3001, Addr: "127.0.0.1", PID: 123, Start: 50, Name: "no\x1b[31mde"},
		// Extra listeners on the same process (including duplicate addr and UDP filtered out by -t).
		{Proto: listen.UDP, Port: 5353, Addr: "0.0.0.0", PID: 123, Start: 50, Name: "node"},
		{Proto: listen.TCP, Port: 9229, Addr: "127.0.0.1", PID: 123, Start: 50, Name: "node"},
		{Proto: listen.TCP, Port: 9229, Addr: "::1", PID: 123, Start: 50, Name: "node"},
		{Proto: listen.UDP, Port: 3000, Addr: "127.0.0.1", PID: 123, Start: 50, Name: "node"},
		{Proto: listen.TCP, Port: 9999, Addr: "127.0.0.1", PID: 124, Start: 99, Name: "other"},
		// Unrelated process with no extra listeners.
		{Proto: listen.TCP, Port: 3001, Addr: "::1", PID: 456, Start: 60, Name: "vite"},
	})
	stubKill(t, func(id listen.Ident) error { return nil })

	var out, errw bytes.Buffer
	if err := run([]string{"-k", "-t", "3000-3001"}, strings.NewReader("y\n"), &out, &errw); err != nil {
		t.Fatalf("err=%v", err)
	}
	got := errw.String()
	wantNotice := "pid 123 (node) also listens on tcp/9229, udp/3000, udp/5353\n"
	if !strings.Contains(got, wantNotice) {
		t.Fatalf("missing or wrong also-listens notice:\ngot:  %q\nwant substring: %q", got, wantNotice)
	}
	if strings.Contains(got, "9999") {
		t.Fatalf("different Start token leaked into notice:\n%s", got)
	}
	if strings.Contains(got, "pid 456 (vite) also listens") {
		t.Fatalf("unexpected notice for pid 456:\n%s", got)
	}
	if strings.Index(got, wantNotice) > strings.Index(got, "Kill 2 processes") {
		t.Fatalf("also-listens notice must appear before confirmation:\n%s", got)
	}

	// Also printed when -y skips the confirmation prompt.
	out.Reset()
	errw.Reset()
	if err := run([]string{"-k", "-y", "-t", "3000-3001"}, strings.NewReader(""), &out, &errw); err != nil {
		t.Fatalf("-y err=%v", err)
	}
	if !strings.Contains(errw.String(), wantNotice) {
		t.Fatalf("-y missing also-listens notice:\n%s", errw.String())
	}
}

func TestRunKillRequiresYesWithoutTTY(t *testing.T) {
	stubEntries(t, []listen.Entry{
		{Proto: listen.TCP, Port: 3000, Addr: "127.0.0.1", PID: 11, Start: 1, Name: "node"},
		{Proto: listen.TCP, Port: 3001, Addr: "127.0.0.1", PID: 22, Start: 2, Name: "node"},
	})
	called := false
	stubKill(t, func(id listen.Ident) error {
		called = true
		return nil
	})
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	var out, errw bytes.Buffer
	err = run([]string{"-k", "3000-3001"}, r, &out, &errw)
	if err == nil || !strings.Contains(err.Error(), "refusing to kill without -y") {
		t.Fatalf("got err=%v, want non-TTY refusal", err)
	}
	if called {
		t.Fatal("killOne called without -y on non-TTY stdin")
	}
}

func TestFilteredKillSafety(t *testing.T) {
	pid := os.Getpid() + 100
	e := listen.Entry{PID: pid, Start: 11, Port: 3000, Addr: "0.0.0.0", Name: "web"}
	unverified := e
	unverified.Proto = listen.UDP
	unverified.UDPUnverified = true
	backend := e
	backend.Name = "com.docker.backend"
	for _, tc := range []struct {
		rows   []listen.Entry
		reason string
	}{
		{[]listen.Entry{backend, dockerEntry(3000, "0.0.0.0", "web")}, "Docker Desktop"},
		{[]listen.Entry{unverified}, "UDP peer unknown"},
		{[]listen.Entry{e, {PID: pid, Start: 22, Port: 3001, Addr: "127.0.0.1"}}, "process identity differs"},
	} {
		stubEntries(t, tc.rows)
		stubKill(t, func(listen.Ident) error { t.Fatal("unsafe kill"); return nil })
		var out, errw bytes.Buffer
		err := run([]string{"-k", "-p", "-e", "-y", "3000-3001"}, strings.NewReader(""), &out, &errw)
		var ee *exitError
		if !errors.As(err, &ee) || ee.code != 1 || !strings.Contains(errw.String(), tc.reason) {
			t.Fatalf("%s: got %v / %s", tc.reason, err, errw.String())
		}
	}
}

func TestFilteredAddressNotice(t *testing.T) {
	stubEntries(t, []listen.Entry{
		{Port: 8080, Addr: "192.168.1.10", PID: 42, Start: 123},
		{Port: 8080, Addr: "127.0.0.1", PID: 42, Start: 123},
	})
	stubKill(t, func(listen.Ident) error { t.Fatal("cancelled"); return nil })
	var out, errw bytes.Buffer
	err := run([]string{"-k", "-e", "8080"}, strings.NewReader("n\n"), &out, &errw)
	if err == nil || !strings.Contains(errw.String(), "also has filtered sockets: tcp 127.0.0.1:8080\nKill ") {
		t.Fatalf("got %v %s", err, errw.String())
	}
}

func TestPortListSpacing(t *testing.T) {
	cfg, err := parseArgs([]string{"3000 - 3010,  8080"})
	if err != nil || listen.FormatPorts(cfg.ports) != "3000-3010,8080" {
		t.Fatalf("%+v %v", cfg, err)
	}
	for _, bad := range []string{"3000,  ", "3000 - 30 10", "3000, ,4000"} {
		if _, err := parseArgs([]string{bad}); err == nil {
			t.Errorf("malformed list accepted: %q", bad)
		}
	}
	cfg, err = parseArgs([]string{"3000 3010"})
	if err != nil || cfg.query != "3000 3010" {
		t.Fatal("lost AND search")
	}
}

func TestOtherUnverifiedUDPNotice(t *testing.T) {
	tcp := listen.Entry{PID: 42, Start: 1, Port: 80, Addr: "127.0.0.1"}
	udp := listen.Entry{PID: 42, Start: 1, Port: 53000, Proto: listen.UDP, Addr: "::1", UDPUnverified: true}
	var msg bytes.Buffer
	printOtherListeners(&msg, []listen.Ident{tcp.Ident()}, []listen.Entry{tcp}, []listen.Entry{tcp, udp})
	if !strings.Contains(msg.String(), "udp? [::1]:53000") || strings.Contains(msg.String(), "listens on") {
		t.Fatal(msg.String())
	}
}
