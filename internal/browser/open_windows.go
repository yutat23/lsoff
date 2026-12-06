//go:build windows

package browser

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// Open launches url in the default browser via ShellExecuteW rather than
// "cmd /c start", avoiding shell quoting and command interpretation.
func Open(url string) error {
	if err := checkURL(url); err != nil {
		return err
	}
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return fmt.Errorf("ShellExecute: %w", err)
	}
	file, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return fmt.Errorf("ShellExecute: %w", err)
	}
	if err := windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("ShellExecute: %w", err)
	}
	return nil
}
