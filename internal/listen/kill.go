package listen

import (
	"fmt"
	"os"
)

func checkKillPID(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("invalid pid %d", pid)
	}
	if pid == 1 {
		return fmt.Errorf("refusing to kill pid 1")
	}
	if pid == os.Getpid() {
		return fmt.Errorf("refusing to kill self")
	}
	return nil
}

func requireIdent(id Ident) error {
	if err := checkKillPID(id.PID); err != nil {
		return err
	}
	if id.Start == 0 {
		return errNoIdentity
	}
	return nil
}

// KillRestriction checks the full snapshot before offering a destructive
// action. A view filter must never hide a conflicting process identity.
func KillRestriction(target Entry, all []Entry) error {
	if target.Source == SourceDocker {
		return fmt.Errorf("Docker publication; use docker stop")
	}
	if target.UDPUnverified {
		return fmt.Errorf("UDP peer unknown on Windows; refusing to kill a possible client")
	}
	if target.PID <= 1 || target.Start == 0 {
		return errNoIdentity
	}
	if isDesktopBackend(target) || isDockerProxy(target) {
		return fmt.Errorf("Docker Desktop backend or Docker proxy protected; use docker stop")
	}
	for _, e := range all {
		if e.PID != target.PID {
			continue
		}
		if e.Start != 0 && e.Start != target.Start {
			return fmt.Errorf("process identity differs between rows (pid reused?); not killing")
		}
		if isDesktopBackend(e) || isDockerProxy(e) {
			return fmt.Errorf("Docker Desktop backend or Docker proxy protected; use docker stop")
		}
	}
	return nil
}

// KillListener rechecks the ownership of the confirmed endpoint immediately
// before Kill performs its platform-specific process identity check.
func KillListener(target Entry) error {
	if err := requireIdent(target.Ident()); err != nil {
		return err
	}
	if err := KillRestriction(target, nil); err != nil {
		return err
	}
	before, err := procStartToken(target.PID)
	if err != nil {
		return ignoreGone(fmt.Errorf("recheck process: %w", err))
	}
	if before != target.Start {
		return errIdentityMismatch
	}
	current, err := listenersForPID(target.PID)
	if err != nil {
		return fmt.Errorf("recheck listeners: %w", err)
	}
	if err := verifyListener(target, current); err != nil {
		// The process itself may have exited during the socket scan.
		if _, checkErr := procStartToken(target.PID); checkErr != nil {
			return ignoreGone(checkErr)
		}
		return err
	}
	return Kill(target.Ident())
}

func verifyListener(target Entry, current []Entry) error {
	if err := KillRestriction(target, current); err != nil {
		return err
	}
	for _, e := range current {
		if e.Ident() == target.Ident() && e.Proto == target.Proto && e.Addr == target.Addr &&
			e.Port == target.Port && e.Source == SourceProcess && !e.UDPUnverified {
			return nil
		}
	}
	return fmt.Errorf("cannot confirm ownership of %s/%s; refresh and retry", target.Proto, SanitizeDisplay(Endpoint(target)))
}
