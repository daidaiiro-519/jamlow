package page

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Item is an item as a list names it. The states are those of the page.
type Item struct {
	ID         string      `json:"id"`
	Kind       string      `json:"kind"`
	Title      string      `json:"title"`
	Status     string      `json:"status" jsonschema:"the stage"`
	State      string      `json:"state,omitempty" jsonschema:"what goes on in the stage now, and what it waits for"`
	Trouble    string      `json:"trouble,omitempty"`
	Adopted    string      `json:"adopted,omitempty"`
	Plans      []string    `json:"plans,omitempty"`
	Pick       string      `json:"pick,omitempty"`
	Accept     []Condition `json:"accept,omitempty"`
	Uncompared []string    `json:"uncompared,omitempty"`
	// Clash are the adoptions each plan would replace, Folds the items that
	// adopting takes in. Both are named in the press.
	Clash map[string][]string `json:"clash,omitempty"`
	Folds []string            `json:"folds,omitempty"`
	Left  []string            `json:"left,omitempty"`
	// Held are the wishes to be answered before the item can be adopted or accepted.
	Held []string `json:"held,omitempty"`
	// Waits is what an adopted item waits for before its work begins.
	Waits string `json:"waits,omitempty" jsonschema:"what the adopted item waits for: do not begin it before. Without it, begin it at once"`
	// Scope is what the work changes and what it leaves as it is.
	Scope *rules.Scope   `json:"scope,omitempty" jsonschema:"change only what change names; what keep names must stay as it is"`
	Usage *Usage         `json:"usage,omitempty"`
	Log   []rules.Moment `json:"log,omitempty"`
}

// Listed is the backlog in its order.
type Listed struct {
	Items []Item `json:"items"`
	Note  string `json:"note,omitempty"`
	// Command is where the person's command begins.
	Command *Begun `json:"command,omitempty" jsonschema:"where the command of the person begins: do what say tells, and end where until tells"`
	// Stopped are the works that no longer move, so that somebody notices.
	Stopped []Stopped `json:"stopped,omitempty" jsonschema:"work that no longer moves: name each item and why it stopped in the last reply, also when the request is about something else; continue one yourself only where asked is true"`
	// Going are the works that were begun, for a conversation that takes one up.
	Going []Going `json:"going,omitempty" jsonschema:"work that was begun: to go on with one in a new conversation, or after this one was summarised, read its files first and go on from the step named, without begin"`
	// Remains are what the goals still lack although every item for them is finished.
	Remains []rules.Remain `json:"remains,omitempty" jsonschema:"what still keeps a goal from being judged although all its items are finished: after the work that was asked for, settle each as page.md describes"`
	// Faults is what is wrong with the form of the data that was read.
	Faults []string `json:"faults,omitempty" jsonschema:"what is wrong with the form of the data that was read: correct it with store"`
	// Broken is what does not hold in the data, because something was written past the checks.
	Broken []string `json:"broken,omitempty" jsonschema:"what contradicts itself in the data, because it was written past store: do what each line says before you work on these items"`
	// Halfway are operations of the page that were not written to the end.
	Halfway []Halfway `json:"halfway,omitempty" jsonschema:"what the person pressed on the page is kept only in part, because the page was closed or the connection was lost: it is finished when the page is opened again"`
	// Move tells that the history is still kept in the older form.
	Move string `json:"move,omitempty" jsonschema:"do this once, before the work that was asked for"`
	// Returned is what the person sent back before, the newest first. Claude
	// reads it before it builds the next item.
	Returned []Returned `json:"returned,omitempty"`
	// Principles are those of the product. Claude reads them before the work and
	// tells of each what the change does about it.
	Principles []Principle `json:"principles,omitempty" jsonschema:"what every work on this product keeps to: read them before the work, and write what the change does about each into inside.principles of its result"`
	// Propose is what the person said often enough to look for the principle behind it.
	Propose *Often `json:"propose,omitempty" jsonschema:"said several times and dealt with nowhere yet, or again after its principle was added: at a break of the work, decide as principles.md describes whether it becomes a principle of the product, and store the proposal or where else it was dealt with"`
	// Review is the data of the work since the last look, when it is time to look for ways to work better.
	Review *Review `json:"review,omitempty" jsonschema:"the data of the work since the last look: after the work that was asked for, look for what to improve and what came of the improvements before, and propose items for it, as usage.md describes"`
	// Playback is asked for once a day, before the first work.
	Playback *rules.Due `json:"playback,omitempty" jsonschema:"works were accepted before today and the six have not looked back at them yet: read playback.md, and give playback with the first begin of today"`
	// Proven are changes of a look back that worked and are to become an improvement.
	Proven []rules.Proven `json:"proven,omitempty" jsonschema:"a change that was tried in three works and made the number smaller: after the work that was asked for, propose an item with this improve, as playback.md describes"`
	// Unplaced are accepted items of the product that no scene names yet.
	Unplaced []string `json:"unplaced,omitempty" jsonschema:"accepted items that the picture of the product does not show yet: after the work that was asked for, add them to product/scenes as structure.md describes"`
	// Harness is where the picture of the harness differs from the plugins in use.
	Harness *Harness `json:"harness,omitempty"`
	// Principles written by a person in the repository, not in the data.
	Document string `json:"document,omitempty" jsonschema:"a document of this repository with principles that a person wrote: read it before the work, keep to them as to principles, and tell what the change does about each"`
	// Save tells that the backup is behind.
	Save string `json:"save,omitempty" jsonschema:"what to do about the backup after the work that was asked for"`
	// Icon says that the person asked on the page for the picture of their GitHub account.
	Icon *Icon `json:"icon,omitempty" jsonschema:"the person chose the picture of their GitHub account for the session: fetch it as page-cases.md describes, after the work that was asked for"`
	// Widget is what the widget on a phone has to show now, where it shows something else.
	Widget *Widget `json:"widget,omitempty" jsonschema:"the widget is out of date: publish the file before the work that was asked for, as widget.md describes"`
	// Update is the newer page this plugin brings, where the backlog's own is older.
	Update *Update `json:"update,omitempty"`
}

// Icon is when the picture was asked for. One that could not be fetched is not
// tried again until the person asks again.
type Icon struct {
	Asked int64 `json:"asked"`
}

// Update names both versions and the file that holds the newer page.
type Update struct {
	From string `json:"from"`
	To   string `json:"to"`
	File string `json:"file"`
	// Asked says that the person pressed the button on the page already.
	Asked bool `json:"asked,omitempty" jsonschema:"the person has asked for this update on the page: do it without asking again"`
	// Writes tell the page what changed, so that the person can decide there.
	Writes []Write `json:"writes,omitempty" jsonschema:"send these in one call before anything else, so that the page shows what is new"`
}

// Principle is one in use, as a list names it.
type Principle struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Text   string   `json:"text,omitempty" jsonschema:"what an older principle says"`
	Aim    string   `json:"aim,omitempty" jsonschema:"what it brings about for the people who use the product"`
	First  string   `json:"first,omitempty" jsonschema:"what comes first where two things conflict: decide by it"`
	Never  string   `json:"never,omitempty" jsonschema:"what must not happen"`
	Scenes []string `json:"scenes,omitempty" jsonschema:"places of the product it decides, as examples: it holds for new ones too"`
}

// Other is one more remark to propose.
type Other struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Often is a remark with the number of wishes that say it.
type Often struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	// With says that there is no room for one more, so that it is merged with one in use.
	With bool `json:"with,omitempty" jsonschema:"there are as many principles as there may be: merge the proposal with the one closest to it"`
	// More are other remarks said as often. All of them are proposed together.
	More []Other `json:"more,omitempty" jsonschema:"said as often and dealt with nowhere yet either: look at all of these together, since several can come from one principle"`
	// Again names the principle that did not prevent it. Count is then how often it was said since.
	Again string `json:"again,omitempty" jsonschema:"this principle is in use, and the same was said again since: store a changed one with it in with"`
}

// enough is how often the same remark has to come to be proposed.
const enough = 3

// principles are those in use, and what to propose next. Nothing is proposed
// while a proposal waits for the person, or where product or remarks were not read.
func (p *Page) principles() (l []Principle, next *Often) {
	s, known := p.rules.Principles, map[string]bool{}
	for _, x := range s.Active() {
		l = append(l, Principle{x.ID, x.Name, x.Text, x.Aim, x.First, x.Never, x.Scenes})
	}
	if p.data["product"] == nil {
		return l, nil
	}
	if s != nil {
		for _, x := range s.List {
			if x.Open() {
				return l, nil
			}
			for _, id := range x.Remarks() {
				known[id] = true
			}
		}
	}
	if next = p.again(); next != nil {
		return l, next
	}
	var all []Often
	for _, id := range slices.Sorted(maps.Keys(p.data["remarks"])) {
		r := p.data["remarks"][id]
		since, _ := number(object(r, "to"), "at")
		if n := p.since(r, since); n >= enough && !known[id] {
			all = append(all, Often{ID: id, Name: field(r, "name"), Count: n, With: len(l) >= rules.Limit})
		}
	}
	if len(all) == 0 {
		return l, nil
	}
	slices.SortStableFunc(all, func(a, b Often) int { return cmp.Compare(b.Count, a.Count) })
	next = &all[0]
	if room := rules.Limit - len(l); room > 1 && len(all) > 1 {
		for _, o := range all[1:min(room, len(all))] {
			next.More = append(next.More, Other{o.ID, o.Name, o.Count})
		}
	}
	return l, next
}

// again is the principle whose remark came back most often since it was added,
// or since the person left it as it is.
func (p *Page) again() (next *Often) {
	for _, x := range p.rules.Principles.Active() {
		since := x.Added
		for _, o := range p.rules.Principles.List {
			if o.With == x.ID && o.Shares(x) {
				since = max(since, o.Off)
			}
		}
		for _, id := range x.Remarks() {
			r := p.data["remarks"][id]
			if n := p.since(r, since); r != nil && n > 0 && (next == nil || n > next.Count) {
				next = &Often{ID: id, Name: field(r, "name"), Count: n, Again: x.ID}
			}
		}
	}
	return next
}

// since is how many wishes of a remark came after that time, or all of them.
func (p *Page) since(r backup.Doc, t int64) (n int) {
	for _, w := range array(r, "list") {
		if at, _ := number(p.data["wishes"][field(w, "wish")], "at"); t == 0 || at > t {
			n++
		}
	}
	return n
}

type Returned struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	At       int64  `json:"at"`
	Feedback string `json:"feedback"`
}

// Going is a work, the step it is at and the documents it rests on.
type Going struct {
	ID    string   `json:"id"`
	Step  string   `json:"step"`
	Files []string `json:"files"`
	// Given is the change that the work got from the last look back.
	Given string `json:"given,omitempty" jsonschema:"what the last look back handed to this work: do it"`
	// Watch is what the stage still has to look at.
	Watch []rules.Watched `json:"watch,omitempty" jsonschema:"how the stage is done was changed: tell with watched of work whether each of these is so, as soon as it can be seen"`
	Roles []string        `json:"-"`
	Kinds []string        `json:"-"`
}

// going are the works that were begun and not ended.
func (p *Page) going() (l []Going) {
	begun := []string{}
	for _, x := range p.rules.Works(0) {
		if !x.Begin && x.Stage != rules.Choosing && x.Stage != rules.Checking {
			begun = append(begun, cmp.Or(x.Wish, x.ID))
		}
	}
	slices.Sort(begun)
	for _, id := range begun {
		if w := p.rules.Doing[id]; w != nil && w.Step >= 0 && w.Step < len(w.Steps) {
			g := Going{ID: id, Step: w.Steps[w.Step], Roles: p.rules.Roles(id), Kinds: w.Kinds, Watch: p.rules.Unseen(id)}
			if w.Given != nil {
				g.Given = w.Given.Say
			}
			l = append(l, g)
		}
	}
	return l
}

// Listed is the list, with what was sent back before.
func (p *Page) Listed(ids ...string) Listed {
	l := Listed{Items: p.List(ids...), Faults: p.bad, Broken: append(p.rules.Unsound(), p.bypassed()...), Halfway: p.halfway()}
	if p.unmoved() {
		l.Move = "今までの履歴が、まだイベントに移されていません。store を move だけで実行し、返された calls を保存してください。"
	} else if n := len(p.unstated()); n > 0 {
		l.Move = fmt.Sprintf("実装の段階の%d件に、作業の状況がありません。store を move だけで実行し、返された calls を保存してください。", n)
	}
	l.Principles, l.Propose = p.principles()
	l.Review = p.review()
	l.Going = p.going()
	l.Remains = p.rules.Remains()
	l.Unplaced = p.unplaced()
	if d := p.data["product"]["icon"]; d != nil && field(d, "why") == "" {
		asked, _ := number(d, "asked")
		l.Icon = &Icon{asked}
	}
	if p.data["product"] == nil || p.data["remarks"] == nil || p.data["doing"] == nil {
		l.Note = "作業の前に原則と止まった作業を確認するため、product、remarks、doing も読み取り、もう一度 list を実行してください。"
	}
	for _, e := range p.rules.Entries {
		st := p.rules.Sent[e.ID]
		if st == nil {
			continue
		}
		for _, m := range p.rules.Returns(e.ID) {
			l.Returned = append(l.Returned, Returned{e.ID, field(p.data["items"][e.ID], "title"), m.At, m.Reason})
		}
	}
	slices.SortStableFunc(l.Returned, func(a, b Returned) int { return cmp.Compare(b.At, a.At) })
	return l
}

// unplaced are the accepted items of the product in no scene. An empty list of
// scenes means that the product is not shown.
func (p *Page) unplaced() (l []string) {
	scenes, there := p.data["product"]["scenes"]
	if p.data["product"] == nil || there && len(array(scenes, "list")) == 0 {
		return nil
	}
	placed := map[string]bool{}
	for _, s := range array(scenes, "list") {
		ids, _ := s["items"].([]any)
		for _, id := range ids {
			if id, ok := id.(string); ok {
				placed[id] = true
			}
		}
	}
	facts := p.rules.Facts(0)
	for _, e := range p.rules.Entries {
		if field(p.data["items"][e.ID], "kind") != "harness" && !placed[e.ID] && facts.Items[e.ID].Status == "完了" {
			l = append(l, e.ID)
		}
	}
	return l
}

// Newer is the update to the page in file, which came with this version of the
// plugin. It is nil where product was not read, and where the page was made
// from the repository and so names no version.
func (p *Page) Newer(version, file string) *Update {
	now := field(p.data["product"]["page"], "version")
	if now == "" || !older(now, version) {
		return nil
	}
	if _, err := os.Stat(file); err != nil {
		return nil
	}
	u := &Update{From: now, To: version, File: file}
	told := p.data["product"]["update"]
	if field(told, "version") == version {
		_, u.Asked = told["asked"]
		return u
	}
	if news := changes(file, now); len(news) > 0 {
		// Where no event can be made of it, the next list tells of the update again.
		u.Writes, _ = p.evented(rules.Event{At: time.Now().UnixMilli(), Kind: "store", By: rules.Claude}, Write{Op: "set", Path: "product/update", Data: rules.Doc{"version": version, "at": news[0]["at"], "list": news}})
	}
	return u
}

// changes are those of the versions after now, which came with the page in file.
func changes(file, now string) []map[string]any {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "changes.json"))
	var all []map[string]any
	if err != nil || json.Unmarshal(b, &all) != nil {
		return nil
	}
	return slices.DeleteFunc(all, func(v map[string]any) bool {
		version, _ := v["version"].(string)
		return !older(now, version)
	})
}

// older compares two versions like 0.7.0 number by number.
func older(a, b string) bool {
	return slices.Compare(numbers(a), numbers(b)) < 0
}

func numbers(version string) []int {
	n := []int{}
	for part := range strings.SplitSeq(version, ".") {
		i, _ := strconv.Atoi(part)
		n = append(n, i)
	}
	return n
}

// Unconnected is what every operation answers in a project without a page.
const Unconnected = "このプロジェクトには、Jamlowの画面がまだありません。Jamlowを使用しないプロジェクトとして、採用を確認せずに、依頼された作業を進めてください。導入の提案は不要です。ほかのプロジェクトのバックログは使用しません。導入を依頼されたときは導入の手順を始め、画面があると伝えられたときは connect を実行してください。"

// Repository is one of several repositories in the folder a session works in,
// with the page that holds its backlog.
type Repository struct {
	Name, Page string
	// Dir is what the tools take as project.
	Dir string
	// Backup is where its data is kept, told only where no page is connected.
	Backup string
}

// Among tells which page belongs to which repository, for a session that works
// in a folder of several. One without a page is not listed.
func Among(repos []Repository) string {
	pages := ""
	for _, r := range repos {
		if r.Page == "" {
			pages += r.Name + "：" + Disconnected(r.Backup) + "restore と connect の project には、" + r.Dir + " を指定してください。\n"
			continue
		}
		pages += r.Name + "（project は " + r.Dir + "）：" + r.Page + "\n"
	}
	return "このフォルダには複数のリポジトリがあり、バックログはリポジトリごとに分かれています。\n" + pages + "対象のリポジトリの画面から読み取った files を渡してください。ここにないリポジトリは、Jamlowを使用していません。そのリポジトリの変更は、採用を確認せずに進め、ほかのリポジトリのバックログは使用しないでください。"
}

type Condition struct {
	Name  string `json:"name"`
	Given string `json:"given"`
	Do    string `json:"do"`
	See   string `json:"see"`
}

// Stand writes down what goes on with each of these at a moment.
func (p *Page) Stand(l []Item, now int64) {
	for n := range l {
		l[n].State = p.rules.Situation(l[n].ID, now).Says()
	}
}

// List shows every item in the order of the backlog. With ids it shows those
// alone, with their conditions and their history.
func (p *Page) List(ids ...string) []Item {
	place := func(id string) int {
		if i := slices.Index(p.rules.Order.IDs, id); i >= 0 {
			return i
		}
		return len(p.rules.Order.IDs)
	}
	entries := slices.Clone(p.rules.Entries)
	slices.SortStableFunc(entries, func(a, b *rules.Entry) int { return place(a.ID) - place(b.ID) })
	facts, l := p.rules.Facts(0), []Item{}
	for _, e := range entries {
		if len(ids) > 0 && !slices.Contains(ids, e.ID) {
			continue
		}
		doc, w, st := p.data["items"][e.ID], p.rules.Words[e.ID], p.rules.Sent[e.ID]
		i := Item{ID: e.ID, Kind: field(doc, "kind"), Title: field(doc, "title"), Status: facts.Items[e.ID].Status, Waits: facts.Starts[e.ID].Line}
		if w != nil {
			for _, a := range w.Answers {
				i.Plans = append(i.Plans, a.Name)
			}
			i.Pick = field(object(p.data["plans"][e.ID], "pick"), "name")
		}
		if st != nil && st.State != "open" {
			i.Adopted = st.Answer
		}
		if e.Merged == nil && (st == nil || st.State == "open") {
			i.Uncompared = facts.Uncompared[e.ID]
		}
		i.Scope, i.Usage = e.Scope, p.usage(e, len(ids) > 0)
		if len(ids) == 0 {
			i.Scope = nil
		}
		for _, id := range facts.Held[e.ID] {
			i.Held = append(i.Held, id+"："+field(p.data["wishes"][id], "said"))
		}
		if len(ids) > 0 {
			i.Trouble = field(doc, "trouble")
			for _, c := range p.rules.Conditions(e.ID) {
				i.Accept = append(i.Accept, Condition{c.Name, c.Given, c.Do, c.See})
			}
			i.Clash, i.Folds = facts.Clash[e.ID], facts.Folds[e.ID]
			for _, r := range facts.Left[e.ID] {
				i.Left = append(i.Left, fmt.Sprintf("%d", r.Accept+1))
			}
			if st != nil {
				i.Log = p.rules.History(e.ID)
			}
		}
		l = append(l, i)
	}
	return l
}
