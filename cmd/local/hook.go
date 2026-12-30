package main

import (
	"io"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/waste"
)

// hook notes one operation of Claude, where the project has a page. Claude Code
// starts it after every operation, so it says nothing and stops nothing: what
// could not be noted is only missing in the sum.
func hook(stdin io.Reader) {
	if c, err := readConnection(); err != nil || c == nil || c.Page == "" && len(c.Among) == 0 {
		return
	}
	_ = waste.Record(stdin, time.Now())
}
