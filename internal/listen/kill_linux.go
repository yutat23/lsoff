//go:build linux

package listen

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// Kill sends SIGTERM via pidfd, then SIGKILL if the same process is still alive.
//
// A process that is already gone counts as killed, as on darwin: a row can go
// stale between listing and the kill (an auto-restarting dev server), and the
// user's goal is met either way. A PID now owned by someone else still fails.
func Kill(id Ident) error {
	if err := requireIdent(id); err != nil {
		return err
	}
	fd, err := unix.PidfdOpen(id.PID, 0)
	if err != nil {
		if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EOPNOTSUPP) {
			return killByStartToken(id)
		}
		return ignoreGone(err)
	}
	defer unix.Close(fd)

	// The pidfd pins the process, not the PID number: if it was reaped after
	// PidfdOpen, /proc/<pid> is either missing (gone) or someone else's
	// (mismatch). Signals below go through fd, so they cannot hit the new owner.
	if err := verifyStart(id); err != nil {
		return ignoreGone(err)
	}
	if err := unix.PidfdSendSignal(fd, unix.SIGTERM, nil, 0); err != nil {
		return ignoreGone(err)
	}
	return waitForExit(
		func() error { return unix.PidfdSendSignal(fd, 0, nil, 0) },
		func() error { return unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0) },
	)
}

func killByStartToken(id Ident) error {
	if err := verifyStart(id); err != nil {
		return ignoreGone(err)
	}
	p, err := os.FindProcess(id.PID)
	if err != nil {
		return err
	}
	defer p.Release()
	if err := p.Signal(syscall.SIGTERM); err != nil {
		return ignoreGone(err)
	}
	return waitForExit(
		func() error { return verifyStart(id) },
		func() error { return p.Kill() },
	)
}
