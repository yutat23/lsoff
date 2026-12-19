//go:build darwin

package listen

import (
	"errors"

	"golang.org/x/sys/unix"
)

// Kill sends SIGTERM, then SIGKILL only if the process start time still matches.
//
// macOS has no pidfd. verifyStart and unix.Kill are separate syscalls, so a
// process can theoretically exit and its PID be reused in that window. Using
// pbi_start_tvsec/usec and killing without os.FindProcess shrinks the window;
// it does not close it. See README "Limitations".
func Kill(id Ident) error {
	if err := requireIdent(id); err != nil {
		return err
	}
	if err := signalIfSame(id, unix.SIGTERM); err != nil {
		if errors.Is(err, unix.ESRCH) {
			return nil
		}
		return err
	}
	return waitForExit(
		func() error { return verifyStart(id) },
		func() error { return signalIfSame(id, unix.SIGKILL) },
	)
}

func signalIfSame(id Ident, sig unix.Signal) error {
	if err := verifyStart(id); err != nil {
		return err
	}
	return unix.Kill(id.PID, sig)
}
