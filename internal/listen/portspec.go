package listen

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// PortRange is an inclusive range of port numbers [Lo, Hi] with Lo <= Hi.
type PortRange struct {
	Lo, Hi uint16
}

// ParsePorts parses a comma-separated list of ports and inclusive ranges such
// as "8080", "3000-3010", or "3000,5173,8000-8010". The returned slice is
// sorted by Lo with duplicate, overlapping, and adjacent ranges merged.
func ParsePorts(s string) ([]PortRange, error) {
	if s == "" {
		return nil, fmt.Errorf("invalid port list %q: empty input", s)
	}
	parts := strings.Split(s, ",")
	ranges := make([]PortRange, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("invalid port list %q: empty item", s)
		}
		loStr, hiStr, hasDash := strings.Cut(part, "-")
		loStr, hiStr = strings.TrimSpace(loStr), strings.TrimSpace(hiStr)
		if !hasDash {
			p, err := parsePortToken(part, s)
			if err != nil {
				return nil, err
			}
			ranges = append(ranges, PortRange{Lo: p, Hi: p})
			continue
		}
		if loStr == "" || hiStr == "" || strings.Contains(hiStr, "-") {
			return nil, fmt.Errorf("invalid port list %q: malformed item %q", s, part)
		}
		lo, err := parsePortToken(loStr, s)
		if err != nil {
			return nil, err
		}
		hi, err := parsePortToken(hiStr, s)
		if err != nil {
			return nil, err
		}
		if lo > hi {
			return nil, fmt.Errorf("invalid port list %q: reversed range %q", s, part)
		}
		ranges = append(ranges, PortRange{Lo: lo, Hi: hi})
	}
	return normalizePortRanges(ranges), nil
}

func parsePortToken(tok, full string) (uint16, error) {
	n, err := strconv.ParseUint(tok, 10, 16)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("invalid port %q in %q (must be 0-65535)", tok, full)
		}
		return 0, fmt.Errorf("invalid port list %q: malformed item %q", full, tok)
	}
	return uint16(n), nil
}

func normalizePortRanges(ranges []PortRange) []PortRange {
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].Lo != ranges[j].Lo {
			return ranges[i].Lo < ranges[j].Lo
		}
		return ranges[i].Hi < ranges[j].Hi
	})
	merged := ranges[:0]
	for _, r := range ranges {
		if len(merged) == 0 {
			merged = append(merged, r)
			continue
		}
		last := &merged[len(merged)-1]
		// Compare in uint32 so Hi == 65535 cannot wrap when adding 1.
		if uint32(r.Lo) <= uint32(last.Hi)+1 {
			if r.Hi > last.Hi {
				last.Hi = r.Hi
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
}

// FormatPorts renders port ranges as a comma-separated list, e.g. "8080" or
// "3000-3010,8080".
func FormatPorts(rs []PortRange) string {
	if len(rs) == 0 {
		return ""
	}
	var b strings.Builder
	for i, r := range rs {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatUint(uint64(r.Lo), 10))
		if r.Lo != r.Hi {
			b.WriteByte('-')
			b.WriteString(strconv.FormatUint(uint64(r.Hi), 10))
		}
	}
	return b.String()
}

// FilterPorts returns entries whose local port falls in any range in rs,
// preserving input order and emitting each matching entry at most once.
func FilterPorts(entries []Entry, rs []PortRange) []Entry {
	out := make([]Entry, 0, 4)
	if len(rs) == 0 {
		return out
	}
	for _, e := range entries {
		for _, r := range rs {
			if e.Port >= r.Lo && e.Port <= r.Hi {
				out = append(out, e)
				break
			}
		}
	}
	return out
}
