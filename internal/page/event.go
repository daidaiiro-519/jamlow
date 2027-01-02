package page

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// documents are all that was read, by path.
func (p *Page) documents() map[string]rules.Doc {
	l := map[string]rules.Doc{}
	for c, docs := range p.data {
		for id, d := range docs {
			l[c+"/"+id] = d
		}
	}
	return l
}

// evented are the writes of one operation with the event of it. All of them go
// to the database in one call, which keeps all or none.
func (p *Page) evented(x rules.Event, all ...Write) ([]Write, error) {
	writes := []rules.Write{}
	for _, w := range all {
		if w.Op == "merge" {
			w.Op = "update"
		}
		writes = append(writes, rules.Write{Op: w.Op, Path: w.Path, Data: w.Data})
	}
	kept, err := rules.Kept(x, "", writes, p.documents(), false, rules.Explained(p.rules.Events))
	if err != nil {
		return nil, err
	}
	out := []Write{}
	for _, w := range kept {
		// Only a merge makes a document that is not there yet.
		if w.Op == "update" && !slices.ContainsFunc(all, func(o Write) bool { return o.Path == w.Path && o.Op == "update" }) {
			w.Op = "merge"
		}
		d := Write{Op: w.Op, Path: w.Path}
		same := slices.DeleteFunc(slices.Clone(all), func(o Write) bool { return o.Path != w.Path })
		if len(same) == 1 {
			d.Data = same[0].Data
		} else if d.Data, err = asStored(w.Data); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return p.writes(out...), nil
}

// asStored is a document as it was read from the database.
func asStored(v any) (backup.Doc, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	d := backup.Doc{}
	return d, json.Unmarshal(b, &d)
}

// stored names what Claude wrote to by itself.
func (p *Page) stored(x rules.Event, writes []Write) rules.Event {
	items, others := []string{}, []string{}
	for _, w := range writes {
		c, id, _ := strings.Cut(w.Path, "/")
		switch c {
		case "items", "plans", "answers", "runs":
			items = append(items, id)
		case "wishes", "goals":
			others = append(others, id)
		}
	}
	all := []string{}
	for _, id := range append(items, others...) {
		if !slices.Contains(all, id) {
			all = append(all, id)
		}
	}
	if len(all) == 0 {
		return x
	}
	x.Of = all[0]
	for _, id := range all[1:] {
		if slices.Contains(items, id) {
			x.Also = append(x.Also, rules.Related{ID: id, Kind: x.Kind})
		}
	}
	return x
}

// failed are the conditions that a result written now did not meet.
func (p *Page) failed(writes []Write, then backup.Data) (l []string) {
	for _, w := range writes {
		c, id, _ := strings.Cut(w.Path, "/")
		if c != "runs" {
			continue
		}
		before := array(p.data[c][id], "list")
		for _, r := range array(then[c][id], "list") {
			if slices.ContainsFunc(before, func(o backup.Doc) bool { return sameRun(o, r) }) || field(r, "rest") != "" {
				continue
			}
			if (rules.Run{Want: field(r, "want"), Got: field(r, "got")}).Matches() {
				continue
			}
			name, all := "", p.rules.Conditions(id)
			at, is := number(r, "accept")
			if n := slices.Index(p.rules.Refs(id), field(r, "of")); n >= 0 {
				name = all[n].Name
			} else if is && int(at) < len(all) {
				name = all[int(at)].Name
			}
			if name != "" && !slices.Contains(l, name) {
				l = append(l, name)
			}
		}
	}
	return l
}

var kindNames = map[string]string{"items": "アイテムの内容", "plans": "案", "answers": "採用と受け入れの記録", "runs": "検証結果", "mixes": "まとめて検討する組み合わせ", "order": "優先順位", "goals": "ゴール", "wishes": "要望", "events": "イベント"}

// bypassed names what was changed in the database without an operation.
func (p *Page) bypassed() (l []string) {
	for _, path := range rules.Bypassed(p.rules.Events, p.documents(), func(path string) bool {
		c, _, _ := strings.Cut(path, "/")
		return p.data[c] != nil
	}) {
		c, id, _ := strings.Cut(path, "/")
		of, _, _ := strings.Cut(id, " ")
		name := kindNames[c]
		if name == "" {
			name = "プロダクトの設定"
		}
		if title := field(p.data["items"][of], "title"); title != "" {
			name = "「" + title + "」の" + name
		} else if name == "ゴール" {
			name = map[string]string{"product": "プロダクトゴール", "harness": "作り方のゴール"}[of]
		}
		what := "を、操作を使わずに直接変更した跡があります。内容を人に確認してください。正しければ、同じ内容を store で保存すると、イベントに記録されます。"
		if c == "events" {
			what = "が、保存した後に書き換えられています。バックアップの内容に戻してください。"
		}
		l = append(l, name+"（"+path+"）"+what)
	}
	return l
}

// Halfway is an operation of the page that stopped before all of it was written.
type Halfway struct {
	Name   string  `json:"name"`
	At     int64   `json:"at"`
	Writes []Write `json:"writes" jsonschema:"the person opens the page again and it is finished there. Only where they can't, send these in one call"`
}

func (p *Page) halfway() (l []Halfway) {
	for _, of := range slices.Sorted(maps.Keys(p.rules.Events)) {
		d := p.rules.Events[of]
		if d == nil || d.Pending == nil {
			continue
		}
		all := []Write{}
		for _, w := range rules.Unfinished(of, *d.Pending, p.documents()) {
			if w.Op == "update" {
				w.Op = "merge"
			}
			all = append(all, Write{Op: w.Op, Path: w.Path, Data: w.Data})
		}
		name, _, _ := strings.Cut(d.Pending.Text, "\n")
		l = append(l, Halfway{name, d.Pending.Event.At, p.writes(all...)})
	}
	return l
}

// Moving brings the history of before into events, and notes what every document
// holds now: from then on, a change without an operation is found.
type Moving struct {
	Text  string        `json:"text"`
	Calls [][]FileWrite `json:"calls,omitempty" jsonschema:"send each list as the files of one db_write_files, one call at a time"`
}

// unmoved tells whether the page was used before there were events.
func (p *Page) unmoved() bool { return len(p.data["events"]) == 0 && len(p.data["items"]) > 0 }

// Move makes the documents of events of a page that has none yet. Documents
// that are there are left alone: it can be repeated.
func (p *Page) Move(top string, t int64) (Moving, error) {
	out, err := files(filepath.Join(top, ".jamlow", "events"))
	if err != nil {
		return Moving{}, err
	}
	all, n, err := rules.Begun(p.documents(), t)
	if err != nil {
		return Moving{}, err
	}
	for _, path := range slices.Sorted(maps.Keys(all)) {
		if p.data["events"][strings.TrimPrefix(path, "events/")] != nil {
			continue
		}
		if err := out.add(path, all[path]); err != nil {
			return Moving{}, err
		}
	}
	return Moving{fmt.Sprintf("今までの履歴%d件を、イベントに移します。calls を順に保存してください。", n), out.calls}, nil
}
