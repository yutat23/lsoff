package listen

import (
	"encoding/json"
	"net"
)

// BindScope classifies the local address a listener is bound to. It reflects
// bind scope only, not actual reachability (a firewall or VPN may still block
// connections).
type BindScope uint8

const (
	// ScopeUnknown indicates an empty or unparseable address.
	ScopeUnknown BindScope = iota
	// ScopeAny indicates an unspecified wildcard address (0.0.0.0 or ::).
	ScopeAny
	// ScopeLoopback indicates a loopback address (127.0.0.0/8, ::1, or IPv4-mapped loopback).
	ScopeLoopback
	// ScopeSpecific indicates any other single IP address (LAN, link-local, routable, etc.).
	ScopeSpecific
)

func (s BindScope) String() string {
	switch s {
	case ScopeAny:
		return "any"
	case ScopeLoopback:
		return "loopback"
	case ScopeSpecific:
		return "specific"
	default:
		return "unknown"
	}
}

func (s BindScope) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// NonLoopback reports whether s is a non-loopback bind scope (wildcard or a
// specific IP). ScopeUnknown returns false so unparseable addresses are not
// treated as non-loopback.
func (s BindScope) NonLoopback() bool {
	return s == ScopeAny || s == ScopeSpecific
}

// ScopeOf classifies a listener's local IP address string. IPv4-mapped IPv6
// addresses (such as ::ffff:127.0.0.1 and ::ffff:0.0.0.0) are normalized to
// their IPv4 form before classification. Anything net.ParseIP cannot parse
// returns ScopeUnknown.
func ScopeOf(addr string) BindScope {
	ip := net.ParseIP(addr)
	if ip == nil {
		return ScopeUnknown
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsUnspecified() {
		return ScopeAny
	}
	if ip.IsLoopback() {
		return ScopeLoopback
	}
	return ScopeSpecific
}

// FilterNonLoopback returns only entries bound to a non-loopback address
// (ScopeAny or ScopeSpecific). Loopback and unknown addresses are dropped.
func FilterNonLoopback(entries []Entry) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if ScopeOf(e.Addr).NonLoopback() {
			out = append(out, e)
		}
	}
	return out
}
