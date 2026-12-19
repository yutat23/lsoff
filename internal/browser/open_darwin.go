//go:build darwin

package browser

import "os/exec"

// Open launches url in the default browser via macOS open(1). It is called by
// absolute path so a different "open" earlier in PATH is never run. Stdin,
// stdout, and stderr stay nil so child output never writes onto the TUI's alt
// screen.
func Open(url string) error {
	if err := checkURL(url); err != nil {
		return err
	}
	cmd := exec.Command("/usr/bin/open", url)
	// The caller already prefixes "open <url>:", so a bare exit status reads
	// as "open http://…: exit status 1" rather than repeating "open".
	return cmd.Run()
}
