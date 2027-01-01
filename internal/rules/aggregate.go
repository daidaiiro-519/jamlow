package rules

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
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
	// held tells that a wish about it is not answered yet, alone that it was not compared with the others.
	held, alone bool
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
	Lines []Line `json:"lines,omitempty"`
	// Roles are whose documents the step rests on, for a conversation that lost them.
	Roles []string `json:"roles,omitempty"`
	// Felt is what the six said at the end of its stages, Given the change it got.
	Felt  []Felt `json:"felt,omitempty"`
	Given *Given `json:"given,omitempty"`
}

// Wait is what only the person can do, or with Until something else that the
// work waits for, and when Claude looks at it again.
type Wait struct {
	Text  string `json:"text"`
	At    int64  `json:"at"`
	Until int64  `json:"until,omitempty"`
}

// Line is one thing that one of the six says to another about what has just
// happened in the work. What the person said is never a line: the page takes it
// word for word from where it is stored.
type Line struct {
	Who  string `json:"who" jsonschema:"who says it: dig (要望の確認), jam (案の作成), mix (案の比較), flow (実装), live (検証) or tune (作り方)"`
	To   string `json:"to,omitempty" jsonschema:"to which of the six; left out where it is said to the person"`
	Say  string `json:"say" jsonschema:"at most 16 letters, in the manner of who says it"`
	Look string `json:"look,omitempty" jsonschema:"sad where a check failed, something was sent back or is not known yet; joy only where all is done"`
	At   int64  `json:"at,omitempty" jsonschema:"leave out"`
}

// What is kept of a conversation, how much is said at once and how long a line is.
const (
	remembered = 24
	atOnce     = 3
	letters    = 16
)

var six = []string{"dig", "jam", "mix", "flow", "live", "tune"}

// spoken tells what is wrong with the lines, or gives them their time.
func spoken(l []Line, t int64) ([]Line, string) {
	if len(l) > atOnce {
		return nil, "セリフ（talk）は、1回に3つまでです。"
	}
	out := []Line{}
	for n, x := range l {
		x.Say, x.At = trim(x.Say), t+int64(n)
		switch {
		case !slices.Contains(six, x.Who) || x.To != "" && !slices.Contains(six, x.To) || x.To == x.Who:
			return nil, "セリフの who と to は、dig、jam、mix、flow、live、tune から、別の2体を指定してください。"
		case x.Say == "" || utf8.RuneCountInString(x.Say) > letters:
			return nil, "セリフは、1〜16文字で書いてください：「" + x.Say + "」"
		case x.Look != "" && x.Look != "sad" && x.Look != "joy":
			return nil, "セリフの look は、sad か joy だけです。"
		}
		out = append(out, x)
	}
	return out, ""
}

// kept adds the words of a stage to those of the work. Where there are too many,
// what went wrong stays the longest: it may not be left out of the look back.
func kept(l, more []Felt) []Felt {
	l = append(slices.Clone(l), more...)
	for len(l) > remembered {
		n := max(0, slices.IndexFunc(l, func(f Felt) bool { return f.Kind != "bad" }))
		l = slices.Delete(l, n, n+1)
	}
	return l
}

func latest(l []Line) []Line { return l[max(0, len(l)-remembered):] }

// told keeps with the item what was said during a work that ends.
func (i *Item) told(more []Line, felt []Felt) []Write {
	if i.entry == nil {
		return nil
	}
	l, f, d := slices.Clone(i.entry.Lines), slices.Clone(i.entry.Felt), Doc{}
	if i.work != nil {
		l, f = append(l, i.work.Lines...), append(f, i.work.Felt...)
		if i.work.Given != nil {
			d["given"] = i.work.Given
		}
	}
	if l = append(l, more...); len(l) > len(i.entry.Lines) {
		d["lines"] = latest(l)
	}
	if f = append(f, felt...); len(f) > len(i.entry.Felt) {
		d["felt"] = kept(f, nil)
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
	Planning = "wait"    // its plans are being made
	Choosing = "choose"  // a plan waits to be adopted
	Decided  = "decided" // adopted, not begun
	Making   = "making"
	Checking = "check" // the result waits to be accepted
	Finished = "done"
	Out      = "out"  // merged into another one, or withdrawn
	Replaced = "void" // the adoption was replaced by another one
)

var statuses = map[string]string{Planning: "案の作成待ち", Choosing: "採用待ち", Decided: "実装待ち", Making: "実装中", Checking: "受け入れ待ち", Finished: "完了", Out: "取り下げ", Replaced: "無効"}

func (s *State) item(id string) *Item {
	e := s.find(id)
	i := &Item{ID: id, title: s.title(id), entry: e, words: s.Words[id], status: s.Sent[id], work: s.Doing[id], held: len(s.waiting(id)) > 0}
	if i.words == nil {
		i.runs = s.Runs[id].List
		return i
	}
	i.alone = !s.stands(id) && len(s.Uncompared(id)) > 0
	refs := []string{}
	for _, c := range s.conditions(id) {
		i.conditions, refs = append(i.conditions, c.Name), append(refs, c.ref)
	}
	// A result of a condition that is no longer there stands for nothing.
	for n, r := range s.Runs[id].List {
		if r.nth = n; r.Of != "" {
			r.Accept = slices.Index(refs, r.Of)
		}
		if r.Accept >= 0 && r.Accept < len(refs) {
			i.runs = append(i.runs, r)
		}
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
	for _, p := range st.Log {
		if p.Said == "差し戻し" {
			from = max(from, p.At)
		}
	}
	return from
}

// counted are the results that stand for what was adopted last.
func (i *Item) counted() []Run {
	from := i.since()
	return slices.DeleteFunc(slices.Clone(i.runs), func(r Run) bool { return r.At < from })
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
		if i.held || len(i.left()) > 0 || len(i.missing()) > 0 {
			return Making
		}
		return Checking
	case i.status.Step == 0 && i.status.Miss == "":
		return Decided
	}
	return Making
}

// Status is the stage in the words of the person.
func (i *Item) Status() string {
	if i.entry != nil && i.entry.Merged != nil && i.entry.Merged.Kind == "in" {
		return "取り込み済み"
	}
	return statuses[i.Stage()]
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
	if l := i.missing(); len(l) > 0 {
		return "検証結果がない条件があります：" + strings.Join(l, "、") + "。"
	}
	if len(i.left()) > 0 {
		return "検証が終わっていない条件があります。"
	}
	return ""
}

// logged is every decision so far and one more. An adoption stored before there
// was a log stands for itself.
func (i *Item) logged(t int64, said, reason string) []Past {
	log := []Past{}
	if st := i.status; st != nil {
		if st.Log != nil {
			log = append(log, st.Log...)
		} else if p := i.plan(st.Answer); p != nil {
			was := ""
			if st.Reason != nil {
				was = *st.Reason
			}
			log = append(log, Past{st.At, p.Said, &was})
		}
	}
	return append(log, Past{t, said, &reason})
}

// decided writes a decision of the person. The work that went on until then was
// for the decision before it, so that it ends with it.
func (i *Item) decided(w Write) []Write { return append([]Write{w}, i.rested()...) }

func (i *Item) rested() []Write {
	if i.work == nil {
		return nil
	}
	return []Write{{Op: "delete", Path: "doing/" + i.ID}}
}

// adopt makes a plan the one to build. Where the same plan was adopted before
// and only its conditions changed, the work goes on from where it was, and the
// results of the other conditions still count.
func (i *Item) adopt(p *Plan, reason string, t int64) []Write {
	from, step := t, 0
	if i.again(p) {
		from, step = i.since(), i.status.Step
	}
	return i.decided(set("answers/"+i.ID, Doc{"answer": p.Name, "at": t, "since": from, "accept": i.words.keys(), "note": "", "reason": reason, "log": i.logged(t, p.Said, reason), "state": "working", "step": step}))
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
	return st != nil && st.State == "open" && st.Answer == p.Name && slices.ContainsFunc(st.Log, func(l Past) bool { return l.At == st.At && l.Said == p.Said })
}

// replaced takes the force from an adoption, because another one contradicts it.
func (i *Item) replaced(by, title string, t int64) []Write {
	was := i.state()
	if was == "" {
		was = "done"
	}
	return i.decided(update("answers/"+i.ID, Doc{"state": "void", "was": was, "by": by, "log": i.logged(t, "「"+title+"」の採用により無効", "")}))
}

// before is the state an adoption had when a new plan was asked for. Where that
// was not noted yet, the results tell it.
func (i *Item) before() string {
	if i.status.Was != "" {
		return i.status.Was
	}
	said, at := i.verdict()
	switch {
	case said == "受け入れ":
		return "done"
	case i.status.DoneAt > at && i.unproven() == "":
		return "check"
	}
	return "working"
}

// verdict is what the person last said about the result since the adoption, and
// when. Without a word of theirs it is the adoption.
func (i *Item) verdict() (string, int64) {
	for _, p := range slices.Backward(i.status.Log) {
		if (p.Said == "受け入れ" || p.Said == "差し戻し") && p.At >= i.status.At {
			return p.Said, p.At
		}
	}
	return "", i.status.At
}

// planned ends the work on the plans: from then on the person can adopt one,
// also where they had asked for a new one.
func (i *Item) planned(more []Line, felt []Felt) []Write {
	if i.words == nil || i.Stage() != Planning {
		return nil
	}
	l := append(i.rested(), i.told(more, felt)...)
	if i.state() == "redo" && i.work != nil {
		l = append(l, update("answers/"+i.ID, Doc{"state": "open", "was": nil}))
	}
	return l
}

// sentBack is what the person said when they last sent the result back.
func (i *Item) sentBack() string {
	for _, p := range slices.Backward(i.status.Log) {
		if p.Said == "差し戻し" && p.At >= i.status.At && p.Reason != nil {
			return *p.Reason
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
		return no("このアイテムは、受け入れ待ちではありません。")
	}
	if what == "accept" && i.held {
		return no("「" + i.title + "」は、要望の対応中です。対応後に受け入れできます。")
	}
	if (what == "redo" || what == "refuse" || what == "why") && say == "" {
		return Command{Refused: "内容を入力してください。"}
	}
	if what == "undone" && st == "redo" && slices.ContainsFunc(i.status.Accept, func(k string) bool { return !slices.Contains(i.words.keys(), k) }) {
		return Command{Refused: "新しい案の作成で、採用した条件が変わっています。案が採用待ちになってから、採用し直してください。"}
	}
	if what == "undone" && st != "redo" || what != "undone" && (st == "redo" || st == "open") {
		return no(elsewhere)
	}
	with := func(tail, said, reason string, d Doc) Command {
		d["log"] = i.logged(t, said, reason)
		c := Command{Text: "「" + text(i.words.Ask) + "」" + tail, Writes: []Write{update("answers/"+i.ID, d)}}
		if what != "why" {
			c.Writes = append(c.Writes, i.rested()...)
		}
		return c
	}
	switch what {
	case "redo":
		return with("の新しい案を依頼します。\nフィードバック："+say, "新しい案を依頼", say, Doc{"state": "redo", "was": st, "miss": say, "note": ""})
	case "undone":
		return with("の新しい案の依頼を取り消します。", "新しい案の依頼を取り消し", "", Doc{"state": i.before(), "was": nil, "miss": i.sentBack()})
	case "reopen":
		tail := "の採用を取り消し、採用待ちに戻します。"
		if say != "" {
			tail += "\n理由：" + say
		}
		return with(tail, "採用待ちに戻す", say, Doc{"state": "open"})
	case "why":
		return with("の採用理由："+say, "採用理由を更新", say, Doc{"reason": say})
	case "refuse":
		return with("を差し戻します。\nフィードバック："+say, "差し戻し", say, Doc{"state": "working", "step": 0, "since": t, "miss": say, "note": ""})
	case "accept":
		if why := i.unproven(); why != "" {
			return no(why)
		}
		return with("を受け入れます。", "受け入れ", "", Doc{"state": "done", "doneAt": t, "seen": t, "note": ""})
	}
	return no("この操作はありません。")
}

// workable tells why there can be no such work on the item now.
func (i *Item) workable(steps []string) string {
	switch i.Stage() {
	case Choosing:
		return "「" + i.title + "」は採用待ちのため、作業を開始できません。"
	case Checking:
		return "「" + i.title + "」は受け入れ待ちのため、作業を開始できません。"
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
			return "「" + i.title + "」は、開始の条件がそろっていません（" + strings.TrimSuffix(b.Line, "。") + "）。人が、待たずに始めると伝えたときは、press の resume で条件を外してから始めてください。"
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
func (s *State) Planned(id string) []Write { return s.item(id).planned(nil, nil) }

// Operation is what Claude does in the course of the work on an item, a wish or
// a goal's next draft. A person's operation is a Press.
type Operation struct {
	Do    string   `json:"do" jsonschema:"begin (steps), next (the next of the steps), beat (the same step goes on, or what was waited for is done), wait (text, and minutes where it is not for the person), finish (an adopted item, once every condition is checked), end (a plan, a wish or a draft that is done)"`
	ID    string   `json:"id" jsonschema:"of the item or the wish; product or harness for a goal's next draft"`
	Steps []string `json:"steps,omitempty" jsonschema:"for begin: 2 to 4 names of at most 6 letters; left out, the usual ones. Only マージ for an accepted item whose change is not merged yet"`
	Text  string   `json:"text,omitempty" jsonschema:"for wait: what the person has to do and where, in one sentence. With minutes: the name of what is waited for, such as GitHubの検査"`
	// Minutes is until when nothing will be written: the page shows the time, and tells of no stop before it.
	Minutes int64  `json:"minutes,omitempty" jsonschema:"1 to 60, where no word can come for a while: with wait, when to look again at what is not for the person to do (a check on GitHub, another merge); with begin, next or beat, how long an operation of more than 5 minutes takes (another conversation, a long test), with some to spare. Update again when the time has come"`
	Talk    []Line `json:"talk,omitempty" jsonschema:"1 to 3 lines in which the six tell what has just happened, as the skill describes. Only what is true: after a failed check or a 差し戻し, one of them is sad"`
	// Felt and Playback are what the six make of the work, at the end of a stage and once a day.
	Felt     []Felt  `json:"felt,omitempty" jsonschema:"with next, finish and end, and with beat before compare: what whoever took the stage that ends makes of it, as playback.md describes. Every failed check is told here, as bad with result and accept"`
	Playback *Replay `json:"playback,omitempty" jsonschema:"with the first begin of the day, where list returns playback: what the six make of the works accepted before, as playback.md describes"`
	// Past are the items whose wishes the plan starts from.
	Past []string `json:"past,omitempty" jsonschema:"with the step that makes the plan (案の作成): ids of the items about the same screen or feature, unfinished and finished. asked in the answer then holds what the person wrote about them. Leave it out where only words or looks change"`
	T    int64    `json:"t,omitempty" jsonschema:"leave out"`
	Zone int      `json:"zone,omitempty" jsonschema:"leave out"`
}

// Work moves the work on. The status of the item and the work itself are
// written together, so that neither can be ahead of the other.
func (s *State) Work(o Operation) Command {
	i, now := s.item(o.ID), s.Doing[o.ID]
	is := s.find(o.ID) != nil
	path := "doing/" + o.ID
	done := func(text string, w ...Write) Command {
		if len(o.Talk) == 0 && slices.Contains([]string{"begin", "next", "finish", "end"}, o.Do) {
			text += "（talk を付けると、この段階の出来事を、6体の会話としてステージに表示します）"
		}
		if is && len(o.Felt) == 0 && slices.Contains([]string{"next", "finish", "end"}, o.Do) {
			text += "（felt を付けると、終えた段階の担当の感想を、次の振り返りに残します）"
		}
		return Command{Text: "「" + i.title + "」" + text, Writes: w}
	}
	talk, bad := spoken(o.Talk, o.T)
	if bad != "" {
		return no(bad)
	}
	felt, bad := s.heard(o.Felt, o.T)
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
			w.Lines, w.Felt, w.Given = now.Lines, now.Felt, now.Given
		}
		w.Lines = latest(append(slices.Clone(w.Lines), talk...))
		// The same work under other steps: what it used is counted from its first day.
		if now != nil && (i.status == nil || now.At >= i.status.At) {
			w.At = now.At
		} else if i.state() == "working" && i.status.Step > 0 {
			// It had begun already, and a request that was taken back only interrupted it.
			_, w.At = i.verdict()
			w.At = max(w.At, i.status.DoneAt)
		}
		w.Roles, w.Felt = s.roles(o.ID, w, Work.Reads, true), kept(w.Felt, felt)
		back := s.Playback
		if o.Playback != nil {
			if back, bad = s.replay(*o.Playback, o.T, o.Zone); bad != "" {
				return no(bad)
			}
		}
		handed := s.hand(o.ID, &w, back, true)
		all := []Write{set(path, w)}
		if o.Playback != nil {
			all = append(all, set("product/playback", back))
		}
		step := 1
		if strings.Contains(steps[0], "検証") {
			step = 2
		}
		// A result that a wish holds up stays while the wish is only looked at. Once something is built again, it has to be verified again.
		if st, b := i.state(), s.start(o.ID); b != nil && !b.Ready() {
			// Only a wish about it is looked at: it still waits.
		} else if st == "working" && i.status.Step != step || st == "check" && (i.unproven() != "" || builds(steps)) || st == "stopped" {
			all = append(all, update("answers/"+o.ID, Doc{"state": "working", "step": step, "note": ""}))
		}
		c := done("の作業を開始します："+steps[0], all...)
		c.Roles, c.Handed = s.roles(o.ID, w, Work.Arrives, true), handed
		if d := s.Due(o.T, o.Zone); o.Playback == nil && d != nil {
			c.Text += fmt.Sprintf("（%sに受け入れた%d件の振り返りが、まだです。list の playback と playback.md に従い、この begin に playback を付けて、もう一度実行してください）", d.Day, len(d.Items))
		} else if o.Playback != nil && back.Next != nil {
			c.Text += "次の返信に、この1行を書いてください：「次に変えること：" + back.Next.Say + "（振り返りの画面で取り消せます）」。"
		}
		return c
	}
	if o.Do == "finish" {
		switch {
		case !is:
			return no("アイテムが見つかりません。")
		case i.state() == "check":
			return no("「" + i.title + "」の結果は保存済みです。要望の対応中か、検証が残っているときは、先に begin で「実装」か「検証」を始めてください。それ以外は、人が差し戻すまで変更できません。")
		case i.state() != "working" && i.state() != "stopped":
			return no("「" + i.title + "」は実装中ではないため、受け入れ待ちにできません。")
		case i.held:
			return no("「" + i.title + "」は、要望の対応中です。対応後に受け入れ待ちにできます。")
		}
		if b := s.start(o.ID); b != nil && !b.Ready() {
			return no(s.workable(o.ID, []string{"検証"}))
		}
		if why := i.unproven(); why != "" {
			return no(why)
		}
		return done("を受け入れ待ちにします。", append([]Write{update("answers/"+o.ID, Doc{"state": "check", "step": 2, "since": i.since(), "doneAt": o.T, "note": ""})}, append(i.rested(), i.told(talk, felt)...)...)...)
	}
	if now == nil || now.Step < 0 || now.Step >= len(now.Steps) {
		return no("「" + i.title + "」の作業は開始していません。先に begin を実行してください。")
	}
	w := *now
	w.Beat, w.Wait, w.Until, w.Lines = o.T, nil, until, latest(append(slices.Clone(now.Lines), talk...))
	w.Felt = kept(w.Felt, felt)
	handed := ""
	switch o.Do {
	case "end":
		if is && (i.Stage() == Decided || i.Stage() == Making) && i.state() == "working" {
			return no("「" + i.title + "」は実装中です。検証結果を保存して、finish で受け入れ待ちにしてください。")
		}
		if l := i.planned(talk, felt); is && len(l) > 0 {
			return done("の作業を終了します。", l...)
		}
		return done("の作業を終了します。", append([]Write{{Op: "delete", Path: path}}, i.told(talk, felt)...)...)
	case "next":
		if w.Step++; w.Step >= len(w.Steps) {
			return no("最後の段階です。結果を保存するときは finish、案や要望の作業を終えるときは end を実行してください。")
		}
		w.Roles, handed = s.roles(o.ID, w, Work.Reads, true), s.hand(o.ID, &w, s.Playback, false)
	case "beat":
	case "wait":
		if w.Wait, bad = o.waits(until); bad != "" {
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
		return done(fmt.Sprintf("は待機中です：%s待ち（%d分後に状況を確認し、beat か wait で更新してください）", w.Wait.Text, o.Minutes), set(path, w))
	}
	if w.Wait != nil {
		return done("は操作待ちです："+w.Wait.Text, set(path, w))
	}
	all := []Write{set(path, w)}
	// The page shows how an item can be proven there from the verification on.
	if is && i.state() == "working" && i.status.Step < 2 && strings.Contains(w.Steps[w.Step], "検証") {
		all = append(all, update("answers/"+o.ID, Doc{"step": 2}))
	}
	c := done("の作業中："+w.Steps[w.Step], all...)
	if o.Do == "next" {
		c.Roles, c.Handed = s.roles(o.ID, w, Work.Arrives, false), handed
	}
	return c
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
