package page

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// A widget on the home screen of a phone can't read the page's database. It
// shows a file that is published with it, and this tells when that file is out of
// date: only then, since every time costs the person usage.

// Widget is what to publish to the widget of this product, and then to store.
type Widget struct {
	Link string `json:"link" jsonschema:"the widget's artifact"`
	File string `json:"file" jsonschema:"absolute path of the file to publish there as data.json, and nothing else"`
	// Writes are sent once the file is published, so that an interrupted work is told again.
	Writes []Write `json:"writes" jsonschema:"send these after the writes of the operation are stored and the file is published; what to do when they are refused stands in widget.md"`
	// Others are the products that the same widget shows too.
	Others []string `json:"others,omitempty" jsonschema:"other products share this widget: never publish file itself, call widget with it first, as widget.md describes"`
	// Page is the page of the product, by which the folder for the file is found.
	Page string `json:"-"`
	feed feed
}

// feed is the file as the widget reads it, at most 16 KB.
type feed struct {
	// Name and Others are set where the person has more than one product.
	Name   string    `json:"name,omitempty"`
	At     string    `json:"at,omitempty"`
	Page   string    `json:"page"`
	Wait   int       `json:"wait"`
	You    []tile    `json:"you"`
	Play   []tile    `json:"play"`
	Others []Sibling `json:"others,omitempty"`
	Off    []Sibling `json:"off,omitempty"`
}

// tile is one work as the widget shows it, at the time it is published.
type tile struct {
	ID     string       `json:"id"`
	Title  string       `json:"title"`
	Status string       `json:"status"`
	Who    string       `json:"who"`
	To     string       `json:"to,omitempty"`
	Talk   []rules.Line `json:"talk,omitempty"`
	// From Turns on it reads Then, if nothing new is published: the widget can't ask the rules.
	Turns int64  `json:"turns,omitempty"`
	Then  string `json:"then,omitempty"`
	// due is when the rules say so. Turns is later.
	due int64
}

// late is how long after the rules the widget says that a work has stopped.
// Every word of a work moves that time, and publishing at every word would cost
// the person usage. So it is published anew only once the time that the widget
// has is too early, and never tells that a work has stopped which goes on.
const late = int64(time.Hour / time.Millisecond)

// key is how the widget's own document keeps what it shows of a work, and until when.
func (t tile) key() string {
	if t.Turns == 0 {
		return t.ID + " " + t.Status
	}
	return fmt.Sprintf("%s %s %d", t.ID, t.Status, t.Turns)
}

// holds tells whether what the widget shows of the work is still so: in the same
// words, for as long as the work goes on by itself, or as it will turn by itself.
func (t tile) holds(key string) bool {
	status, until := strings.TrimPrefix(key, t.ID+" "), int64(0)
	if i := strings.LastIndex(status, " "); i >= 0 {
		until, _ = strconv.ParseInt(status[i+1:], 10, 64)
		status = status[:i]
	}
	if id, is := strings.CutSuffix(t.Status, rules.ActName(rules.Silent)); is && until > 0 {
		return status == id+rules.ActName(rules.Playing) || status == id+rules.ActName(rules.Holding)
	}
	return status == t.Status && until >= t.due
}

// tiles are the works as the widget shows them: what waits for the person, and
// the others, those first of which somebody has to know.
func (p *Page) tiles(now int64) (you, play []tile) {
	all := p.rules.Works(now)
	for _, a := range rules.Acts {
		for _, w := range all {
			if w.Act != a.Act {
				continue
			}
			t := tile{ID: w.ID, Title: w.Title, Status: w.Named(w.Act), Who: w.Who, Talk: p.rules.Talk(w.ID)}
			if w.Turns > 0 && w.Act != rules.Silent {
				t.Turns, t.Then, t.due = w.Turns+late, w.Named(rules.Silent), w.Turns
			}
			switch {
			case w.To == "goal":
				t.To = "goal-" + w.ID
			case w.To == "":
				t.To = "session"
			}
			if w.Act == rules.Yours {
				you = append(you, t)
			} else {
				play = append(play, t)
			}
		}
	}
	return you, play
}

// shown is how many works of each kind the widget can turn through, and told how
// long a title can be: a wish without a name is as long as what was said. With two
// lines of the talk each, that is what 16 KB hold.
const (
	shown = 15
	told  = 60
)

// Widget is nil where the product has no widget, where product or doing was not
// read, and where the widget already shows the same works where they stand.
func (p *Page) Widget(t int64) *Widget {
	doc := p.data["product"]["widget"]
	if doc == nil || p.data["doing"] == nil || p.partly {
		return nil
	}
	you, play := p.tiles(t)
	now, was, same := []any{}, values(doc, "shown"), []any{}
	for _, m := range append(append([]tile{}, you...), play...) {
		kept := m.key()
		now = append(now, kept)
		for _, w := range was {
			if w, _ := w.(string); strings.HasPrefix(w, m.ID+" ") && m.holds(w) {
				kept = w
			}
		}
		same = append(same, kept)
	}
	name, others := p.products()
	names := []string{}
	for _, o := range others {
		names = append(names, o.Name)
	}
	if len(others) > 0 {
		key := name + " " + bare(field(doc, "page"))
		for _, o := range others {
			key += "｜" + o.Name + " " + bare(o.Page)
		}
		now, same = append(now, key), append(same, key)
	}
	if alike(same, was) && doc["at"] != nil {
		return nil
	}
	short := func(l []tile) []tile {
		out := []tile{}
		for _, m := range l[:min(len(l), shown)] {
			if r := []rune(m.Title); len(r) > told {
				m.Title = string(r[:told]) + "…"
			}
			out = append(out, m)
		}
		return out
	}
	return &Widget{
		Link: field(doc, "link"), Page: field(doc, "page"), Others: names,
		Writes: p.writes(Write{Op: "merge", Path: "product/widget", Data: rules.Doc{"at": t, "shown": now}}),
		feed:   feed{name, time.UnixMilli(t).UTC().Format(time.RFC3339), field(doc, "page"), len(you), short(you), short(play), others, nil},
	}
}

// alike leaves out the order: that of the backlog alone is no reason to publish.
func alike(a, b []any) bool {
	n := map[any]int{}
	for _, x := range a {
		n[x]++
	}
	for _, x := range b {
		n[x]--
	}
	for _, c := range n {
		if c != 0 {
			return false
		}
	}
	return true
}

// Keep writes the file into the folder of the product, or into a new one
// where the product's folder isn't known.
func (w *Widget) Keep(top string) error {
	b, err := json.Marshal(w.feed)
	if err != nil {
		return err
	}
	dir := filepath.Join(top, ".jamlow", "widget")
	if top == "" {
		if dir, err = os.MkdirTemp("", "jamlow-widget-"); err != nil {
			return err
		}
	} else if err = os.MkdirAll(dir, 0o755); err != nil {
		return err
	} else if err = backup.LeaveOut(top, "widget/"); err != nil {
		return err
	}
	// Each has its own file: two works at once must not publish each other's.
	sweep(dir)
	f, err := os.CreateTemp(dir, "data-*.json")
	if err != nil {
		return err
	}
	w.File = f.Name()
	if _, err = f.Write(b); err != nil {
		return errors.Join(err, f.Close())
	}
	return f.Close()
}

// at is where a write goes, in the form of either tool.
func (w Write) at() (collection, id string) {
	if w.Path == "" {
		return w.Collection, w.ID
	}
	collection, id, _ = strings.Cut(w.Path, "/")
	return collection, id
}

// with is the page once these writes are stored.
func (p *Page) with(all []Write) (*Page, error) {
	data := backup.Data{}
	for c, docs := range p.data {
		data[c] = map[string]backup.Doc{}
		for id, d := range docs {
			data[c][id] = d
		}
	}
	for _, w := range all {
		c, id := w.at()
		if data[c] == nil {
			continue
		}
		if w.Op == "delete" {
			delete(data[c], id)
			continue
		}
		b, err := json.Marshal(w.Data)
		if err != nil {
			return nil, err
		}
		d := backup.Doc{}
		if err = json.Unmarshal(b, &d); err != nil {
			return nil, err
		}
		if w.Op != "set" {
			d = merged(data[c][id], d)
		}
		data[c][id] = d
	}
	n := &Page{data: data, versions: p.versions, folder: p.folder}
	return n, n.ready()
}
