package rules

import (
	"fmt"
	"slices"
	"strings"
)

// Item is the aggregate of an item: its plans and conditions, what became of it,
// the results and the work going on. Whatever has to agree among these is
// decided here and nowhere else, and what one operation changes is written in
// one go. What concerns several items, such as two adoptions that contradict
// each other, is decided by the operations on State that use it.
type Item struct {
	ID     string
	title  string
	entry  *Entry
	words  *Words
	status *Status
	work   *Work
	// runs are the results of its conditions, each with the place its condition has now.
	runs []Run
	// conditions are the names of all of them, also those taken in from other items.
	conditions []string
	// refs are their names in the results.
	refs []string
	// past is what happened to it, the oldest first.
	past []Moment
	// fixed is from when the results count after an item whose result it uses was sent back, late
	// names those that are not mended yet. redo is the same for single conditions, after a change,
	// open names where a change came from that nobody has looked at. moved is when any of it happened.
	fixed, moved int64
	redo         []int64
	late, open   []string
	// came is what has reached it with the operation that goes on.
	came []Got
	// watch is what the next works look at, once this change is accepted, watched what this one saw.
	watch   []Watch
	watched []Watched
	// held tells that a wish about it is not answered yet, alone that it was not compared with the others.
	held, alone bool
	// holds are the wishes that do, in the words of the person.
	holds string
}

// Work is how far the work on an item, a wish or a goal's next draft is.
type Work struct {
	Steps []string `json:"steps"`
	Step  int      `json:"step"`
	At    int64    `json:"at"`
	Beat  int64    `json:"beat"`
	Wait  *Wait    `json:"wait,omitempty"`
	// Until is when the next word is announced for, while the work itself takes longer than usual.
	Until int64 `json:"until,omitempty"`
	// Lines are what the six said since the work began. They move to the item when it ends.
	Lines Conversation `json:"lines,omitempty"`
	// Roles are whose documents the step rests on, for a conversation that lost them.
	Roles []string `json:"roles,omitempty"`
	// Kinds are those of the common principles the step rests on. A step that was
	// begun before there were any has none, and nothing is asked of it.
	Kinds []string `json:"kinds,omitempty"`
	// Used are the common principles that the adopted plan names.
	Used []string `json:"used,omitempty"`
	// Felt is what an older version kept beside the lines, Given the change the work got.
	Felt  []Felt `json:"felt,omitempty"`
	Given *Given `json:"given,omitempty"`
	// Got is what other works handed over to this one. It moves to the item when the work ends.
	Got []Got `json:"got,omitempty"`
	// Watched is what the work looks at, because how it is done was changed. It moves to the item too.
	Watched []Watched `json:"watched,omitempty"`
	// Asked are the items whose work has stopped, and about which the person was asked.
	Asked []string `json:"asked,omitempty"`
	// Past are the items the plan starts from: what was delivered of them is gone back to in its aim.
	Past []string `json:"past,omitempty"`
}

// guide keeps which common principles the step that begins rests on.
func (w *Work) guide(o Operation) {
	w.Kinds, w.Used = nil, nil
	if o.Kinds != nil && len(w.Roles) > 0 {
		w.Kinds, w.Used = o.Kinds(w.Roles), o.Used
	}
}

// task is the name of the step a work is at.
func (w *Work) task() string {
	if w.Step < 0 || w.Step >= len(w.Steps) {
		return ""
	}
	return w.Steps[w.Step]
}

// Wait is what the work waits for: what only the person can do (Text alone), or
// one of the others. Text then says what it is, or what is done afterwards.
type Wait struct {
	Text string `json:"text"`
	At   int64  `json:"at"`
	// Until is when Claude looks again at something that is not for the person.
	Until int64 `json:"until,omitempty"`
	// Begin says that nobody has begun yet: the item tells whether only the person lets it begin (until).
	Begin bool `json:"begin,omitempty"`
	// Behind is the item that the same conversation does before this one, where there is only one.
	Behind string `json:"behind,omitempty"`
	// After are items that have to be finished first.
	After []string `json:"after,omitempty"`
	// Count is how many items have to be finished since Since.
	Count int   `json:"count,omitempty"`
	Since int64 `json:"since,omitempty"`
}

// told keeps with the item what was said during a work that ends.
func (i *Item) told(more Conversation) []Write {
	if i.entry == nil {
		return nil
	}
	l, d := i.entry.Lines, Doc{}
	if i.work != nil {
		l = slices.Concat(l, i.work.Lines).within(remembered)
		if len(i.work.Felt) > 0 {
			d["felt"] = shortened(slices.Concat(i.entry.Felt, i.work.Felt), remembered, func(f Felt) bool { return f.Kind != "bad" })
		}
		if i.work.Given != nil {
			d["given"] = i.work.Given
		}
	}
	if got := i.got(); len(i.came) > 0 || i.work != nil && len(i.work.Got) > 0 {
		if len(i.came) > 0 {
			got = i.came
		}
		d["got"] = got
	}
	if len(i.watch) > 0 {
		d["watch"] = i.watch
	}
	seen := i.watched
	if seen == nil && i.work != nil {
		seen = i.work.Watched
	}
	// What nobody answered goes to another work.
	if slices.ContainsFunc(seen, func(x Watched) bool { return x.OK != nil }) {
		d["watched"] = once(i.entry.Watched, seen)
	}
	if l = l.and(more); len(l) > 0 && !slices.Equal(l, i.entry.Lines) {
		d["lines"] = l
	}
	if len(d) == 0 {
		return nil
	}
	return []Write{update("items/"+i.ID, d)}
}

// Quiet is how long a work may go without a word, in milliseconds, before it counts as stopped.
const Quiet = int64(10 * 60000)

// The stages. Every item is in exactly one of them at any time.
const (
	Planning = "wait"   // its plans are being made
	Choosing = "choose" // a plan waits to be adopted
	Making   = "making" // adopted; what goes on tells whether it was begun
	Checking = "check"  // the result waits to be accepted
	Finished = "done"
	Out      = "out"  // merged into another one, or withdrawn
	Replaced = "void" // the adoption was replaced by another one
)

// stages are their names. They say how far an item is, never what goes on.
var stages = map[string]string{Planning: "案の作成", Choosing: "採用", Making: "実装", Checking: "受け入れ", Finished: "完了", Out: "取り下げ", Replaced: "無効"}

func (s *State) item(id string) *Item {
	e := s.find(id)
	i := &Item{ID: id, title: s.title(id), entry: e, words: s.Words[id], status: s.Sent[id], work: s.Doing[id], holds: s.Waiting(id), past: s.History(id)}
	i.held = i.holds != ""
	if i.words == nil {
		i.runs = s.Runs[id].List
		return i
	}
	i.alone = !s.stands(id) && len(s.Uncompared(id)) > 0
	for _, c := range s.conditions(id) {
		i.conditions, i.refs = append(i.conditions, c.Name), append(i.refs, c.ref)
	}
	refs := i.refs
	// A result of a condition that is no longer there stands for nothing.
	for n, r := range s.Runs[id].List {
		if r.nth = n; r.Of != "" {
			r.Accept = slices.Index(refs, r.Of)
		}
		if r.Accept >= 0 && r.Accept < len(refs) {
			i.runs = append(i.runs, r)
		}
	}
	if slices.Contains([]string{"working", "stopped", "check"}, i.state()) {
		s.weigh(i, i.got())
	}
	return i
}

// since is from when the results count. What the person had accepted, or was
// asked to accept, before this was kept stays as it is.
func (i *Item) since() int64 {
	st := i.status
	if st == nil || st.State == "done" || st.State == "check" && st.Since == 0 {
		return 0
	}
	from := st.Since
	if from == 0 {
		from = st.At
	}
	for _, m := range i.past {
		if m.Kind == SentBack {
			from = max(from, m.At)
		}
	}
	return max(from, i.fixed)
}

// counted are the results that stand for what was adopted last.
func (i *Item) counted() []Run {
	from := i.since()
	return slices.DeleteFunc(slices.Clone(i.runs), func(r Run) bool {
		return r.At < from || r.Accept < len(i.redo) && r.At < i.redo[r.Accept]
	})
}

func (i *Item) state() string {
	if i.status == nil {
		return ""
	}
	return i.status.State
}

// plan finds a plan by its present or its former name.
func (i *Item) plan(name string) *Plan {
	if i.words == nil || name == "" {
		return nil
	}
	n := slices.IndexFunc(i.words.Answers, func(p Plan) bool { return p.Name == name })
	if n < 0 {
		return nil
	}
	return &i.words.Answers[n]
}

// Stage is worked out from everything else and stored nowhere.
func (i *Item) Stage() string {
	st := i.state()
	switch {
	case i.entry != nil && i.entry.Merged != nil:
		return Out
	case i.words == nil:
		return Planning
	case st == "void":
		return Replaced
	case st == "redo":
		return Planning
	case i.status == nil || st == "open" || i.plan(i.status.Answer) == nil:
		if i.alone || i.held {
			return Planning
		}
		return Choosing
	case st == "done":
		return Finished
	case st == "check":
		if i.held || len(i.open) > 0 || len(i.left()) > 0 || len(i.missing()) > 0 {
			return Making
		}
		return Checking
	}
	return Making
}

// Status is the name of the stage in the words of the person.
func (i *Item) Status() string {
	if i.entry != nil && i.entry.Merged != nil && i.entry.Merged.Kind == "in" {
		return "取り込み済み"
	}
	return stages[i.Stage()]
}

// left is what the last check of each condition left open.
func (i *Item) left() []Run {
	last, order := map[int]Run{}, []int{}
	for _, r := range i.counted() {
		if _, seen := last[r.Accept]; !seen {
			order = append(order, r.Accept)
		}
		last[r.Accept] = r
	}
	l := []Run{}
	for _, n := range order {
		if r := last[n]; r.Rest != "" || !r.Matches() {
			l = append(l, r)
		}
	}
	return l
}

// missing are the conditions that nobody has checked yet.
func (i *Item) missing() (l []string) {
	for _, n := range i.unchecked() {
		l = append(l, i.conditions[n])
	}
	return l
}

func (i *Item) unchecked() (l []int) {
	runs := i.counted()
	for n := range i.conditions {
		if !slices.ContainsFunc(runs, func(r Run) bool { return r.Accept == n }) {
			l = append(l, n)
		}
	}
	return l
}

// Shown is how the page shows the last result of each condition of an adopted
// item, where one does not match: what was meant as a pass, a failure or as not
// run can read as another of them. Nothing is said where all of them match.
func (s *State) Shown(id string) string {
	i := s.item(id)
	if s.find(id) == nil || i.status == nil || len(i.missing())+len(i.left()) == 0 {
		return ""
	}
	last, l := map[int]Run{}, []string{}
	for _, r := range i.counted() {
		last[r.Accept] = r
	}
	for n, name := range i.conditions {
		r, is := last[n]
		switch {
		case !is:
			name += "：結果なし"
		case r.Rest != "":
			name += "：未検証（rest がある）"
		case r.Matches():
			name += "：一致"
		default:
			name += "：不一致（期待「" + r.Want + "」、実際「" + r.Got + "」）"
		}
		l = append(l, "- "+name)
	}
	return strings.Join(l, "\n")
}

// unproven tells why the results do not stand for the whole item yet.
func (i *Item) unproven() string {
	if len(i.late) > 0 {
		return "「" + strings.Join(i.late, "」「") + "」が差し戻されています。直した内容が届いた後に確かめた結果だけを数えます。"
	}
	if len(i.open) > 0 {
		return "「" + strings.Join(i.open, "」「") + "」で変わった内容を、まだ確かめていません。beat で内容を受け取り、関係する条件のIDを again に付けて（なければ none）、もう一度 beat を実行してください。"
	}
	if l := i.missing(); len(l) > 0 {
		return "検証結果がない条件があります：" + strings.Join(l, "、") + "。"
	}
	if left := i.left(); len(left) > 0 {
		l := []string{}
		for _, r := range left {
			if r.Accept < 0 || r.Accept >= len(i.conditions) {
				continue
			}
			why := "want と got が違う文なので、失敗と判定"
			if r.Rest != "" {
				why = "rest に未検証の内容がある"
			}
			l = append(l, i.conditions[r.Accept]+"（"+why+"）")
		}
		return "検証が終わっていない条件があります：" + strings.Join(l, "、") + "。合格した条件は、want と got を同じ文にし、rest を書きません。"
	}
	return ""
}

// decided writes a decision of the person. The work that went on until then was
// for the decision before it, so that it ends with it.
func (i *Item) decided(w Write) []Write {
	l := append([]Write{w}, i.rested()...)
	if i.work == nil || len(i.work.Got) == 0 && !slices.ContainsFunc(i.work.Lines, func(x Line) bool { return x.Pass != nil }) {
		return l
	}
	// What was handed over may not have been read yet, and what reached it is not told twice: both stay with the item.
	for _, kept := range i.told(nil) {
		d, is := w.Data.(Doc)
		if !is || w.Path != kept.Path {
			l = append(l, kept)
			continue
		}
		for k, v := range kept.Data.(Doc) {
			d[k] = v
		}
	}
	return l
}

func (i *Item) rested() []Write {
	if i.work == nil {
		return nil
	}
	return []Write{{Op: "delete", Path: "doing/" + i.ID}}
}

// awaiting is the work on an item from the decision of the person on, before
// anybody has begun it. It is written together with the decision, so that what
// was not begun never stands as work that goes on. at is the day it counts from.
func (i *Item) awaiting(at, t int64) Write {
	w := Work{Steps: []string{"設計", "実装", "検証"}, At: at, Beat: t, Wait: &Wait{Text: "実装の開始", At: t, Begin: true}}
	if i.work != nil {
		w.Lines, w.Felt, w.Given, w.Got = i.work.Lines, i.work.Felt, i.work.Given, i.work.Got
	}
	return set("doing/"+i.ID, w)
}

// adopt makes a plan the one to build. Where the same plan was adopted before
// and only its conditions changed, the results of the other conditions still count.
func (i *Item) adopt(p *Plan, reason string, t int64) []Write {
	from := t
	if i.again(p) {
		from = i.since()
	}
	return []Write{set("answers/"+i.ID, Doc{"answer": p.Name, "at": t, "since": from, "accept": i.words.keys(), "note": "", "reason": reason, "state": "working"}), i.awaiting(t, t)}
}

// keys are the IDs of the conditions of a plan.
func (w *Words) keys() []string {
	l := []string{}
	for n, c := range w.Accept {
		l = append(l, c.key(n))
	}
	return l
}

// again tells whether a plan is the one that was adopted last, in the same words.
func (i *Item) again(p *Plan) bool {
	st := i.status
	return st != nil && st.State == "open" && st.Answer == p.Name && slices.ContainsFunc(i.past, func(m Moment) bool { return m.Kind == Adopted && m.At == st.At && m.Said == p.Said })
}

// replaced takes the force from an adoption, because another one contradicts it.
func (i *Item) replaced(by string) []Write {
	was := i.state()
	if was == "" {
		was = "done"
	}
	return i.decided(update("answers/"+i.ID, Doc{"state": "void", "was": was, "by": by}))
}

// before is the state an adoption had when a new plan was asked for. Where that
// was not noted yet, the results tell it.
func (i *Item) before() string {
	if i.status.Was != "" {
		return i.status.Was
	}
	kind, at := i.verdict()
	switch {
	case kind == Accepted:
		return "done"
	case i.status.DoneAt > at && i.unproven() == "":
		return "check"
	}
	return "working"
}

// verdict is what the person last said about the result since the adoption, and
// when. Without a word of theirs it is the adoption.
func (i *Item) verdict() (string, int64) {
	for _, m := range slices.Backward(i.past) {
		if (m.Kind == Accepted || m.Kind == SentBack) && m.At >= i.status.At {
			return m.Kind, m.At
		}
	}
	return "", i.status.At
}

// planned ends the work on the plans: from then on the person can adopt one,
// also where they had asked for a new one.
func (i *Item) planned(more Conversation) []Write {
	if i.words == nil || i.Stage() != Planning {
		return nil
	}
	l := append(i.rested(), i.told(more)...)
	if i.state() == "redo" && i.work != nil {
		l = append(l, update("answers/"+i.ID, Doc{"state": "open", "was": nil}))
	}
	return l
}

// sentBack is what the person said when they last sent the result back.
func (i *Item) sentBack() string {
	for _, m := range slices.Backward(i.past) {
		if m.Kind == SentBack && m.At >= i.status.At {
			return m.Reason
		}
	}
	return ""
}

// step is what the person can do about an adoption: redo and its undone, reopen,
// why, refuse and accept.
func (i *Item) step(what, words string, t int64) Command {
	st, say := i.state(), trim(words)
	if i.words == nil || i.entry != nil && i.entry.Merged != nil || st == "void" {
		return no("このアイテムは終了しています。")
	}
	if i.status == nil {
		return no("このアイテムは、まだ採用していません。")
	}
	if (what == "accept" || what == "refuse") && st != "check" {
		return no("このアイテムは、「受け入れ」の段階ではありません。")
	}
	if what == "accept" && i.held {
		return no("「" + i.title + "」は、要望の対応中です。対応後に受け入れできます。まだ見直していない要望：" + i.holds + "。")
	}
	if (what == "redo" || what == "refuse" || what == "why") && say == "" {
		return Command{Refused: "内容を入力してください。"}
	}
	if what == "undone" && st == "redo" && slices.ContainsFunc(i.status.Accept, func(k string) bool { return !slices.Contains(i.words.keys(), k) }) {
		return Command{Refused: "新しい案の作成で、採用した条件が変わっています。案ができてから、採用し直してください。"}
	}
	if what == "undone" && st != "redo" || what != "undone" && (st == "redo" || st == "open") {
		return no(elsewhere)
	}
	with := func(tail string, d Doc) Command {
		c := Command{Text: "「" + text(i.words.Ask) + "」" + tail, Writes: []Write{update("answers/"+i.ID, d)}}
		switch {
		case what == "why":
		case d["state"] == "working":
			at := t
			if what == "undone" {
				// The request that was taken back only interrupted the work.
				_, at = i.verdict()
				at = max(at, i.status.DoneAt)
			}
			c.Writes = append(c.Writes, i.awaiting(at, t))
		default:
			c.Writes = i.decided(c.Writes[0])
		}
		return c
	}
	switch what {
	case "redo":
		return with("の新しい案を依頼します。\nフィードバック："+say, Doc{"state": "redo", "was": st, "miss": say, "note": ""})
	case "undone":
		return with("の新しい案の依頼を取り消します。", Doc{"state": i.before(), "was": nil, "miss": i.sentBack()})
	case "reopen":
		tail := "の採用を取り消し、採用前に戻します。"
		if say != "" {
			tail += "\n理由：" + say
		}
		return with(tail, Doc{"state": "open"})
	case "why":
		return with("の採用理由："+say, Doc{"reason": say})
	case "refuse":
		return with("を差し戻します。\nフィードバック："+say, Doc{"state": "working", "since": t, "miss": say, "note": ""})
	case "accept":
		if why := i.unproven(); why != "" {
			return no(why)
		}
		return with("を受け入れます。", Doc{"state": "done", "doneAt": t, "seen": t, "note": ""})
	}
	return no("この操作はありません。")
}

// workable tells why there can be no such work on the item now.
func (i *Item) workable(steps []string) string {
	switch i.Stage() {
	case Choosing, Checking:
		return "「" + i.title + "」の作業は開始できません。" + impossible(i.Stage(), Playing)
	case Finished:
		if merges(steps) {
			return ""
		}
		return "「" + i.title + "」は完了しているため、作業を開始できません。"
	case Out, Replaced:
		return "「" + i.title + "」は終了しているため、作業を開始できません。"
	case Planning:
		if slices.ContainsFunc(steps, func(s string) bool { return strings.Contains(strings.ReplaceAll(s, "実装案", ""), "実装") }) {
			return "「" + i.title + "」は案を採用していないため、実装を開始できません。"
		}
	}
	if merges(steps) {
		return "「" + i.title + "」は受け入れていないため、" + Merging + "だけの作業を開始できません。"
	}
	return ""
}

// builds tells whether these steps change what was built, or verify it.
func builds(steps []string) bool {
	return slices.ContainsFunc(steps, func(s string) bool {
		return !strings.Contains(s, "案") && !strings.Contains(s, "検討") && (strings.Contains(s, "実装") || strings.Contains(s, "修正") || strings.Contains(s, "検証"))
	})
}

// usual are the steps of a work that names none.
func (i *Item) usual() []string {
	if i.held || i.Stage() == Planning {
		return []string{"要望の確認", "案の作成", "案の比較"}
	}
	return []string{"設計", "実装", "検証"}
}

// workable tells why there can be no such work on an item, a wish or a goal.
func (s *State) workable(id string, steps []string) string {
	if id == "product" || id == "harness" {
		return ""
	}
	if s.find(id) != nil {
		i := s.item(id)
		if b := s.start(id); b != nil && !b.Ready() && (!i.held || builds(steps)) {
			return "「" + i.title + "」は、人が開始を決めるまで始められません（" + strings.TrimSuffix(b.Line, "。") + "）。人が始めると伝えたときは、press の resume を実行してから始めてください。"
		}
		return i.workable(steps)
	}
	for _, w := range s.Wishes {
		if w.ID == id {
			if w.Done || w.Off > 0 || w.Answered > 0 {
				return "この要望は対応済みのため、作業を開始できません。"
			}
			return ""
		}
	}
	return id + " のアイテムも要望もありません。"
}

// Planned ends the work on the plans of an item, once it was compared with the others.
func (s *State) Planned(id string) []Write { return s.item(id).planned(nil) }

// Operation is what Claude does in the course of the work on an item, a wish or
// a goal's next draft. A person's operation is a Press.
type Operation struct {
	Do    string   `json:"do" jsonschema:"begin (steps), next (the next of the steps), beat (the same step goes on, or what was waited for is done), wait (text, and minutes, count or after where it is not for the person), finish (an adopted item, once every condition is checked), end (a plan, a wish or a draft that is done)"`
	ID    string   `json:"id" jsonschema:"of the item or the wish; product or harness for a goal's next draft"`
	Steps []string `json:"steps,omitempty" jsonschema:"for begin: 2 to 4 names of at most 6 letters; left out, the usual ones. Only マージ for an accepted item whose change is not merged yet"`
	Text  string   `json:"text,omitempty" jsonschema:"for wait: what the person has to do and where, in one sentence. With minutes: the name of what is waited for, such as GitHubの検査. With count or after: what is done then, such as 効果を確認"`
	// Count and After are waits that no time ends: the page shows what is left, and tells of a stop only once it is there.
	Count int      `json:"count,omitempty" jsonschema:"with wait: how many items have to be finished from since on"`
	Since int64    `json:"since,omitempty" jsonschema:"with count: counted from this time on, in milliseconds; left out, from now"`
	After []string `json:"after,omitempty" jsonschema:"with wait: ids of the items that have to be finished first. Never for an item whose result this one uses, unless that one has stopped and nothing else is left to do: then the person is asked whether to go on"`
	// Minutes is until when nothing will be written: the page shows the time, and tells of no stop before it.
	Minutes int64 `json:"minutes,omitempty" jsonschema:"1 to 60, where no word can come for a while: with wait, when to look again at what is not for the person to do (a check on GitHub, another merge); with begin, next or beat, how long an operation of more than 5 minutes takes (another conversation, a long test), with some to spare. Update again when the time has come"`
	// Queue and Again belong to the results that go from work to work (handoff.go).
	Queue []string `json:"queue,omitempty" jsonschema:"with begin, only where no other conversation can be started: ids of the adopted items that this conversation does afterwards, in this order. The page shows them as next, not as stopped"`
	Again []string `json:"again,omitempty" jsonschema:"once a change came in passed: ids of the conditions it touches, which are then verified again, or none alone where it touches none. Before that the item cannot be handed over"`
	// Page tells that the page itself ends the work: nobody reads there what arrives.
	Page bool `json:"page,omitempty" jsonschema:"leave out"`
	// Watch is what a changed way of working has to bring about, Watched what was seen of it (watch.go).
	Watch   []Watch `json:"watch,omitempty" jsonschema:"with finish, only where the change is one of how the work itself is done (the documents, tools or hooks that Claude works by): 1 to 3 things that the next real works look at once it is accepted, in place of a trial with a made-up product"`
	Watched []Sight `json:"watched,omitempty" jsonschema:"where watch was returned, needed before the last stage of who looks at it ends: whether each was so, and what proves it"`
	Talk    []Line  `json:"talk,omitempty" jsonschema:"1 to 3 lines in which the six tell what the work has just shown, as page.md describes. The first says what failed (bad), was decided or went well (good) or was found (see), with kind and data; the lines after it answer what was done about it. Left out where nothing happened"`
	// Playback is what the six make of the works before, once a day.
	Playback *Replay `json:"playback,omitempty" jsonschema:"with the first begin of the day, where list returns playback: what the six make of the works accepted before, as playback.md describes"`
	// Past are the items whose wishes the plan starts from.
	Past []string `json:"past,omitempty" jsonschema:"with the step that makes the plan (案の作成): ids of the items about the same screen or feature, unfinished and finished. asked in the answer then holds what the person wrote about them, and delivered what those accepted before were made for. Leave it out where only words or looks change"`
	// Kinds and Used are what the common principles say to the members who take a step.
	Kinds func(members []string) []string `json:"-"`
	Used  []string                        `json:"-"`
	// Looks tells that it is time to look at what the last works used.
	Looks bool  `json:"-"`
	T     int64 `json:"t,omitempty" jsonschema:"leave out"`
	Zone  int   `json:"zone,omitempty" jsonschema:"leave out"`
}

// Work moves the work on. The status of the item and the work itself are
// written together, so that neither can be ahead of the other.
func (s *State) Work(o Operation) Command {
	c := s.work(o)
	if c.Refused == "" {
		x := o.event(c.Writes)
		c.Event = &x
	}
	return c
}

func (s *State) work(o Operation) Command {
	i, now := s.item(o.ID), s.Doing[o.ID]
	is := s.find(o.ID) != nil
	path := "doing/" + o.ID
	done := func(text string, w ...Write) Command {
		if len(o.Talk) == 0 && slices.Contains([]string{"begin", "next", "finish", "end"}, o.Do) {
			text += "（talk を付けると、この段階で起きたことを、6体がステージで話します。起きたことがなければ、付けません）"
		}
		return Command{Text: "「" + i.title + "」" + text, Writes: w}
	}
	talk, bad := s.spoken(o.ID, o.Talk, o.T)
	if bad != "" {
		return no(bad)
	}
	if o.Playback != nil && o.Do != "begin" {
		return no("振り返り（playback）は、begin のときだけ指定できます。")
	}
	if o.Do != "finish" && o.Do != "end" && slices.ContainsFunc(talk, func(l Line) bool { return l.Look == "joy" }) {
		return no("look の joy は、作業を終えるとき（finish、end）だけです。")
	}
	until, bad := o.announced()
	if bad != "" {
		return no(bad)
	}
	if len(o.Queue) > 0 && o.Do != "begin" {
		return no("queue は、begin のときだけ指定できます。")
	}
	if i.watch, bad = watch(o.Watch); bad != "" {
		return no(bad)
	}
	if len(o.Watch) > 0 && o.Do != "finish" {
		return no("次の作業で確かめること（watch）は、finish のときだけ指定できます。")
	}
	seen, told, saw, bad := s.sights(o, now)
	if bad != "" {
		return no(bad)
	}
	if left := s.due(o, now, seen); len(left) > 0 {
		return Command{Refused: Unanswered(left)}
	}
	i.watched, talk = seen, append(told, talk...)
	// What other works handed over reaches this one with whatever it does next.
	var came []Passed
	got := i.got()
	if is && !o.Page {
		if got, bad = i.settle(got, o.Again); bad != "" {
			return no(bad)
		}
		s.weigh(i, got)
		came, got = i.arrive(s.passed(o.ID), got, o.Do == "begin", o.T)
		s.weigh(i, got)
		i.came = got
	} else if len(o.Again) > 0 {
		return no("again は、アイテムの作業だけで指定できます。")
	}
	hand := func(c Command) Command {
		if c.Refused == "" {
			c.Text += saw
		}
		if c.Refused == "" && is {
			if c.Passed = came; o.Do == "begin" || o.Do == "next" {
				c.Uses, c.UsedBy = s.ties(o.ID)
			}
			if slices.ContainsFunc(got, func(g Got) bool { return g.Open }) {
				c.Text += "\n使っている内容が変わりました。passed を読み、関係する条件のIDを again に付けて（なければ none）beat を実行し、その条件を確かめ直してください。"
			}
			for _, l := range talk {
				if l.Pass != nil && l.Pass.Kind == ToRedo {
					for _, to := range l.Pass.To {
						if s.state(to) == "check" {
							c.Text += "\n「" + s.title(to) + "」は、検証に戻ります。"
						}
					}
				}
			}
		}
		return c
	}
	if o.Do == "begin" {
		steps := o.Steps
		if len(steps) == 0 {
			steps = []string{"要望の確認", "案の作成"}
			if is {
				steps = i.usual()
			}
		}
		if why := s.workable(o.ID, steps); why != "" {
			return no(why)
		}
		w := Work{Steps: steps, At: o.T, Beat: o.T, Until: until}
		if now != nil {
			w.Lines, w.Felt, w.Given, w.Asked, w.Watched = now.Lines, now.Felt, now.Given, now.Asked, seen
		}
		if w.Past = o.Past; len(o.Past) == 0 && now != nil && !builds(steps) {
			w.Past = now.Past
		}
		w.Got = got
		w.Lines = w.Lines.and(talk)
		// The same work under other steps: what it used is counted from its first day.
		if now != nil && (i.status == nil || now.At >= i.status.At) {
			w.At = now.At
		}
		if now != nil && now.Wait != nil && now.Wait.Begin && now.At >= now.Wait.At {
			w.At = o.T
		}
		// Tune looks back once a day, and at what was used whenever that is due.
		looks := o.Looks || o.Playback != nil || s.Due(o.T, o.Zone) != nil
		w.Roles = s.roles(o.ID, w, Work.Reads, true, looks)
		w.guide(o)
		back := s.Playback
		if o.Playback != nil {
			if back, bad = s.replay(*o.Playback, o.T, o.Zone); bad != "" {
				return no(bad)
			}
		}
		handed := s.hand(o.ID, &w, back, true)
		s.watching(o.ID, &w, true)
		all := []Write{set(path, w)}
		if o.Playback != nil {
			all = append(all, set("product/playback", back))
		}
		// A result that a wish holds up stays while the wish is only looked at. Once something is built again, it has to be verified again.
		if st, b := i.state(), s.start(o.ID); b != nil && !b.Ready() {
			// Only a wish about it is looked at: it still waits.
		} else if st == "check" && (i.unproven() != "" || builds(steps)) || st == "stopped" {
			all = append(all, update("answers/"+o.ID, Doc{"state": "working", "note": ""}))
		}
		row, bad := s.queued(o)
		if bad != "" {
			return no(bad)
		}
		c := done("の作業を開始します："+steps[0], append(all, row...)...)
		c.Roles, c.Handed, c.Watch = s.roles(o.ID, w, Work.Arrives, true, looks), handed, unseen(w.Watched)
		if d := s.Due(o.T, o.Zone); o.Playback == nil && d != nil {
			c.Text += fmt.Sprintf("（%sに受け入れた%d件の振り返りが、まだです。list の playback と playback.md に従い、この begin に playback を付けて、もう一度実行してください）", d.Day, len(d.Items))
		} else if o.Playback != nil && back.Next != nil {
			c.Text += "次の返信に、この1行を書いてください：「次に変えること：" + back.Next.Say + "（振り返りの画面で取り消せます）」。"
		}
		return hand(c)
	}
	if o.Do == "finish" {
		switch {
		case !is:
			return no("アイテムが見つかりません。")
		case i.state() == "check":
			return no("「" + i.title + "」の結果は保存済みです。要望の対応中か、検証が残っているときは、先に begin で「実装」か「検証」を始めてください。それ以外は、人が差し戻すまで変更できません。")
		case i.state() != "working" && i.state() != "stopped":
			return no("「" + i.title + "」は「実装」の段階ではないため、受け入れを依頼できません。")
		case i.held:
			return no("「" + i.title + "」は、要望の対応中です。対応後に受け入れを依頼できます。まだ見直していない要望：" + i.holds + "。")
		}
		if b := s.start(o.ID); b != nil && !b.Ready() {
			return no(s.workable(o.ID, []string{"検証"}))
		}
		if why := i.unproven(); why != "" {
			return no(why)
		}
		c := done("の受け入れを依頼します。", append([]Write{update("answers/"+o.ID, Doc{"state": "check", "since": i.since(), "doneAt": o.T, "note": ""})}, append(i.rested(), i.told(talk)...)...)...)
		c.Text += s.turns(o.ID)
		return hand(c)
	}
	if now == nil || now.Step < 0 || now.Step >= len(now.Steps) || now.Wait != nil && now.Wait.Begin && o.Do != "end" {
		return no("「" + i.title + "」の作業は開始していません。先に begin を実行してください。")
	}
	w := *now
	w.Beat, w.Wait, w.Until, w.Lines, w.Got, w.Watched = o.T, nil, until, now.Lines.and(talk), got, seen
	handed := ""
	switch o.Do {
	case "end":
		if is && i.Stage() == Making && i.state() == "working" {
			// After a look at a wish about it, it waits to be begun as before.
			if b := s.start(o.ID); b != nil && !(now.Wait != nil && now.Wait.Begin) {
				return hand(done("の作業を終了します。", append([]Write{i.awaiting(i.status.At, o.T)}, i.told(talk)...)...))
			}
			return no("「" + i.title + "」は「実装」の段階です。検証結果を保存して、finish で受け入れを依頼してください。")
		}
		if l := i.planned(talk); is && len(l) > 0 {
			return hand(done("の作業を終了します。", l...))
		}
		return hand(done("の作業を終了します。", append([]Write{{Op: "delete", Path: path}}, i.told(talk)...)...))
	case "next":
		if w.Step++; w.Step >= len(w.Steps) {
			return no("最後の段階です。結果を保存するときは finish、案や要望の作業を終えるときは end を実行してください。")
		}
		if len(o.Past) > 0 {
			w.Past = o.Past
		}
		w.Roles, handed = s.roles(o.ID, w, Work.Reads, true, slices.Contains(now.Roles, tune)), s.hand(o.ID, &w, s.Playback, false)
		w.guide(o)
		s.watching(o.ID, &w, false)
	case "beat":
	case "wait":
		if w.Wait, bad = o.waits(until); bad != "" {
			return no(bad)
		}
		if bad = s.halts(o, &w); bad != "" {
			return no(bad)
		}
		w.Until = 0
	default:
		return no("この操作はありません。")
	}
	if is {
		if why := i.workable(w.Steps); why != "" {
			return no(why)
		}
	}
	if w.Wait != nil && w.Wait.Until > 0 {
		return hand(done(fmt.Sprintf("は待機中です：%s待ち（%d分後に状況を確認し、beat か wait で更新してください）", w.Wait.Text, o.Minutes), set(path, w)))
	}
	if w.Wait != nil && w.Wait.open() {
		say, _, _ := s.awaits(o.ID, &w)
		return hand(done("は待機中です："+say, set(path, w)))
	}
	if w.Wait != nil {
		return hand(done("は操作待ちです："+w.Wait.Text, set(path, w)))
	}
	c := done("の作業中："+w.Steps[w.Step], set(path, w))
	if o.Do == "next" {
		c.Roles, c.Handed, c.Watch = s.roles(o.ID, w, Work.Arrives, false, false), handed, unseen(w.Watched)
	}
	return hand(c)
}

// proof names, for each condition, the last of all the results that stands for it.
func (i *Item) proof() []int {
	if i.words == nil {
		return []int{}
	}
	l := slices.Repeat([]int{-1}, len(i.conditions))
	for _, r := range i.counted() {
		l[r.Accept] = r.nth
	}
	return l
}
