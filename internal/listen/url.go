package listen

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
)

// BrowserURL builds an http or https URL for opening a TCP listener in a browser.
func BrowserURL(e Entry) (string, error) {
	if e.Proto != TCP {
		return "", errors.New("udp listeners cannot be opened in a browser")
	}
	ip := net.ParseIP(e.Addr)
	if ip == nil {
		return "", fmt.Errorf("cannot open address %q", SanitizeDisplay(e.Addr))
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	var host string
	switch ScopeOf(e.Addr) {
	case ScopeAny:
		// Map each wildcard to its own family's loopback rather than
		// "localhost": if IPv4 and IPv6 sockets on the same port belong to
		// different processes, localhost could reach the other one.
		if ip.To4() != nil {
			host = "127.0.0.1"
		} else {
			host = "::1"
		}
	case ScopeLoopback, ScopeSpecific:
		if ip.To4() == nil && ip.IsLinkLocalUnicast() {
			// Link-local IPv6 addresses need a zone ID to dial, which browsers
			// do not support in URLs.
			return "", errors.New("cannot open a link-local IPv6 address (no zone)")
		}
		host = ip.String()
	default:
		return "", fmt.Errorf("cannot open address %q", SanitizeDisplay(e.Addr))
	}
	scheme := "http"
	if e.Port == 443 || e.Port == 8443 {
		scheme = "https"
	}
	return (&url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(host, strconv.Itoa(int(e.Port))),
		Path:   "/",
	}).String(), nil
}
