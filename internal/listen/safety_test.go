package listen

import (
	"bytes"
	"net"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestKillRestrictions(t *testing.T) {
	e := Entry{PID: os.Getpid() + 100, Start: 23, Port: 9000, Addr: "127.0.0.1", Name: "server"}
	if err := verifyListener(e, []Entry{e}); err != nil {
		t.Fatal(err)
	}
	if err := verifyListener(e, nil); err == nil {
		t.Fatal("accepted closed socket")
	}
	for _, change := range []func(*Entry){
		func(r *Entry) { r.PID++ }, func(r *Entry) { r.Start++ }, func(r *Entry) { r.Start = 0 },
		func(r *Entry) { r.Port++ }, func(r *Entry) { r.Addr = "::1" }, func(r *Entry) { r.Proto = UDP },
		func(r *Entry) { r.Path = "/Applications/Docker.app/Contents/MacOS/com.docker.backend" },
		func(r *Entry) { r.Path = "C:\\Docker\\com.docker.backend.exe" },
		func(r *Entry) { r.Name = "com.docker.backend" },
		func(r *Entry) { r.Path = "/opt/docker-desktop/bin/com.docker.backend (deleted)" },
		func(r *Entry) { r.Path = "/usr/bin/docker-proxy" },
		func(r *Entry) { r.UDPUnverified = true },
	} {
		current := e
		change(&current)
		if err := verifyListener(e, []Entry{current}); err == nil {
			t.Errorf("accepted %+v", current)
		}
	}
}

func TestDesktopBackendProtection(t *testing.T) {
	host := Entry{PID: os.Getpid() + 100, Start: 12, Addr: "127.0.0.1", Port: 31234, Name: "com.docker.backend", Path: "/Applications/Docker.app/Contents/MacOS/com.docker.backend"}
	published := Entry{Source: SourceDocker, Port: host.Port, Addr: host.Addr, Name: "docker:web"}
	rows := mergeDocker([]Entry{host}, []Entry{published})
	if len(rows) != 1 || rows[0] != published || len(FilterHasPID(rows)) != 0 {
		t.Fatalf("got %+v", rows)
	}
	if err := KillRestriction(host, nil); err == nil {
		t.Fatal("missing fallback protection")
	}
}

func TestUDPUnverified(t *testing.T) {
	e := Entry{Proto: UDP, PID: os.Getpid() + 100, Start: 42, Port: 50000, UDPUnverified: true}
	if err := KillRestriction(e, nil); err == nil {
		t.Fatal("accepted possible UDP client")
	}
	var b bytes.Buffer
	if err := FormatTable(&b, []Entry{e}); err != nil || !strings.Contains(b.String(), "udp?") {
		t.Fatalf("table: %s (%v)", b.String(), err)
	}
	b.Reset()
	if err := FormatJSON(&b, []Entry{e}); err != nil || !strings.Contains(b.String(), "\"udp_unverified\": true") {
		t.Fatalf("JSON: %s (%v)", b.String(), err)
	}
	tcp := e
	tcp.Proto = TCP
	tcp.UDPUnverified = false
	got, _ := KillTargets([]Entry{e, tcp})
	if len(got) != 1 || got[0] != tcp {
		t.Fatal("did not prefer verified TCP socket")
	}
}

func TestConnectedUDPIsNeverKillable(t *testing.T) {
	for _, network := range []string{"udp4", "udp6"} {
		t.Run(network, func(t *testing.T) {
			ip := net.IPv4(127, 0, 0, 1)
			if network == "udp6" {
				ip = net.IPv6loopback
			}
			addr := &net.UDPAddr{IP: ip}
			srv, err := net.ListenUDP(network, addr)
			if err != nil {
				t.Skip(err)
			}
			defer srv.Close()
			client, err := net.DialUDP(network, addr, srv.LocalAddr().(*net.UDPAddr))
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			rows, err := listenersForPID(os.Getpid())
			if err != nil {
				t.Fatal(err)
			}
			foundServer := false
			for _, row := range rows {
				if row.PID != os.Getpid() || row.Proto != UDP {
					continue
				}
				if int(row.Port) == srv.LocalAddr().(*net.UDPAddr).Port {
					foundServer = true
					if row.UDPUnverified != (runtime.GOOS == "windows") {
						t.Errorf("unexpected peer verification flag: %v", row.UDPUnverified)
					}
				}
				if int(row.Port) == client.LocalAddr().(*net.UDPAddr).Port && !row.UDPUnverified {
					t.Fatalf("connected UDP client classified as listener: %v", row.Port)
				}
			}
			if !foundServer {
				t.Fatal("missing local UDP server")
			}
		})
	}
}
