package page

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/waste"
)

// talks are what this conversation, and on a PC the others of the same folder,
// did for an item, as their notes tell it.
func (p *Page) talks(id string) (l []rules.Talk) {
	here, since := os.Getenv("CLAUDE_CODE_SESSION_ID"), p.began(id)
	if at, is := number(p.data["items"][id], "madeAt"); is && (since == 0 || at < since) {
		since = at
	}
	if here == "" || since == 0 {
		return nil
	}
	from, about := []string{}, []string{}
	for _, i := range append([]string{id}, p.together(id)...) {
		if i != id {
			from = append(from, i)
		}
		for _, f := range array(p.data["items"][i], "from") {
			from = append(from, field(f, "wish"))
		}
		for w, d := range p.data["wishes"] {
			if field(d, "of") == i {
				about = append(about, w)
			}
		}
	}
	files := map[string]string{here: ""}
	for _, f := range worked(id, since) {
		files[strings.TrimSuffix(filepath.Base(f), ".jsonl")] = f
	}
	for session, file := range files {
		s, ok := waste.Shared(session, id, from, about)
		if !ok {
			continue
		}
		t := rules.Talk{ID: s.Talk, Plan: s.Plan, Build: s.Build, After: s.After, Used: s.Used, Checks: s.Checks, Runs: s.Runs}
		if file != "" {
			t.Used, t.Reread = logged([]string{file}, func(at time.Time) bool { return s.Has(at.UnixMilli()) })
		}
		l = append(l, t)
	}
	return l
}

// tallied is what the notes add to the usage of an item, or nothing. Each
// conversation counts once, however often it is looked at, and one whose notes
// are gone stays as it was stored.
func (p *Page) tallied(id string) backup.Doc {
	if p.inUse(id) {
		return nil
	}
	fresh := p.talks(id)
	if len(fresh) == 0 {
		return nil
	}
	i := slices.IndexFunc(p.rules.Entries, func(e *rules.Entry) bool { return e.ID == id })
	if i < 0 {
		return nil
	}
	was := rules.Usage{}
	if u := p.rules.Entries[i].Usage; u != nil {
		was = *u
	}
	all := slices.Clone(was.Talks)
	for _, t := range fresh {
		if k := slices.IndexFunc(all, func(o rules.Talk) bool { return o.ID == t.ID }); k >= 0 {
			if t.Used == 0 {
				t.Used, t.Reread = all[k].Used, all[k].Reread
			}
			all[k] = t
		} else {
			all = append(all, t)
		}
	}
	slices.SortStableFunc(all, func(a, b rules.Talk) int { return strings.Compare(a.ID, b.ID) })
	add := backup.Doc{"talks": all}
	// What was stored without the conversations it came from stays a part of it.
	used, reread := was.Used, was.Reread
	for _, t := range was.Talks {
		used, reread = used-t.Used, reread-t.Reread
	}
	for _, t := range all {
		if t.Used == 0 {
			return add // A part that isn't known would make the sum too small.
		}
		used, reread = used+t.Used, reread+t.Reread
	}
	if add["used"] = used; reread > 0 {
		add["reread"] = reread
	}
	return add
}

// plainly has a document hold nothing but what JSON knows, as those that were read.
func plainly(d backup.Doc) backup.Doc {
	n := backup.Doc{}
	if b, err := json.Marshal(d); err == nil {
		_ = json.Unmarshal(b, &n)
	}
	return n
}

// Recounted are the writes for the items that this conversation has handed over
// and gone on with: the work after the acceptance counts too, and in the cloud
// the total is there only after a turn has ended.
func (p *Page) Recounted() []Write {
	l := []Write{}
	for _, e := range p.rules.Entries {
		if st := p.rules.Sent[e.ID]; st == nil || st.State != "check" && st.State != "done" {
			continue
		}
		add := p.tallied(e.ID)
		if add == nil || e.Usage != nil && reflect.DeepEqual(add["talks"], e.Usage.Talks) && (add["used"] == nil || add["used"] == e.Usage.Used) {
			continue
		}
		l = append(l, Write{Op: "merge", Path: "items/" + e.ID, Data: plainly(backup.Doc{"usage": add})})
	}
	return p.writes(l...)
}
