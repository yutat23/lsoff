package tui

import (
	"errors"

	"github.com/yutat23/lsoff/internal/listen"
)

func init() {
	disabled := errors.New("action disabled in demo")
	killOne = func(listen.Entry) error { return disabled }
	openURL = func(string) error { return disabled }
	writeClipboard = func(string) error { return disabled }
}
