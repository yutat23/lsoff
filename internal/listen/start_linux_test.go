//go:build linux

package listen

import (
	"os"
	"testing"
	"time"
)

func TestParseProcStatStart(t *testing.T) {
	stat := []byte("10 (a b) S 1 1 1 0 -1 4194304 0 0 0 0 0 0 0 0 20 0 1 0 99 0")
	got, err := parseProcStatStart(stat)
	if err != nil {
		t.Fatal(err)
	}
	if got != 99 {
		t.Fatalf("got %d, want 99", got)
	}
}

func TestProcStartTokenSelf(t *testing.T) {
	got, err := procStartToken(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if got == 0 {
		t.Fatal("expected non-zero starttime")
	}
}

func TestStartClockSelf(t *testing.T) {
	tok, err := procStartToken(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	got, ok := startClock()(tok)
	if !ok {
		t.Fatalf("startClock()(token=%d) returned !ok", tok)
	}
	if got.Location() != time.UTC {
		t.Fatalf("location=%v, want UTC", got.Location())
	}
	now := time.Now().UTC()
	if got.After(now.Add(time.Minute)) || now.Sub(got) > 24*time.Hour {
		t.Fatalf("implausible start time for test process: %v (now %v)", got, now)
	}
}
