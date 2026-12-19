//go:build unix

package listen

import (
	"errors"
	"io/fs"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

const killWait = 2 * time.Second

// Only a missing process is success. If the check itself failed, report
// that failure and do not escalate to SIGKILL.
func waitForExit(check, force func() error) error {
	deadline := time.Now().Add(killWait)
	for time.Now().Before(deadline) {
		if err := check(); err != nil {
			return ignoreGone(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := check(); err != nil {
		return ignoreGone(err)
	}
	return ignoreGone(force())
}

func verifyStart(id Ident) error {
	cur, err := procStartToken(id.PID)
	if err != nil {
		return err
	}
	if cur != id.Start {
		return errIdentityMismatch
	}
	return nil
}

// processGone reports whether err only says that the target process no
// longer exists. Each case is a "no such process" spelling on some kill path:
//   - ESRCH: pidfd_open, pidfd_send_signal and kill for a reaped process, and
//     a read of /proc/<pid>/stat whose task exited after the open.
//   - fs.ErrNotExist (ENOENT): /proc/<pid> vanished when the process was
//     reaped. hidepid could also hide it, but then no start token would have
//     been captured and requireIdent refuses first.
//   - os.ErrProcessDone: os.Process reports ESRCH this way.
//
// errIdentityMismatch, EPERM/EACCES and everything else are real failures.
func processGone(err error) bool {
	return errors.Is(err, unix.ESRCH) ||
		errors.Is(err, fs.ErrNotExist) ||
		errors.Is(err, os.ErrProcessDone)
}

func ignoreGone(err error) error {
	if processGone(err) {
		return nil
	}
	return err
}
