//go:build linux

package listen

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// atClkTck is AT_CLKTCK from Linux <elf.h>; golang.org/x/sys/unix does not export it.
const atClkTck = 17

func procStartToken(pid int) (uint64, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	return parseProcStatStart(b)
}

func parseProcStatStart(stat []byte) (uint64, error) {
	i := bytes.LastIndexByte(stat, ')')
	if i < 0 || i+2 >= len(stat) {
		return 0, fmt.Errorf("malformed /proc/stat")
	}
	fields := strings.Fields(string(stat[i+2:]))
	// After comm, field 3 is state; starttime is field 22 → index 19.
	if len(fields) < 20 {
		return 0, fmt.Errorf("malformed /proc/stat")
	}
	return strconv.ParseUint(fields[19], 10, 64)
}

func startClock() func(token uint64) (time.Time, bool) {
	// Read /proc/stat btime and AT_CLKTCK once per List call rather than per process.
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return func(uint64) (time.Time, bool) { return time.Time{}, false }
	}
	btime, err := parseBtime(b)
	if err != nil {
		return func(uint64) (time.Time, bool) { return time.Time{}, false }
	}
	clktck, err := linuxClkTck()
	if err != nil || clktck == 0 {
		return func(uint64) (time.Time, bool) { return time.Time{}, false }
	}
	return func(token uint64) (time.Time, bool) {
		return linuxStartToTime(btime, clktck, token)
	}
}

func linuxClkTck() (uint64, error) {
	auxv, err := unix.Auxv()
	if err != nil {
		return 0, err
	}
	for _, kv := range auxv {
		if kv[0] == atClkTck {
			if kv[1] == 0 {
				return 0, fmt.Errorf("AT_CLKTCK is 0")
			}
			return uint64(kv[1]), nil
		}
	}
	return 0, fmt.Errorf("AT_CLKTCK not found in auxv")
}
