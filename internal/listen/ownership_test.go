package listen

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Use a private child with two listeners. After closing the first socket,
// the child still has the same PID and start token.
func TestKillListenerRechecksOwnership(t *testing.T) {
	const marker = "LSOFF_TEST_CHILD"
	if os.Getenv(marker) == "listener" {
		a, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		b, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		fmt.Println(a.Addr(), b.Addr())
		sc := bufio.NewScanner(os.Stdin)
		if sc.Scan() {
			if err := a.Close(); err != nil {
				t.Fatal(err)
			}
			fmt.Println("closed")
			sc.Scan()
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestKillListenerRechecksOwnership$")
	cmd.Env = append([]string{marker + "=listener"}, os.Environ()...)
	if runtime.GOOS == "darwin" {
		cmd.Args[0] = ""
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		in.Close()
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	}()
	sc := bufio.NewScanner(out)
	if !sc.Scan() {
		t.Fatalf("child did not start: %v", sc.Err())
	}
	endpoints := strings.Fields(sc.Text())
	if len(endpoints) != 2 {
		t.Fatalf("child returned %q", sc.Text())
	}
	rows, err := listenersForPID(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	lookup := func(endpoint string) Entry {
		t.Helper()
		for _, e := range rows {
			if e.PID == cmd.Process.Pid && e.Proto == TCP && Endpoint(e) == endpoint {
				if runtime.GOOS == "darwin" && (!strings.Contains(e.Cmdline, "TestKillListenerRechecksOwnership") || strings.Contains(e.Cmdline, marker)) {
					t.Fatal("empty argv[0] lost arguments or exposed the environment")
				}
				return e
			}
		}
		t.Fatalf("child missing %s", endpoint)
		return Entry{}
	}
	first, second := lookup(endpoints[0]), lookup(endpoints[1])
	if _, err := fmt.Fprintln(in, "close"); err != nil {
		t.Fatal(err)
	}
	if !sc.Scan() || sc.Text() != "closed" {
		t.Fatal("expected close acknowledgement")
	}
	if err := KillListener(first); err == nil || !strings.Contains(err.Error(), "ownership") {
		t.Fatalf("accepted stale socket or wrong error: %v", err)
	}
	// Reap the child as soon as it exits so the wait loop sees it disappear.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	err = KillListener(second)
	in.Close()
	exit := <-done
	if err != nil || exit == nil || ctx.Err() != nil {
		t.Fatalf("kill=%v exit=%v context=%v", err, exit, ctx.Err())
	}
	if runtime.GOOS != "windows" {
		if err := KillListener(second); err != nil {
			t.Fatalf("reaped child: %v", err)
		}
	}
}
