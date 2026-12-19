//go:build unix && !linux && !darwin

package listen

import (
	"errors"
	"os"
	"syscall"
)

// Kill sends SIGTERM then SIGKILL, re-checking the start token before SIGKILL.
func Kill(id Ident) error {
	if err := requireIdent(id); err != nil {
		return err
	}
	if err := verifyStart(id); err != nil {
		return err
	}
	p, err := os.FindProcess(id.PID)
	if err != nil {
		return err
	}
	if err := p.Signal(syscall.SIGTERM); err != nil {
		if errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.ESRCH) {
			return nil
		}
		return err
	}
	return waitForExit(
		func() error { return verifyStart(id) },
		func() error { return p.Kill() },
	)
}
