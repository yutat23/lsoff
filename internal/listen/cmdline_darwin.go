//go:build darwin

package listen

import (
	"bytes"
	"encoding/binary"
	"strings"

	"golang.org/x/sys/unix"
)

func procCmdline(pid int) string {
	raw, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil {
		return ""
	}
	return parseProcArgs2(raw)
}

func parseProcArgs2(buf []byte) string {
	if len(buf) < 4 {
		return ""
	}
	argc := int(int32(binary.LittleEndian.Uint32(buf[:4])))
	if argc <= 0 {
		return ""
	}
	// XNU exec_extract_strings pads the executable path to the target's
	// pointer width, relative to the bytes after argc. Both supported Mac
	// architectures are 64-bit. Extra NULs are empty arguments, and skipping
	// them would advance the argc-counted scan into the environment.
	data := buf[4:]
	end := bytes.IndexByte(data, 0)
	if end <= 0 {
		return ""
	}
	offset := (end + 8) &^ 7
	if offset > len(data) || argc > len(data)-offset {
		return ""
	}
	for _, b := range data[end:offset] {
		if b != 0 {
			return ""
		}
	}
	rest := data[offset:]
	args := make([]string, 0, argc)
	for range argc {
		n := bytes.IndexByte(rest, 0)
		if n < 0 {
			return ""
		}
		if n > 0 {
			args = append(args, string(rest[:n]))
		}
		rest = rest[n+1:]
	}
	return strings.TrimSpace(strings.Join(args, " "))
}
