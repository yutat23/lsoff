package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/yutat23/lsoff/internal/listen"
	"github.com/yutat23/lsoff/internal/tui"
	"golang.org/x/term"
)

var version = "0.1.6"

// listAll is the socket source. Tests replace it with a fixture.
var listAll = listen.List

// killOne terminates one process. Tests replace it so no real process dies.
var killOne = listen.Kill

type config struct {
	tcp         bool
	udp         bool
	pid         bool
	nonLoopback bool
	json        bool
	kill        bool
	yes         bool
	help        bool
	version     bool
	ports       []listen.PortRange
	query       string
}

type exitError struct {
	code int
	msg  string
}

func (e *exitError) Error() string { return e.msg }

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		var ee *exitError
		if errors.As(err, &ee) {
			if ee.msg != "" {
				fmt.Fprintln(os.Stderr, ee.msg)
			}
			os.Exit(ee.code)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string, in io.Reader, out, errw io.Writer) error {
	cfg, err := parseArgs(args)
	if err != nil {
		return err
	}
	if cfg.help {
		fmt.Fprint(out, usage())
		return nil
	}
	if cfg.version {
		fmt.Fprintf(out, "lsoff %s\n", version)
		return nil
	}

	useTUI := len(cfg.ports) == 0 && !cfg.json && !cfg.kill && isTTY(out)
	if useTUI {
		return tui.Run(cfg.tcp, cfg.udp, cfg.pid, cfg.nonLoopback, cfg.query)
	}
	allEntries, err := listAll()
	if err != nil {
		return err
	}
	entries := listen.FilterProto(allEntries, cfg.tcp, cfg.udp)
	if cfg.pid {
		entries = listen.FilterHasPID(entries)
	}
	if cfg.nonLoopback {
		entries = listen.FilterNonLoopback(entries)
	}
	if len(cfg.ports) > 0 {
		entries = listen.FilterPorts(entries, cfg.ports)
	}
	if cfg.query != "" {
		entries = listen.FilterQuery(entries, cfg.query)
	}

	if cfg.kill {
		return runKill(cfg, entries, allEntries, in, out, errw)
	}

	// -p and -e are view filters like -t / -u, so an empty result is not an error.
	// Only an explicit lookup (port or query) that matches nothing exits 1.
	if len(entries) == 0 && (len(cfg.ports) > 0 || cfg.query != "") {
		return &exitError{code: 1, msg: noneFound(cfg)}
	}
	if cfg.json {
		return listen.FormatJSON(out, entries)
	}
	return listen.FormatTable(out, entries)
}

func runKill(cfg config, entries, all []listen.Entry, in io.Reader, out, errw io.Writer) error {
	if len(entries) == 0 {
		return &exitError{code: 1, msg: noneFound(cfg)}
	}
	if err := listen.FormatTable(out, entries); err != nil {
		return err
	}
	ids, conflicts := listen.KillTargets(entries)
	for _, pid := range conflicts {
		fmt.Fprintf(errw, "pid %d: process identity differs between rows (pid reused?); not killing\n", pid)
	}
	if len(ids) == 0 {
		if len(conflicts) > 0 {
			return &exitError{code: 1}
		}
		return &exitError{code: 1, msg: noPIDsToKill(entries)}
	}
	printOtherListeners(errw, ids, entries, all)
	skipped := 0
	for _, e := range entries {
		if e.PID <= 0 {
			skipped++
		}
	}
	if skipped > 0 {
		label := "listeners"
		if skipped == 1 {
			label = "listener"
		}
		fmt.Fprintf(errw, "skipping %d %s with no pid (Docker or unknown owner)\n", skipped, label)
	}
	pids := make([]int, len(ids))
	for i, id := range ids {
		pids[i] = id.PID
	}
	if !cfg.yes {
		ok, err := confirmKill(in, errw, pids)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(errw, "cancelled")
			return &exitError{code: 1}
		}
	}
	failed := len(conflicts) > 0
	for _, id := range ids {
		if err := killOne(id); err != nil {
			fmt.Fprintf(errw, "pid %d: %v\n", id.PID, err)
			failed = true
			continue
		}
		fmt.Fprintf(errw, "killed pid %d\n", id.PID)
	}
	if failed {
		// Each failure or conflict was already reported above.
		return &exitError{code: 1}
	}
	return nil
}

type protoPort struct {
	proto listen.Proto
	port  uint16
}

// printOtherListeners reports sockets owned by each target in the full listing
// that are outside the matched rows, because killing a process closes all of
// its sockets regardless of view or port filters.
func printOtherListeners(errw io.Writer, ids []listen.Ident, matched, all []listen.Entry) {
	for _, id := range ids {
		seenMatched := make(map[protoPort]struct{})
		name := ""
		for _, e := range matched {
			if !sameProcess(id, e) {
				continue
			}
			seenMatched[protoPort{proto: e.Proto, port: e.Port}] = struct{}{}
			if name == "" && e.Name != "" {
				name = listen.SanitizeDisplay(e.Name)
			}
		}
		seenExtra := make(map[protoPort]struct{})
		var extras []protoPort
		for _, e := range all {
			if !sameProcess(id, e) {
				continue
			}
			if name == "" && e.Name != "" {
				name = listen.SanitizeDisplay(e.Name)
			}
			pp := protoPort{proto: e.Proto, port: e.Port}
			if _, ok := seenMatched[pp]; ok {
				continue
			}
			if _, ok := seenExtra[pp]; ok {
				continue
			}
			seenExtra[pp] = struct{}{}
			extras = append(extras, pp)
		}
		if len(extras) == 0 {
			continue
		}
		sort.Slice(extras, func(i, j int) bool {
			if extras[i].proto != extras[j].proto {
				return extras[i].proto < extras[j].proto
			}
			return extras[i].port < extras[j].port
		})
		parts := make([]string, len(extras))
		for i, pp := range extras {
			parts[i] = fmt.Sprintf("%s/%d", pp.proto, pp.port)
		}
		if name != "" {
			fmt.Fprintf(errw, "pid %d (%s) also listens on %s\n", id.PID, name, strings.Join(parts, ", "))
		} else {
			fmt.Fprintf(errw, "pid %d also listens on %s\n", id.PID, strings.Join(parts, ", "))
		}
	}
}

func sameProcess(id listen.Ident, e listen.Entry) bool {
	if e.PID != id.PID {
		return false
	}
	if id.Start != 0 && e.Start != 0 && e.Start != id.Start {
		return false
	}
	return true
}

// noPIDsToKill explains why entries have nothing to kill. Docker rows never
// have a PID, so for them "try as root" is the wrong hint: name the
// containers and point at docker stop instead.
func noPIDsToKill(entries []listen.Entry) string {
	var names []string
	seen := make(map[string]bool)
	unknown := false
	for _, e := range entries {
		if e.Source != listen.SourceDocker {
			unknown = true
			continue
		}
		name := listen.SanitizeDisplay(listen.ContainerName(e))
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "no process ids to kill (try as root)"
	}
	label := "container"
	if len(names) != 1 {
		label = "containers"
	}
	msg := fmt.Sprintf("no process ids to kill: published by Docker %s %s; lsoff cannot stop containers (use docker stop %s)",
		label, strings.Join(names, ", "), strings.Join(names, " "))
	if unknown {
		msg += "; other listeners have an unknown pid (try as root)"
	}
	return msg
}

func confirmKill(in io.Reader, errw io.Writer, pids []int) (bool, error) {
	if f, ok := in.(*os.File); ok && !term.IsTerminal(int(f.Fd())) {
		return false, fmt.Errorf("refusing to kill without -y (stdin is not a TTY)")
	}
	label := "process"
	if len(pids) != 1 {
		label = "processes"
	}
	fmt.Fprintf(errw, "Kill %d %s %v? [y/N] ", len(pids), label, pids)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	s := strings.ToLower(strings.TrimSpace(line))
	return s == "y" || s == "yes", nil
}

func noneFound(cfg config) string {
	hasPorts := len(cfg.ports) > 0
	singlePort := len(cfg.ports) == 1 && cfg.ports[0].Lo == cfg.ports[0].Hi
	switch {
	case singlePort && cfg.query != "":
		return fmt.Sprintf("no listeners on port %d matching %q", cfg.ports[0].Lo, cfg.query)
	case singlePort:
		return fmt.Sprintf("no listeners on port %d", cfg.ports[0].Lo)
	case hasPorts && cfg.query != "":
		return fmt.Sprintf("no listeners on ports %s matching %q", listen.FormatPorts(cfg.ports), cfg.query)
	case hasPorts:
		return fmt.Sprintf("no listeners on ports %s", listen.FormatPorts(cfg.ports))
	case cfg.query != "":
		return fmt.Sprintf("no listeners matching %q", cfg.query)
	default:
		return "no listeners"
	}
}

func isTTY(out io.Writer) bool {
	f, ok := out.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func parseArgs(args []string) (config, error) {
	var cfg config
	var positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			cfg.help = true
			return cfg, nil
		case a == "-v" || a == "--version":
			cfg.version = true
			return cfg, nil
		case a == "-t" || a == "--tcp":
			cfg.tcp = true
		case a == "-u" || a == "--udp":
			cfg.udp = true
		case a == "-p" || a == "--pid":
			cfg.pid = true
		case a == "-e" || a == "--non-loopback":
			cfg.nonLoopback = true
		case a == "-j" || a == "--json":
			cfg.json = true
		case a == "-k" || a == "--kill":
			cfg.kill = true
		case a == "-y" || a == "--yes":
			cfg.yes = true
		case a == "-q" || a == "--query":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("%s requires a value\n\n%s", a, usage())
			}
			i++
			cfg.query = args[i]
		case strings.HasPrefix(a, "--query="):
			cfg.query = strings.TrimPrefix(a, "--query=")
		case strings.HasPrefix(a, "-q="):
			cfg.query = strings.TrimPrefix(a, "-q=")
		case strings.HasPrefix(a, "-"):
			return cfg, fmt.Errorf("unknown flag %s\n\n%s", a, usage())
		default:
			positional = append(positional, a)
		}
	}
	if len(positional) > 1 {
		return cfg, fmt.Errorf("too many arguments\n\n%s", usage())
	}
	if len(positional) == 1 {
		arg := positional[0]
		switch {
		case isDigits(arg):
			n, err := strconv.ParseUint(arg, 10, 16)
			if err != nil {
				// All digits but not a port: a typo, not a search term.
				return cfg, fmt.Errorf("invalid port %q (must be 0-65535)", arg)
			}
			p := uint16(n)
			cfg.ports = []listen.PortRange{{Lo: p, Hi: p}}
		case isPortSpec(arg):
			rs, err := listen.ParsePorts(arg)
			if err != nil {
				return cfg, err
			}
			cfg.ports = rs
		default:
			if cfg.query != "" {
				return cfg, fmt.Errorf("too many search terms (use quotes: %q)", cfg.query+" "+arg)
			}
			cfg.query = arg
		}
	}
	if cfg.kill && len(cfg.ports) == 0 {
		return cfg, fmt.Errorf("-k requires a port or port list\n\n%s", usage())
	}
	if cfg.kill && cfg.json {
		return cfg, fmt.Errorf("cannot combine -k and --json")
	}
	if cfg.yes && !cfg.kill {
		return cfg, fmt.Errorf("-y can only be used with -k")
	}
	return cfg, nil
}

// isDigits reports whether s is one or more ASCII digits.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isPortSpec reports whether s consists only of ASCII digits, ',' and '-' and
// contains at least one digit, so it should be parsed as a port list or range
// rather than treated as a search query.
func isPortSpec(s string) bool {
	hasDigit := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			hasDigit = true
		case c == ',' || c == '-':
		default:
			return false
		}
	}
	return hasDigit
}

func usage() string {
	return `lsoff - list listening TCP/UDP ports

Usage:
  lsoff              interactive TUI (table if stdout is not a TTY)
  lsoff <ports>      show processes on 8080, 3000-3010 or 3000,5173
  lsoff <query>      search by name, project, path, pid, or port substring
  lsoff -k <ports>   kill those processes (asks for confirmation)
  lsoff -h           help
  lsoff -v           version

Flags:
  -t, --tcp            TCP only
  -u, --udp            UDP only
  -p, --pid            hide rows with an unknown PID
  -e, --non-loopback   only listeners not bound to loopback (any or a specific IP)
  -q, --query <str>    search (name, project, path, pid, port); words are AND
  -j, --json           JSON output
  -k, --kill           kill processes on <ports>
  -y, --yes            do not ask before -k (required if stdin is not a TTY)

TUI:
  / or click Search      filter as you type
  ctrl+f                 same as /
  enter while searching  keep the filter, return to the list
  ↑/↓ / j/k / wheel      move
  ctrl+p / ctrl+n        move up / down
  ctrl+u / ctrl+d        page up / down
  pgup / pgdn            page up / down
  g / G / home / end     first / last row
  click a row            select it
  click header           sort by column
  p                      hide rows with an unknown PID
  4 / 6                  IPv4 / IPv6 only (same key again shows both)
  e                      only listeners not bound to loopback (! marks them)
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
  q / ctrl+c             quit (outside search)
`
}
