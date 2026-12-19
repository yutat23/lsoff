package main

import (
	"errors"

	"github.com/yutat23/lsoff/internal/listen"
)

func init() {
	killOne = func(listen.Entry) error { return errors.New("kill disabled in demo") }
}
