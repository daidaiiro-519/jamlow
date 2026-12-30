package page

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// Kept is one row that the app had stored on a PC before both used one
// backlog. It is kept as it was: In is the file it came from, Table its table.
type Kept struct {
	In      string `json:"in"`
	Table   string `json:"table"`
	Key     string `json:"key"`
	Version int    `json:"version,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Payload string `json:"payload"`
	At      string `json:"at,omitempty"`
}

// room is how much of one document the rows may fill. The database allows
// 256 KiB, and no single row of the app comes near that.
const room = 150_000

// Import adds the rows that the page does not hold yet, each time in a new
// document: what was brought before is never written again. It answers with the
// number of rows that are the same on both sides.
func (p *Page) Import(rows []Kept, t int64) (Result, error) {
	have := map[Kept]bool{}
	for _, d := range p.data["imports"] {
		b, err := json.Marshal(d["rows"])
		if err != nil {
			return Result{}, err
		}
		var l []Kept
		if err := json.Unmarshal(b, &l); err != nil {
			return Result{}, err
		}
		for _, r := range l {
			have[r] = true
		}
	}
	add, again := []Kept{}, 0
	for _, r := range rows {
		if have[r] {
			again++
			continue
		}
		have[r] = true
		add = append(add, r)
	}
	if len(add) == 0 {
		return Result{Text: fmt.Sprintf("PCのデータ%d件は、すべて画面のデータと一致しています。", len(rows)), Writes: []Write{}}, nil
	}
	slices.SortStableFunc(add, func(a, b Kept) int { return cmp.Or(cmp.Compare(a.In, b.In), cmp.Compare(a.Table, b.Table)) })
	r, n, part, size := Result{Text: fmt.Sprintf("PCのデータ%d件のうち、%d件を追加します。一致は%d件です。", len(rows), len(add), again)}, len(p.data["imports"]), []Kept{}, 0
	flush := func() {
		n++
		r.Writes = append(r.Writes, p.writes(Write{Op: "set", Path: fmt.Sprintf("imports/%03d", n), Data: backup.Doc{"at": t, "rows": part}})...)
		part, size = []Kept{}, 0
	}
	for _, k := range add {
		b, err := json.Marshal(k)
		if err != nil {
			return Result{}, err
		}
		if size > 0 && size+len(b) > room {
			flush()
		}
		part, size = append(part, k), size+len(b)
	}
	flush()
	return r, nil
}
