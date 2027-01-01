package page

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// named gives the conditions of the plans that are written their IDs, and the
// results the condition they stand for. Claude writes neither: it names a
// condition by its place, and that place may be another one later.
func (p *Page) named(all []Change) []Change {
	out, before, written := slices.Clone(all), map[string][]string{}, map[string]bool{}
	for n, w := range out {
		c, id, _ := strings.Cut(w.Path, "/")
		written[w.Path] = true
		if c != "plans" || w.Op == "delete" || w.Data["accept"] == nil {
			continue
		}
		out[n].Data = p.numbered(id, w.Data)
		// The results stored so far stand for the conditions as they were.
		if p.data["runs"][id] != nil {
			before[id] = p.rules.Refs(id)
		}
	}
	now := p.rules
	if len(before) > 0 {
		now = p.revised(out)
	}
	for n, w := range out {
		if c, id, _ := strings.Cut(w.Path, "/"); c == "runs" && w.Op != "delete" && w.Data["list"] != nil {
			out[n].Data = p.referred(id, w.Data, now.Refs(id))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(before)) {
		was := p.data["runs"][id]
		if d := p.referred(id, was, before[id]); !written["runs/"+id] && !reflect.DeepEqual(d, was) {
			out = append(out, Change{Op: "merge", Path: "runs/" + id, Data: backup.Doc{"list": d["list"]}})
		}
	}
	return out
}

// revised are the rules with the plans as they will be. Plans that cannot be
// read are refused later, with what is wrong with them.
func (p *Page) revised(all []Change) *rules.State {
	data := maps.Clone(p.data)
	data["plans"] = maps.Clone(data["plans"])
	for _, w := range all {
		if c, id, _ := strings.Cut(w.Path, "/"); c == "plans" && w.Op != "delete" {
			d := w.Data
			if w.Op == "merge" {
				d = merged(data["plans"][id], d)
			}
			data["plans"][id] = d
		}
	}
	if s, err := data.State(); err == nil {
		return s
	}
	return p.rules
}

// sameRun tells whether two results are the same one, whatever they call their condition.
func sameRun(a, b backup.Doc) bool {
	said := func(r backup.Doc) string {
		d := maps.Clone(r)
		delete(d, "of")
		t, _ := json.Marshal(d)
		return string(t)
	}
	return said(a) == said(b)
}

// numbered is a plan whose conditions have their IDs.
func (p *Page) numbered(id string, plan backup.Doc) backup.Doc {
	now := []rules.Condition{}
	if b, err := json.Marshal(plan["accept"]); err != nil || json.Unmarshal(b, &now) != nil {
		return plan
	}
	l, docs := []any{}, array(plan, "accept")
	if len(docs) != len(now) {
		return plan
	}
	for n, key := range p.rules.Named(id, now) {
		c := maps.Clone(docs[n])
		c["id"] = key
		l = append(l, map[string]any(c))
	}
	d := maps.Clone(plan)
	d["accept"] = l
	return d
}

// referred are results that name their condition. One stored before keeps the
// name it has, and without one it stands for the condition at its place then.
func (p *Page) referred(id string, runs backup.Doc, refs []string) backup.Doc {
	docs, l := array(runs, "list"), []any{}
	if len(docs) != len(values(runs, "list")) {
		return runs
	}
	stored, were := array(p.data["runs"][id], "list"), p.rules.Refs(id)
	for _, r := range docs {
		d, from := maps.Clone(r), refs
		delete(d, "of")
		if n := slices.IndexFunc(stored, func(o backup.Doc) bool { return sameRun(o, r) }); n >= 0 {
			if from = were; field(stored[n], "of") != "" {
				d["of"], from = stored[n]["of"], nil
			}
		}
		if at, is := number(r, "accept"); is && int(at) >= 0 && int(at) < len(from) {
			d["of"] = from[int(at)]
		}
		l = append(l, map[string]any(d))
	}
	d := maps.Clone(runs)
	d["list"] = l
	return d
}
