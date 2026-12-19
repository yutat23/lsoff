//go:build unix

package listen

import (
	"errors"
	"testing"

	"golang.org/x/sys/unix"
)

func TestWaitForExitCheckFailures(t *testing.T) {
	for _, err := range []error{unix.EPERM, unix.EACCES, errIdentityMismatch, unix.ESRCH} {
		got := waitForExit(func() error { return err }, func() error { t.Fatal("escalated despite check failure"); return nil })
		if err == unix.ESRCH {
			if got != nil {
				t.Fatal(got)
			}
		} else if !errors.Is(got, err) {
			t.Fatalf("got %v, want %v", got, err)
		}
	}
}
