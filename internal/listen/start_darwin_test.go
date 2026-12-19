//go:build darwin

package listen

import (
	"os"
	"testing"
	"time"
)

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
