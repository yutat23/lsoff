//go:build !darwin && !windows

package browser

import (
	"errors"
	"fmt"
	"os/exec"
)

// Open launches url in the default browser via xdg-open. Stdin, stdout, and
// stderr stay nil so child output never writes onto the TUI's alt screen.
func Open(url string) error {
	if err := checkURL(url); err != nil {
		return err
	}
	path, err := exec.LookPath("xdg-open")
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("xdg-open not found")
		}
		return fmt.Errorf("xdg-open: %w", err)
	}
	cmd := exec.Command(path, url)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("xdg-open: %w", err)
	}
	return nil
}
