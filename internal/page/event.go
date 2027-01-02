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

// Moved brings what an older version stored into the form of now: the history
// of before as events, and the work of what was adopted.
type Moved struct {
	Text  string        `json:"text"`
	Calls [][]FileWrite `json:"calls,omitempty" jsonschema:"send each list as the files of one db_write_files, one call at a time"`
}

// unmoved tells whether the page was used before there were events.
func (p *Page) unmoved() bool { return len(p.data["events"]) == 0 && len(p.data["items"]) > 0 }

// unstated are the works of the adopted items that have none: an older version
// told from a number in the answer whether the work had begun.
func (p *Page) unstated() map[string]rules.Work {
	l := map[string]rules.Work{}
	if p.data["doing"] == nil {
		return l
	}
	for _, e := range p.rules.Entries {
		x, was := p.rules.Situation(e.ID, 0), p.rules.Doing[e.ID]
		if x.Stage != rules.Making || !x.Begin || x.Checks || was != nil && was.Wait != nil && was.Wait.Begin {
			continue
		}
		st := p.rules.Sent[e.ID]
		step, _ := number(p.data["answers"][e.ID], "step")
		w := rules.Work{Steps: []string{"設計", "実装", "検証"}, Step: int(min(max(step, 0), 2)), At: st.At, Beat: max(st.At, st.Since, st.DoneAt)}
		switch {
		case e.Improve != nil && e.Improve.Since > 0:
			w.Step, w.Wait = 2, &rules.Wait{Text: "効果を確認", At: e.Improve.Since, Count: after, Since: e.Improve.Since}
		case step < 1:
			w.Step, w.Wait = 0, &rules.Wait{Text: "実装の開始", At: w.Beat, Begin: true}
		}
		l[e.ID] = w
	}
	return l
}

// Move makes the documents of events of a page that has none yet, and the works
// that are missing. Documents that are there are left alone: it can be repeated.
func (p *Page) Move(top string, t int64) (Moved, error) {
	out, err := files(filepath.Join(top, ".jamlow", "events"))
	if err != nil {
		return Moved{}, err
	}
	all, n := map[string]rules.Doc{}, 0
	if p.unmoved() {
		if all, n, err = rules.Begun(p.documents(), t); err != nil {
			return Moved{}, err
		}
	}
	for _, path := range slices.Sorted(maps.Keys(all)) {
		if p.data["events"][strings.TrimPrefix(path, "events/")] != nil {
			continue
		}
		if err := out.add(path, all[path]); err != nil {
			return Moved{}, err
		}
	}
	text := ""
	if p.unmoved() {
		text = fmt.Sprintf("今までの履歴%d件を、イベントに移します。", n)
	}
	left := p.unstated()
	for _, id := range slices.Sorted(maps.Keys(left)) {
		if err := out.add("doing/"+id, left[id]); err != nil {
			return Moved{}, err
		}
	}
	if len(left) > 0 {
		text += fmt.Sprintf("実装の段階の%d件に、作業の状況を加えます。", len(left))
	}
	if text == "" {
		return Moved{Text: "移すデータはありません。"}, nil
	}
	return Moved{text + "calls を順に保存してください。", out.calls}, nil
}
