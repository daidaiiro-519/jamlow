package rules

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Situation is where an item stands: its stage, what goes on in it, and what it
// waits for, as one value. It is made by stand alone, so that only what can be
// true together ever exists. Every screen, the widget and Claude's tools read
// it; none of them works any part of it out again.
type Situation struct {
	// Stage is how far it is, Status the name of that. A wish and a goal have none.
	Stage  string `json:"stage,omitempty"`
	Status string `json:"status,omitempty"`
	// Act is what goes on, State the name of that. Both are empty where nothing goes on any more.
	Act   string `json:"act,omitempty"`
	State string `json:"state,omitempty"`
	// Task is the step of the work, For what it waits for or what is asked of the person.
	Task string `json:"task,omitempty"`
	For  string `json:"for,omitempty"`
	// Turn is what kind of act the person has to do.
	Turn string `json:"turn,omitempty"`
	// Begin tells that nobody has begun the step yet.
	Begin bool `json:"begin,omitempty"`
	// Checks tells that it is at the verification of what was built.
	Checks bool `json:"checks,omitempty"`
	// Since is when it got there, or for a silent one when the next word was due.
	// Until is when that word is announced for.
	Since int64 `json:"since,omitempty"`
	Until int64 `json:"until,omitempty"`
	// Asked tells that the person has asked for a silent one to go on.
	Asked bool `json:"asked,omitempty"`
	// Turns is from when on it is another one, if nobody does anything.
	Turns int64 `json:"turns,omitempty"`
}

// Acts are the names of what goes on, in the order of who has to know of it first.
var Acts = []struct{ Act, Name string }{{Yours, "操作待ち"}, {Silent, "停止中"}, {Playing, "作業中"}, {Holding, "待機中"}}

// Named is where it stands in one word, with this act. A wish and a goal have no stage.
func (x Situation) Named(act string) string {
	return strings.Trim(x.Status+"・"+ActName(act), "・")
}

// ActName is the name of an act.
func ActName(act string) string {
	for _, a := range Acts {
		if a.Act == act {
			return a.Name
		}
	}
	return ""
}

// What the person has to do.
const (
	ToAdopt  = "採用"
	ToAccept = "受け入れ"
	ToAct    = "操作"
	ToJudge  = "達成の判断"
)

// possible are the acts that each stage can have; "" is none. Nothing else is ever true.
var possible = map[string][]string{
	"":       {Yours, Silent, Playing, Holding},
	Planning: {Yours, Silent, Playing, Holding},
	Choosing: {Yours},
	Making:   {Yours, Silent, Playing, Holding},
	Checking: {Yours, Holding},
	Finished: {"", Yours, Silent, Playing, Holding},
	Out:      {""},
	Replaced: {""},
}

// Says is what goes on and why, in one line.
func (x Situation) Says() string {
	if x.For == "" {
		return x.State
	}
	return x.State + "：" + x.For
}

// stand makes a situation, or tells why there is none like it.
func stand(x Situation) (Situation, string) {
	can, is := possible[x.Stage]
	if !is {
		return Situation{}, "「" + x.Stage + "」という段階はありません。"
	}
	if x.Status == "" {
		x.Status = stages[x.Stage]
	}
	if x.Act != "" && ActName(x.Act) == "" {
		return Situation{}, "「" + x.Act + "」という動きはありません。"
	}
	if x.State = ActName(x.Act); !slices.Contains(can, x.Act) {
		return Situation{}, impossible(x.Stage, x.Act)
	}
	if (x.Act == Yours || x.Act == Holding) && x.For == "" {
		return Situation{}, "「" + x.State + "」には、待つ物が必要です。"
	}
	if (x.Act == Yours) != (x.Turn != "") {
		return Situation{}, "人の操作は、「" + ActName(Yours) + "」だけで指定できます。"
	}
	return x, ""
}

// impossible says that a stage cannot have such an act, and which it can have.
func impossible(stage, act string) string {
	l := []string{}
	for _, a := range possible[stage] {
		if a != "" {
			l = append(l, "「"+ActName(a)+"」")
		}
	}
	say := "「" + stages[stage] + "」の段階は、「" + ActName(act) + "」にできません。"
	switch {
	case act == "":
		say = "「" + stages[stage] + "」の段階には、作業の状況が必要です。"
	case len(l) == 0:
		return say + "作業は終了しています。"
	}
	return say + "この段階は、" + strings.Join(l, "") + "だけです。"
}

// must is for what the rules themselves put together: the table of TestEverySituation holds all of it.
func must(x Situation) Situation {
	n, why := stand(x)
	if why != "" {
		panic(why)
	}
	return n
}

// awaits is what came of a wait that no time ends: what it is in words, and
// since when it is there. ready tells that it is.
func (s *State) awaits(id string, w *Work) (say string, since int64, ready bool) {
	then := w.Wait.Text
	switch {
	case w.Wait.Count > 0:
		ends := []int64{}
		for _, e := range s.Entries {
			if st := s.Sent[e.ID]; st != nil && st.State == "done" && st.DoneAt > w.Wait.Since {
				ends = append(ends, st.DoneAt)
			}
		}
		slices.Sort(ends)
		if n := w.Wait.Count - len(ends); n > 0 {
			return fmt.Sprintf("%d件の完了後に%s（あと%d件）", w.Wait.Count, then, n), w.Wait.At, false
		}
		return fmt.Sprintf("%d件が完了済み・これから%s", w.Wait.Count, then), max(w.Wait.At, ends[w.Wait.Count-1]), true
	case len(w.Wait.After) > 0:
		names, last := s.ahead(id, w.Wait.After)
		if len(names) > 0 {
			return strings.Join(names, "") + "の完了後に" + then, w.Wait.At, false
		}
		return "これから" + then, max(w.Wait.At, last), true
	}
	return "", 0, false
}

// ahead names the items among ids that are not finished, and tells when the last one was.
func (s *State) ahead(id string, ids []string) (names []string, last int64) {
	for _, x := range ids {
		o := s.final(x)
		if o == nil || o.ID == id {
			continue
		}
		switch i := s.item(o.ID); i.Stage() {
		case Finished:
			last = max(last, i.status.DoneAt)
		case Out, Replaced:
			if o.Merged != nil {
				last = max(last, o.Merged.At)
			}
		default:
			if n := "「" + i.title + "」"; !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	return names, last
}

// at is the situation of a work that was begun.
func (s *State) at(id, stage string, w *Work, asked, now int64) Situation {
	x := Situation{Stage: stage, Task: w.task()}
	x.Checks = stage == Making && strings.Contains(x.Task, "検証")
	seen := *w
	if w.Wait != nil && w.Wait.open() {
		say, since, ready := s.awaits(id, w)
		if x.For = say; !ready {
			x.Act, x.Since = Holding, since
			return must(x)
		}
		seen.Beat, seen.Wait, seen.Until = max(w.Beat, since), nil, 0
	}
	t := seen.Stands(now, asked)
	x.Act, x.Since, x.Until, x.Asked, x.Turns = t.State, t.Since, t.Until, t.Asked, t.Turns
	switch {
	case x.Act == Yours:
		x.For, x.Turn = w.Wait.Text, ToAct
	case x.For != "":
		// What it waited for is there, and nobody has gone on yet.
		if x.Act == Playing {
			x.Act = Holding
		}
	case w.Wait != nil && w.Wait.Until > 0:
		x.For = w.Wait.Text
	case x.Act == Holding:
		x.For = "これから作業を再開"
	}
	if x.For == "" && (x.Act == Yours || x.Act == Holding) {
		// What an older version stored may not say it.
		x.For = "作業を続ける条件（記載なし）"
	}
	return must(x)
}

// idle is the situation of an adopted item that nobody has begun: it waits for
// its conditions, and is silent once it could have begun long ago.
func (s *State) idle(id string, now int64) Situation {
	b, x := s.start(id), Situation{Stage: Making, Task: "実装", Begin: true}
	switch {
	case b.Ask != "":
		x.Act, x.For, x.Turn, x.Since = Yours, b.Ask, ToAct, b.At
	default:
		if f, _ := s.behind(s.item(id)); f != nil {
			x.Act, x.For, x.Since = Holding, "「"+f.title+"」の次に始める", b.At
			break
		}
		x.For = "これから実装を開始"
		return unbegun(x, b.At, s.find(id).Asked, now)
	}
	return must(x)
}

// unbegun is what could have begun at that time: it waits, and has stopped where it is not begun for long.
func unbegun(x Situation, at, asked, now int64) Situation {
	t := (&Work{Beat: at}).Stands(now, asked)
	if x.Act, x.Since, x.Asked, x.Turns, x.Begin = t.State, t.Since, t.Asked, t.Turns, true; x.Act == Playing {
		x.Act = Holding
	}
	return must(x)
}

// Situation is where an item stands at a moment. There is no other place that decides it.
func (s *State) Situation(id string, now int64) Situation {
	i := s.item(id)
	stage, e := i.Stage(), i.entry
	over := func() Situation { return must(Situation{Stage: stage, Status: i.Status()}) }
	switch stage {
	case Out, Replaced:
		return over()
	case Choosing:
		since := int64(0)
		if i.status != nil {
			since = i.status.At
		}
		if e != nil && e.MadeAt != nil {
			since = max(since, *e.MadeAt)
		}
		return must(Situation{Stage: stage, Act: Yours, Task: "案の採用", For: "案を比較し、採用する案を判断", Turn: ToAdopt, Since: since})
	case Checking:
		if l := s.first(id); len(l) > 0 {
			if slices.ContainsFunc(l, func(f *Item) bool { return f.Stage() != Checking }) {
				return must(Situation{Stage: stage, Act: Holding, Task: "結果の受け入れ", For: titled(l) + "の次に受け入れ", Since: i.status.DoneAt})
			}
			return must(Situation{Stage: stage, Act: Yours, Task: "結果の受け入れ", For: titled(l) + "の次に、結果を確認し、受け入れるか、差し戻すかを判断", Turn: ToAccept, Since: i.status.DoneAt})
		}
		return must(Situation{Stage: stage, Act: Yours, Task: "結果の受け入れ", For: "結果を確認し、受け入れるか、差し戻すかを判断", Turn: ToAccept, Since: i.status.DoneAt})
	}
	asked := int64(0)
	if e != nil {
		asked = e.Asked
	}
	own := i.going()
	if stage == Finished {
		if !own.Merges() {
			return over()
		}
		return s.at(id, stage, own, asked, now)
	}
	if e != nil && e.Usage != nil && e.Usage.Over != nil && e.Usage.Over.OK == 0 {
		task := "実装"
		if own != nil {
			task = own.task()
		}
		return must(Situation{Stage: stage, Act: Yours, Task: task, For: "使用量が見込みを超えます。続行する場合は、ボタンを押してください。", Turn: ToAct, Since: e.Usage.Over.At})
	}
	if own == nil {
		if b := s.start(id); b != nil && b.Ask != "" {
			return s.idle(id, now)
		}
	}
	wishes := s.waiting(id)
	for _, w := range wishes {
		if own != nil {
			break
		}
		own = current(s.Doing[w.ID], w.At)
	}
	switch {
	case own != nil:
		return s.at(id, stage, own, asked, now)
	case len(wishes) > 0:
		return must(Situation{Stage: stage, Act: Holding, Task: "要望の確認", For: "これから要望を確認", Begin: true, Since: wishes[len(wishes)-1].At})
	case stage == Planning:
		return s.unplanned(i)
	}
	if s.start(id) == nil {
		// A result that was handed over lacks a check: it has to be verified again.
		if len(i.late) > 0 {
			return must(Situation{Stage: stage, Act: Holding, Task: "検証", For: "「" + strings.Join(i.late, "」「") + "」の直しの後に、もう一度検証", Checks: true, Begin: true, Since: i.moved})
		}
		return unbegun(Situation{Stage: stage, Task: "検証", For: "これから検証", Checks: true}, max(i.status.At, i.status.DoneAt, i.moved), asked, now)
	}
	return s.idle(id, now)
}

// unplanned is an item whose plans nobody works on, with what is to be done
// about them. Time alone never makes it stop: others can come first.
func (s *State) unplanned(i *Item) Situation {
	x := Situation{Stage: Planning, Act: Holding, Task: "案の作成", For: "これから案を作成", Begin: true}
	if i.entry != nil {
		x.Since = i.entry.At
	}
	switch {
	case i.state() == "redo":
		x.For = "これから新しい案を作成"
	case i.words != nil && i.alone:
		x.Task, x.For = "案の比較", "これから案を比較"
		// It was compared before, and the other one has changed since.
		for _, o := range s.Uncompared(i.ID) {
			if i.entry.Compared[o] != "" {
				x.For = "「" + s.title(o) + "」の変更後の比べ直し"
				break
			}
		}
	}
	return must(x)
}

// going is the work on the item that was begun since the person last decided
// about it. One that only waits to be begun is none yet.
func (i *Item) going() *Work {
	since := int64(0)
	if i.status != nil {
		if since = i.status.At; i.state() == "done" {
			since = max(since, i.status.DoneAt)
		}
	}
	if w := current(i.work, since); w != nil && w.Step >= 0 && w.Step < len(w.Steps) && (w.Wait == nil || !w.Wait.Begin) {
		return w
	}
	return nil
}

// begun tells that what was adopted is being made. A look at a wish about it is not that yet.
func (i *Item) begun() bool {
	w := i.going()
	if w == nil || builds(w.Steps) {
		return w != nil
	}
	return !i.held && slices.ContainsFunc(w.Steps, func(s string) bool {
		return !strings.Contains(s, "要望") && !strings.Contains(s, "案") && !strings.Contains(s, "検討")
	})
}

// Working is one work that is not finished: what it is, where it stands and who
// of the six has it. The session, the lists and the widget show the same ones.
type Working struct {
	Situation
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Who   string `json:"who"`
	// To is the screen the person acts on, where there is one.
	To string `json:"to,omitempty"`
	// Wish is the one whose work it is, where that is not the item's own.
	Wish string `json:"wish,omitempty"`
	// Steps are those of the work once it was begun, Step the one it is at.
	Steps []string `json:"steps,omitempty"`
	Step  int      `json:"step,omitempty"`
}

// by puts the steps of its work with it.
func (n Working) by(w *Work) Working {
	if w != nil && w.Step >= 0 && w.Step < len(w.Steps) {
		n.Steps, n.Step = w.Steps, w.Step
	}
	return n
}

const product, harness = "product", "harness"

// who takes a work: the one of its step, but Tune whatever is about the way of working.
func (s *State) who(kind, on string, w *Work, usual string) string {
	switch {
	case kind == harness:
		return tune
	case w != nil && w.Step >= 0 && w.Step < len(w.Steps):
		return w.Takers(on)[w.Step]
	}
	return usual
}

// Works are all works that are not finished, in the order of the backlog: the
// items, the wishes without one, and what the goals wait for.
func (s *State) Works(now int64) []Working {
	out, held := []Working{}, map[string]bool{}
	for _, e := range s.ordered() {
		x := s.Situation(e.ID, now)
		for _, w := range s.waiting(e.ID) {
			held[w.ID] = true
		}
		if x.Act == "" {
			continue
		}
		i := s.item(e.ID)
		w, on, wish := i.going(), OnBuild, ""
		if x.Stage == Planning {
			on = OnPlan
		}
		if l := s.waiting(e.ID); w == nil && len(l) > 0 {
			for _, h := range l {
				if d := current(s.Doing[h.ID], h.At); w == nil && d != nil {
					w, on, wish = d, OnWish, h.ID
				}
			}
		}
		usual := map[string]string{"案の比較": mix, "案の作成": jam, "案の採用": mix, "結果の受け入れ": live, "要望の確認": dig, "検証": live}[x.Task]
		if usual == "" {
			usual = flow
		}
		if x.Stage == Choosing || x.Stage == Checking {
			w = nil
		}
		n := Working{Situation: x, ID: e.ID, Kind: kindOfItem(e), Title: i.title, Who: s.who(e.Kind, on, w, usual), To: e.ID, Wish: wish}
		out = append(out, n.by(w))
	}
	for _, w := range s.Wishes {
		if held[w.ID] || w.Done || w.Off > 0 {
			continue
		}
		kind := product
		if w.Of == harness {
			kind = harness
		}
		x, d, on := s.handling(w, now)
		if !on {
			continue
		}
		n := Working{Situation: x, ID: w.ID, Kind: kind, Title: w.title()}
		// Who takes a wish is told by its step alone.
		if n.Who = dig; d != nil {
			n.Who = d.Takers(OnWish)[d.Step]
		}
		out = append(out, n.by(d))
	}
	for _, k := range []string{product, harness} {
		if n := s.judging(k, now); n != nil {
			out = append(out, *n)
		}
	}
	return out
}

func kindOfItem(e *Entry) string { return cmp.Or(e.Kind, product) }

// ordered are the items in the order of the backlog.
func (s *State) ordered() []*Entry {
	l := slices.Clone(s.Entries)
	place := func(id string) int {
		if n := slices.Index(s.Order.IDs, id); n >= 0 {
			return n
		}
		return len(s.Order.IDs)
	}
	slices.SortStableFunc(l, func(a, b *Entry) int { return place(a.ID) - place(b.ID) })
	return l
}

// handling is what goes on with a wish by itself, with the work where it was
// begun. on tells whether anything does.
func (s *State) handling(w *Wish, now int64) (x Situation, d *Work, on bool) {
	// Without the time of the wish, nothing tells whether the work is of a session long gone.
	if d = current(s.Doing[w.ID], w.At); d != nil && w.At > 0 && d.Step >= 0 && d.Step < len(d.Steps) {
		return s.at(w.ID, "", d, 0, now), d, true
	}
	if s.unsorted(w) {
		return must(Situation{Act: Holding, Task: "要望の確認", For: "これから要望を確認", Begin: true, Since: w.At}), nil, true
	}
	return Situation{}, nil, false
}

// unsorted tells that nothing came of a wish yet, neither an item nor an answer.
func (s *State) unsorted(w *Wish) bool {
	made := slices.ContainsFunc(s.Entries, func(e *Entry) bool {
		return slices.ContainsFunc(e.From, func(f Origin) bool { return f.Wish == w.ID })
	})
	return !made && w.Note == "" && w.Answered == 0 && (w.Issue == nil || w.Issue.What == "add")
}

// title is the name of a wish. What the person wrote is none: it may be as long
// as they like, so that only its beginning stands for it.
func (w *Wish) title() string {
	if w.Name != "" {
		return w.Name
	}
	first, _, _ := strings.Cut(strings.TrimSpace(w.Said), "\n")
	if r := []rune(first); len(r) > 20 {
		return string(r[:20]) + "…"
	}
	return first
}

// judging is what a goal waits for: its draft to be adopted, the judgement
// whether it is achieved, or the next draft, which Claude makes from the press on.
func (s *State) judging(k string, now int64) *Working {
	g := s.Goals[k]
	if g == nil {
		return nil
	}
	who := func(m string) string {
		if k == harness {
			return tune
		}
		return m
	}
	n := &Working{ID: k, Kind: k, To: "goal"}
	at := func(d map[string]any) int64 { f, _ := d["at"].(float64); return int64(f) }
	switch {
	case g.Usable() && g.next() != nil:
		n.Title = map[string]string{"add": "達成条件の追加案", "change": "ゴールの変更案", "fresh": "次のゴール案"}[g.Sort()]
		if str(g, "text") == "" {
			n.Title = s.aim(k).title() + "案"
		}
		n.Who = who(mix)
		n.Situation = must(Situation{Act: Yours, Task: "ゴール案の採用", For: "内容を確認し、採用するかを判断", Turn: ToAdopt, Since: at(g.next())})
	case g.Usable() && s.progress(g).Ripe:
		last := int64(0)
		for _, c := range conds(g) {
			d, _ := c.(map[string]any)
			survey, _ := d["now"].(map[string]any)
			last = max(last, at(survey))
		}
		n.Title, n.Who = s.aim(k).title(), who(mix)
		n.Situation = must(Situation{Act: Yours, Task: "達成の判断", For: "結果を確認し、達成したかを判断", Turn: ToJudge, Since: last})
	default:
		d := g.drafting(s.Doing[k])
		if d == nil {
			return nil
		}
		if n.Title = "次のゴール案の作成"; !isSet(g, "done") {
			n.Title = "達成条件の追加案の作成"
		}
		n.Who, n.Situation = who(d.Takers(OnGoal)[d.Step]), s.at(k, "", d, 0, now)
		x := n.by(d)
		return &x
	}
	return n
}

// drafting is the work on the next draft. It goes on from the press of the
// person, so that nothing waits for Claude to write it down.
func (g Goal) drafting(d *Work) *Work {
	if g.next() != nil {
		return nil
	}
	pressed, _ := g["done"].(float64)
	if lack, _ := g["lack"].(map[string]any); !isSet(g, "done") {
		pressed, _ = lack["at"].(float64)
	}
	if pressed == 0 {
		return nil
	}
	if w := current(d, int64(pressed)); w != nil && w.Step >= 0 && w.Step < len(w.Steps) {
		return w
	}
	return &Work{Steps: []string{"要望の確認", "案の作成", "画面に追加"}, At: int64(pressed), Beat: int64(pressed)}
}

// next is the earliest time at which one of these is another one by itself.
func next(l []Working) (t int64) {
	for _, w := range l {
		if w.Turns > 0 && (t == 0 || w.Turns < t) {
			t = w.Turns
		}
	}
	return t
}

// lately is what happened last in a work and the last answer to it.
func (s *State) lately(id string, kept Conversation) []Line {
	l := slices.Clone(kept)
	if d := s.Doing[id]; d != nil {
		l = append(l, d.Lines...)
	}
	for _, w := range s.Wishes {
		if d := s.Doing[w.ID]; d != nil && w.Of == id {
			l = append(l, d.Lines...)
		}
	}
	l = append(l, s.heardBy(id)...)
	slices.SortStableFunc(l, func(a, b Line) int { return cmp.Compare(a.At, b.At) })
	l = l.last()
	for i := range l {
		l[i].At, l[i].Kind, l[i].Data, l[i].Pass = 0, "", nil, nil
	}
	return l
}

// Talk is what the six said last about a work, for the stage of the widget.
func (s *State) Talk(id string) []Line {
	if e := s.find(id); e != nil {
		return s.lately(id, e.Lines)
	}
	return s.lately(id, nil)
}

// current is the work that began after t: one from before belongs to an earlier
// press. The clocks of the phone and of Claude can differ a little.
func current(d *Work, t int64) *Work {
	if d == nil || d.At < t-60000 {
		return nil
	}
	return d
}
