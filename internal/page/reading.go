package page

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/tools"
)

// Reading remembers where the collections of a product were saved when they
// were read last, so that only what has changed since is read again. Every
// operation leaves an event that names the documents it changed: the events are
// read each time, and tell of every other collection whether it is still as it
// was. Nothing of the data is kept here, only where it lies. Whatever can't be
// told for sure is asked for, as if nothing had been read before.
type Reading struct {
	// File holds what is remembered. Without one, everything is read each time.
	File string
}

// Remembered is the file for this product below the folder dir.
func Remembered(dir, product string) Reading {
	if dir == "" || product == "" {
		return Reading{}
	}
	sum := sha256.Sum256([]byte(product))
	return Reading{filepath.Join(dir, hex.EncodeToString(sum[:8])+".json")}
}

// Explains is the first version of the page that leaves an event for everything.
const explains = "0.57.0"

// trusted is how long a collection that was saved is used again.
const trusted = 12 * time.Hour

// remembered is what the file holds.
type remembered struct {
	At int64 `json:"at"`
	// Version is that of the page, where product was read.
	Version string `json:"version,omitempty"`
	// Events names every event known then, with its mark.
	Events map[string]string `json:"events"`
	// Files are those of each collection, with what tells that they are still the same.
	Files map[string][]saved `json:"files"`
}

type saved struct {
	Path  string `json:"path"`
	State string `json:"state"`
	// Written says that an answer changed it: it is read again, and until then
	// only helps to tell what else has changed.
	Written bool `json:"written,omitempty"`
}

// stateOf tells a file or a folder from what it was: names, sizes and times.
func stateOfFile(path string) string {
	if path == "" {
		return "none"
	}
	at, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if !at.IsDir() {
		return fmt.Sprint(at.Size(), "-", at.ModTime().UnixNano())
	}
	h := sha256.New()
	if filepath.WalkDir(path, func(at string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		f, err := e.Info()
		if err == nil {
			fmt.Fprintln(h, at, f.Size(), f.ModTime().UnixNano())
		}
		return err
	}) != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func (r Reading) last() *remembered {
	if r.File == "" {
		return nil
	}
	b, err := os.ReadFile(r.File)
	m := &remembered{}
	if err != nil || json.Unmarshal(b, m) != nil || time.Since(time.UnixMilli(m.At)) > trusted {
		return nil
	}
	return m
}

func (r Reading) keep(m *remembered) {
	b, err := json.Marshal(m)
	if r.File == "" || err != nil || os.MkdirAll(filepath.Dir(r.File), 0o700) != nil {
		return
	}
	// What can't be remembered is read again.
	_ = os.WriteFile(r.File, b, 0o600)
}

// Read takes the files as they were saved, and of the collections left out
// those read before, where the events tell that nothing has changed in them.
func (r Reading) Read(files []File, also ...string) (*Page, error) {
	given := func(c string) bool { return slices.ContainsFunc(files, func(f File) bool { return f.Collection == c }) }
	left := slices.DeleteFunc(slices.Clone(tools.Proven()), given)
	m := r.last()
	files, parts, err := m.over(files)
	if err != nil {
		return nil, err
	}
	if len(left)+len(parts) > 0 && m != nil && !given("events") {
		need := slices.DeleteFunc(append([]string{"events"}, also...), given)
		return nil, fmt.Errorf("読み取っていないデータがあります: %s。イベント（events）は、操作のたびに読み取ってください。ほかの種類が変わったかどうかを、イベントから調べます", strings.Join(need, "、"))
	}
	if len(left)+len(parts) > 0 && m != nil {
		all, old, lost, single := slices.Clone(files), slices.Sorted(maps.Keys(parts)), []string{}, []string{}
		for _, c := range left {
			if len(m.Files[c]) == 0 || slices.ContainsFunc(m.Files[c], func(s saved) bool { return stateOfFile(s.Path) != s.State }) {
				lost = append(lost, c)
				continue
			}
			for _, s := range m.Files[c] {
				all = append(all, File{c, s.Path})
			}
			if m.Files[c][0].Written && !m.single(c) {
				lost = append(lost, c)
				continue
			}
			old = append(old, c)
		}
		if missing := slices.DeleteFunc(slices.Clone(also), given); len(missing) > 0 {
			lost = append(lost, missing...)
		} else if len(old) > 0 {
			changed, why := m.changed(all, old)
			if why {
				lost = append(left, slices.Collect(maps.Keys(parts))...)
			}
			for _, path := range changed {
				c, id, _ := strings.Cut(path, "/")
				switch {
				case slices.Contains(parts[c], id):
				case id == "" || !m.single(c):
					lost = append(lost, c)
				default:
					single = append(single, path)
				}
			}
		}
		single = slices.DeleteFunc(single, func(path string) bool { c, _, _ := strings.Cut(path, "/"); return slices.Contains(lost, c) })
		if len(single) > 0 {
			slices.Sort(single)
			more := ""
			if len(lost) > 0 {
				slices.Sort(lost)
				more = "次の種類は、最後のページまで読み取ってください: " + strings.Join(slices.Compact(lost), "、") + "。"
			}
			return nil, fmt.Errorf("前に読み取った後に変わった文書があります: %s。%sこの文書は、種類のすべてではなく、1件ずつ db_get（as_file）で読み取り、今回の files に加えて、もう一度実行してください。文書がなくなっているときだけ、その種類のすべてを読み取ってください", strings.Join(slices.Compact(single), "、"), more)
		}
		if len(lost) > 0 {
			slices.Sort(lost)
			return nil, fmt.Errorf("読み取っていないか、前に読み取った後に変わったデータがあります: %s。この種類だけを最後のページまで読み取り、今回の files に加えて、もう一度実行してください", strings.Join(slices.Compact(lost), "、"))
		}
		files = all
	}
	p, err := Read(files, also...)
	if err == nil {
		r.note(p, files, m)
	}
	return p, err
}

// Whole takes every collection, for a backup of all of it. Plans and results are
// the largest, and nothing in them changes without an event: those alone may be
// left out, or given in part, where they were read before. In the others the
// usage, or that somebody looked, changes without one.
func (r Reading) Whole(files []File) (*Page, error) {
	lacks := func(c string) bool {
		return !slices.ContainsFunc(files, func(f File) bool { return f.Collection == c })
	}
	_, parts, err := r.last().over(files)
	if err != nil {
		return nil, err
	}
	if (len(parts) > 0 || slices.ContainsFunc(large, lacks)) && !slices.ContainsFunc(Needs, func(c string) bool { return !slices.Contains(large, c) && lacks(c) }) {
		return r.Read(files)
	}
	p, err := Read(files)
	if err == nil {
		r.note(p, files, r.last())
	}
	return p, err
}

// large are the collections that take several pages to read: of these, single
// documents can be read again.
var large = []string{"plans", "runs"}

// single tells whether single documents of a collection can be read again, over
// the list from before. A folder holds a list as a whole.
func (m *remembered) single(c string) bool {
	return slices.Contains(large, c) && len(m.Files[c]) > 0 && !slices.ContainsFunc(m.Files[c], func(s saved) bool {
		at, err := os.Stat(s.Path)
		return err != nil || at.IsDir()
	})
}

// over lays single documents over the list that was read before. A list that
// holds everything known takes its place. parts are the documents given alone.
func (m *remembered) over(files []File) ([]File, map[string][]string, error) {
	parts := map[string][]string{}
	if m == nil {
		return files, parts, nil
	}
	out := files
	for _, c := range large {
		ids, before := []string{}, []File{}
		for _, f := range files {
			if at, err := os.Stat(f.Path); f.Collection != c || err != nil || at.IsDir() {
				continue
			}
			rows, err := backup.Rows(f.Path)
			if err != nil {
				return nil, nil, err
			}
			for _, x := range rows {
				ids = append(ids, x.ID)
			}
		}
		if len(ids) == 0 || !m.single(c) || slices.ContainsFunc(m.Files[c], func(s saved) bool { return stateOfFile(s.Path) != s.State }) {
			continue
		}
		whole := true
		for _, s := range m.Files[c] {
			rows, err := backup.Rows(s.Path)
			if s.Path == "" || err != nil {
				continue
			}
			before = append(before, File{c, s.Path})
			for _, x := range rows {
				whole = whole && slices.Contains(ids, x.ID)
			}
		}
		if !whole {
			// Later files win, so that the single documents stand over the list.
			out, parts[c] = append(before, out...), ids
		}
	}
	return out, parts, nil
}

// changed tells which documents of the collections read before are not as they
// are now.
// unsure says that the events can't tell it for this page at all.
func (m *remembered) changed(files []File, old []string) (l []string, unsure bool) {
	p := &Page{data: backup.Data{}, versions: map[string]any{}}
	if err := p.load(files); err != nil {
		// A collection that was cut off: what is given has to be read whole again.
		return old, false
	}
	version := m.Version
	if v := field(p.data["product"]["page"], "version"); v != "" {
		version = v
	}
	if version == "" || older(version, explains) || p.ready() != nil || p.partly || len(p.rules.Events) == 0 {
		return nil, true
	}
	now := marks(p.rules.Events)
	for id, mark := range m.Events {
		// An event is only ever added: these are the events of something else.
		if now[id] != mark {
			return nil, true
		}
	}
	add := func(path string) {
		if c, _, _ := strings.Cut(path, "/"); slices.Contains(old, c) && !slices.Contains(l, path) {
			l = append(l, path)
		}
	}
	for of, d := range p.rules.Events {
		if d == nil {
			continue
		}
		for id, x := range d.List {
			if _, known := m.Events[of+" "+id]; known {
				continue
			}
			for _, c := range x.Changes {
				add(c.Path)
			}
		}
		if d.Pending != nil {
			for _, w := range d.Pending.Writes {
				add(w.Path)
			}
		}
	}
	for _, path := range rules.Bypassed(p.rules.Events, p.documents(), func(path string) bool {
		c, _, _ := strings.Cut(path, "/")
		return slices.Contains(old, c)
	}) {
		add(path)
	}
	return l, false
}

// marks are all events by their document and id.
func marks(events map[string]*rules.Events) map[string]string {
	l := map[string]string{}
	for of, d := range events {
		if d == nil {
			continue
		}
		for id, x := range d.List {
			l[of+" "+id] = x.Mark
		}
	}
	return l
}

// note remembers where everything lies that this page was read from.
func (r Reading) note(p *Page, files []File, was *remembered) {
	m := &remembered{At: time.Now().UnixMilli(), Version: field(p.data["product"]["page"], "version"), Events: marks(p.rules.Events), Files: map[string][]saved{}}
	if m.Version == "" && was != nil {
		m.Version = was.Version
	}
	for _, f := range files {
		if slices.Contains(tools.Proven(), f.Collection) {
			m.Files[f.Collection] = append(m.Files[f.Collection], saved{Path: f.Path, State: stateOfFile(f.Path)})
		}
	}
	r.keep(m)
}

// Returned marks the collections that the writes of an answer change, and
// names them: once stored, they are read again.
func (r Reading) Returned(writes []Write) (l []string) {
	m := r.last()
	for _, w := range writes {
		c, id := w.at()
		if !slices.Contains(tools.Proven(), c) {
			continue
		}
		name := c
		if m != nil && w.Op != "delete" && m.single(c) {
			name += "/" + id
		}
		if !slices.Contains(l, name) {
			l = append(l, name)
		}
		if m != nil {
			for n := range m.Files[c] {
				m.Files[c][n].Written = true
			}
		}
	}
	slices.Sort(l)
	if m != nil && len(l) > 0 {
		r.keep(m)
	}
	return l
}

// Adopted is what the person adopted for an item, from where it was read last:
// what the work changes, what it leaves as it is, and when it is done. It is
// empty where that is not known here any more.
func (r Reading) Adopted(id string) string {
	m := r.last()
	if m == nil {
		return ""
	}
	p := &Page{data: backup.Data{}, versions: map[string]any{}}
	files := []File{}
	for _, c := range []string{"items", "plans", "answers"} {
		for _, s := range m.Files[c] {
			if stateOfFile(s.Path) != s.State {
				return ""
			}
			files = append(files, File{c, s.Path})
		}
	}
	if p.load(files) != nil || p.ready() != nil || p.data["items"][id] == nil || p.data["plans"][id] == nil {
		return ""
	}
	l := []string{}
	for _, x := range [][2]string{{"change", "変更する範囲"}, {"keep", "変更しない範囲"}} {
		names := []string{}
		for _, v := range values(object(p.data["items"][id], "scope"), x[0]) {
			if s, is := v.(string); is {
				names = append(names, s)
			}
		}
		if len(names) > 0 {
			l = append(l, x[1]+"："+strings.Join(names, "、"))
		}
	}
	// Those of the items it took in count as its own.
	for n, c := range p.rules.Conditions(id) {
		l = append(l, fmt.Sprintf("条件%d「%s」 前提：%s／操作：%s／結果：%s", n+1, c.Name, c.Given, c.Do, c.See))
	}
	return strings.Join(l, "\n")
}
