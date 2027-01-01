package page

import (
	"time"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Looked tells what the six have to look back at, and which change of theirs
// proved itself. Without product it is not known whether they have already.
func (p *Page) Looked(t int64) (*rules.Due, []rules.Proven) {
	if p.data["product"] == nil || p.partly {
		return nil, nil
	}
	_, east := time.UnixMilli(t).Zone()
	return p.rules.Due(t, east/60), p.rules.Proven()
}
