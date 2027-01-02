package page

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/tools"
)

// desk is where a conversation saves what it reads of a product.
type desk struct {
	*shelf
	dir  string
	n    int
	last map[string]string
	Reading
}

func newDesk(t *testing.T) *desk {
	l := newShelf(t)
	// A page that leaves an event for everything.
	l.data["product"]["page"] = stored(t, `{"version":"0.64.0","at":1790000000001}`)
	dir := t.TempDir()
	return &desk{shelf: l, dir: dir, last: map[string]string{}, Reading: Remembered(filepath.Join(dir, "read"), "https://claude.ai/artifact/x")}
}

// saves reads these collections from the page, each time to a new file.
func (d *desk) saves(kinds ...string) (l []File) {
	d.t.Helper()
	for _, c := range kinds {
		rows := []string{}
		// A path is a single document.
		c, one, _ := strings.Cut(c, "/")
		for id, doc := range d.data[c] {
			if one != "" && id != one {
				continue
			}
			b, err := json.Marshal(map[string]any{"id": id, "version": 1, "data": doc})
			if err != nil {
				d.t.Fatal(err)
			}
			rows = append(rows, string(b))
		}
		slices.Sort(rows)
		d.n++
		path := filepath.Join(d.dir, fmt.Sprint(c, d.n))
		if err := os.WriteFile(path, []byte(strings.Join(rows, "\n")), 0o600); err != nil {
			d.t.Fatal(err)
		}
		d.last[c] = path
		l = append(l, File{c, path})
	}
	return l
}

// always is what the tool work reads each time.
var always = append(tools.Always(), tools.Of("work").Also...)

func everything() []string { return append(slices.Clone(Needs), "doing", "product", "remarks") }

// does runs an operation on what was read in part and on all of it, and tells
// whether both decide the same.
func (d *desk) does(name string, do func(*Page) Result, files []File) Result {
	d.t.Helper()
	p, err := d.Read(files, "doing", "product")
	if err != nil {
		d.t.Fatal(name, err)
	}
	whole, err := Read(d.saves(everything()...))
	if err != nil {
		d.t.Fatal(err)
	}
	a, b := do(p), do(whole)
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	if string(x) != string(y) {
		d.t.Errorf("%s:\n%s\n%s", name, x, y)
	}
	return a
}

// Of a product that was read once, only what has changed is read again, and
// every operation still decides what it does with all of it.
func TestOnlyWhatHasChangedIsReadAgain(t *testing.T) {
	d := newDesk(t)
	work := func(o rules.Operation, result map[string]any) func(*Page) Result {
		return func(p *Page) Result {
			r, err := p.Work(o, result, d.at)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}
	}
	press := func(x rules.Press) func(*Page) Result {
		return func(p *Page) Result { return p.Press(x, d.at) }
	}
	files := d.saves(everything()...)
	for _, x := range []struct {
		name string
		do   func(*Page) Result
		read string
	}{
		{"採用", press(adopting("P-01")), "answers"},
		{"開始", work(rules.Operation{Do: "begin", ID: "P-01"}, nil), ""},
		{"次の段階", work(rules.Operation{Do: "next", ID: "P-01"}, nil), ""},
		{"最後の段階", work(rules.Operation{Do: "next", ID: "P-01"}, nil), ""},
		{"受け入れの依頼", work(rules.Operation{Do: "finish", ID: "P-01"}, d.results("P-01")), "answers items runs/P-01"},
		{"受け入れ", press(rules.Press{Do: "step", ID: "P-01", What: "accept"}), "answers"},
		{"取り下げ", press(rules.Press{Do: "keep", ID: "P-02", Text: "今は要らない"}), "items"},
		{"優先順位", press(rules.Press{Do: "reorder", IDs: []string{"P-03"}}), "order"},
	} {
		r := d.does(x.name, x.do, files)
		if r.Refused != "" {
			t.Fatal(x.name, r.Refused)
		}
		read := d.Returned(r.Writes)
		if got := strings.Join(read, " "); got != x.read {
			t.Errorf("%s: read %q again, not %q", x.name, got, x.read)
		}
		if why := d.takes(r); why != "" {
			t.Fatal(why)
		}
		d.at += 60000
		files = d.saves(append(slices.Clone(always), read...)...)
	}
}

// results is a whole result of an item.
func (d *desk) results(id string) map[string]any {
	return stored(d.t, `{"list":`+"["+d.result(id)+"]"+`}`)
}

// What the person changes on the page is found, and only that is asked for.
func TestWhatChangedMeanwhileIsAskedFor(t *testing.T) {
	d := newDesk(t)
	if _, err := d.Read(d.saves(everything()...), "doing", "product"); err != nil {
		t.Fatal(err)
	}
	// The person adopts a plan on the page.
	d.fine(d.press(adopting("P-02")))
	_, err := d.Read(d.saves(always...), "doing", "product")
	if err == nil || !strings.Contains(err.Error(), "あります: answers。") {
		t.Fatal(err)
	}
	do := func(p *Page) Result { return p.Press(adopting("P-01"), d.at) }
	if r := d.does("1種類だけ", do, d.saves(append(slices.Clone(always), "answers")...)); r.Refused != "" {
		t.Error(r.Refused)
	}
}

// Where it can't be told what has changed, all of it is read, as before.
func TestEverythingIsReadWhereNothingIsKnown(t *testing.T) {
	all := "answers、events、goals、items、mixes、order、plans、runs、wishes"
	short := func(err error) string {
		if err == nil {
			return "nothing"
		}
		_, s, _ := strings.Cut(err.Error(), "あります: ")
		s, _, _ = strings.Cut(s, "。")
		l := strings.Split(s, "、")
		slices.Sort(l)
		return strings.Join(l, "、")
	}
	rest := strings.Replace(all, "events、", "", 1)
	for name, x := range map[string]struct {
		before func(*desk)
		want   string
	}{
		"nothing was read before":  {func(d *desk) { _ = os.Remove(d.File) }, rest},
		"no memory at all":         {func(d *desk) { d.Reading = Reading{} }, rest},
		"an older page":            {func(d *desk) { d.data["product"]["page"]["version"] = "0.56.0" }, rest},
		"no version":               {func(d *desk) { delete(d.data["product"], "page"); d.version("") }, rest},
		"another product":          {func(d *desk) { d.data["events"] = newDesk(d.t).data["events"] }, rest},
		"a file is gone":           {func(d *desk) { _ = os.Remove(d.last["plans"]) }, "plans"},
		"a file was written again": {func(d *desk) { _ = os.WriteFile(d.last["runs"], []byte("\n\n"), 0o600) }, "runs"},
		"nothing has changed":      {func(*desk) {}, "nothing"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDesk(t)
			d.fine(d.press(adopting("P-01")))
			if _, err := d.Read(d.saves(everything()...), "doing", "product"); err != nil {
				t.Fatal(err)
			}
			x.before(d)
			_, err := d.Read(d.saves(always...), "doing", "product")
			if got := short(err); got != x.want {
				t.Errorf("asks for %s, not %s", got, x.want)
			}
			if err != nil {
				if _, err = d.Read(d.saves(everything()...), "doing", "product"); err != nil {
					t.Error("all of it:", err)
				}
			}
		})
	}
	d := newDesk(t)
	if _, err := d.Read(d.saves(everything()...), "doing"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Read(d.saves("doing"), "doing", "product"); short(err) != "events、product" {
		t.Error("without the events:", err)
	}
}

// version puts another version into what is remembered.
func (d *desk) version(v string) {
	m := d.Reading.last()
	m.Version = v
	d.keep(m)
}

// An operation that was broken off on the page may have changed anything it names.
func TestAnOperationThatIsNotFinishedIsReadAgain(t *testing.T) {
	d := newDesk(t)
	d.fine(d.press(adopting("P-01")))
	if _, err := d.Read(d.saves(everything()...), "doing", "product"); err != nil {
		t.Fatal(err)
	}
	if d.data["events"]["P-02"] == nil {
		d.data["events"]["P-02"] = stored(t, `{"list":{}}`)
	}
	d.data["events"]["P-02"]["pending"] = map[string]any(stored(t, `{"id":"1-keep","event":{"at":1,"kind":"keep","by":"person"},"writes":[{"op":"update","path":"items/P-02","data":{"merged":null}}]}`))
	if _, err := d.Read(d.saves(always...), "doing", "product"); err == nil || !strings.Contains(err.Error(), "あります: items。") {
		t.Error(err)
	}
}

// Plans and results take many pages: of them, only the changed document is read
// again, by every operation and by a save.
func TestOnlyTheChangedDocumentOfALargeList(t *testing.T) {
	d := newDesk(t)
	if _, err := d.Read(d.saves(everything()...), "doing", "product"); err != nil {
		t.Fatal(err)
	}
	d.fine(d.press(adopting("P-01")))
	d.fine(d.verify("P-01", d.result("P-01")))
	small := slices.DeleteFunc(everything(), func(c string) bool { return slices.Contains(large, c) })
	_, err := d.Whole(d.saves(small...))
	if err == nil || !strings.Contains(err.Error(), "文書があります: runs/P-01。") {
		t.Fatal(err)
	}
	// Another document does not do.
	if _, err := d.Whole(d.saves(append(slices.Clone(small), "plans/P-02")...)); err == nil {
		t.Error("not the one that changed")
	}
	p, err := d.Whole(d.saves(append(slices.Clone(small), "runs/P-01")...))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range large {
		if len(p.data[c]) != len(d.data[c]) {
			t.Errorf("%s: %d of %d", c, len(p.data[c]), len(d.data[c]))
		}
	}
	a, _ := json.Marshal(p.data["runs"]["P-01"])
	b, _ := json.Marshal(d.data["runs"]["P-01"])
	if !same(a, b) {
		t.Errorf("%s", a)
	}
}
