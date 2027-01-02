// Package page works on the backlog that the Jamlow page holds. The page's
// database is reached by Claude alone, with the tools for artifacts: it saves
// each collection to a file, this package reads those files, decides with the
// same rules as the page, and answers with the writes for Claude to send. Every
// write names the version it was decided on, so that the database refuses it
// where somebody changed the document meanwhile.
package page

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/format"
	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/tools"
)

// Needs are the collections every operation reads. With one missing a rule
// would decide on less than the page does, so none may be left out.
var Needs = []string{"items", "plans", "answers", "runs", "mixes", "order", "goals", "wishes", "events"}

// Page is what was read of the page.
type Page struct {
	data     backup.Data
	versions map[string]any
	folder   bool // Read from folders, which hold the documents without their versions.
	rules    *rules.State
	bad      []string         // What is wrong with the form of the documents that were read.
	partly   bool             // The rules can't read all of them, so that nothing may be decided.
	pulls    [][]rules.Commit // What ran on GitHub for the work that is handed over.
}

// Write is one document for the database. Version is the one it was decided
// on; a document that is not there yet has none. Claude has one of two tools
// for the database, which name the same things differently: db_write takes path
// and ifVersion, ArtifactData takes collection, doc_id and if_version.
type Write struct {
	Op         string `json:"op"`
	Path       string `json:"path,omitempty"`
	Collection string `json:"collection,omitempty"`
	ID         string `json:"doc_id,omitempty"`
	Data       any    `json:"data,omitempty"`
	Version    any    `json:"ifVersion,omitempty"`
	Pin        string `json:"if_version,omitempty"`
}

// Shown stands where Claude puts the version. ArtifactData shows it in its
// answer and leaves it out of the files, and refuses a write that has this text.
const Shown = "一覧の読み取り結果に表示された版（数値）に置き換える"

// writes puts the writes in the form of the tool the documents were read with.
func (p *Page) writes(all ...Write) []Write {
	out := []Write{}
	for _, w := range all {
		v, there := p.versions[w.Path]
		if !p.folder {
			w.Version = v
		} else {
			if there {
				w.Pin = Shown
			}
			w.Collection, w.ID, _ = strings.Cut(w.Path, "/")
			w.Path = ""
		}
		out = append(out, w)
	}
	return out
}

// Result is what an operation comes to. With Refused set nothing is written.
type Result struct {
	Text string `json:"text,omitempty"`
	// Faults are those of the documents that were read, not of the writes.
	Faults  []string `json:"faults,omitempty" jsonschema:"what is wrong with the form of the data that was read: correct it with store"`
	Refused string   `json:"refused,omitempty"`
	// Missing and Next tell how to go on after it was refused.
	Missing []string `json:"missing,omitempty" jsonschema:"the values that were not given"`
	Next    []string `json:"next,omitempty" jsonschema:"what to do next: do the one that fits what the person asked for"`
	// Read are the collections that these writes change.
	Read   []string `json:"read,omitempty" jsonschema:"once the writes are stored, read these again for the next operation, beside those it always needs; the others need not be read again. A path such as plans/P-01 is one document: db_get with as_file, and its file beside the others"`
	Words  []string `json:"words,omitempty" jsonschema:"words to replace before storing"`
	Common []string `json:"common,omitempty" jsonschema:"words to replace only where they have the meaning given; what the product itself calls so stays"`
	Look   []string `json:"look,omitempty" jsonschema:"colours and sizes of text that a picture writes by itself: use the design token named, or name a colour of the product itself once as --own-..."`
	// Widget is set where the writes change what the product's widget shows.
	Widget *Widget `json:"widget,omitempty" jsonschema:"the widget is out of date: publish the file as widget.md describes, after the writes are stored"`
	// Documents are those of the members who take the stage that begins.
	Documents []Document `json:"documents,omitempty" jsonschema:"how the stage that begins is done: follow it to its end, before the next stage begins. A link in it starts from the folder of its file"`
	// Roles names these members. Their documents lie beside the app, which adds them.
	Roles []string `json:"-"`
	// Principles are the common ones that belong to the stage.
	Principles []Common `json:"principles,omitempty" jsonschema:"the principles of this stage: decide by them. Read the document of a situation (場面の例) only where it fits. A plan names those it used in checked.principles, a result tells what was done by them in inside.principles"`
	// Handed is the one thing to change that the last look back handed to this stage.
	Handed string `json:"handed,omitempty" jsonschema:"the last look back hands this to the stage that begins: do it in this stage. At the next look back you tell whether it was done"`
	// Watch is what to look at in the stage, since how it is done was changed.
	Watch []rules.Watched `json:"watch,omitempty" jsonschema:"how this stage is done was changed: look in the real work whether each of these is so, and tell it with watched as soon as it can be seen. Begin no trial for it"`
	// Memories are what those who take the stage said themselves before.
	Memories map[string][]rules.Memory `json:"memories,omitempty" jsonschema:"what each of those who take the stage said itself before, good or bad: start from it, and do not fall for the same thing twice. It changes no fact, number or pass criterion"`
	// Known is what the makers have learned, for the one who makes the plan.
	Known []Known `json:"known,omitempty" jsonschema:"what was learned and what the person remarked three times or more: use each in the plan, and write how in checked.uses of the plan"`
	// Passed, Uses and UsedBy tie the work to those on other items.
	Passed []rules.Passed `json:"passed,omitempty" jsonschema:"what the works on other items hand over to this one. It comes only once: read it before you go on. use is a part to be used from now on, change another state of what was handed over before, ask a question to be answered with pass (reply), reply the answer to one"`
	Uses   []rules.Tie    `json:"uses,omitempty" jsonschema:"the items whose result this work uses. Begin without waiting for them"`
	UsedBy []rules.Tie    `json:"usedBy,omitempty" jsonschema:"the unfinished items that use the result of this work: decide the parts they use first, and hand each over with talk and pass as soon as it is decided, and again when it changes"`
	// Calls are the writes in files, which Claude only hands on.
	Calls [][]FileWrite `json:"calls,omitempty" jsonschema:"send each list unchanged as the files of one db_write_files, one call at a time, before writes"`
	// Asked is what the person wrote about the same screen or feature before.
	Asked []Asked `json:"asked,omitempty" jsonschema:"what the person wrote before about the items in past, the newest first: find what the person wants to reach by it, and write that into aim of the plan. Where they differ, the newer one holds"`
	// Delivered are those of past that the person accepted: the plan goes back to the aim of each.
	Delivered []Delivered `json:"delivered,omitempty" jsonschema:"the items in past that the person accepted before: judge by the wishes whether the aim of each still lacks something, and write that into aim.before of the plan"`
	// Patterns and Designs are what a plan and its making start from.
	Patterns []Pattern `json:"patterns,omitempty" jsonschema:"the design patterns that this product keeps to: choose those that the change uses, before the plan is made, and make it in the same way"`
	Designs  []Design  `json:"designs,omitempty" jsonschema:"the designs of the items that are not finished, the item itself among them: where one of them already holds what happens here, use its data and add none"`
	Writes   []Write   `json:"writes" jsonschema:"where it holds any, send these in one call after calls, as the ops of db_write or the writes of ArtifactData; where if_version holds a text, put the version there that the list showed"`
}

// Document is the document of one of the six.
type Document struct {
	Member string `json:"member"`
	File   string `json:"file"`
	Text   string `json:"text,omitempty"`
}

// File is one saved page of a collection, one document a line, or a folder with
// one file per document.
type File struct {
	Collection string `json:"collection,omitempty" jsonschema:"the name of the collection, needed only where path is empty"`
	Path       string `json:"path" jsonschema:"absolute path of the file that db_list saved with as_file, or of the folder that ArtifactData saved the collection to with out_dir; empty where the collection holds nothing"`
}

// Read takes the files as they were saved. A collection may come in several.
func Read(files []File, also ...string) (*Page, error) {
	missing := slices.DeleteFunc(append(slices.Clone(Needs), also...), func(c string) bool {
		return slices.ContainsFunc(files, func(f File) bool { return f.Collection == c })
	})
	if len(missing) > 0 {
		return nil, fmt.Errorf("読み取っていないデータがあります: %s", strings.Join(missing, "、"))
	}
	p := &Page{data: backup.Data{}, versions: map[string]any{}}
	if err := p.load(files); err != nil {
		return nil, err
	}
	return p, p.ready()
}

// load takes the documents from the files.
func (p *Page) load(files []File) error {
	for _, f := range files {
		c := f.Collection
		if p.data[c] == nil {
			p.data[c] = map[string]backup.Doc{}
		}
		if f.Path == "" {
			continue
		}
		at, err := os.Stat(f.Path)
		if err != nil {
			return err
		}
		from := f.Path
		if at.IsDir() {
			p.folder = true
			if in, err := os.Stat(filepath.Join(from, c)); err == nil && in.IsDir() {
				from = filepath.Join(from, c)
			}
		}
		rows, err := backup.Rows(from)
		if err != nil {
			return err
		}
		if at.IsDir() && len(rows) == 0 {
			return fmt.Errorf("%s: %s にデータのファイルがありません。データがない種類は、場所を空にしてください", c, f.Path)
		}
		for _, r := range rows {
			if r.Version == nil && !at.IsDir() {
				return fmt.Errorf("%s: %s の版がありません。データベースの一覧を、そのまま保存してください", c, r.ID)
			}
			p.versions[c+"/"+r.ID] = r.Version
			p.data[c][r.ID] = r.Data
		}
	}
	// A list that was cut off would make a rule decide on less than there is.
	for _, c := range []string{"plans", "answers"} {
		for id := range p.data[c] {
			if p.data["items"][id] == nil {
				return fmt.Errorf("%s のアイテムを読み取っていません。一覧の続き（nextCursor）も保存してください", id)
			}
		}
	}
	return nil
}

// ready checks the form of everything that was read, and makes the rules.
func (p *Page) ready() error {
	sound, bad, err := sound(p.data)
	if err != nil {
		return err
	}
	p.bad = bad
	if p.rules, err = p.data.State(); err == nil || len(bad) == 0 {
		return err
	}
	// The list still shows the rest, and store still takes the correction.
	p.partly = true
	p.rules, err = sound.State()
	return err
}

// sound leaves out every document with a wrong form, and tells what is wrong.
func sound(d backup.Data) (backup.Data, []string, error) {
	rest, bad := backup.Data{}, []string{}
	for _, c := range slices.Sorted(maps.Keys(d)) {
		rest[c] = maps.Clone(d[c])
		for _, id := range slices.Sorted(maps.Keys(d[c])) {
			l, err := format.Unreadable(c, id, d[c][id])
			if err != nil {
				return nil, nil, err
			}
			if len(l) > 0 {
				bad = append(bad, l...)
				delete(rest[c], id)
			}
		}
	}
	return rest, bad, nil
}

// faults are those between the documents, as far as the rules can read them.
func faults(d backup.Data) ([]string, error) {
	if _, err := d.State(); err != nil {
		if d, _, err = sound(d); err != nil {
			return nil, err
		}
	}
	return d.Faults()
}

// Told adds the faults of what was read to a result. Where the rules could not
// read all of it, there is no result but these.
func (p *Page) Told(do func() (Result, error)) (Result, error) {
	if p.partly {
		return Result{Refused: "データの形式に誤りがあるため、操作を中止しました。faults の値を store で修正し、読み直してから、もう一度実行してください", Faults: p.bad, Writes: []Write{}}, nil
	}
	r, err := do()
	r.Faults = p.bad
	return r, err
}

// Shown adds to a result what the widget has to show once its writes are stored.
func (p *Page) Shown(r Result, t int64) (Result, error) {
	if r.Refused != "" || p.data["product"]["widget"] == nil {
		return r, nil
	}
	// Where the widget itself is written, its version is known only after that: the next list tells.
	for _, w := range r.Writes {
		if c, id := w.at(); c+"/"+id == "product/widget" {
			return r, nil
		}
	}
	// What the person did comes first: where the data can't be read after the writes, the next list tells of the widget.
	if n, err := p.with(r.Writes); err == nil {
		r.Widget = n.Widget(t)
	}
	return r, nil
}

// Press runs one operation of a person, exactly as the page does.
func (p *Page) Press(press rules.Press, t int64) Result {
	if press.T == 0 {
		press.T = t
	}
	if why, missing, next := tools.Missing(press); why != "" {
		return Result{Refused: why, Missing: missing, Next: append([]string{next}, p.stands(press.ID)...), Writes: []Write{}}
	}
	// Claude runs it because the person asked for it in the conversation.
	press.Via = "chat"
	c := p.rules.Do(press)
	if c.Refused != "" {
		return Result{Refused: c.Refused, Writes: []Write{}}
	}
	all := []Write{}
	for _, w := range c.Writes {
		all = append(all, Write{Op: w.Op, Path: w.Path, Data: w.Data})
	}
	writes, err := p.evented(*c.Event, all...)
	if err != nil {
		return Result{Refused: err.Error(), Writes: []Write{}}
	}
	return Result{Text: c.Text, Writes: writes}
}

// Work moves the work on an item, a wish or a goal's draft on. A result comes
// with finish: it is checked like everything Claude writes, and stored together
// with the status.
func (p *Page) Work(o rules.Operation, result backup.Doc, t int64) (Result, error) {
	o.T = t
	_, east := time.UnixMilli(t).Zone()
	o.Zone = east / 60
	then, all, own := p.rules, []Change{}, map[string]bool{}
	if result != nil {
		if o.Do != "finish" {
			return Result{}, errors.New("result は、finish のときだけ指定してください")
		}
		if bad, err := wrong([]Write{{Op: "set", Path: "runs/" + o.ID, Data: result}}); err != nil || bad != "" {
			return Result{Refused: bad, Writes: []Write{}}, err
		}
		result = p.referred(o.ID, result, p.rules.Refs(o.ID))
		data := maps.Clone(p.data)
		data["runs"] = maps.Clone(data["runs"])
		data["runs"][o.ID] = result
		var err error
		if then, err = data.State(); err != nil {
			return Result{}, err
		}
		all = append(all, Change{Op: "set", Path: "runs/" + o.ID, Data: result})
	}
	o.Kinds, o.Looks = p.guided(o.ID), p.review() != nil
	if field(p.data["answers"][o.ID], "answer") != "" {
		o.Used = followed(p.data["plans"][o.ID])
	}
	c := then.Work(o)
	if c.Refused != "" {
		return Result{Refused: c.Refused, Writes: []Write{}}, nil
	}
	var kinds []string
	for _, w := range c.Writes {
		b, err := json.Marshal(w.Data)
		if err != nil {
			return Result{}, err
		}
		d := backup.Doc{}
		if err = json.Unmarshal(b, &d); err != nil {
			return Result{}, err
		}
		if w.Op == "update" {
			w.Op = "merge"
		}
		if w.Path == "doing/"+o.ID {
			for _, k := range values(d, "kinds") {
				kinds = append(kinds, fmt.Sprint(k))
			}
		}
		all, own[w.Path] = append(all, Change{Op: w.Op, Path: w.Path, Data: d}), true
	}
	// Whoever makes the plan starts from what was learned before.
	var known []Known
	var asked []Asked
	if slices.Contains(c.Roles, "jam") && o.ID != "product" && o.ID != "harness" {
		if p.data["remarks"] == nil {
			return Result{}, errors.New("remarks の一覧も files に指定してください。案の作成に、3回以上の指摘を使うためです")
		}
		known = p.known()
		var lost []string
		if asked, lost = p.asked(o.ID, o.Past); len(lost) > 0 {
			return Result{Refused: "past に、アイテムではないIDがあります：" + strings.Join(lost, "、"), Writes: []Write{}}, nil
		}
	} else if len(o.Past) > 0 {
		return Result{Refused: "past は、案の作成を始めるときだけ指定できます。", Writes: []Write{}}, nil
	}
	r, err := p.store(all, own, *c.Event)
	if r.Refused == "" {
		r.Roles, r.Handed, r.Known, r.Asked = c.Roles, c.Handed, known, asked
		// past is refused at every step but the one that makes the plan.
		r.Delivered = p.delivered(o.Past)
		r.Watch = c.Watch
		r.Passed, r.Uses, r.UsedBy = c.Passed, c.Uses, c.UsedBy
		before := []string{}
		if d := p.rules.Doing[o.ID]; d != nil && o.Do == "next" {
			before = d.Kinds
			// The same member goes on, but the plan rests on more than before.
			if len(c.Roles) == 0 {
				r.Principles = commons(slices.DeleteFunc(kinds, func(k string) bool { return slices.Contains(before, k) }), nil)
			}
		}
		if len(c.Roles) > 0 {
			r.Principles = commons(o.Kinds(c.Roles), before)
			// A look back that comes with this begin is remembered already.
			after := *p.rules
			for _, w := range c.Writes {
				if b, is := w.Data.(*rules.Playback); is {
					after.Playback = b
				}
			}
			for _, m := range c.Roles {
				if l := after.Memories(m); len(l) > 0 {
					if r.Memories == nil {
						r.Memories = map[string][]rules.Memory{}
					}
					r.Memories[m] = l
				}
			}
			if slices.Contains(c.Roles, "flow") || slices.Contains(c.Roles, "live") {
				c.Text += recall(o.Used)
			}
		}
		if known != nil && o.Past == nil && len(p.data["items"]) > 1 {
			c.Text += "（同じ画面か機能のアイテムがあれば、この返事の writes を保存する前に、そのIDを past に付けて実行し直してください。過去の要望が asked で届きます。文言や見た目だけの変更では要りません）"
		}
		if o.ID != "product" && o.ID != "harness" && making(c) {
			if r.Patterns = p.patterns(); r.Patterns != nil {
				r.Designs = p.designs()
				if slices.Contains(c.Roles, "flow") {
					c.Text += p.toBuild(o.ID)
				}
			}
		}
		r.Text = c.Text + strings.TrimPrefix(r.Text, fmt.Sprintf(formed, len(all)))
	}
	return r, err
}

// Compared marks an item as compared with the unfinished ones before it.
// Claude has read them first: do they overlap, or contradict each other?
func (p *Page) Compared(id string, with []string, t int64) (Result, error) {
	e := p.data["items"][id]
	if e == nil {
		return Result{}, errors.New("アイテムがありません: " + id)
	}
	if l := p.rules.Unseen(id); len(l) > 0 {
		return Result{Refused: rules.Unanswered(l), Missing: []string{"watched"}, Next: []string{"work の beat に watched を付けて保存した後に、もう一度実行する"}, Writes: []Write{}}, nil
	}
	left, marks := p.rules.Uncompared(id), map[string]any{}
	if had, is := e["compared"].(map[string]any); is {
		maps.Copy(marks, had)
	}
	for _, o := range left {
		if !slices.Contains(with, o) {
			return Result{Refused: "まだ照合していないアイテムがあります: " + strings.Join(left, "、"), Missing: []string{"with"}, Writes: []Write{}}, nil
		}
		marks[o] = p.rules.Mark(id) + "-" + p.rules.Mark(o)
	}
	// The comparison is the last step of a plan: then it waits for the person.
	all, kept := []Write{}, rules.Doc{}
	for _, w := range p.rules.Planned(id) {
		if d, is := w.Data.(rules.Doc); is && w.Path == "items/"+id {
			maps.Copy(kept, d)
			continue
		}
		all = append(all, Write{Op: w.Op, Path: w.Path, Data: w.Data})
	}
	open := ""
	if st := p.rules.Sent[id]; st != nil && st.State == "redo" && len(all) == 0 {
		open = "新しい案の依頼が残っています。案を作成したら、work の begin と end で「採用」の段階に戻してください。"
	}
	if len(kept) > 0 && len(left) == 0 {
		all = append(all, Write{Op: "update", Path: "items/" + id, Data: kept})
	}
	x := rules.Event{At: t, Kind: "compare", By: rules.Claude, Of: id}
	if len(left) == 0 {
		writes, err := p.evented(x, all...)
		if err != nil {
			return Result{}, err
		}
		return p.settled(Result{Text: "照合は済んでいます。" + open, Writes: writes})
	}
	// An item is written once: what the end of the work changes goes with the marks.
	kept["compared"] = marks
	all = append([]Write{{Op: "update", Path: "items/" + id, Data: kept}}, all...)
	writes, err := p.evented(x, all...)
	if err != nil {
		return Result{}, err
	}
	return p.settled(Result{Text: "重複と矛盾の照合を保存します。" + open, Writes: writes})
}
