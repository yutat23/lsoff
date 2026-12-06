package listen

import (
	"bytes"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"time"
)

// darwinStartToTime converts a macOS start token (pbi_start_tvsec*1e6 + usec)
// to a UTC time.Time.
func darwinStartToTime(token uint64) (time.Time, bool) {
	if token == 0 || token > math.MaxInt64 {
		return time.Time{}, false
	}
	return time.UnixMicro(int64(token)).UTC(), true
}

// filetimeToTime converts a Windows FILETIME packed as High<<32|Low
// (100-nanosecond intervals since 1601-01-01 UTC) to a UTC time.Time.
func filetimeToTime(token uint64) (time.Time, bool) {
	// 100-nanosecond intervals between 1601-01-01 and 1970-01-01 UTC.
	const epochDiff = 116444736000000000
	if token < epochDiff {
		return time.Time{}, false
	}
	ticks := token - epochDiff
	sec := ticks / 10_000_000
	nsec := (ticks % 10_000_000) * 100
	if sec > math.MaxInt64 {
		return time.Time{}, false
	}
	return time.Unix(int64(sec), int64(nsec)).UTC(), true
}

// parseBtime extracts the system boot time (Unix seconds) from /proc/stat.
func parseBtime(stat []byte) (int64, error) {
	// Scan lines directly rather than with bufio.Scanner: the intr line on
	// large systems can exceed Scanner's 64 KiB token limit.
	for len(stat) > 0 {
		var line []byte
		if i := bytes.IndexByte(stat, '\n'); i >= 0 {
			line = stat[:i]
			stat = stat[i+1:]
		} else {
			line = stat
			stat = nil
		}
		line = bytes.TrimSpace(line)
		if !bytes.HasPrefix(line, []byte("btime")) {
			continue
		}
		fields := strings.Fields(string(line))
		if len(fields) >= 2 && fields[0] == "btime" {
			v, err := strconv.ParseInt(fields[1], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("parse btime: %w", err)
			}
			if v <= 0 {
				return 0, fmt.Errorf("invalid btime %d", v)
			}
			return v, nil
		}
	}
	return 0, fmt.Errorf("btime not found in /proc/stat")
}

// linuxStartToTime converts a /proc/<pid>/stat starttime (clock ticks since
// boot) to a UTC time.Time using /proc/stat btime and the kernel tick rate.
func linuxStartToTime(btime int64, clktck, ticks uint64) (time.Time, bool) {
	if btime <= 0 || clktck == 0 {
		return time.Time{}, false
	}
	sec := ticks / clktck
	rem := ticks % clktck
	if sec > uint64(math.MaxInt64-btime) {
		return time.Time{}, false
	}
	// Since rem < clktck and time.Second < 2^64, hi < clktck holds for every
	// positive clktck, so bits.Div64 never overflows.
	hi, lo := bits.Mul64(rem, uint64(time.Second))
	nsec, _ := bits.Div64(hi, lo, clktck)
	return time.Unix(btime+int64(sec), int64(nsec)).UTC(), true
}
