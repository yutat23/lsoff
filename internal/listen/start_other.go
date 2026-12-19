//go:build !linux && !darwin && !windows

package listen

import (
	"fmt"
	"time"
)

func procStartToken(pid int) (uint64, error) {
	return 0, fmt.Errorf("process identity not supported")
}

func startClock() func(token uint64) (time.Time, bool) {
	return func(uint64) (time.Time, bool) { return time.Time{}, false }
}
