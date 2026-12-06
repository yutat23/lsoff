// Package browser opens http and https URLs in the user's default browser.
package browser

import (
	"errors"
	"strings"
)

// checkURL enforces an http:// or https:// prefix as defence in depth so the
// OS opener can never be asked to launch a local file, custom scheme, or
// flag-like argument.
func checkURL(rawURL string) error {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return errors.New("only http and https URLs are supported")
	}
	return nil
}
