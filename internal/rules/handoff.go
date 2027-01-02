package rules

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// The work on one item can use what another one makes. It never waits for that
// one to be accepted: what was decided, asked and changed goes from work to
// work in the conversation of the six, and only the order of the acceptances
// is kept. Everything about that is decided here.

// Pass is what makes a line more than a word: it reaches the work on other items, once.
type Pass struct {
	To   []string `json:"to" jsonschema:"ids of the unfinished items whose work gets it"`
	Kind string   `json:"kind" jsonschema:"use (a part is decided or made: it can be used from now on), change (what was handed over before is another one now), ask (a question; go on with other parts meanwhile) or reply"`
	Note string   `json:"note,omitempty" jsonschema:"needed with use and change, at most 200 letters: what exactly it is, and where it is found (branch, document, name in the code). With ask and reply what the line has no room for"`
}

// The kinds of what is handed over.
const (
	ToUse   = "use"
	ToRedo  = "change"
	Asks    = "ask"
	Replies = "reply"
)

const noted = 200

// Got is a line that reached a work. One of a change stays open until it is
// said which conditions it touches: only results from after At stand for those.
type Got struct {
	From  string   `json:"from"`
	Line  int64    `json:"line"`
	At    int64    `json:"at"`
	Open  bool     `json:"open,omitempty"`
	Again []string `json:"again,omitempty"`
}

// Passed is what another work hands over, as the one that gets it reads it.
type Passed struct {
	From  string `json:"from"`
	Title string `json:"title"`
	Who   string `json:"who"`
	Kind  string `json:"kind"`
	Say   string `json:"say"`
	Note  string `json:"note,omitempty"`
	At    int64  `json:"at"`
}

// Tie is another item whose result is used, or that uses the result.
type Tie struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// wrong tells why nothing can be handed over like this.
func (p *Pass) wrong(s *State, id string) string {
	switch {
	case s.find(id) == nil:
		return "受け渡し（pass）は、アイテムの作業だけで使えます。"
	case !slices.Contains([]string{ToUse, ToRedo, Asks, Replies}, p.Kind):
		return "pass の kind は、use、change、ask、reply のどれかを指定してください。"
	case len(p.To) == 0:
		return "pass の to に、渡す相手のアイテムのIDを指定してください。"
	case (p.Kind == ToUse || p.Kind == ToRedo) && p.Note == "":
		return "pass の note に、渡す内容と、使える場所（ブランチ、文書など）を書いてください。"
	case utf8.RuneCountInString(p.Note) > noted:
		return fmt.Sprintf("pass の note は、%d文字以内で書いてください。", noted)
	}
	for _, x := range p.To {
		switch o := s.final(x); {
		case o == nil || o.ID == id:
			return "渡す相手「" + x + "」が正しくありません。"
		case slices.Contains([]string{Finished, Out, Replaced}, s.item(o.ID).Stage()):
			return "「" + s.title(o.ID) + "」の作業は終わっているため、渡せません。"
		}
	}
	return ""
}

// spokenOf is everything that was said about an item, in the work that goes on too.
func (s *State) spokenOf(e *Entry) Conversation {
	if w := s.Doing[e.ID]; w != nil {
		return slices.Concat(e.Lines, w.Lines)
	}
	return e.Lines
}

// passed is what the other works handed over to this one, the oldest first.
func (s *State) passed(id string) (l []Passed) {
	for _, e := range s.Entries {
		if e.ID == id {
			continue
		}
		for _, x := range s.spokenOf(e) {
			if x.Pass != nil && slices.ContainsFunc(x.Pass.To, func(to string) bool { o := s.final(to); return o != nil && o.ID == id }) {
				l = append(l, Passed{e.ID, s.title(e.ID), x.Who, x.Pass.Kind, x.Say, x.Pass.Note, x.At})
			}
		}
	}
	slices.SortStableFunc(l, func(a, b Passed) int { return int(a.At/1000 - b.At/1000) })
	return l
}

// heardBy are the lines of the other works that were said to this one: they belong to its talk too.
func (s *State) heardBy(id string) (l Conversation) {
	for _, p := range s.passed(id) {
		l = append(l, Line{Who: p.Who, Say: p.Say, At: p.At, Pass: &Pass{Kind: p.Kind}})
	}
	return l
}

// got is what reached the work on the item until now.
func (i *Item) got() (l []Got) {
	if i.entry != nil {
		l = append(l, i.entry.Got...)
	}
	if i.work != nil {
		for _, g := range i.work.Got {
			// What the work wrote down later stands for the same line.
			l = append(slices.DeleteFunc(l, g.same), g)
		}
	}
	return l
}

func (g Got) same(o Got) bool { return g.From == o.From && g.Line == o.Line }

// arrive gives what did not reach the item yet. A change touches no result
// where the work only begins and nothing was verified so far.
func (i *Item) arrive(all []Passed, now []Got, begins bool, t int64) (fresh []Passed, _ []Got) {
	now = slices.Clone(now)
	for _, p := range all {
		g := Got{From: p.From, Line: p.At, At: t}
		if slices.ContainsFunc(now, g.same) {
			continue
		}
		g.Open = p.Kind == ToRedo && (!begins || len(i.counted()) > 0)
		fresh, now = append(fresh, p), append(now, g)
	}
	// What is not there any more needs no mark, but what has to be verified again stays.
	now = slices.DeleteFunc(now, func(g Got) bool {
		return !g.Open && len(g.Again) == 0 && !slices.ContainsFunc(all, func(p Passed) bool { return p.From == g.From && p.At == g.Line })
	})
	return fresh, now
}

// untouched says that a change touches no condition.
const untouched = "none"

// settle says which conditions the changes touch that had reached the work.
func (i *Item) settle(now []Got, again []string) ([]Got, string) {
	if len(again) == 0 {
		return now, ""
	}
	if !slices.ContainsFunc(now, func(g Got) bool { return g.Open }) {
		return now, "確かめ直す変更は、届いていません。again を省略してください。"
	}
	if slices.Equal(again, []string{untouched}) {
		again = nil
	}
	again = slices.Clone(again)
	for n, x := range again {
		// Its own conditions go by their name alone too.
		if !strings.Contains(x, "/") {
			x = i.ID + "/" + x
		}
		if again[n] = x; !slices.Contains(i.refs, x) {
			l := []string{}
			for n, r := range i.refs {
				l = append(l, r+"（"+i.conditions[n]+"）")
			}
			return now, "again の「" + x + "」は、条件のIDではありません。関係する条件のIDか、関係がなければ none だけを指定してください：" + strings.Join(l, "、") + "。"
		}
	}
	now = slices.Clone(now)
	for n := range now {
		if now[n].Open {
			now[n].Open, now[n].Again = false, again
		}
	}
	return now, ""
}

// weigh says which results of the item stand, after what the works before it have become.
func (s *State) weigh(i *Item, now []Got) {
	i.redo, i.open, i.late, i.fixed, i.moved = make([]int64, len(i.conditions)), nil, nil, 0, 0
	changed := func(title string, at int64) {
		if i.moved = max(i.moved, at); !slices.Contains(i.open, title) {
			i.open = append(i.open, title)
		}
	}
	for _, p := range s.passed(i.ID) {
		if p.Kind == ToRedo && !slices.ContainsFunc(now, func(g Got) bool { return g.From == p.From && g.Line == p.At }) {
			changed(p.Title, p.At)
		}
	}
	for _, g := range now {
		// It stays open even where the line itself is not kept any more.
		if g.Open {
			changed(s.title(g.From), g.Line)
		}
		for n, r := range i.refs {
			if slices.Contains(g.Again, r) {
				i.redo[n] = max(i.redo[n], g.At)
			}
		}
	}
	formers := s.formers(i.ID)
	for _, f := range formers {
		back := s.refused(f)
		// Nothing is mended any more in one that is withdrawn or replaced.
		if back == 0 || s.find(f).Merged != nil || s.state(f) == "void" {
			continue
		}
		at := s.mended(f, back, append([]string{i.ID}, formers...))
		if at == math.MaxInt64 {
			i.late = append(i.late, s.title(f))
			at = back
			i.fixed = math.MaxInt64
		}
		i.fixed, i.moved = max(i.fixed, at), max(i.moved, at)
	}
}

// refused is when the person last sent back what was adopted there, 0 where they did not.
func (s *State) refused(id string) int64 {
	st := s.Sent[id]
	if st == nil {
		return 0
	}
	for _, m := range slices.Backward(s.History(id)) {
		if m.Kind == SentBack && m.At >= st.At {
			return m.At
		}
	}
	return 0
}

// mended is when what was sent back could be used again: it was handed over to
// one of these, or handed in again after the last of its checks.
func (s *State) mended(id string, back int64, to []string) int64 {
	at := int64(math.MaxInt64)
	for _, x := range s.spokenOf(s.find(id)) {
		if x.Pass != nil && (x.Pass.Kind == ToUse || x.Pass.Kind == ToRedo) && x.At > back && slices.ContainsFunc(x.Pass.To, func(id string) bool { o := s.final(id); return o != nil && slices.Contains(to, o.ID) }) {
			at = min(at, x.At)
		}
	}
	if st := s.state(id); st == "check" || st == "done" {
		last := back
		for _, r := range s.Runs[id].List {
			last = max(last, r.At)
		}
		at = min(at, last)
	}
	return at
}

// before are the items whose result this one uses, as they are now.
func (s *State) before(id string) (l []string) {
	for _, p := range s.parts(id) {
		for _, x := range p.After {
			if o := s.final(x); o != nil && o.ID != id && !slices.Contains(l, o.ID) {
				l = append(l, o.ID)
			}
		}
	}
	return l
}

// formers are those, and the ones that they use themselves.
func (s *State) formers(id string) []string {
	l := s.before(id)
	for n := 0; n < len(l); n++ {
		for _, x := range s.before(l[n]) {
			if x != id && !slices.Contains(l, x) {
				l = append(l, x)
			}
		}
	}
	return l
}

// first are the items to be accepted before this one.
func (s *State) first(id string) (l []*Item) {
	for _, x := range s.before(id) {
		if i := s.item(x); !slices.Contains([]string{Finished, Out, Replaced}, i.Stage()) {
			l = append(l, i)
		}
	}
	return l
}

func titled(l []*Item) (say string) {
	for _, i := range l {
		say += "「" + i.title + "」"
	}
	return say
}

// ties are the items whose result this one uses, and the unfinished ones that use its own.
func (s *State) ties(id string) (uses, by []Tie) {
	tie := func(x string) Tie { return Tie{x, s.title(x), s.item(x).Status()} }
	for _, x := range s.before(id) {
		uses = append(uses, tie(x))
	}
	for _, e := range s.ordered() {
		if e.Merged == nil && s.unfinished(e) && slices.Contains(s.before(e.ID), id) {
			by = append(by, tie(e.ID))
		}
	}
	return uses, by
}

// falls are the items handed over whose results stand no more once this one is sent back.
func (s *State) falls(id string) (say string) {
	for _, e := range s.ordered() {
		if s.state(e.ID) == "check" && slices.Contains(s.formers(e.ID), id) {
			say += "「" + s.title(e.ID) + "」"
		}
	}
	return say
}

// stuck tells that nothing more comes from there by itself: it is withdrawn, not adopted any more, or its work has stopped.
func (s *State) stuck(id string, now int64) bool {
	switch x := s.Situation(id, now); x.Stage {
	case Out, Replaced, Planning, Choosing:
		return true
	default:
		return x.Act == Silent
	}
}

// halts is a wait for a work whose result is used. There is none while that one
// goes on. Once it has stopped, the person is asked whether to go on, one time.
func (s *State) halts(o Operation, w *Work) string {
	names := ""
	for _, x := range o.After {
		f := s.final(x)
		if f == nil || s.item(f.ID).Stage() == Finished {
			continue
		}
		if slices.Contains(w.Asked, f.ID) {
			return "「" + s.title(f.ID) + "」が止まっていることは、確認済みです。その答えに従って進めてください。"
		}
		if !slices.Contains(s.formers(o.ID), f.ID) {
			continue
		}
		if !s.stuck(f.ID, o.T) {
			return "「" + s.title(f.ID) + "」の完了を待たずに進めてください。必要な内容は talk の pass（ask）で聞き、返事を待つ間は、ほかの部分を進めます。相手の会話が終わっているときは、保存されている設計とブランチを読んで決め、決めた内容を pass（use）で残してください。"
		}
		w.Asked, names = append(slices.Clone(w.Asked), f.ID), names+"「"+s.title(f.ID)+"」"
	}
	if names != "" {
		w.Wait = &Wait{Text: shortly(names+"の作業が終わらないため、続けるかを判断", 50), At: o.T}
	}
	return ""
}

// without lets an item go on without those that have stopped, once the person
// was asked about them: it does not use their result any more. d is what is
// written to the item itself.
func (s *State) without(id string, d Doc) (l []Write) {
	w := s.Doing[id]
	if w == nil || len(w.Asked) == 0 {
		return nil
	}
	for _, e := range s.parts(id) {
		left := slices.DeleteFunc(slices.Clone(e.After), func(x string) bool { o := s.final(x); return o != nil && slices.Contains(w.Asked, o.ID) })
		switch {
		case len(left) == len(e.After):
		case e.ID == id:
			d["after"] = left
		default:
			l = append(l, update("items/"+e.ID, Doc{"after": left}))
		}
	}
	return l
}

// shortly cuts a text that is longer than it may be.
func shortly(say string, most int) string {
	if r := []rune(say); len(r) > most {
		return string(r[:most-1]) + "…"
	}
	return say
}

// queued puts the adopted items that one conversation takes one after another in
// their row, so that none of them counts as stopped before its turn.
func (s *State) queued(o Operation) (l []Write, bad string) {
	last := o.ID
	for _, id := range o.Queue {
		if id == o.ID || s.find(id) == nil || s.start(id) == nil || slices.Contains(o.Queue[:len(l)], id) {
			return nil, "queue の「" + id + "」が正しくありません。採用済みで、まだ始めていないアイテムのIDを、進める順に指定してください。"
		}
		w, is := s.item(id).awaiting(s.Sent[id].At, o.T).Data.(Work)
		if is {
			w.Wait.Behind, last = last, id
			l = append(l, set("doing/"+id, w))
		}
	}
	return l, ""
}

// behind is the item whose turn comes before this one's in the same conversation, while it is not handed over.
func (s *State) behind(i *Item) (former *Item, since int64) {
	if i.work == nil || i.work.Wait == nil || i.work.Wait.Behind == "" {
		return nil, 0
	}
	o := s.final(i.work.Wait.Behind)
	if o == nil || o.ID == i.ID {
		return nil, 0
	}
	f := s.item(o.ID)
	if f.Stage() == Making {
		return f, 0
	}
	if f.status != nil {
		since = f.status.DoneAt
	}
	return nil, since
}

// turns asks for what this conversation takes next.
func (s *State) turns(id string) string {
	for _, e := range s.ordered() {
		if w := s.Doing[e.ID]; w != nil && w.Wait != nil && w.Wait.Behind == id && s.start(e.ID) != nil {
			return "\n続けて、「" + s.title(e.ID) + "」（" + e.ID + "）の作業を begin で始めてください。"
		}
	}
	return ""
}
