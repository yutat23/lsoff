//go:build !linux && !darwin && !windows

package listen

import (
	"fmt"
	"runtime"
)

// List is not implemented on this OS.
func listPlatform() ([]Entry, error) {
	return nil, fmt.Errorf("unsupported OS: %s", runtime.GOOS)
}

func listenersForPID(pid int) ([]Entry, error) { return listPlatform() }
