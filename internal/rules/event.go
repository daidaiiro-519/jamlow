package rules

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Every operation, of the person and of Claude, leaves one event: what was done,
// when, by whom, and what it changed. The state stays in its own documents and
// is written with the event. An event is only ever added. What is asked about the
// past is answered from the events by their kind, never by the words shown for it.

// Event is one operation.
type Event struct {
	At   int64  `json:"at"`
	Kind string `json:"kind"`
	// By is the person or Claude. Via tells where the person did it: on the page,
	// or in the conversation, where Claude runs it for them.
	By  string `json:"by"`
	Via string `json:"via,omitempty"`
	// Of is the item, wish or goal it is about. Also are the other items that it
	// decided something for.
	Of     string    `json:"of,omitempty"`
	Plan   string    `json:"plan,omitempty"`
	Said   string    `json:"said,omitempty"`
	Reason string    `json:"reason,omitempty"`
	Step   string    `json:"step,omitempty"`
	Failed []string  `json:"failed,omitempty"`
	Also   []Related `json:"also,omitempty"`
	// Changes are the documents, each with its fields before and after. An event
	// that was made from the older history has none.
	Changes []Changed `json:"changes,omitempty"`
	// Mark stands for everything above, so that a later change of it is found.
	Mark string `json:"mark,omitempty"`
}

// Related is what an operation did to an item beside the one it is about.
type Related struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Plan string `json:"plan,omitempty"`
	Said string `json:"said,omitempty"`
}

// Changed is one document. From and To stand for its content before and after;
// left out, there was none.
type Changed struct {
	Path   string  `json:"path"`
	From   string  `json:"from,omitempty"`
	To     string  `json:"to,omitempty"`
	Fields []Field `json:"fields,omitempty"`
}

// Field is a value before and after, short enough to be read.
type Field struct {
	Name string `json:"name"`
	Was  any    `json:"was,omitempty"`
	Now  any    `json:"now,omitempty"`
}

// Events is the document that holds the events of one item, wish or goal.
type Events struct {
	List map[string]Event `json:"list"`
	// Start are the contents from which on a change without an event is found.
	Start map[string]string `json:"start,omitempty"`
	// Pending is an operation of the page that is being written.
	Pending *Pending `json:"pending,omitempty"`
}

// Pending holds all that is left to write, should the page be closed halfway.
type Pending struct {
	ID     string  `json:"id"`
	Text   string  `json:"text,omitempty"`
	Event  Event   `json:"event"`
	Writes []Write `json:"writes"`
}

const (
	Person = "person"
	Claude = "claude"
)

// The kinds that something is decided by.
const (
	Adopted  = "adopt"
	Accepted = "accept"
	SentBack = "refuse"
	Reopened = "reopen"
	Voided   = "void"
)

// words of the older history, which had no kind.
var former = map[string]string{"受け入れ": Accepted, "差し戻し": SentBack, "採用待ちに戻す": Reopened, "新しい案を依頼": "redo", "新しい案の依頼を取り消し": "undone", "採用理由を更新": "why", "採用を有効に戻す": "restore"}

func kindOf(said string) string {
	switch {
	case former[said] != "":
		return former[said]
	case strings.HasSuffix(said, "により無効"):
		return Voided
	case strings.HasSuffix(said, "採用待ちに戻す") || strings.HasSuffix(said, "採用前に戻す"):
		return Reopened
	case strings.HasPrefix(said, "新しい案を") || strings.HasPrefix(said, "新しい案の"):
		return "redo"
	case strings.HasPrefix(said, "実装を依頼"):
		return "resume"
	}
	return Adopted
}

// names of the kinds for the person. Nothing is decided by them.
var wording = map[string]string{
	Adopted: "採用", Accepted: "受け入れ", SentBack: "差し戻し", Reopened: "採用前に戻す", Voided: "採用の無効", "redo": "新しい案を依頼", "undone": "新しい案の依頼を取り消し", "why": "採用理由を更新", "restore": "元に戻す",
	"keep": "取り下げ", "mix": "まとめて検討", "apart": "別々に検討", "unmix": "まとめた検討を取り消し", "merged": "統合", "parted": "統合の取り消し", "out": "取り下げ", "adoptMix": "まとめて採用",
	"correct": "整理の修正を依頼", "takeBack": "要望の取り消し", "add": "要望の追加", "decline": "要望の見送り", "hurry": "案の作成を優先", "goOn": "実装の続行", "resume": "実装を依頼", "reorder": "優先順位の変更",
	"wish": "要望", "renew": "画面の更新を依頼", "guard": "脆弱性の検査を開始", "mend": "修正のマージを承認", "playback": "次に変えることの取り消し",
	"goal-adopt": "ゴールの採用", "goal-decline": "ゴールの変更案の見送り", "goal-done": "ゴールの達成", "goal-lack": "ゴールの足りない点", "goal-undo": "ゴールの判断の取り消し",
	"principle-add": "原則の追加", "principle-decline": "原則の見送り", "principle-end": "原則の使用の終了", "principle-all": "原則の追加",
}

func (x *Event) id() string { return fmt.Sprintf("%d-%s", x.At, x.Kind) }

// sum stands for a text. It is no secret: it only tells two contents apart.
func sum(b []byte) string {
	h := uint64(0xcbf29ce484222325)
	for _, c := range b {
		h = (h ^ uint64(c)) * 0x100000001b3
	}
	return strconv.FormatUint(h, 36)
}

// loose are the fields that change without an operation: when somebody looked,
// what the six say and feel, what was used, and the time of the work.
var loose = map[string][]string{
	"items": {"seen", "lines", "felt", "given", "watched", "usage"}, "answers": {"seen"}, "wishes": {"seen"}, "mixes": {"seen"}, "product": {"seen"}, "goals": {"seen"},
	"doing": {"beat", "until", "at", "lines", "felt", "given", "watched", "roles"},
}

// covered tells whether an operation on this document leaves an event. What the
// page or the widget keeps for itself is no work on the backlog.
func covered(path string) bool {
	kind, id, _ := strings.Cut(path, "/")
	switch kind {
	case "items", "plans", "answers", "runs", "mixes", "order", "goals", "wishes", "doing":
		return true
	case "product":
		return slices.Contains([]string{"principles", "security", "update", "playback", "structure", "harness", "scenes"}, id)
	}
	return false
}

// firm is the part of a document that only an operation changes. Nothing and a
// field that is not there are the same.
func firm(path string, d Doc) Doc {
	kind, _, _ := strings.Cut(path, "/")
	if d == nil {
		return nil
	}
	// Numbers are the same however they were read.
	same, err := plainDoc(d)
	if err != nil {
		return d
	}
	n, _ := dense(map[string]any(same)).(map[string]any)
	for _, k := range loose[kind] {
		delete(n, k)
	}
	return n
}

func dense(v any) any {
	switch v := v.(type) {
	case Doc:
		return dense(map[string]any(v))
	case map[string]any:
		n := map[string]any{}
		for k, x := range v {
			if x != nil {
				n[k] = dense(x)
			}
		}
		return n
	case []any:
		n := make([]any, len(v))
		for i, x := range v {
			n[i] = dense(x)
		}
		return n
	}
	return v
}

// MarkOf stands for the content of a document, "" where there is none.
func MarkOf(path string, d Doc) string {
	if d == nil {
		return ""
	}
	b, err := json.Marshal(firm(path, d))
	if err != nil {
		return ""
	}
	return sum(b)
}

// seenMark is the mark of a goal as it was up to 0.63.1, when the time somebody
// looked still counted. The events of then keep it.
func seenMark(path string, d Doc) string {
	if d == nil || !strings.HasPrefix(path, "goals/") {
		return MarkOf(path, d)
	}
	b, err := json.Marshal(firm("", d))
	if err != nil {
		return ""
	}
	return sum(b)
}

// plainDoc is any value as the database keeps it.
func plainDoc(v any) (Doc, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	d := Doc{}
	return d, json.Unmarshal(b, &d)
}

// laid is a document after fields were written to it, as the database does it:
// what is an object in both grows together, everything else is replaced.
func laid(old, with map[string]any) map[string]any {
	d := map[string]any{}
	maps.Copy(d, old)
	for k, v := range with {
		in, is := v.(map[string]any)
		if gone, _ := in["__delete__"].(bool); gone {
			delete(d, k)
			continue
		}
		if was, both := d[k].(map[string]any); is && both {
			v = laid(was, in)
		}
		d[k] = v
	}
	return d
}

// drawn are the fields that hold a picture or what only belongs to one.
var drawn = []string{"picture", "change", "view", "photo", "shot", "html", "points"}

const briefly = 80

// inShort is a value in a few words: of a list how many there are, and their names.
func inShort(v any) any {
	switch v := v.(type) {
	case string:
		return cut(v, briefly)
	case []any:
		l := []string{}
		for _, x := range v {
			if s, is := inShort(x).(string); is && s != "" {
				l = append(l, s)
			}
		}
		return cut(strings.TrimSuffix(fmt.Sprintf("%d件：%s", len(v), strings.Join(l, "、")), "："), briefly)
	case map[string]any:
		for _, k := range []string{"name", "title", "text", "said", "say", "id", "wish"} {
			if s, _ := v[k].(string); s != "" {
				return cut(s, briefly)
			}
		}
		l := []string{}
		for _, k := range slices.Sorted(maps.Keys(v)) {
			if s := fmt.Sprint(inShort(v[k])); !slices.Contains(drawn, k) && v[k] != nil && s != "" {
				l = append(l, k+" "+s)
			}
		}
		return cut(strings.Join(l, "、"), briefly)
	}
	return v
}

// beside is a value next to the other one: of two lists only what differs is told.
func beside(v, other any) any {
	l, is := v.([]any)
	o, both := other.([]any)
	if !is || !both {
		return inShort(v)
	}
	out := []string{}
	for _, x := range l {
		b, _ := json.Marshal(x)
		if slices.ContainsFunc(o, func(y any) bool { c, _ := json.Marshal(y); return string(b) == string(c) }) {
			continue
		}
		s := fmt.Sprint(inShort(x))
		if m, is := x.(map[string]any); is {
			// The same thing with another content: the fields tell it.
			if n := slices.IndexFunc(o, func(y any) bool { _, is := y.(map[string]any); return is && fmt.Sprint(inShort(y)) == s }); n >= 0 {
				more := []string{}
				for _, f := range differ("", o[n].(map[string]any), m) {
					more = append(more, fmt.Sprint(f.Name, " ", f.Now))
				}
				s += "（" + strings.ReplaceAll(strings.Join(more, "、"), "<nil>", "なし") + "）"
			}
		}
		out = append(out, s)
	}
	return cut(strings.TrimSuffix(fmt.Sprintf("%d件：%s", len(l), strings.Join(out, "、")), "："), briefly)
}

// differ are the fields that are not the same in both.
func differ(path string, was, now Doc) (l []Field) {
	a, b := firm(path, was), firm(path, now)
	keys := maps.Clone(map[string]any(a))
	if keys == nil {
		keys = map[string]any{}
	}
	maps.Copy(keys, b)
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		x, _ := json.Marshal(a[k])
		y, _ := json.Marshal(b[k])
		if string(x) == string(y) {
			continue
		}
		f := Field{Name: k}
		// That a picture has changed is told, the picture itself is not kept.
		if !slices.Contains(drawn, k) {
			f.Was, f.Now = beside(a[k], b[k]), beside(b[k], a[k])
		}
		l = append(l, f)
	}
	return l
}

// about names the document of events that an operation belongs to.
func (x *Event) about() string {
	if x.Of != "" {
		return x.Of
	}
	return "backlog-" + time.UnixMilli(x.At).UTC().Format("2006-01")
}

// Touched are the documents that have to be read before an operation is written:
// those it changes, and those that hold the events.
func (x *Event) Touched(writes []Write) []string {
	l := []string{"events/" + x.about()}
	for _, r := range x.Also {
		l = append(l, "events/"+r.ID)
	}
	for _, w := range writes {
		if id, is := strings.CutPrefix(w.Path, "answers/"); is {
			l = append(l, "events/"+id)
		}
		l = append(l, w.Path)
	}
	slices.Sort(l)
	return slices.Compact(l)
}

// single makes one write of several on the same document.
func single(writes []Write) ([]Write, error) {
	out, at := []Write{}, map[string]int{}
	for _, w := range writes {
		if w.Op != "delete" {
			d, err := plainDoc(w.Data)
			if err != nil {
				return nil, err
			}
			w.Data = d
		} else {
			w.Data = nil
		}
		n, had := at[w.Path]
		if !had {
			at[w.Path] = len(out)
			out = append(out, w)
			continue
		}
		if o := out[n]; w.Op != "set" && w.Op != "delete" && o.Op != "delete" {
			out[n].Data = Doc(laid(o.Data.(Doc), w.Data.(Doc)))
			continue
		}
		if w.Op != "delete" {
			w.Op = "set"
		}
		out[n] = w
	}
	return out, nil
}

// Happened gives an operation its event: what it changes is taken from the
// documents as they are (was), by path. It returns nothing where Claude changed
// nothing that counts. known tells documents whose content no event explains.
func Happened(x Event, writes []Write, was map[string]Doc, known func(path, mark string) bool) (*Event, []Write, error) {
	writes, err := single(writes)
	if err != nil {
		return nil, nil, err
	}
	x.Changes = nil
	for _, w := range writes {
		if !covered(w.Path) {
			continue
		}
		old, now := was[w.Path], Doc(nil)
		switch w.Op {
		case "set":
			now = w.Data.(Doc)
		case "delete":
		default:
			now = laid(old, w.Data.(Doc))
		}
		c := Changed{Path: w.Path, From: MarkOf(w.Path, old), To: MarkOf(w.Path, now)}
		if c.From == c.To && (known == nil || known(c.Path, c.To)) {
			continue
		}
		c.Fields = differ(w.Path, old, now)
		// A work has an end, not a content that could be changed past it.
		if strings.HasPrefix(w.Path, "doing/") {
			c.From, c.To = "", ""
			if now == nil {
				c.Fields = nil
			}
		}
		x.Changes = append(x.Changes, c)
	}
	// A word that the work goes on is no event. That it begins again is one.
	if x.By == Claude && len(x.Changes) == 0 && x.Kind != "begin" {
		return nil, writes, nil
	}
	x.Mark = x.seal()
	return &x, writes, nil
}

func (x Event) seal() string {
	x.Mark = ""
	d, err := plainDoc(x)
	if err != nil {
		return ""
	}
	b, _ := json.Marshal(dense(map[string]any(d)))
	return sum(b)
}

// Kept adds to the writes of an operation those that keep its event, and the
// older history of the items it touches. With halves the writes are made one at
// a time: then the operation is noted first and ended last, in the same write
// that adds the event, so that it can be finished by whoever opens the page next.
func Kept(x Event, text string, writes []Write, was map[string]Doc, halves bool, known func(path, mark string) bool) ([]Write, error) {
	e, all, err := Happened(x, writes, was, known)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return all, nil
	}
	at, id := "events/"+e.about(), e.id()
	older := []Write{}
	first := map[string]Event{}
	for _, path := range e.Touched(writes) {
		of, is := strings.CutPrefix(path, "events/")
		if !is {
			continue
		}
		l, err := missing(was["answers/"+of], was[path])
		if err != nil {
			return nil, err
		}
		if path == at {
			first = l
		} else if len(l) > 0 {
			older = append(older, grown(path, was[path], Doc{"list": l}))
		}
	}
	// Two operations in the same moment are still two.
	for had := record(was[at], "list"); had[id] != nil || first[id].Kind != ""; {
		id += "-2"
	}
	if !halves {
		list := maps.Clone(first)
		list[id] = *e
		return append(append(all, older...), grown(at, was[at], Doc{"list": list})), nil
	}
	note := Doc{"list": first, "pending": Pending{id, text, *e, append(slices.Clone(older), all...)}}
	out := append([]Write{grown(at, was[at], note)}, older...)
	return append(append(out, all...), update(at, Doc{"list": map[string]Event{id: *e}, "pending": nil})), nil
}

func grown(path string, was Doc, d Doc) Write {
	if was == nil {
		return set(path, d)
	}
	return update(path, d)
}

func record(d Doc, k string) map[string]any { m, _ := d[k].(map[string]any); return m }

// missing are the events of the older history that its item has no events for yet.
func missing(answer, events Doc) (map[string]Event, error) {
	l := map[string]Event{}
	if answer == nil {
		return l, nil
	}
	st := &Status{}
	b, err := json.Marshal(answer)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, st); err != nil {
		return nil, err
	}
	had := record(events, "list")
	for id, x := range st.older() {
		if had[id] == nil {
			x.Mark = x.seal()
			l[id] = x
		}
	}
	return l, nil
}

// Begun are the first documents of events of a page that was used before there
// were any: the history of every item, and what each document holds now. n is how
// many events the history gives.
func Begun(docs map[string]Doc, t int64) (all map[string]Doc, n int, err error) {
	all, start := map[string]Doc{}, map[string]string{}
	for path, d := range docs {
		kind, id, _ := strings.Cut(path, "/")
		if !covered(path) || kind == "doing" {
			continue
		}
		start[path] = MarkOf(path, d)
		if kind != "answers" {
			continue
		}
		l, err := missing(d, nil)
		if err != nil {
			return nil, 0, err
		}
		if len(l) > 0 {
			all["events/"+id], n = Doc{"list": l}, n+len(l)
		}
	}
	all["events/"+(&Event{At: t}).about()] = Doc{"list": map[string]Event{}, "start": start}
	return all, n, nil
}

// older are the events that the history of before tells, by their ids.
func (st *Status) older() map[string]Event {
	l := map[string]Event{}
	// One that was stored before there was a history stands for itself.
	if st.Log == nil && st.Since == 0 && st.Answer != "" {
		x := Event{At: st.At, Kind: Adopted, By: Person, Plan: st.Answer, Reason: text(st.Reason)}
		l[x.id()] = x
	}
	for _, p := range st.Log {
		x := Event{At: p.At, Kind: kindOf(p.Said), By: Person, Said: p.Said, Reason: text(p.Reason)}
		if x.Kind == Adopted && p.At == st.At {
			x.Plan = st.Answer
		}
		key := x.id()
		for l[key].Kind != "" {
			key += "-2"
		}
		l[key] = x
	}
	return l
}

// Unfinished are the writes that are left of an operation that stopped halfway,
// with its event at the end. A document that somebody changed since stays as it is.
func Unfinished(of string, p Pending, now map[string]Doc) []Write {
	l := []Write{}
	for _, w := range p.Writes {
		n := slices.IndexFunc(p.Event.Changes, func(c Changed) bool { return c.Path == w.Path })
		switch kind, _, _ := strings.Cut(w.Path, "/"); kind {
		case "doing":
			// What somebody began since stays.
			switch old := now[w.Path]; {
			case old == nil:
				// Without the document it was never written, or it has ended since.
				if w.Op != "delete" && p.Event.stillHolds(strings.TrimPrefix(w.Path, kind+"/"), now) {
					l = append(l, w)
				}
			case w.Op == "delete" || !later(old, w):
				l = append(l, w)
			}
			continue
		case "events":
			// The history of before is only added to, however often.
			if w.Op = "update"; now[w.Path] == nil {
				w.Op = "set"
			}
			l = append(l, w)
			continue
		}
		old := now[w.Path]
		switch {
		case n >= 0:
			if MarkOf(w.Path, old) == p.Event.Changes[n].From {
				l = append(l, w)
			}
		case !covered(w.Path) || harmless(w, old):
			l = append(l, w)
		}
	}
	return append(l, update("events/"+of, Doc{"list": map[string]Event{p.ID: p.Event}, "pending": nil}))
}

// stillHolds tells that nobody changed the status of an item since this event
// changed it, or was about to.
func (x Event) stillHolds(id string, now map[string]Doc) bool {
	path := "answers/" + id
	n := slices.IndexFunc(x.Changes, func(c Changed) bool { return c.Path == path })
	if n < 0 {
		return false
	}
	is := MarkOf(path, now[path])
	return is == x.Changes[n].From || is == x.Changes[n].To
}

// later tells that a work began after the one of this write.
func later(old Doc, w Write) bool {
	d, err := plainDoc(w.Data)
	if err != nil || old == nil {
		return false
	}
	was, _ := old["at"].(float64)
	is, _ := d["at"].(float64)
	return was > is
}

// harmless tells whether a write leaves what counts in a document as it is now:
// the event says nothing of it, so it may not undo what somebody else did since.
func harmless(w Write, old Doc) bool {
	if old == nil {
		return false
	}
	d, err := plainDoc(w.Data)
	if err != nil || w.Op == "delete" {
		return false
	}
	if w.Op != "set" {
		d = laid(old, d)
	}
	return MarkOf(w.Path, d) == MarkOf(w.Path, old)
}

// Explained tells whether the events account for a document as it is now.
func Explained(events map[string]*Events) func(path, mark string) bool {
	type trail struct {
		from, to map[string]bool
		last     string
		at       int64
		any      bool
	}
	all := map[string]*trail{}
	of := func(path string) *trail {
		if all[path] == nil {
			all[path] = &trail{from: map[string]bool{}, to: map[string]bool{}}
		}
		return all[path]
	}
	for _, d := range events {
		if d == nil {
			continue
		}
		for path, mark := range d.Start {
			t := of(path)
			t.to[mark], t.any = true, true
			if t.at == 0 {
				t.last = mark
			}
		}
		for _, x := range d.List {
			for _, c := range x.Changes {
				if strings.HasPrefix(c.Path, "doing/") {
					continue
				}
				t := of(c.Path)
				t.any, t.to[c.To] = true, true
				if c.From != c.To {
					t.from[c.From] = true
				}
				if x.At >= t.at {
					t.at, t.last = x.At, c.To
				}
			}
		}
	}
	return func(path, mark string) bool {
		t := all[path]
		// The clocks of two devices differ: what no other event started from is the newest, too.
		return t == nil || !t.any || mark == t.last || t.to[mark] && !t.from[mark]
	}
}

// followed are all documents that events tell of.
func followed(events map[string]*Events) map[string]bool {
	l := map[string]bool{}
	for _, d := range events {
		if d == nil {
			continue
		}
		for path := range d.Start {
			l[path] = true
		}
		for _, x := range d.List {
			for _, c := range x.Changes {
				if !strings.HasPrefix(c.Path, "doing/") {
					l[c.Path] = true
				}
			}
		}
	}
	return l
}

// Bypassed names the documents that were changed without an operation, and the
// events that were changed at all. read tells which collections are known here.
func Bypassed(events map[string]*Events, docs map[string]Doc, read func(path string) bool) (l []string) {
	known, open := Explained(events), map[string]bool{}
	for of, d := range events {
		if d == nil {
			continue
		}
		if d.Pending != nil {
			for _, w := range d.Pending.Writes {
				open[w.Path] = true
			}
		}
		for id, x := range d.List {
			if x.Mark != "" && x.Mark != x.seal() {
				l = append(l, "events/"+of+" の "+id)
			}
		}
	}
	for path := range followed(events) {
		if read(path) && !open[path] && !known(path, MarkOf(path, docs[path])) && !known(path, seenMark(path, docs[path])) {
			l = append(l, path)
		}
	}
	slices.Sort(l)
	return l
}

// Moment is an event as it concerns one item, in the words of the person.
type Moment struct {
	ID     string `json:"id"`
	At     int64  `json:"at"`
	Kind   string `json:"kind"`
	By     string `json:"by"`
	Via    string `json:"via,omitempty"`
	Name   string `json:"name"`
	Plan   string `json:"plan,omitempty"`
	Said   string `json:"said,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// History is what happened to an item, the oldest first: its events, those of
// other items that decided something for it, and the history of before.
func (s *State) History(id string) []Moment {
	l := []Moment{}
	seen := map[string]bool{}
	if d := s.Events[id]; d != nil {
		for key, x := range d.List {
			seen[key] = true
			l = append(l, s.moment(key, x))
		}
	}
	for _, r := range s.related()[id] {
		l = append(l, r)
	}
	if st := s.Sent[id]; st != nil {
		for key, x := range st.older() {
			if !seen[key] {
				l = append(l, s.moment(key, x))
			}
		}
	}
	for n, m := range l {
		if p := s.plan(id, m.Plan); m.Kind == Adopted && m.Said == "" && p != nil {
			l[n].Said = p.Said
		}
	}
	slices.SortFunc(l, func(a, b Moment) int {
		if a.At != b.At {
			return int(max(-1, min(1, a.At-b.At)))
		}
		return strings.Compare(a.ID, b.ID)
	})
	return l
}

func (s *State) related() map[string][]Moment {
	if s.beside == nil {
		s.beside = map[string][]Moment{}
		for _, d := range s.Events {
			if d == nil {
				continue
			}
			for key, x := range d.List {
				for _, r := range x.Also {
					m := s.moment(key, Event{At: x.At, Kind: r.Kind, By: x.By, Via: x.Via, Plan: r.Plan, Said: r.Said})
					if r.Kind == Voided {
						m.Said = "「" + s.title(x.Of) + "」の採用により無効"
					}
					s.beside[r.ID] = append(s.beside[r.ID], m)
				}
			}
		}
	}
	return s.beside
}

func (s *State) moment(key string, x Event) Moment {
	// What the name says already is not said again.
	if x.Said == x.name() {
		x.Said = ""
	}
	return Moment{ID: key, At: x.At, Kind: x.Kind, By: x.By, Via: x.Via, Name: x.name(), Plan: x.Plan, Said: x.Said, Reason: x.Reason}
}

// name tells an event in the words of the person.
func (x Event) name() string {
	if x.By != Claude {
		if n := wording[x.Kind]; n != "" {
			return n
		}
		return "更新"
	}
	wrote := func(kind string) bool {
		return slices.ContainsFunc(x.Changes, func(c Changed) bool { return strings.HasPrefix(c.Path, kind+"/") })
	}
	switch x.Kind {
	case "begin", "next":
		return x.Step + "を開始"
	case "beat":
		return "作業を再開"
	case "wait":
		if x.Step != "" {
			return x.Step + "待ち"
		}
		return "操作を依頼：" + x.Said
	case "finish":
		return "受け入れを依頼"
	case "end":
		return "作業を終了"
	case "compare":
		return "重複と矛盾を照合"
	case "propose":
		return "アイテムを追加"
	}
	switch {
	case len(x.Failed) > 0:
		return "条件「" + strings.Join(x.Failed, "」「") + "」の検証に失敗"
	case wrote("runs"):
		return "検証結果を保存"
	case wrote("plans"):
		return "案を保存"
	case wrote("items"):
		return "アイテムを更新"
	}
	return "データを更新"
}

// last is the newest of these kinds since a time.
func (s *State) last(id string, since int64, kinds ...string) *Moment {
	for _, m := range slices.Backward(s.History(id)) {
		if m.At >= since && slices.Contains(kinds, m.Kind) {
			return &m
		}
	}
	return nil
}

// Returns are the times the person sent the result of an item back.
func (s *State) Returns(id string) (l []Moment) {
	for _, m := range s.History(id) {
		if m.Kind == SentBack {
			l = append(l, m)
		}
	}
	return l
}

// event tells of a press. What it did to other items is read from its writes.
func (p Press) event(s *State, writes []Write) Event {
	x := Event{At: p.T, Kind: p.Do, By: Person, Via: p.Via, Reason: trim(p.Text)}
	switch p.Do {
	case "step", "triage":
		x.Kind = p.What
	case "mix":
		if x.Kind = p.What; p.What == "undo" {
			x.Kind = "unmix"
		}
	case "goal", "principle":
		x.Kind = p.Do + "-" + p.What
	case "resume", "correct":
		x.Said, x.Reason = x.Reason, ""
	}
	switch {
	case p.Do == "mix" || p.Do == "adoptMix":
		if m := s.mix(p.ID); m != nil {
			x.Of = m.Into
			if x.Of == "" && len(m.IDs) > 0 {
				x.Of = m.IDs[0]
			}
		}
	case s.find(p.ID) != nil || s.wish(p.ID) != nil || p.Do == "goal":
		x.Of = p.ID
	}
	for _, w := range writes {
		kind, id, _ := strings.Cut(w.Path, "/")
		d, err := plainDoc(w.Data)
		if err != nil {
			continue
		}
		r := Related{ID: id}
		state, _ := d["state"].(string)
		merged, writes := d["merged"]
		switch {
		case kind == "answers" && state == "working" && str(d, "answer") != "" && (p.Do == "adopt" || p.Do == "adoptMix"):
			r.Kind, r.Plan = Adopted, str(d, "answer")
			if p := s.plan(id, r.Plan); p != nil {
				r.Said = p.Said
			}
			if id == x.Of {
				x.Kind, x.Plan, x.Said = Adopted, r.Plan, r.Said
			}
		case kind == "answers" && state == "void":
			r.Kind = Voided
		case kind == "answers" && state == "open":
			r.Kind = Reopened
		case kind == "items" && writes && merged == nil:
			r.Kind = "parted"
		case kind == "items" && writes:
			r.Kind = "merged"
			if m, _ := merged.(map[string]any); str(m, "kind") == "out" {
				r.Kind = "out"
			}
		}
		if r.Kind != "" && id != x.Of {
			x.Also = append(x.Also, r)
		}
	}
	// What is only put together is decided for every one of them.
	if p.Do == "mix" && len(x.Also) == 0 {
		if m := s.mix(p.ID); m != nil {
			for _, id := range m.IDs {
				if id != x.Of {
					x.Also = append(x.Also, Related{ID: id, Kind: x.Kind})
				}
			}
		}
	}
	return x
}

// event tells of an operation of Claude's.
func (o Operation) event(writes []Write) Event {
	x := Event{At: o.T, Kind: o.Do, By: Claude, Of: o.ID}
	if o.Do == "wait" && o.Minutes == 0 && o.Count == 0 && len(o.After) == 0 {
		x.Said = trim(o.Text)
	}
	for _, w := range writes {
		now, is := w.Data.(Work)
		is = is && w.Path == "doing/"+o.ID
		switch {
		case !is:
		// It is asked nothing of the person: the history tells what the work waits for.
		case now.Wait != nil && (now.Wait.Until > 0 || now.Wait.open()):
			x.Step = now.Wait.Text
			if now.Wait.Count > 0 {
				x.Step = fmt.Sprintf("%d件の完了", now.Wait.Count)
			} else if len(now.Wait.After) > 0 {
				x.Step = "ほかのアイテムの完了"
			}
		case o.Do != "wait" && now.Step < len(now.Steps):
			x.Step = now.Steps[now.Step]
		}
	}
	return x
}
