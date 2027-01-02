package page

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// Whole are all collections of a page that are worth keeping. What is only of
// the moment (doing), of one device, or of an older version is left out.
var Whole = append(slices.Clone(Needs), "product", "remarks", "shots", "screens", "talk", "imports")

// Saving is where the data of a page goes. Only the first time the place is told.
type Saving struct {
	Visibility string `json:"visibility,omitempty" jsonschema:"only the first time: private or public, what the product's own repository is on its host. Look it up, do not guess. none, where the person said that they want no backup"`
	Folder     string `json:"folder,omitempty" jsonschema:"only the first time, for a public product: absolute path of the folder for the data, in a private repository the person chose"`
	Repository string `json:"repository,omitempty" jsonschema:"absolute path of the repository that holds the backup, where it does not stand beside the product's"`
	Moved      bool   `json:"moved,omitempty" jsonschema:"the page connected now takes the place of the one saved from before: only once the person said that it is the right one"`
	Told
}

// Saved is what a save wrote. Claude commits and pushes it.
type Saved struct {
	Text    string `json:"text"`
	Refused string `json:"refused,omitempty"`
	// Next tells how to go on after it was refused.
	Next []string `json:"next,omitempty" jsonschema:"what to do next"`
	// Folder is where the data was written.
	Folder    string   `json:"folder,omitempty"`
	Documents []string `json:"documents,omitempty" jsonschema:"documents of the product that were made again from the data"`
	Found     []string `json:"found,omitempty" jsonschema:"files of the public repository that hold what the person said, or a link to the page or a conversation: take it out before they are pushed"`
	// Ignored would be lost with this computer.
	Ignored []string `json:"ignored,omitempty" jsonschema:"git ignores these files: change the rule in .gitignore, so that the backup can be pushed"`
	// Publish, Calls and Writes come in this order: the page names the version and the works it shows.
	Publish []Publish     `json:"publish,omitempty" jsonschema:"publish these before anything is stored, each to its artifact (to), on top of the version that is live; its other files stay. Where one can't be published, store nothing and call save again with skip"`
	Calls   [][]FileWrite `json:"calls,omitempty" jsonschema:"then send each list unchanged as the files of one db_write_files, one call at a time"`
	Writes  []Write       `json:"writes,omitempty" jsonschema:"then send these in one call to the page, unchanged"`
	Commit  []string      `json:"commit,omitempty" jsonschema:"at last commit what changed in these repositories and push it"`
	Read    []string      `json:"read,omitempty" jsonschema:"once the writes are stored, read these again for the next operation, beside those it always needs. A path such as plans/P-01 is one document, read with db_get and as_file"`
	// Todo is what needs somebody to judge.
	Todo   []string `json:"todo,omitempty" jsonschema:"what this can't decide: settle each, and hand all of it to one more save"`
	Widget *Widget  `json:"widget,omitempty" jsonschema:"the widget is out of date, and live was not given: publish the file as widget.md describes, after the writes are stored"`
}

// save makes the documents of the product again from the data as well. Written
// twice, nothing changes.
func (p *Page) save(top, link string, in Saving, now time.Time) (Saved, error) {
	if p.partly {
		return Saved{Refused: "保存を中止しました。形式に誤りのあるデータがあります。先に、list の faults に従って直してください：" + some(p.bad)}, nil
	}
	place, err := backup.ReadPlace(top)
	if err != nil {
		return Saved{}, err
	}
	if place != nil && place.None {
		if in.Visibility == "" || in.Visibility == "none" {
			return Saved{Text: "人の希望により、バックアップは保存しません。"}, nil
		}
		place = nil
	}
	first := place == nil
	if first && in.Visibility == "none" {
		return Saved{Text: "バックアップを保存しないことを、設定に書きました。次からは聞きません。", Commit: []string{top}}, (&backup.Place{None: true}).Keep(top)
	}
	if first {
		var no string
		if place, no = chosen(top, in); no != "" {
			return Saved{Refused: no}, nil
		}
		if place.Repository != "" {
			in.Repository = above(in.Folder)
		}
	}
	dir, err := place.Dir(top, in.Repository)
	if err != nil {
		return Saved{Refused: err.Error()}, nil
	}
	// An empty or another page must never take the place of what was kept.
	from, at, branch, done, err := backup.Newest(dir)
	if err != nil {
		return Saved{}, err
	}
	defer done()
	lost, err := backup.Lost(from, p.data)
	if err != nil {
		return Saved{}, err
	}
	if len(lost) > 0 {
		return Saved{Refused: fmt.Sprintf("保存を中止しました。バックアップにある%d件が、読み取ったデータにありません：%s。一覧の続き（nextCursor）を読み取ったか、このプロダクトの画面かを確認してください。画面を作り直したときは、先に restore で復元してください", len(lost), some(lost))}, nil
	}
	data := maps.Clone(p.data)
	maps.DeleteFunc(data, func(c string, _ map[string]backup.Doc) bool { return !slices.Contains(Whole, c) })
	// What was not read again stays as it was saved: most saves follow one
	// operation, which leaves the pictures and the talk alone.
	before, err := backup.Load(from)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Saved{}, err
	}
	if was := page(from); was != "" && was != link && !in.Moved && !brought(top, link, at) {
		if l := behind(before, data); len(l) > 0 {
			return Saved{Refused: fmt.Sprintf("保存を中止しました。バックアップは別の画面（%s）のデータで、今の画面と%d件が違います：%s。どちらが新しいかを人に確認し、今の画面が正しいときだけ moved を付けてください", was, len(l), some(l))}, nil
		}
	}
	var missing []string
	for _, c := range Whole {
		if data[c] != nil {
			continue
		}
		if data[c] = before[c]; at == 0 && before["items"] == nil {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		return Saved{Refused: "最初の保存には、すべての種類のデータが必要です。読み取っていない種類：" + strings.Join(missing, "、")}, nil
	}
	// The pictures are listed in several pages, or only the new ones were read:
	// those of a result that is still there are kept.
	data["shots"] = maps.Clone(data["shots"])
	for id, d := range before["shots"] {
		if data["runs"][id] != nil && data["shots"][id] == nil {
			data["shots"][id] = d
		} else if data["runs"][id] == nil && before["runs"][id] != nil {
			delete(data["shots"], id)
		}
	}
	// The screens too, but those that two later acceptances replaced: the page
	// removes them.
	data["screens"] = maps.Clone(data["screens"])
	if data["screens"] == nil {
		data["screens"] = map[string]backup.Doc{}
	}
	for id, d := range before["screens"] {
		if data["screens"][id] == nil {
			data["screens"][id] = d
		}
	}
	for id := range before["screens"] {
		if later(data, id) > 1 {
			delete(data["screens"], id)
		}
	}
	papers, err := backup.Documents(data)
	if err != nil {
		return Saved{}, err
	}
	private := backup.Private{}
	if place.Public {
		private = backup.Said(data)
		for _, d := range papers {
			if bad := d.Clean(private); bad != "" {
				return Saved{Refused: "保存を中止しました。公開される文書に、公開できない内容があります（" + bad + "）。元のデータを、内容の要約に直してください"}, nil
			}
		}
	}
	diff, err := backup.Diff(dir, data)
	if err != nil {
		return Saved{}, err
	}
	linked := page(dir) == link
	if len(diff) > 0 || !linked || branch != "" {
		if err := backup.Save(dir, data); err != nil {
			return Saved{}, err
		}
		b, err := json.Marshal(source{link})
		if err != nil {
			return Saved{}, err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Saved{}, err
		}
		if err := os.WriteFile(filepath.Join(dir, "page.json"), append(b, '\n'), 0o644); err != nil {
			return Saved{}, err
		}
		if err := backup.Mark(dir, now); err != nil {
			return Saved{}, err
		}
	}
	named := !backup.Here(top)
	if first || named {
		if err := place.Keep(top); err != nil {
			return Saved{}, err
		}
	}
	if err := place.Remember(top, in.Repository); err != nil {
		return Saved{}, err
	}
	s := Saved{Folder: dir, Text: fmt.Sprintf("%d件のデータを保存しました（前回からの変更は%d件）。", data.Count(), len(diff))}
	for _, d := range papers {
		file, err := d.Put(top)
		if err != nil {
			return Saved{}, err
		}
		if file != "" {
			s.Documents = append(s.Documents, file)
		}
	}
	if place.Public {
		if s.Found, err = private.Found(top); err != nil {
			return Saved{}, err
		}
	}
	if place.Repository == "" || first || named || len(s.Documents) > 0 {
		s.Commit = append(s.Commit, top)
	}
	if place.Repository != "" {
		s.Commit = append(s.Commit, dir)
	}
	s.Ignored = append(backup.Ignored(top, filepath.Join(top, ".jamlow", "backup.json")), backup.Ignored(dir, filepath.Join(dir, "page.json"))...)
	return s, nil
}

// behind names what a page holds otherwise than the backup of another one. A
// page the backup was just brought to differs in nothing but its own version.
func behind(before, data backup.Data) []string {
	l := []string{}
	for c, docs := range before {
		for id, d := range docs {
			if data[c] != nil && data[c][id] != nil && c+"/"+id != "product/page" && c+"/"+id != "product/widget" && !reflect.DeepEqual(d, data[c][id]) {
				l = append(l, c+"/"+id)
			}
		}
	}
	slices.Sort(l)
	return l
}

func some(l []string) string {
	if len(l) > 5 {
		return strings.Join(l[:5], "、") + " など"
	}
	return strings.Join(l, "、")
}

// chosen is the place the first save was told, or what is missing to choose it.
func chosen(top string, in Saving) (*backup.Place, string) {
	switch in.Visibility {
	case "private":
		if in.Folder != "" {
			return nil, "非公開のプロダクトのデータは、そのリポジトリの " + backup.Own + " に保存します。folder は指定しないでください"
		}
		return &backup.Place{Folder: backup.Own}, ""
	case "public":
	default:
		return nil, "バックアップの保存先がまだありません。プロダクトのリポジトリが公開か非公開かを調べ、visibility に public か private を指定してください"
	}
	if in.Folder == "" {
		return nil, "公開のリポジトリには、発言の原文を保存できません。バックアップを保存する非公開のリポジトリを人に1回だけ聞き、その中のフォルダを folder に指定してください"
	}
	at := above(in.Folder)
	name, root := backup.Origin(at), backup.Root(at)
	if name == "" || root == "" {
		return nil, "folder は、GitHubなどに保存しているリポジトリの中のフォルダを指定してください"
	}
	if strings.EqualFold(name, backup.Origin(top)) || root == backup.Root(top) {
		return nil, "folder が、公開のプロダクトのリポジトリの中にあります。非公開のリポジトリのフォルダを指定してください"
	}
	real, err := filepath.EvalSymlinks(at)
	if err != nil {
		return nil, err.Error()
	}
	below, err := filepath.Rel(root, filepath.Join(real, strings.TrimPrefix(in.Folder, at)))
	if err != nil || below == "." {
		return nil, "folder は、リポジトリの中のフォルダを指定してください"
	}
	return &backup.Place{Repository: name, Folder: filepath.ToSlash(below), Public: true}, ""
}

// above is the folder itself, or the closest one above it that is there.
func above(dir string) string {
	for {
		if _, err := os.Stat(dir); err == nil || dir == filepath.Dir(dir) {
			return dir
		}
		dir = filepath.Dir(dir)
	}
}

type source struct {
	Page string `json:"page"`
}

func page(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "page.json"))
	k := source{}
	if err != nil || json.Unmarshal(b, &k) != nil {
		return ""
	}
	return k.Page
}

// Unsaved counts what the backup does not have yet, as far as it was read. When
// a person last looked is not worth a save of its own.
func (p *Page) Unsaved(top string) string {
	if backup.Origin(top) == "" {
		return ""
	}
	place, err := backup.ReadPlace(top)
	if err != nil {
		return err.Error()
	}
	if place == nil {
		return "このプロダクトのデータには、バックアップがまだありません。依頼された作業の後に、details/data/backup.md に従って save を実行してください。"
	}
	if place.None {
		return ""
	}
	dir, err := place.Dir(top, "")
	if err != nil {
		return err.Error()
	}
	from, _, _, done, err := backup.Newest(dir)
	if err != nil {
		return err.Error()
	}
	defer done()
	old, err := backup.Load(from)
	if err != nil {
		return err.Error()
	}
	n, unseen := 0, func(at string, d backup.Doc) backup.Doc {
		d = maps.Clone(d)
		delete(d, "seen")
		// What the widget shows right now is no reason to save: a restore leaves it out.
		if at == "product/widget" {
			delete(d, "shown")
			delete(d, "at")
		}
		return d
	}
	for c, docs := range p.data {
		if !slices.Contains(Whole, c) {
			continue
		}
		for id, d := range docs {
			if !reflect.DeepEqual(unseen(c+"/"+id, d), unseen(c+"/"+id, old[c][id])) {
				n++
			}
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("バックアップにない変更が%d件あります。依頼された作業の後に、details/data/backup.md に従って save を実行してください。", n)
}

// Restored is what brings an empty page to the last save.
type Restored struct {
	Text    string `json:"text"`
	Refused string `json:"refused,omitempty"`
	// Next tells how to go on after it was refused.
	Next []string `json:"next,omitempty" jsonschema:"what to do next"`
	// Page is the one the data was saved from. It may still be there.
	Page   string `json:"page,omitempty" jsonschema:"the page the data was saved from: where it still opens, connect to it and restore nothing"`
	Saved  string `json:"saved,omitempty" jsonschema:"when the backup was saved"`
	Branch string `json:"branch,omitempty" jsonschema:"the branch that holds the newest save, where it is not the one checked out"`
	// Calls are the writes, as many in each as one call may hold.
	Calls [][]FileWrite `json:"calls,omitempty" jsonschema:"send each list as the files of one db_write_files, one call at a time; without that tool, read the files and send their content as data with the tool you have"`
	Left  int           `json:"left" jsonschema:"documents of the backup that the page does not have yet"`
	// Different are documents that both have, but not alike. The page's stays.
	Different []string `json:"different,omitempty" jsonschema:"documents that the page has too, with another content: they are not written over, since the page may be newer"`
}

// FileWrite is one entry of db_write_files. Version is the one it was decided
// on; a document that is not there yet has none.
type FileWrite struct {
	Op      string `json:"op"`
	Path    string `json:"path"`
	File    string `json:"file_path"`
	Version any    `json:"ifVersion,omitempty"`
}

// filed are documents written to files, in as many calls as it takes.
type filed struct {
	dir     string
	n, size int
	calls   [][]FileWrite
}

// files starts with an empty folder.
func files(dir string) (*filed, error) { return &filed{dir: dir, size: callBytes}, os.RemoveAll(dir) }

func (f *filed) add(path string, doc any) error {
	return f.put(FileWrite{Op: "set", Path: path}, doc)
}

func (f *filed) put(w FileWrite, doc any) error {
	b, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	if f.n == 0 {
		if err := unseen(f.dir); err != nil {
			return err
		}
	}
	f.n++
	w.File = filepath.Join(f.dir, strconv.Itoa(f.n)+".json")
	if err := os.WriteFile(w.File, b, 0o644); err != nil {
		return err
	}
	if last := len(f.calls) - 1; last < 0 || f.size+len(b) > callBytes || len(f.calls[last]) == callFiles {
		f.calls, f.size = append(f.calls, nil), 0
	}
	f.size += len(b)
	f.calls[len(f.calls)-1] = append(f.calls[len(f.calls)-1], w)
	return nil
}

const (
	callFiles = 50
	callBytes = 900 << 10
)

// Restore finds the last save. With p, what the page holds now, it also makes
// the writes for what is missing in the page of link. It never writes over a document.
func Restore(top, link, repository string, p *Page) (Restored, error) {
	place, err := backup.ReadPlace(top)
	if err != nil {
		return Restored{}, err
	}
	if place == nil || place.None {
		return Restored{Refused: "このプロダクトには、Jamlowのバックアップがありません"}, nil
	}
	dir, err := place.Dir(top, repository)
	if err != nil {
		return Restored{Refused: err.Error()}, nil
	}
	if err := place.Remember(top, repository); err != nil {
		return Restored{}, err
	}
	from, at, branch, done, err := backup.Newest(dir)
	if err != nil {
		return Restored{}, err
	}
	defer done()
	all, err := backup.Load(from)
	if err != nil {
		return Restored{Refused: "バックアップのフォルダを読み取れません：" + dir}, nil
	}
	maps.DeleteFunc(all, func(c string, _ map[string]backup.Doc) bool { return !slices.Contains(Whole, c) })
	r := Restored{Page: page(from), Branch: branch}
	// The widget of the old page opens the new one from now on, and has to be told.
	if w := all["product"]["widget"]; w != nil && link != "" {
		all["product"]["widget"] = backup.Doc{"link": w["link"], "page": link}
	}
	if at > 0 {
		r.Saved = time.UnixMilli(at).Format("2006-01-02 15:04 MST")
	}
	if p == nil {
		r.Left = all.Count()
		r.Text = fmt.Sprintf("%d件のデータがあります。page の画面を開けるなら connect だけを行い、開けないときだけ、新しい画面に復元してください。", all.Count())
		return r, nil
	}
	out := filepath.Join(top, ".jamlow", "restore")
	f, err := files(out)
	if err != nil {
		return Restored{}, err
	}
	// The items go first: a page that holds the rest without them can't be read,
	// and a restore that stopped there could not go on.
	for _, c := range Whole {
		for _, id := range slices.Sorted(maps.Keys(all[c])) {
			if now := p.data[c][id]; now != nil {
				if c+"/"+id != "product/page" && c+"/"+id != "product/widget" && !reflect.DeepEqual(now, all[c][id]) {
					r.Different = append(r.Different, c+"/"+id)
				}
				continue
			}
			if err := f.add(c+"/"+id, all[c][id]); err != nil {
				return Restored{}, err
			}
		}
	}
	n := f.n
	r.Calls = f.calls
	r.Left = n
	switch {
	case n > 0:
		r.Text = fmt.Sprintf("%d件を、%d回に分けて保存します。すべて保存したら、読み直してもう一度 restore を実行し、left が0になることを確かめてください。", n, len(r.Calls))
	case len(r.Different) > 0:
		r.Text = "足りないデータはありません。内容の異なるデータは、画面のほうを残します。"
	default:
		r.Text = fmt.Sprintf("画面のデータは、バックアップの%d件とすべて一致しました。", all.Count())
		if link == "" || r.Page == link {
			break
		}
		r.Text += "次に、人に確認せずに save を実行し、コミットしてpushしてください。ほかの環境でも、新しい画面で続けられるようになります。"
		b, err := json.Marshal(filled{link, at})
		if err != nil {
			return Restored{}, err
		}
		if err := unseen(out); err != nil {
			return Restored{}, err
		}
		if err := os.WriteFile(filepath.Join(out, filledFile), b, 0o644); err != nil {
			return Restored{}, err
		}
	}
	return r, nil
}

// filled says which page holds everything of which save. The person may change
// something there before the next save, which is no other page's data then.
type filled struct {
	Page  string `json:"page"`
	Saved int64  `json:"saved"`
}

const filledFile = "filled.json"

func brought(top, link string, saved int64) bool {
	b, err := os.ReadFile(filepath.Join(top, ".jamlow", "restore", filledFile))
	w := filled{}
	return err == nil && json.Unmarshal(b, &w) == nil && w == filled{link, saved}
}

// unseen makes a folder that git leaves out.
func unseen(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n"), 0o644)
}

// Away tells of a project whose backlog is kept in its backup, while no page is
// connected here.
func Away(top string) string {
	place, err := backup.ReadPlace(top)
	if err != nil {
		// There is a backup, and restore says what is wrong with its place.
		return ".jamlow/backup.json"
	}
	if place == nil || place.None {
		return ""
	}
	where := place.Folder
	if place.Repository != "" {
		where = place.Repository + " の " + place.Folder
	}
	return where
}

// Disconnected is what the operations answer there.
func Disconnected(where string) string {
	return "このプロジェクトのバックログは、バックアップ（" + where + "）にあります。画面には、まだ接続していません。作業の前に、details/data/backup.md の「続きを始める」に従って restore を実行し、画面に接続してください。"
}

// later is how many pictures of the same screen belong to items accepted after
// the one of this picture.
func later(data map[string]map[string]backup.Doc, id string) (n int) {
	accepted := func(id string) int64 {
		item := strings.TrimSuffix(id, "-"+field(data["screens"][id], "screen"))
		if a := data["answers"][item]; field(a, "state") == "done" {
			at, _ := number(a, "doneAt")
			return at
		}
		return 0
	}
	at := accepted(id)
	for other, d := range data["screens"] {
		if at > 0 && field(d, "screen") == field(data["screens"][id], "screen") && accepted(other) > at {
			n++
		}
	}
	return n
}
