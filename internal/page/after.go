package page

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// After an acceptance the same things change every time: the version of the
// page and of the plugins in the picture, what the work used, what the goals
// still lack, the widget and the backup. Save works all of them out from one
// reading, each from the state the one before leaves. The judgements stay where
// they are: here is only the order.

// Told is what only Claude or the person can tell a save.
type Told struct {
	Docs    []Edit   `json:"docs,omitempty" jsonschema:"what you wrote yourself and would give to store, such as product/structure or product/scenes: it is checked in the same way"`
	Settled []string `json:"settled,omitempty" jsonschema:"what the goals still lacked (left) and is done now, word for word as it stands there: it is taken away"`
	Update  bool     `json:"update,omitempty" jsonschema:"put the newer page of this plugin in place: only once the person agreed to it. What the person asked for on the page is done without"`
	Live    string   `json:"live,omitempty" jsonschema:"where product/widget is there: absolute path of the data.json that the widget has right now, saved unchanged. Then the widget is brought up to date too"`
}

// Edit is a change to a document as Claude read it.
type Edit struct {
	Change
	Version any `json:"version,omitempty" jsonschema:"the version of the document that you read and changed; left out for a new one"`
}

// Bundle is what came with this app in the plugin.
type Bundle struct {
	Version string
	// Page and Widget are the files of the page and of the widget's code.
	Page, Widget string
	Plugins      map[string]Plugin
}

// Save writes everything that was read to the backup, together with what it
// brings up to date, and answers with what to publish and to store. Nothing is
// kept of it: called again it finds what is left to do.
func (p *Page) Save(top, link string, in Saving, with Bundle, now time.Time) (Saved, error) {
	if p.partly {
		return p.save(top, link, in, now)
	}
	t, s := now.UnixMilli(), Saved{}
	n, all := p, []Write{}
	then := func(writes []Write) (err error) {
		if len(writes) == 0 {
			return nil
		}
		all = append(all, writes...)
		n, err = n.become(writes)
		return err
	}
	for _, part := range []func() ([]Change, string){
		func() ([]Change, string) { return n.edited(in.Docs) },
		func() ([]Change, string) {
			l, unknown := n.done(in.Settled)
			for _, x := range unknown {
				s.Text += "達成条件の残りに、この文はありません（前に済んだか、文が違います）：" + x + "\n"
			}
			return l, ""
		},
	} {
		docs, why := part()
		if why != "" {
			return Saved{Refused: why}, nil
		}
		if len(docs) == 0 {
			continue
		}
		r, err := n.Store(docs, t)
		if err != nil || r.Refused != "" {
			return Saved{Refused: r.Refused}, err
		}
		s.Text += r.Text + "\n"
		for name, l := range map[string][]string{"直す言葉": r.Words, "意味を確かめる言葉": r.Common, "直す色と文字の大きさ": r.Look} {
			if len(l) > 0 {
				s.Todo = append(s.Todo, name+"："+strings.Join(l, "、"))
			}
		}
		if err := then(r.Writes); err != nil {
			return Saved{}, err
		}
	}
	if h := n.Drawn(with.Plugins); h != nil {
		for _, g := range h.Gaps {
			s.Todo = append(s.Todo, "構成図と、使用中のプラグインの違い（structure.md の「ハーネスの構成」）："+g)
		}
		if err := then(h.Writes); err != nil {
			return Saved{}, err
		}
	}
	if err := then(n.Recounted()); err != nil {
		return Saved{}, err
	}
	if u := n.Newer(with.Version, with.Page); u != nil && (in.Update || u.Asked) {
		s.Publish = append(s.Publish, Publish{To: link, As: "index.html", Path: u.File})
		if err := then(n.writes(Write{Op: "merge", Path: "product/page", Data: backup.Doc{"version": u.To, "at": t}})); err != nil {
			return Saved{}, err
		}
	} else if u != nil {
		s.Todo = append(s.Todo, fmt.Sprintf("新しい版の画面（%s → %s）：人が更新に同意したら、update を付けて、もう一度 save を実行する", u.From, u.To))
	}
	if w := n.Widget(t); w != nil && len(w.Others) > 0 && in.Live == "" {
		s.Widget = w
	} else if w != nil {
		if err := w.Keep(top); err != nil {
			return Saved{}, err
		}
		files := []Publish{{As: "data.json", Path: w.File}}
		if len(w.Others) > 0 {
			var err error
			if files, err = Together(w.File, in.Live, with.Widget, false); err != nil {
				return Saved{}, err
			}
		}
		for _, f := range files {
			f.To = w.Link
			s.Publish = append(s.Publish, f)
		}
		if err := then(w.Writes); err != nil {
			return Saved{}, err
		}
	}
	for _, x := range n.rules.Remains() {
		s.Todo = append(s.Todo, fmt.Sprintf("達成条件「%s」の残り：%s。済んだ物は、settled に同じ文を書く", x.Cond, strings.Join(x.Left, "、")))
	}
	if l := n.unplaced(); len(l) > 0 {
		s.Todo = append(s.Todo, "「今のプロダクト」にないアイテム："+strings.Join(l, "、")+"。structure.md に従って、docs に product/scenes を書く")
	}
	kept, err := n.save(top, link, in, now)
	if err != nil || kept.Refused != "" {
		return kept, err
	}
	kept.Text = strings.TrimSpace(s.Text + kept.Text)
	if kept.Commit != nil {
		kept.Text += n.untold()
	}
	kept.Publish, kept.Todo, kept.Widget = s.Publish, s.Todo, s.Widget
	kept.Writes, err = p.once(all, n)
	return kept, err
}

// become is the page once these writes are stored, with the numbers of the
// documents as the backup has them.
func (p *Page) become(all []Write) (*Page, error) {
	n, err := p.with(all)
	if err != nil {
		return nil, err
	}
	for _, w := range all {
		if c, id := w.at(); n.data[c][id] != nil {
			if n.data[c][id], err = numbered(n.data[c][id]); err != nil {
				return nil, err
			}
		}
	}
	return n, nil
}

// once has every document written once: a call takes each only one time.
func (p *Page) once(all []Write, n *Page) ([]Write, error) {
	times, l := map[string]int{}, []Write{}
	for _, w := range all {
		c, id := w.at()
		times[c+"/"+id]++
	}
	for _, w := range all {
		c, id := w.at()
		path := c + "/" + id
		switch {
		case times[path] == 1:
			l = append(l, w)
		case times[path] > 1:
			l = append(l, p.writes(Write{Op: "set", Path: path, Data: n.data[c][id]})...)
		}
		delete(times, path)
	}
	return l, nil
}

// edited are the changes that are not stored yet. Somebody else may have
// changed the same document since Claude read it: what would take that away is
// refused, and nothing is stored.
func (p *Page) edited(all []Edit) (l []Change, why string) {
	late := []string{}
	for _, e := range all {
		c, id, _ := strings.Cut(e.Path, "/")
		if e.Op == "delete" {
			return nil, "save の docs では、削除できません。store を使ってください：" + e.Path
		}
		was := p.data[c][id]
		if was != nil {
			now, err := p.after(Write{Op: e.Op, Path: e.Path, Data: e.Data})
			if err != nil {
				return nil, err.Error()
			}
			if reflect.DeepEqual(now, plainNumbers(was)) {
				continue
			}
			if v := p.versions[e.Path]; !p.folder && fmt.Sprint(v) != fmt.Sprint(e.Version) && (e.Version != nil || replaces(e.Change)) {
				late = append(late, fmt.Sprintf("%s（今の版は%v）", e.Path, v))
				continue
			}
		}
		l = append(l, e.Change)
	}
	if len(late) > 0 {
		return nil, "保存を中止しました。version が、読み取ったデータの版と違うか、書かれていません。ほかの会話の変更を消さないように、今の内容を読み、自分の変更だけを加えて、その版を version に書いてください：" + strings.Join(late, "、")
	}
	return l, ""
}

// plainNumbers is a stored document as numbered makes it, for comparing.
func plainNumbers(d backup.Doc) backup.Doc {
	if n, err := numbered(d); err == nil {
		return n
	}
	return d
}

// replaces tells whether a change puts something whole in the place of what is
// there: a document, or a list in it.
func replaces(c Change) bool {
	var list func(v any) bool
	list = func(v any) bool {
		switch v := v.(type) {
		case []any:
			return true
		case map[string]any:
			return slices.ContainsFunc(slices.Collect(maps.Values(v)), list)
		}
		return false
	}
	return c.Op == "set" || list(c.Data)
}

// done takes what is done away from what the goals in use still lack.
func (p *Page) done(said []string) (l []Change, unknown []string) {
	seen := map[string]bool{}
	for _, goal := range []string{"product", "harness"} {
		conds, changed := []any{}, false
		for _, c := range array(p.data["goals"][goal], "conds") {
			c = maps.Clone(c)
			left := []any{}
			for _, x := range array(object(c, "now"), "left") {
				if s := field(x, "text"); slices.Contains(said, s) {
					seen[s], changed = true, true
					continue
				}
				left = append(left, x)
			}
			if now := maps.Clone(object(c, "now")); now != nil && now["left"] != nil {
				now["left"], c["now"] = left, map[string]any(now)
			}
			conds = append(conds, map[string]any(c))
		}
		if changed {
			l = append(l, Change{Op: "merge", Path: "goals/" + goal, Data: backup.Doc{"conds": conds}})
		}
	}
	for _, s := range said {
		if !seen[s] {
			unknown = append(unknown, s)
		}
	}
	return l, unknown
}
