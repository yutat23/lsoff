# lsoff

[English](README.md) | [日本語](README.ja.md)

[![Homebrew version](https://img.shields.io/homebrew/v/lsoff?logo=homebrew)](https://formulae.brew.sh/formula/lsoff)
[![lsoff on The Terminal Index](https://cli.masoko.net/badge/lsoff.svg)](https://cli.masoko.net/tools/lsoff/)

CLI / TUI that lists listening TCP/UDP ports on Windows, Linux, and macOS.

Think of it as a port-focused `lsof`: quickly see who is holding a port, then kill the process if you need to.

![lsoff demo showing IPv4 and IPv6 sockets, filtering non-loopback addresses, searching for Node.js, and cancelling termination after reviewing port 5173](docs/lsoff.gif)

Recorded in xterm with sample data. To try it from the repository root, run `go run -overlay=docs/demo/overlay.json .`. The demo disables process termination, browser launch, and clipboard writes.

## Install

Binaries are attached to [GitHub Releases](https://github.com/yutat23/lsoff/releases) (`lsoff-darwin-arm64`, `lsoff-linux-amd64`, `lsoff-windows-amd64.exe`, …).

### Windows (WinGet)

```powershell
winget install yutat23.lsoff
```

### macOS / Linux (Homebrew)

```bash
brew install lsoff
```

If you installed lsoff from `yutat23/tap`, run `brew update` to switch to the [official formula](https://formulae.brew.sh/formula/lsoff).

### Go install

```bash
go install github.com/yutat23/lsoff@latest
```

### Build from source

```bash
git clone https://github.com/yutat23/lsoff
cd lsoff
go build -o lsoff .
```

A tagged push (`git tag v0.1.0 && git push origin v0.1.0`) builds those binaries and publishes the release.

macOS uses libproc, so CGO is required (enabled by a normal `go build`).

## Usage

```bash
lsoff                    # TUI (prints a table if stdout is not a TTY)
lsoff 8080               # show processes holding port 8080
lsoff 3000-3010          # show processes in an inclusive port range
lsoff 3000,5173,8080     # show processes on several ports
lsoff nginx              # search by name, path, PID, cmdline, project, service…
lsoff -q "node 8080"     # space-separated words are AND
lsoff -t                 # TCP only (TUI)
lsoff -p                 # hide rows with an unknown PID
lsoff -e                 # only listeners not bound to loopback
lsoff -u 53              # UDP port 53
lsoff --json nginx       # search results as JSON
lsoff -k 8080            # kill those processes (with confirmation)
lsoff -k 3000-3010       # kill processes across a port range (with confirmation)
lsoff -k -y 8080         # skip confirmation (required when piped)
lsoff -h
lsoff -v
```

Example output for a port query:

```
PROTO  PORT  ADDRESS      PID    PROJECT  PROCESS  PATH                 CMD                   CWD
tcp    8080  127.0.0.1    41233  lsoff    node     /usr/local/bin/node  /usr/local/bin/node   ~/mywork/lsoff
```

Port arguments accept a single port, a comma-separated list, or inclusive ranges (`3000-3010`, `3000,5173,8080`, `0-65535`). Any argument containing letters is still treated as a search query; use `-q` to search for literal text that looks like a port range (such as `lsoff -q 3000-3010`). Lookups exit 0 if at least one listener matched (printing only the matches), 1 if nothing matched, and 2 if a port or port list is malformed. With `-k`, lsoff prints notices before killing when a target process also listens on other ports outside the matched rows, when matched rows with no PID (Docker containers or unknown owners) are skipped alongside killable processes, or when rows for the same PID carry conflicting process identities (refusing to kill that PID and exiting 1).

Quote the whole argument to allow spaces around separators, for example `lsoff "3000 - 3010, 8080"`. Without separators, `"3000 8080"` is an AND search.

`-k` also warns about filtered addresses on the same port. Identity conflicts are checked across the unfiltered listing. Before termination, the CLI and TUI recheck ownership of the selected socket (one verifiable representative per matched PID in the CLI). An unverifiable owner blocks termination. On Unix, a process that has already exited counts as success. Permission and other inspection errors are reported as failures.

### TUI

| Key / action | What it does |
|------|------|
| `?` | Show or close help (scroll with `↑` / `↓` or `pgup` / `pgdn`) |
| `/` / click `Search:` / `ctrl+f` | Search (port, PID, name, project, path, cmdline; spaces are AND) |
| `enter` while searching | Keep the search and return to the list |
| `↑` / `↓` / `j` / `k` / `ctrl+p` / `ctrl+n` / click / wheel | Move and select (works while searching too) |
| `ctrl+u` / `ctrl+d` / `pgup` / `pgdn` | Move one page up / down (works while searching too) |
| `g` / `G` / `home` / `end` | Jump to the first / last row |
| Click a header | Sort by that column (click again for descending) |
| `s` / `S` | Cycle sort column / toggle ascending-descending |
| `p` | Hide rows with an unknown PID (toggle) |
| `4` | Show IPv4 rows only (press again to clear) |
| `6` | Show IPv6 rows only (press again to clear) |
| `e` | Show non-loopback listeners only (toggle; `!` marks them) |
| `y` | Copy the selected `addr:port` |
| `o` | Open the selected TCP listener in a browser |
| `a` | Auto-refresh every 2 seconds (toggle) |
| `enter` / `space` / click `▸` | Expand or collapse sockets within a group |
| `h` / `l` / `←` / `→` | Collapse / expand |
| `esc` / `ctrl+c` | Clear the search |
| `r` / `ctrl+r` | Reload the list now |
| `x` | Kill the selected process (asks first) |
| `q` / `ctrl+c` | Quit (when not searching) |

In the TUI, `tcp` is green and `udp` is amber. The selected row uses the highlight background instead. The CLI table stays uncolored so it stays script-friendly. Process names, command lines, and paths are sanitized for the terminal (control characters and ANSI/OSC sequences). JSON keeps the original strings.

Multiple bindings for the same logical process or Docker container endpoint (same protocol and port, such as an IPv4 + IPv6 pair) start collapsed as one row with `▸` and a `+N` count. `enter` expands them into a small tree: the head shows `▾`, the last child is drawn with `└─`, and every child before it with `├─`. So a pair of sockets shows a single `└─` child, and three or more chain as `├─`, … , `└─`. Different ports and protocols remain separate groups; Docker groups use the container identity rather than a PID.

The `4` and `6` filters are mutually exclusive. Press the other key to switch families, or press the same key again to show both.

In the TUI, rows bound to a non-loopback address show a red `!` at the end of the `ADDRESS` column; a collapsed group shows `!` if any of its sockets is non-loopback. Pressing `e` (or starting with `lsoff -e`) filters per socket before grouping to show only non-loopback rows (`any` or `specific`). Every row is classified into one of four `bind_scope` values: `any` (`0.0.0.0` / `::`), `loopback` (`127.0.0.0/8`, `::1`, or IPv4-mapped loopback), `specific` (any other single IP, such as a LAN or link-local address), or `unknown` (address is not an IP). This reflects the *bound address*, not network reachability: a host firewall may still block connections, and `::` may or may not also accept IPv4 depending on the OS.

Known service names (http, postgres, redis, vite, …) are searchable and shown on the `SVC` footer line. Ambiguous ports such as 3000 are aliases-only and have no single display name. Historic ports (echo, chargen) are not included. JSON always includes `"bind_scope"` and may include `"service"` when a display name exists.

The TUI detail pane also shows `UP` with the process uptime and local start time (or `-` when unknown or for Docker rows). JSON includes `"start_time"` in UTC RFC3339 and omits it when unknown (for example when permission is denied or on Docker rows). On Linux, the start time is derived from boot time (`btime` in `/proc/stat`) and so is accurate to about a second.

Pressing `o` opens the selected TCP listener in the default browser (for a collapsed group, the representative socket, same as `y`). Wildcard addresses open as `127.0.0.1` (`0.0.0.0`) or `[::1]` (`::`) rather than `localhost`, so an IPv4 socket and an IPv6 socket on the same port do not cross over. Ports `443` and `8443` use `https://`; all other ports use `http://`. UDP listeners and link-local IPv6 addresses (`fe80::/10`) are refused. Opening uses `open` on macOS, `xdg-open` on Linux and other Unix systems, and `ShellExecute` on Windows; over SSH or without a desktop session it fails and shows the error on the status line.

The `BIND` detail shows the endpoint and bind scope. The address on a collapsed group belongs to the representative socket. Search uses the entire query even when it scrolls past the edge.

During confirmation, check the PID, selected socket, project, working directory, uptime and other socket count. Other addresses are shown as space permits. If the prompt cannot fit, enlarge the terminal or press `esc` to cancel. Pressing `q` or `ctrl+c` during termination quits after success. A failure leaves the TUI open with the error.

After `x`, press `y` to confirm, or `n` / `esc` to cancel. Kill verifies that the process is still the same one that was listed: Linux uses `pidfd_open` (the fd refers to that process, not the PID number), macOS checks `pbi_start_tvsec`/`usec` then signals, and Windows checks `CreationTime` on an open process handle. On Unix it sends SIGTERM first, then SIGKILL if that same process is still alive after 2 seconds. On Windows it uses `TerminateProcess`. pid 1 and the lsoff process itself are never killed.

CLI `-k` follows the same rules. If the same PID appears more than once (across ports or IPv4 and IPv6), it is killed only once. When stdin is not a TTY, `-y` is required so a pipe cannot kill by accident.

## Limitations

- **macOS kill is not atomic.** There is no pidfd. lsoff re-reads `pbi_start_tvsec`/`usec` immediately before `kill(2)`, but a PID can still be reused in that tiny window. Linux pidfd and Windows process handles do not have this gap.
- **Windows cmdline/cwd** use `NtQueryInformationProcess`, which Microsoft documents as an internal API that may change. A 64-bit build reads WOW64 (32-bit) process strings from the 32-bit PEB; `ProcessCommandLineInformation` is parsed with the *caller's* pointer size, then PEB `CommandLine` is used as a target-bitness fallback. A 32-bit lsoff cannot inspect 64-bit processes' cmdline or cwd.
- **Version** is baked in at `go build` time. Rebuild after pulling if `lsoff -v` disagrees with `main.go`.

## How it collects data

Listing does not use external commands (`lsof` / `ss` / `netstat`). Opening a listener in a browser with `o` uses the OS opener (`open` on macOS, `xdg-open` on Linux and other Unix systems, `ShellExecute` on Windows).

| OS | API |
|----|-----|
| Linux | `/proc/net/{tcp,tcp6,udp,udp6}`, `/proc/<pid>/{fd,cmdline,cwd}` |
| macOS | `sysctl net.inet.{tcp,udp}.pcblist64` (all listeners), `libproc` (owning process and cwd) and `sysctl kern.procargs2` |
| Windows | IP Helper, `QueryFullProcessImageName`, `NtQueryInformationProcess` (cmdline and cwd) |

Without permission, PID, path, and cmdline may be empty. Run as root / Administrator in that case.

Docker-published ports are supported as well. lsoff supplements kernel socket
discovery with published-port metadata from the local Docker Engine API over a
Unix socket; it does not imply that the container owns a host namespace
socket. If `DOCKER_HOST` is a `unix://` socket, only that socket is used.
Otherwise lsoff tries `/var/run/docker.sock`, `$XDG_RUNTIME_DIR/docker.sock`
(rootless Docker) and `~/.docker/run/docker.sock` (Docker Desktop) in that
order and uses the first one that answers. Any other `DOCKER_HOST` value
(`tcp://`, `ssh://`, `npipe://`, …) disables Docker discovery, because a
remote engine's ports are not listeners on this host. Other runtimes (Colima,
OrbStack, Rancher Desktop, Podman) work by pointing `DOCKER_HOST` at their
`unix://` socket. The current user must have permission to access the socket.
If Docker is absent, no socket is available, or access/API calls fail,
normal host-process discovery continues unchanged.

Docker rows show a container name such as `docker:grafana` in `PROCESS`. The TUI details show the container-side port and protocol, and the container ID. These rows have no PID, so `p` / `-p` hides them, and `x` / `-k` cannot stop containers. Docker rows are classified by their published host IP (all interfaces by default). On Linux, Docker forwards published ports with its own iptables/nftables rules that bypass `ufw` rules, so `any` on a Docker row is usually reachable from the network (see [Docker packet filtering and firewalls](https://docs.docker.com/engine/network/packet-filtering-firewalls/)).

The Docker Desktop shared backend and `docker-proxy` are protected from termination. Matching forwarding processes are merged into the published Docker row. Identifiable forwarders remain protected with `-p` or when the Docker API is unavailable.

UDP has no LISTEN state. On Linux and macOS, only bound UDP sockets without a remote peer are shown. Windows IP Helper does not provide peer state. Host UDP rows can include connected clients and appear as `udp?` (JSON keeps `"proto": "udp"` and adds `"udp_unverified": true`). Neither `x` nor `-k` will terminate a process based solely on such a row, even with `-y`. A matching TCP listener can still qualify the same PID for termination, closing all its sockets. The CLI returns 1 if a PID is refused and still processes other eligible PIDs.

## License

MIT
