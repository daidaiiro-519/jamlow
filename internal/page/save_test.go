package page

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// Put together here, so that this file itself holds no link.
const link = "https://claude.ai/" + "artifact/AbCdEfGh12345678"

const wished = "本の題名を大きく表示して、すぐに見つけられるようにしてほしい"

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, b)
	}
}

func repo(t *testing.T, dir, name string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, dir, "init", "-q", "-b", "main")
	run(t, dir, "remote", "add", "origin", "https://example.com/library/"+name+".git")
	place(t, dir, "README.md", "# 図書館アプリ\n")
	commit(t, dir)
	return dir
}

func commit(t *testing.T, dir string) {
	t.Helper()
	run(t, dir, "add", "-A")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "a")
}

func place(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// library is a page with one of nearly everything.
func library() map[string]string {
	return map[string]string{
		"items":  item,
		"plans":  plan,
		"wishes": `{"id":"W-01","version":1,"data":{"said":"` + wished + `","at":1}}`,
		"goals":  `{"id":"product","version":1,"data":{"text":"読みたい本が見つかる","why":"w","at":1,"conds":[],"log":[]}}`,
		"product": `{"id":"principles","version":3,"data":{"list":[{"id":"PR-01","name":"本の題名が、すぐに見つかる","short":"題名","aim":"迷わずに本を選べる","first":"飾りより題名の大きさを優先する","never":"題名を省略する","scenes":["一覧：2行まで表示する","詳細：先頭に表示する","通知：題名を書く"],"at":1,"added":2},{"id":"PR-02","name":"まだ追加していない","short":"案","at":1}]}}
{"id":"structure","version":1,"data":{"at":1,"parts":[{"id":"page","name":"画面","role":"検索と予約","box":[0,0,1,1]},{"id":"db","name":"データベース","role":"貸出の保存","box":[0,0,1,1]}],"links":[{"ends":["page","db"],"path":[[0,0],[1,1]]}],"stack":[{"name":"画面","list":[{"name":"TypeScript","version":"7.1","note":"画面の処理"}]}]}}`,
	}
}

// all reads every collection, those without data with an empty path.
func all(t *testing.T, with map[string]string) *Page {
	t.Helper()
	dir, l := t.TempDir(), []File{}
	for _, c := range Whole {
		path := ""
		if with[c] != "" {
			path = filepath.Join(dir, c)
			place(t, dir, c, with[c])
		}
		l = append(l, File{c, path})
	}
	p, err := Read(l, Whole...)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func save(t *testing.T, p *Page, top string, in Saving, at int64) Saved {
	t.Helper()
	s, err := p.Save(top, link, in, Bundle{}, time.UnixMilli(at))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func restore(t *testing.T, top string, p *Page) Restored {
	t.Helper()
	r, err := Restore(top, "https://claude.ai/"+"artifact/New", "", p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// sent is the page after every call of a restore was sent.
func sent(t *testing.T, r Restored) map[string]string {
	t.Helper()
	with := map[string]string{}
	for _, c := range r.Calls {
		if len(c) > callFiles {
			t.Error("too many files in a call:", len(c))
		}
		for _, w := range c {
			name, id, _ := strings.Cut(w.Path, "/")
			b, _ := json.Marshal(map[string]any{"id": id, "version": 1, "data": json.RawMessage(get(t, "", w.File))})
			with[name] += string(b) + "\n"
		}
	}
	return with
}

// A private product keeps its data in its own repository. A new page made from
// nothing but the repository holds the same, and so does the next one.
func TestSaveAndRestorePrivate(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	p := all(t, library())
	if u := p.Unsaved(top); !strings.Contains(u, "まだありません") {
		t.Error(u)
	}
	if s := save(t, p, top, Saving{}, 5); !strings.Contains(s.Refused, "visibility") {
		t.Errorf("saved without knowing who can read it: %+v", s)
	}
	s := save(t, p, top, Saving{Visibility: "private"}, 5)
	if s.Refused != "" || len(s.Documents) != 2 || len(s.Commit) != 1 {
		t.Fatalf("%+v", s)
	}
	text := get(t, top, "docs/PRINCIPLES.md")
	if !strings.Contains(text, "### PR-01 本の題名が、すぐに見つかる") || !strings.Contains(text, "- 大事にすること：飾りより題名の大きさを優先する") || strings.Contains(text, "PR-02") {
		t.Error(text)
	}
	if text = get(t, top, "docs/ARCHITECTURE.md"); !strings.Contains(text, "| 画面 | 検索と予約 |") || !strings.Contains(text, "- 画面 → データベース") || !strings.Contains(text, "| 画面 | TypeScript | 7.1 |") {
		t.Error(text)
	}
	commit(t, top)
	// Nothing changed: nothing is written.
	if s = save(t, p, top, Saving{}, 6); s.Refused != "" || len(s.Documents) != 0 {
		t.Errorf("%+v", s)
	}
	if b, _ := exec.Command("git", "-C", top, "status", "--porcelain").Output(); len(b) > 0 {
		t.Errorf("changed by saving the same: %s", b)
	}
	if u := p.Unsaved(top); u != "" {
		t.Error(u)
	}

	copied := filepath.Join(t.TempDir(), "copy")
	run(t, top, "clone", "-q", top, copied)
	if Away(copied) != backup.Own {
		t.Error(Away(copied))
	}
	r := restore(t, copied, nil)
	if r.Page != link || r.Left != 5+0 && r.Left != p.data.Count() || len(r.Calls) > 0 {
		t.Errorf("%+v", r)
	}
	for range 2 {
		r = restore(t, copied, all(t, nil))
		if r.Left != p.data.Count() {
			t.Errorf("%+v", r)
		}
		again := all(t, sent(t, r))
		if diff, err := backup.Diff(filepath.Join(top, backup.Own), again.data); err != nil || len(diff) > 0 {
			t.Error(diff, err)
		}
		if r = restore(t, copied, again); r.Left != 0 || len(r.Different) > 0 || !strings.Contains(r.Text, "すべて一致") {
			t.Errorf("%+v", r)
		}
	}
}

// Many documents are sent in several calls, and what the page holds already
// stays as it is there.
func TestRestoreIsRepeatedWhereItStopped(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with := library()
	for i := range 120 {
		b, _ := json.Marshal(map[string]any{"id": "m" + string(rune('a'+i/26)) + string(rune('a'+i%26)), "version": 1, "data": map[string]any{"said": "s", "at": i, "reply": "r"}})
		with["talk"] += string(b) + "\n"
	}
	p := all(t, with)
	save(t, p, top, Saving{Visibility: "private"}, 5)
	r := restore(t, top, all(t, map[string]string{"items": item, "wishes": `{"id":"W-01","version":2,"data":{"said":"新しい内容","at":9}}`}))
	if len(r.Calls) != 3 || r.Left != p.data.Count()-2 || len(r.Different) != 1 || r.Different[0] != "wishes/W-01" {
		t.Errorf("%d calls, %d left, %v", len(r.Calls), r.Left, r.Different)
	}
}

// The newest save counts, on whatever branch it was pushed.
func TestTheNewestBranch(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with := library()
	save(t, all(t, with), top, Saving{Visibility: "private"}, 5)
	commit(t, top)
	run(t, top, "checkout", "-q", "-b", "work")
	with["wishes"] += "\n" + `{"id":"W-02","version":1,"data":{"said":"予約も","at":2}}`
	save(t, all(t, with), top, Saving{}, 9)
	commit(t, top)
	run(t, top, "checkout", "-q", "main")
	r := restore(t, top, all(t, nil))
	if r.Branch != "work" || !strings.Contains(sent(t, r)["wishes"], "W-02") {
		t.Errorf("%+v", r)
	}
	// Data without the newest wish is refused here too.
	if s := save(t, all(t, library()), top, Saving{}, 10); !strings.Contains(s.Refused, "wishes/W-02") {
		t.Errorf("%+v", s)
	}
	// Two branches that both saved merge without a conflict.
	run(t, top, "checkout", "-q", "-b", "other")
	save(t, all(t, with), top, Saving{}, 11)
	commit(t, top)
	run(t, top, "checkout", "-q", "main")
	run(t, top, "merge", "-q", "work")
	run(t, top, "merge", "-q", "--no-edit", "other")
	if r = restore(t, top, nil); r.Branch != "" || r.Left != all(t, with).data.Count() {
		t.Errorf("%+v", r)
	}
}

// The first save may stand on a branch only: whoever has the default branch
// finds it, is not asked for a place again, and names it here too.
func TestTheFirstSaveOnABranch(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	run(t, top, "checkout", "-q", "-b", "work")
	save(t, all(t, library()), top, Saving{Visibility: "private"}, 5)
	commit(t, top)
	run(t, top, "checkout", "-q", "main")
	if s := Start(top, ""); !strings.Contains(s, "読みたい本が見つかる") {
		t.Error(s)
	}
	if r := restore(t, top, all(t, nil)); r.Branch != "work" || r.Left != all(t, library()).data.Count() {
		t.Errorf("%+v", r)
	}
	if s := save(t, all(t, library()), top, Saving{}, 6); s.Refused != "" || !backup.Here(top) {
		t.Errorf("%+v", s)
	}
}

// Damaged data is never kept.
func TestSaveRefusesDamagedData(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with := library()
	with["product"] = `{"id":"principles","version":1,"data":{"list":[{"text":["a"]}]}}`
	if s := save(t, all(t, with), top, Saving{Visibility: "private"}, 5); !strings.Contains(s.Refused, "faults") || backup.Here(top) {
		t.Errorf("%+v", s)
	}
}

// A public product keeps its data elsewhere, and nothing that was wished is in
// what everybody can read.
func TestSavePublic(t *testing.T) {
	home := t.TempDir()
	top, notes := repo(t, filepath.Join(home, "app"), "app"), repo(t, filepath.Join(home, "notes"), "notes")
	p := all(t, library())
	for folder, want := range map[string]string{"": "人に1回だけ", filepath.Join(top, "data"): "公開のプロダクト", filepath.Join(t.TempDir(), "x"): "保存しているリポジトリ"} {
		if s := save(t, p, top, Saving{Visibility: "public", Folder: folder}, 5); !strings.Contains(s.Refused, want) {
			t.Errorf("%q: %+v", folder, s)
		}
	}
	if _, err := os.Stat(filepath.Join(top, ".jamlow")); err == nil {
		t.Error("written although refused")
	}
	s := save(t, p, top, Saving{Visibility: "public", Folder: filepath.Join(notes, "jamlow", "app")}, 5)
	if s.Refused != "" || len(s.Found) > 0 || len(s.Commit) != 2 {
		t.Fatalf("%+v", s)
	}
	if got := get(t, top, ".jamlow/backup.json"); !strings.Contains(got, `"library/notes"`) || !strings.Contains(got, `"jamlow/app"`) {
		t.Error(got)
	}
	place(t, top, ".jamlow/page.json", `{"page":"`+link+`"}`)
	commit(t, top)
	b, err := exec.Command("git", "-C", top, "grep", "-l", "-e", wished, "-e", "claude.ai/artifact").CombinedOutput()
	if err == nil {
		t.Errorf("in the public repository: %s", b)
	}
	place(t, top, "docs/NOTE.md", "要望："+wished+"\n")
	place(t, top, "LINK.txt", link+"\n")
	if s = save(t, p, top, Saving{}, 6); len(s.Found) != 2 {
		t.Errorf("%+v", s)
	}
	// Found again beside the product, without being told.
	if r := restore(t, top, nil); r.Page != link || r.Left == 0 {
		t.Errorf("%+v", r)
	}
	if err := os.Rename(notes, filepath.Join(home, "gone")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(home, "gone")); err != nil {
		t.Fatal(err)
	}
	if r := restore(t, top, nil); !strings.Contains(r.Refused, "library/notes") {
		t.Errorf("%+v", r)
	}
	// A principle that repeats what was wished is not made public.
	with := library()
	with["product"] = strings.Replace(with["product"], "迷わずに本を選べる", wished, 1)
	with["product"] = strings.Replace(with["product"], `"aim"`, `"text"`, 1)
	notes = repo(t, filepath.Join(home, "notes"), "notes")
	if s = save(t, all(t, with), top, Saving{}, 7); !strings.Contains(s.Refused, "発言の原文") {
		t.Errorf("%+v", s)
	}
}

// What a person wrote in a document stays, and is found as principles.
func TestDocuments(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	if backup.Written(top) != "" {
		t.Error("nothing is written yet")
	}
	place(t, top, "docs/PRINCIPLES.md", "# 原則\n\n## 静かに読める\n通知の音を出さない。\n")
	place(t, top, "ARCHITECTURE.md", "# 構成\r\n\r\n<!-- jamlow:structure -->\r\n古い\r\n<!-- /jamlow:structure -->\r\n\r\n## 経緯\r\n")
	s := save(t, all(t, library()), top, Saving{Visibility: "private"}, 5)
	if strings.Join(s.Documents, " ") != "docs/PRINCIPLES.md ARCHITECTURE.md" {
		t.Error(s.Documents)
	}
	if text := get(t, top, "docs/PRINCIPLES.md"); !strings.HasPrefix(text, "# 原則\n\n## 静かに読める\n通知の音を出さない。\n\n## プロダクトの原則\n") || !strings.Contains(text, "PR-01") {
		t.Error(text)
	}
	text := get(t, top, "ARCHITECTURE.md")
	if !strings.HasSuffix(text, "\r\n\r\n## 経緯\r\n") || strings.Contains(text, "古い") || strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") {
		t.Errorf("%q", text)
	}
	if got := backup.Written(top); got != filepath.Join(top, "docs", "PRINCIPLES.md") {
		t.Error(got)
	}
	place(t, top, "docs/PRINCIPLES.md", "")
	save(t, all(t, library()), top, Saving{}, 6)
	if got := backup.Written(top); got != "" {
		t.Error("made from the data only:", got)
	}
}

// With one plan there is nothing to recommend it over.
func TestOnePlanHasNoRecommendation(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan})
	one := p.data["plans"]["P-90"]
	for _, k := range []string{"pick", "table"} {
		v := map[string]any{"pick": map[string]any{"name": "一覧", "why": "w"}, "table": map[string]any{"head": []any{"一覧"}, "rows": []any{}}}[k]
		r, err := p.Store([]Change{{Op: "merge", Path: "plans/P-90", Data: backup.Doc{k: v}}}, now0)
		if err != nil || !strings.Contains(r.Refused, "案が1つ") {
			t.Errorf("%s: %+v %v", k, r, err)
		}
	}
	in := Proposal{Title: "予約", Kind: "product", Trouble: "t", Rank: "r", Plan: backup.Doc{"accept": one["accept"], "answers": one["answers"], "pick": map[string]any{"name": "一覧", "why": "w"}}}
	if _, err := p.Propose(in, now); err == nil || !strings.Contains(err.Error(), "案が1つ") {
		t.Error(err)
	}
}

// Most saves follow one operation: what was not read again stays as it was, and
// the pictures of a result go away only with it.
func TestSaveOnlyWhatWasReadAgain(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with := library()
	with["runs"] = `{"id":"P-90","version":1,"data":{"at":1}}`
	with["answers"] = `{"id":"P-90","version":1,"data":{"answer":"a","at":1,"state":"done"}}`
	with["shots"] = `{"id":"P-90","version":1,"data":{"0":"a"}}`
	with["screens"] = `{"id":"P-90-home","version":1,"data":{"screen":"home","at":1}}` + "\n" + `{"id":"P-90-book","version":1,"data":{"screen":"book","at":1}}`
	part := func(with map[string]string) *Page {
		dir, l := t.TempDir(), []File{}
		for _, c := range Needs {
			path := ""
			if with[c] != "" {
				path = filepath.Join(dir, c)
				place(t, dir, c, with[c])
			}
			l = append(l, File{c, path})
		}
		p, err := Read(l)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if s := save(t, part(with), top, Saving{Visibility: "private"}, 5); !strings.Contains(s.Refused, "shots") {
		t.Errorf("%+v", s)
	}
	save(t, all(t, with), top, Saving{Visibility: "private"}, 6)
	with["goals"] = strings.Replace(with["goals"], "読みたい本", "借りたい本", 1)
	if s := save(t, part(with), top, Saving{}, 7); s.Refused != "" || !strings.Contains(s.Text, "変更は1件") {
		t.Errorf("%+v", s)
	}
	get(t, top, ".jamlow/data/shots/P-90.json")
	get(t, top, ".jamlow/data/screens/P-90-home.json")
	get(t, top, ".jamlow/data/product/principles.json")
	gone := library()
	gone["answers"], gone["runs"] = with["answers"], ""
	if s := save(t, part(gone), top, Saving{}, 8); !strings.Contains(s.Refused, "runs/P-90") {
		t.Errorf("%+v", s)
	}
	gone["answers"] = ""
	if s := save(t, part(gone), top, Saving{}, 9); s.Refused != "" {
		t.Errorf("%+v", s)
	}
	if _, err := os.Stat(filepath.Join(top, ".jamlow/data/shots/P-90.json")); err == nil {
		t.Error("the picture of a result that is gone")
	}
}

// Only one screen was read, and it was accepted twice more: the others stay, and
// of this one the two newest.
func TestSaveScreens(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with := library()
	with["screens"] = `{"id":"P-90-home","version":1,"data":{"screen":"home","at":1}}` + "\n" + `{"id":"P-90-book","version":1,"data":{"screen":"book","at":1}}`
	save(t, all(t, with), top, Saving{Visibility: "private"}, 6)
	some := maps.Clone(with)
	for _, id := range []string{"P-91", "P-92"} {
		for _, c := range []string{"items", "plans"} {
			some[c] += "\n" + strings.ReplaceAll(with[c], "P-90", id)
		}
	}
	some["screens"] = `{"id":"P-91-home","version":1,"data":{"screen":"home","at":2}}` + "\n" + `{"id":"P-92-home","version":1,"data":{"screen":"home","at":3}}`
	answer := func(id, at string) string {
		return `{"id":"` + id + `","version":1,"data":{"answer":"一覧","at":1,"state":"done","doneAt":` + at + `}}`
	}
	some["answers"] = answer("P-90", "2") + "\n" + answer("P-91", "3")
	if s := save(t, all(t, some), top, Saving{}, 7); s.Refused != "" {
		t.Errorf("%+v", s)
	}
	get(t, top, ".jamlow/data/screens/P-90-home.json")
	get(t, top, ".jamlow/data/screens/P-90-book.json")
	some["answers"] += "\n" + answer("P-92", "4")
	if s := save(t, all(t, some), top, Saving{}, 7); s.Refused != "" {
		t.Errorf("%+v", s)
	}
	if _, err := os.Stat(filepath.Join(top, ".jamlow/data/screens/P-90-home.json")); err == nil {
		t.Error("a screen that was replaced twice is still in the backup")
	}
	get(t, top, ".jamlow/data/screens/P-90-book.json")
	get(t, top, ".jamlow/data/screens/P-92-home.json")
}

// A sentence is the same with other spaces, and wherever the person said it.
func TestSaidIsFoundInAnyForm(t *testing.T) {
	home := t.TempDir()
	top, notes := repo(t, filepath.Join(home, "app"), "app"), repo(t, filepath.Join(home, "notes"), "notes")
	in := Saving{Visibility: "public", Folder: filepath.Join(notes, "バックアップ", "app")}
	with := library()
	with["wishes"] = `{"id":"W-01","version":1,"data":{"said":"本の題名を　大きく表示して、すぐに見つけられるようにしてほしい","at":1}}`
	with["product"] = strings.Replace(with["product"], "迷わずに本を選べる", "本の題名を　大きく表示して、すぐに見つけられるようにしてほしい", 1)
	if s := save(t, all(t, with), top, in, 5); !strings.Contains(s.Refused, "発言の原文") {
		t.Errorf("%+v", s)
	}
	with = library()
	with["answers"] = `{"id":"P-90","version":1,"data":{"answer":"a","at":1,"state":"redo","log":[{"at":1,"said":"差し戻し","reason":"棚の番号が小さくて、離れると読めないので大きくしてほしい"}]}}`
	place(t, top, "docs/NOTE.md", "棚の番号が小さくて、離れると読めないので大きくしてほしい\n")
	if s := save(t, all(t, with), top, in, 5); len(s.Found) != 1 {
		t.Errorf("%+v", s)
	}
	// The reason is as private where an event holds it.
	with["answers"] = `{"id":"P-90","version":1,"data":{"answer":"a","at":1,"state":"redo"}}`
	with["events"] = `{"id":"P-90","version":1,"data":{"list":{"1-refuse":{"at":1,"kind":"refuse","by":"person","via":"page","of":"P-90","reason":"棚の番号が小さくて、離れると読めないので大きくしてほしい"}}}}`
	if s := save(t, all(t, with), top, in, 5); len(s.Found) != 1 {
		t.Errorf("%+v", s)
	}
	// The newest save is found where the folder has a Japanese name.
	commit(t, notes)
	run(t, notes, "checkout", "-q", "-b", "work")
	with["goals"] = strings.Replace(with["goals"], "読みたい本", "借りたい本", 1)
	save(t, all(t, with), top, in, 6)
	commit(t, notes)
	run(t, notes, "checkout", "-q", "main")
	if r := restore(t, top, nil); r.Branch != "work" {
		t.Errorf("%+v", r)
	}
	// A repository elsewhere has to be told only once.
	far := filepath.Join(t.TempDir(), "far")
	if err := os.Rename(notes, far); err != nil {
		t.Skip(err)
	}
	if r, err := Restore(top, "", far, nil); err != nil || r.Refused != "" {
		t.Errorf("%+v %v", r, err)
	}
	if r := restore(t, top, nil); r.Refused != "" || r.Left == 0 {
		t.Errorf("%+v", r)
	}
}

func TestSaveKeepsTheRightPage(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	place(t, top, ".gitignore", "/.jamlow/\n")
	place(t, top, "x", "")
	if err := os.Symlink("gone.md", filepath.Join(top, "OLD.md")); err != nil {
		t.Log(err)
	}
	s := save(t, all(t, library()), top, Saving{Visibility: "private"}, 5)
	if len(s.Ignored) != 2 || len(s.Commit) == 0 {
		t.Errorf("%+v", s)
	}
	old := library()
	old["goals"] = strings.Replace(old["goals"], "読みたい本", "古い本", 1)
	other := func(in Saving) Saved {
		s, err := all(t, old).Save(top, "https://claude.ai/"+"artifact/Other", in, Bundle{}, time.UnixMilli(6))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := other(Saving{}); !strings.Contains(s.Refused, "goals/product") {
		t.Errorf("%+v", s)
	}
	if s := other(Saving{Moved: true}); s.Refused != "" {
		t.Errorf("%+v", s)
	}
}

// A new page that got everything may be changed before the next save, which
// asks nothing. After a later save from elsewhere it does.
func TestSaveAfterARestore(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	save(t, all(t, library()), top, Saving{Visibility: "private"}, 5)
	commit(t, top)
	if r := restore(t, top, all(t, library())); !strings.Contains(r.Text, "save を実行") {
		t.Errorf("%+v", r)
	}
	changed := library()
	changed["goals"] = strings.Replace(changed["goals"], "読みたい本", "新しい本", 1)
	next := func(at int64) Saved {
		s, err := all(t, changed).Save(top, "https://claude.ai/"+"artifact/New", Saving{}, Bundle{}, time.UnixMilli(at))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	run(t, top, "checkout", "-q", "-b", "work")
	other := library()
	other["goals"] = strings.Replace(other["goals"], "読みたい本", "古い本", 1)
	save(t, all(t, other), top, Saving{}, 7)
	commit(t, top)
	run(t, top, "checkout", "-q", "main")
	if s := next(8); !strings.Contains(s.Refused, "goals/product") {
		t.Errorf("%+v", s)
	}
	run(t, top, "branch", "-q", "-D", "work")
	if s := next(9); s.Refused != "" {
		t.Errorf("%+v", s)
	}
}

func TestSaveOfAnEmptyPage(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	if s := save(t, all(t, nil), top, Saving{Visibility: "private"}, 5); s.Refused != "" {
		t.Errorf("%+v", s)
	}
	l := []File{}
	for _, c := range Needs {
		l = append(l, File{c, ""})
	}
	p, err := Read(l)
	if err != nil {
		t.Fatal(err)
	}
	if s := save(t, p, top, Saving{}, 6); s.Refused != "" {
		t.Errorf("%+v", s)
	}
}

func TestNoBackupIsAskedOnce(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	p := all(t, library())
	if p.Unsaved(top) == "" {
		t.Error("nothing asked")
	}
	save(t, p, top, Saving{Visibility: "none"}, 5)
	if got := p.Unsaved(top) + Away(top) + Start(top, ""); got != "" {
		t.Error(got)
	}
	if s := save(t, p, top, Saving{Visibility: "private"}, 6); s.Folder == "" {
		t.Errorf("%+v", s)
	}
	place(t, top, ".jamlow/backup.json", "<<<<<<< HEAD\n")
	if Away(top) != ".jamlow/backup.json" || Start(top, "") == "" {
		t.Error("a damaged place is taken for none")
	}
}

// Another person's branch may hold the last save: a start repeats no long text of it.
func TestStartIsShort(t *testing.T) {
	if s := brief("一行目\n" + strings.Repeat("長", 500)); len([]rune(s)) != startText+1 || strings.Contains(s, "\n") {
		t.Error(s)
	}
	if s := brief("本を、すぐに借りられる。"); s != "本を、すぐに借りられる。" {
		t.Error(s)
	}
}

// The path of this computer stays out of a public repository, also where
// somebody else wrote the rules, and their rules stay.
func TestTheLocalPathIsLeftOut(t *testing.T) {
	dir := t.TempDir()
	top, far := repo(t, filepath.Join(dir, "app"), "app"), repo(t, filepath.Join(dir, "far", "notes"), "notes")
	place(t, top, ".jamlow/.gitignore", "page.json\n*.tmp")
	p := &backup.Place{Repository: backup.Origin(far), Folder: "jamlow/app", Public: true}
	if err := p.Remember(top, far); err != nil {
		t.Fatal(err)
	}
	if got := backup.Ignored(top, ".jamlow/local.json", ".jamlow/a.tmp"); len(got) != 2 {
		t.Error(got)
	}
	if err := p.Keep(top); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(top, ".jamlow", ".gitignore")); string(b) != "page.json\n*.tmp\nlocal.json\nrestore/\n" {
		t.Errorf("%q", b)
	}
}

// A page that got only the first call can be read, and gets the rest.
func TestRestoreSendsTheItemsFirst(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with, l := library(), []string{}
	for _, n := range []string{"91", "92", "93"} {
		l = append(l, strings.ReplaceAll(item, "P-90", "P-"+n))
	}
	with["items"] += "\n" + strings.Join(l, "\n")
	save(t, all(t, with), top, Saving{Visibility: "private"}, 5)
	r := restore(t, top, all(t, nil))
	for i, w := range r.Calls[0][:4] {
		if !strings.HasPrefix(w.Path, "items/") {
			t.Errorf("%d: %s", i, w.Path)
		}
	}
}
