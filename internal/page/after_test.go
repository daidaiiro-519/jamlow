package page

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// database is the page's own, which takes a write only on the version it was decided on.
type database struct {
	t    *testing.T
	docs map[string]map[string]any
	at   map[string]int
	sets map[string]int
}

func stand(t *testing.T, with map[string]string) *database {
	t.Helper()
	d := &database{t, map[string]map[string]any{}, map[string]int{}, map[string]int{}}
	for c, rows := range with {
		for _, row := range strings.Split(rows, "\n") {
			var r struct {
				ID      string
				Version int
				Data    map[string]any
			}
			if err := json.Unmarshal([]byte(row), &r); err != nil {
				t.Fatal(err)
			}
			d.docs[c+"/"+r.ID], d.at[c+"/"+r.ID] = r.Data, r.Version
		}
	}
	return d
}

// read is the page as it is now, from files.
func (d *database) read() *Page {
	d.t.Helper()
	rows, files := map[string][]string{}, []File{}
	for path, doc := range d.docs {
		c, id, _ := strings.Cut(path, "/")
		b, _ := json.Marshal(map[string]any{"id": id, "version": d.at[path], "data": doc})
		rows[c] = append(rows[c], string(b))
	}
	dir := d.t.TempDir()
	for _, c := range append([]string{"doing"}, Whole...) {
		if rows[c] == nil {
			files = append(files, File{c, ""})
			continue
		}
		place(d.t, dir, c, strings.Join(rows[c], "\n"))
		files = append(files, File{c, filepath.Join(dir, c)})
	}
	p, err := Read(files, Whole...)
	if err != nil {
		d.t.Fatal(err)
	}
	return p
}

// send is one db_write_files: all of it or nothing.
func (d *database) send(call []FileWrite) bool {
	d.t.Helper()
	for _, w := range call {
		if v, _ := json.Marshal(w.Version); w.Version == nil && d.at[w.Path] != 0 || w.Version != nil && string(v) != fmt.Sprint(d.at[w.Path]) {
			return false
		}
	}
	for _, w := range call {
		doc := map[string]any{}
		if w.Op != "set" || json.Unmarshal([]byte(get(d.t, "", w.File)), &doc) != nil {
			d.t.Fatal(w)
		}
		d.docs[w.Path] = doc
		d.at[w.Path]++
		d.sets[w.Path]++
	}
	return true
}

func (d *database) field(path, name string) any { return d.docs[path][name] }

// accepted is a page right after an acceptance, with all that is out of date then.
func accepted(t *testing.T) *database {
	l := library()
	l["goals"] = `{"id":"product","version":4,"data":{"text":"読みたい本が見つかる","why":"w","at":1798000000000,"log":[],"conds":[{"name":"題名で探せる","items":["P-90"],"now":{"short":"題名","icon":"M1 1h9","level":"part","at":1798000000000,"have":[],"left":[{"text":"長い題名の確認"},{"text":"著者名の確認"}]}}]}}`
	l["product"] += "\n" + hung + "\n" + `{"id":"page","version":2,"data":{"version":"0.9.3","at":1}}` +
		"\n" + `{"id":"harness","version":3,"data":{"at":1,"parts":[],"links":[],"areas":[{"id":"a","name":"貸出","plugin":"library","version":"1.9.0","box":[0,0,1,1],"has":["clerk"]}]}}`
	l["product"] = strings.Replace(l["product"], `"structure","version":1,"data":{"at":1,`, `"structure","version":1,"data":{"at":1798000000000,`, 1)
	return stand(t, l)
}

func bundle(t *testing.T) Bundle {
	return Bundle{Version: "0.10.0", Page: laid(t, "index.html", "x"), Widget: laid(t, "widget.js", named), Plugins: map[string]Plugin{"library": {"1.10.0", []string{"clerk"}}}}
}

func (d *database) save(top string, in Saving, with Bundle) (Saved, [][]FileWrite) {
	d.t.Helper()
	p := d.read()
	in.Visibility = "private"
	s, err := p.Save(top, link, in, with, time.UnixMilli(now))
	if err != nil {
		d.t.Fatal(err)
	}
	calls, rest, err := p.Filed(top, s.Writes)
	if err != nil || len(rest) > 0 {
		d.t.Fatal(rest, err)
	}
	return s, calls
}

// One save brings everything up to date that an acceptance leaves behind, and
// the backup holds what the page holds then. A second one has nothing left to do.
func TestOneSaveAfterAnAcceptance(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	top, d, with := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t), bundle(t)
	wrote := Saving{Told: Told{Update: true, Settled: []string{"長い題名の確認", "ない文"}}}
	s, calls := d.save(top, wrote, with)
	if len(calls) != 1 || len(s.Commit) != 1 || !strings.Contains(s.Text, "ない文") {
		t.Fatalf("%+v %v", s, calls)
	}
	to := []string{}
	for _, f := range s.Publish {
		to = append(to, f.To+" "+f.As)
	}
	if !slices.Equal(to, []string{link + " index.html", "https://claude.ai/artifact/widget data.json"}) {
		t.Error(to)
	}
	if !d.send(calls[0]) {
		t.Fatal("refused")
	}
	if d.field("product/page", "version") != "0.10.0" || d.field("product/widget", "shown") == nil {
		t.Error(d.docs["product/page"], d.docs["product/widget"])
	}
	if b, _ := json.Marshal(d.docs["product/harness"]); !strings.Contains(string(b), `"1.10.0"`) {
		t.Error(string(b))
	}
	if b, _ := json.Marshal(d.docs["goals/product"]); strings.Contains(string(b), "長い題名") || !strings.Contains(string(b), "著者名") {
		t.Error(string(b))
	}
	for path, n := range d.sets {
		if n != 1 {
			t.Error(path, n)
		}
	}
	kept, err := backup.Load(filepath.Join(top, ".jamlow/data"))
	if err != nil {
		t.Fatal(err)
	}
	for path := range d.docs {
		c, id, _ := strings.Cut(path, "/")
		if c == "doing" {
			continue
		}
		a, _ := json.Marshal(kept[c][id])
		b, _ := json.Marshal(d.docs[path])
		if !same(a, b) {
			t.Errorf("%s\n%s\n%s", path, a, b)
		}
	}
	if s, calls := d.save(top, wrote, with); len(calls) != 0 || len(s.Publish) != 0 {
		t.Errorf("again: %+v %v", s, calls)
	}
}

func same(a, b []byte) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

// Without the word of the person the page stays, and the answer says so.
func TestThePageWaitsForTheWord(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	s, calls := d.save(top, Saving{}, bundle(t))
	if slices.ContainsFunc(s.Publish, func(f Publish) bool { return f.As == "index.html" }) || !strings.Contains(strings.Join(s.Todo, ""), "0.9.3 → 0.10.0") || !d.send(calls[0]) || d.field("product/page", "version") != "0.9.3" {
		t.Errorf("%+v", s)
	}
}

// Where the widget shows other products too, it is laid over what is live, and
// without that it is only told.
func TestTheWidgetIsPartOfTheSave(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	d.docs["product/products"], d.at["product/products"] = map[string]any{"name": "図書館", "others": []any{map[string]any{"name": "博物館", "page": arts}}}, 1
	if s, _ := d.save(top, Saving{}, bundle(t)); s.Widget == nil || len(s.Publish) != 0 {
		t.Errorf("%+v", s)
	}
	live := laid(t, "data.json", `{"page":"`+arts+`","name":"博物館","wait":0,"you":[],"play":[]}`)
	s, _ := d.save(top, Saving{Told: Told{Live: live}}, bundle(t))
	if s.Widget != nil || len(s.Publish) == 0 || s.Publish[0].As != "data.json" || !strings.Contains(get(t, "", s.Publish[0].Path), "博物館") {
		t.Errorf("%+v", s)
	}
}

// Stopped after the first of several calls, the same operation returns only
// the rest, and nothing is stored twice.
func TestASaveGoesOnWhereItStopped(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	top, d, with := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t), bundle(t)
	in := Saving{Told: Told{Update: true, Settled: []string{"長い題名の確認"}}}
	for i := range callFiles + 5 {
		id := fmt.Sprintf("W-%d", 100+i)
		in.Docs = append(in.Docs, Edit{Change: Change{Op: "set", Path: "wishes/" + id, Data: map[string]any{"said": "返却日を見たい", "at": 1798000000000 + int64(i)}}})
	}
	s, calls := d.save(top, in, with)
	if len(calls) != 2 || !d.send(calls[0]) {
		t.Fatalf("%d %+v", len(calls), s)
	}
	done := len(calls[0])
	_, rest := d.save(top, in, with)
	if len(rest) != 1 || len(rest[0]) != len(calls[1]) || !d.send(rest[0]) {
		t.Fatalf("%d: %v", done, rest)
	}
	for path, n := range d.sets {
		if n != 1 {
			t.Error("stored twice:", path, n)
		}
	}
	if s, calls := d.save(top, in, with); len(calls) != 0 || len(s.Publish) != 0 {
		t.Errorf("%+v", calls)
	}
}

// What another conversation stored meanwhile is never taken away: neither where
// it came before the save, nor where it comes before the writes are sent.
func TestASaveKeepsWhatOthersChanged(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	parts := func(doc map[string]any, add string) map[string]any {
		b, _ := json.Marshal(doc)
		n := map[string]any{}
		_ = json.Unmarshal(b, &n)
		n["parts"] = append(n["parts"].([]any), map[string]any{"id": add, "name": add, "role": "予約の受付", "box": []any{0, 0, 1, 1}})
		return n
	}
	path := "product/structure"
	mine := parts(d.docs[path], "mine")
	edit := func(v int) Saving {
		return Saving{Told: Told{Docs: []Edit{{Change{Op: "set", Path: path, Data: mine}, v}}}}
	}
	d.docs[path], d.at[path] = parts(d.docs[path], "theirs"), 2
	s, calls := d.save(top, edit(1), Bundle{})
	if !strings.Contains(s.Refused, path+"（今の版は2）") || len(calls) != 0 {
		t.Fatalf("%+v", s)
	}
	mine = parts(d.docs[path], "mine")
	if s, calls = d.save(top, edit(2), Bundle{}); len(calls) != 1 {
		t.Fatalf("%+v", s)
	}
	d.at[path]++ // somebody was faster
	if d.send(calls[0]) {
		t.Error("written over")
	}
	if _, calls = d.save(top, edit(3), Bundle{}); !d.send(calls[0]) {
		t.Fatal("refused")
	}
	if b, _ := json.Marshal(d.docs[path]); !strings.Contains(string(b), "theirs") || !strings.Contains(string(b), "mine") {
		t.Error(string(b))
	}
}

// A file says by itself what it holds, and nothing is guessed.
func TestTheKindOfAFile(t *testing.T) {
	l := []File{}
	with := library()
	with["items"] = `{"id":"P-90","version":1,"data":{"title":"本の検索","kind":"product","trouble":"見つからない","rank":"毎日使う","at":1798000000000}}`
	// The fixtures of other tests lack what the page needs.
	with["goals"] = strings.Replace(with["goals"], `"at":1`, `"at":1798000000000`, 1)
	// A wish with nothing but its words could be a talk as well.
	wish := strings.Replace(with["wishes"], `"at":1`, `"at":1798000000000`, 1)
	delete(with, "wishes")
	with["product"] = `{"id":"page","version":2,"data":{"version":"0.9.3","at":1798000000000}}`
	for c, rows := range with {
		l = append(l, File{"", laid(t, c, rows)})
	}
	named, err := Named(l)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range named {
		if f.Collection != filepath.Base(f.Path) {
			t.Error(f)
		}
	}
	for _, rows := range []string{"", wish, `{"id":"x","version":1,"data":{}}`} {
		if got, err := Named([]File{{"", laid(t, "a", rows)}}); err == nil {
			t.Error(rows, got)
		}
	}
	if _, err := Named([]File{{}}); err == nil {
		t.Error("no kind and no file")
	}
}

// What takes something away stays in one call with all that belongs to it, and
// where the lists came in a folder, Claude writes as before.
func TestWhatIsPutIntoFiles(t *testing.T) {
	p := accepted(t).read()
	all := []Write{{Op: "delete", Path: "wishes/W-01", Version: 1}, {Op: "merge", Path: "items/P-90", Version: 1, Data: backup.Doc{"rank": "a"}}, {Op: "set", Path: "plans/P-90", Version: 1, Data: backup.Doc{"at": 1}}}
	calls, rest, err := p.Filed(t.TempDir(), all)
	if err != nil || len(calls) != 1 || len(calls[0]) != 1 || calls[0][0].Path != "plans/P-90" || len(rest) != 2 {
		t.Errorf("%v %v %v", calls, rest, err)
	}
	calls, rest, _ = p.Filed("", all[1:])
	if len(calls) != 1 || len(rest) != 0 || calls[0][0].Path != "plans/P-90" || !strings.Contains(get(t, "", calls[0][1].File), `"trouble"`) {
		t.Errorf("%v %v", calls, rest)
	}
	_ = os.RemoveAll(filepath.Dir(calls[0][0].File))
	p.folder = true
	if calls, rest, _ := p.Filed("", all); calls != nil || len(rest) != 3 {
		t.Error(calls, rest)
	}
}

// Two changes of one document go into one file, which holds both.
func TestTwoChangesOfOneDocument(t *testing.T) {
	p := accepted(t).read()
	calls, rest, err := p.Filed(t.TempDir(), []Write{
		{Op: "merge", Path: "items/P-90", Version: 1, Data: backup.Doc{"rank": "a"}},
		{Op: "merge", Path: "items/P-90", Version: 1, Data: backup.Doc{"lines": []any{"x"}}},
	})
	if err != nil || len(rest) != 0 || len(calls) != 1 || len(calls[0]) != 1 {
		t.Fatal(calls, rest, err)
	}
	doc := get(t, "", calls[0][0].File)
	for _, part := range []string{`"rank":"a"`, `"lines":["x"]`, `"trouble"`} {
		if !strings.Contains(strings.ReplaceAll(doc, " ", ""), part) {
			t.Error(part, doc)
		}
	}
}

// A place that can't be written is no reason to leave the rest undone.
func TestTheWidgetFindsAnotherPlace(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	if err := os.MkdirAll(filepath.Join(top, ".jamlow"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(top, ".jamlow", "widget"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s, _ := d.save(top, Saving{}, bundle(t))
	if s.Commit == nil || !slices.ContainsFunc(s.Publish, func(x Publish) bool { return x.As == "data.json" }) {
		t.Errorf("%+v", s)
	}
}

// What the page does not hold yet is not in the backup either: the next save
// would take it for lost. Where the page or the widget can't be published, the
// rest goes on without it.
func TestASaveThatNeverReachesThePage(t *testing.T) {
	top, d, with := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t), bundle(t)
	wish := Edit{Change: Change{Op: "set", Path: "wishes/W-100", Data: map[string]any{"said": "返却日を見たい", "at": 1798000000000}}}
	if s, calls := d.save(top, Saving{Told: Told{Docs: []Edit{wish}}}, with); len(calls) != 1 || !strings.Contains(s.Text, "wishes/W-100") {
		t.Fatalf("%+v", s)
	}
	d.docs["product/update"], d.at["product/update"] = map[string]any{"version": "0.10.0", "asked": 1798000000000}, 1
	if s, _ := d.save(top, Saving{}, with); s.Refused != "" || len(s.Publish) != 2 {
		t.Errorf("%+v", s)
	}
	s, calls := d.save(top, Saving{Told: Told{Skip: []string{"page", "widget"}}}, with)
	if len(s.Publish) != 0 || len(calls) != 1 || slices.ContainsFunc(calls[0], func(w FileWrite) bool { return w.Path == "product/page" || w.Path == "product/widget" }) {
		t.Errorf("%+v %v", s, calls)
	}
}

// Folders tell no version: what Claude changed goes out with the one it read.
func TestTheVersionWhereTheFilesTellNone(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	p := d.read()
	p.folder = true
	data := cloned(d.docs["product/structure"])
	data["parts"] = data["parts"].([]any)[:1]
	data["links"] = []any{}
	try := func(version any) Saved {
		s, err := p.Save(top, link, Saving{Visibility: "private", Told: Told{Docs: []Edit{{Change{Op: "set", Path: "product/structure", Data: data}, version}}}}, Bundle{}, time.UnixMilli(now))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := try(nil); !strings.Contains(s.Refused, "product/structure") {
		t.Errorf("%+v", s)
	}
	s := try(7)
	if i := slices.IndexFunc(s.Writes, func(w Write) bool { return w.ID == "structure" }); i < 0 || s.Writes[i].Pin != "7" {
		t.Errorf("%+v", s)
	}
}

func cloned(doc map[string]any) map[string]any {
	b, _ := json.Marshal(doc)
	n := map[string]any{}
	_ = json.Unmarshal(b, &n)
	return n
}

// A document that somebody deleted does not come back.
func TestWhatIsDeletedStaysAway(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	data := d.docs["product/structure"]
	delete(d.docs, "product/structure")
	if s, _ := d.save(top, Saving{Told: Told{Docs: []Edit{{Change{Op: "set", Path: "product/structure", Data: data}, 1}}}}, Bundle{}); !strings.Contains(s.Refused, "削除") {
		t.Errorf("%+v", s)
	}
}

// The same words in two conditions are taken away only from the one that is
// named, and a condition that lacks nothing but is not reached is told.
func TestWhatIsSettled(t *testing.T) {
	top, d := repo(t, filepath.Join(t.TempDir(), "app"), "app"), accepted(t)
	now := func() map[string]any {
		return map[string]any{"short": "実機", "icon": "M1 1h9", "level": "part", "at": 1798000000000, "have": []any{}, "left": []any{map[string]any{"text": "実機での確認"}}}
	}
	d.docs["goals/product"]["conds"] = []any{map[string]any{"name": "探せる", "items": []any{}, "now": now()}, map[string]any{"name": "借りられる", "items": []any{}, "now": now()}}
	if s, _ := d.save(top, Saving{Told: Told{Settled: []string{"実機での確認"}}}, Bundle{}); !strings.Contains(s.Text, "複数の条件") {
		t.Errorf("%+v", s)
	}
	s, calls := d.save(top, Saving{Told: Told{Settled: []string{"探せる：実機での確認"}}}, Bundle{})
	if !slices.ContainsFunc(s.Todo, func(x string) bool { return strings.Contains(x, "達成になっていない条件：探せる。") }) || !d.send(calls[0]) {
		t.Errorf("%+v", s)
	}
	if b, _ := json.Marshal(d.docs["goals/product"]); strings.Count(string(b), "実機での確認") != 1 {
		t.Error(string(b))
	}
}

// The status and its event go out together, also where contents come before them.
func TestTheStatusIsStoredInOneCall(t *testing.T) {
	p, all := accepted(t).read(), []Write{}
	for i := range callFiles - 1 {
		all = append(all, Write{Op: "set", Path: fmt.Sprint("shots/", i), Data: backup.Doc{"at": 1}})
	}
	all = append(all, Write{Op: "merge", Path: "items/P-90", Data: backup.Doc{"rank": "a"}}, Write{Op: "set", Path: "events/P-90", Data: backup.Doc{"list": 1}})
	p.data["shots"] = map[string]backup.Doc{}
	if calls, _, err := p.Filed(t.TempDir(), all); err != nil || len(calls) != 2 || len(calls[1]) != 2 {
		t.Error(len(calls), err)
	}
	if calls, _, _ := p.Filed(t.TempDir(), all[40:]); len(calls) != 1 {
		t.Error(len(calls))
	}
}
