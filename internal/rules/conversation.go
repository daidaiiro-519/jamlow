package rules

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

// Conversation is what the six said about a work, the oldest first. It is one
// value with its rules: a talk begins with what the work has shown and the data
// that proves it, and what is forgotten first is decided here. The stage, the
// widget and the look back only read it. What the person said is never in it:
// the page takes that word for word from where it is stored.
type Conversation []Line

// Line is one thing that one of the six says. One with data tells what happened
// and begins a talk; those without answer it. A line of an older version has none.
type Line struct {
	Who  string `json:"who" jsonschema:"who says it: dig (要望の確認), jam (案の作成), mix (案の比較), flow (実装), live (検証) or tune (振り返り)"`
	To   string `json:"to,omitempty" jsonschema:"to which of the six; left out where it is said to the person"`
	Say  string `json:"say" jsonschema:"at most 30 letters, in the manner of who says it: the first line names what it is about and what became of it, so that one understands it alone; an answer says what was done"`
	Look string `json:"look,omitempty" jsonschema:"sad for an answer where it is not known yet; a failure is sad by itself; joy only where all is done"`
	Kind string `json:"kind,omitempty" jsonschema:"needed in the first line: good (良かった、決めた), bad (だめだった) or see (気づいた)"`
	Data *Ref   `json:"data,omitempty" jsonschema:"needed in the first line: what proves it. Without it nothing is kept"`
	// Pass hands it over to the work on other items.
	Pass *Pass `json:"pass,omitempty" jsonschema:"hands the line over to the work on other items, where it arrives once as passed: as soon as a part is decided that another one uses, and whenever it changes. Needs no data"`
	At   int64 `json:"at,omitempty" jsonschema:"leave out"`
}

// begins tells that the line begins a talk: it tells what happened, or hands something over.
func (x Line) begins() bool { return x.Data != nil || x.Pass != nil }

// What is kept of a conversation, how much is said at once and how long a line
// and the words of a check are.
const (
	remembered = 24
	atOnce     = 3
	letters    = 30
	seen       = 60
)

var six = []string{"dig", "jam", "mix", "flow", "live", "tune"}

// spoken tells what is wrong with the lines said in the work on id, or gives them their time.
func (s *State) spoken(id string, l []Line, t int64) (Conversation, string) {
	if len(l) > atOnce {
		return nil, "セリフ（talk）は、1回に3つまでです。"
	}
	out := Conversation{}
	for n, x := range l {
		x.Say, x.At = trim(x.Say), t+int64(n)
		switch {
		case !slices.Contains(six, x.Who) || x.To != "" && !slices.Contains(six, x.To) || x.To == x.Who:
			return nil, "セリフの who と to は、dig、jam、mix、flow、live、tune から、別の2体を指定してください。"
		case x.Say == "" || utf8.RuneCountInString(x.Say) > letters:
			return nil, fmt.Sprintf("セリフは、1〜%d文字で書いてください：「%s」", letters, x.Say)
		case x.Look != "" && x.Look != "sad" && x.Look != "joy":
			return nil, "セリフの look は、sad か joy だけです。"
		case n == 0 && !x.begins():
			return nil, "根拠のデータがない会話は、保存できません。最初のセリフの data に、" + proofs + "のどれかを指定してください。起きたことがなければ、talk を省略してください。"
		case x.Data == nil && x.Kind != "" && x.Pass == nil:
			return nil, "kind は、根拠のデータ（data）があるセリフだけに書いてください：「" + x.Say + "」"
		}
		if x.Pass != nil {
			if x.Data == nil {
				// What is handed over needs no proof, and its own kind tells what it is.
				x.Kind = ""
			}
			p := *x.Pass
			if p.Note = trim(p.Note); p.wrong(s, id) != "" {
				return nil, p.wrong(s, id)
			}
			x.Pass = &p
		}
		if x.Data != nil {
			if why := sorted(x.Kind); why != "" {
				return nil, why
			}
			r := *x.Data
			if r.Kind == OfCheck {
				r.ID, r.Label = id, trim(r.Label)
			} else {
				r.Label = ""
			}
			if _, why := s.label(r, x.Kind == "bad"); why != "" {
				return nil, why
			}
			if x.Data = &r; x.Kind == "bad" {
				x.Look = "sad"
			}
		}
		out = append(out, x)
	}
	return out, ""
}

// and adds what was said later. Where there is too much, the answers go first
// and the failures last, each from the oldest: what happened has to be there
// for the look back. What was just said always stays, or nobody would see it.
func (c Conversation) and(more Conversation) Conversation {
	return append(c.within(remembered-len(more)), more...)
}

// within is what stays of it where there is room for so many.
func (c Conversation) within(most int) Conversation {
	return shortened(c, most,
		func(x Line) bool { return !x.begins() },
		// Whoever it was handed to may not have read it yet.
		func(x Line) bool { return x.Kind != "bad" && x.Pass == nil },
		func(x Line) bool { return x.Pass == nil },
		func(x Line) bool { return x.Pass == nil || x.Pass.Kind != ToRedo })
}

// shortened leaves at most so many: first those that the first rule lets go,
// then those of the next, and the rest from the oldest.
func shortened[T any](l []T, most int, goes ...func(T) bool) []T {
	l = slices.Clone(l)
	for _, g := range append(goes, func(T) bool { return true }) {
		for len(l) > most {
			n := slices.IndexFunc(l, g)
			if n < 0 {
				break
			}
			l = slices.Delete(l, n, n+1)
		}
	}
	return l
}

// proven are the lines that tell what happened, with the answers left out.
func (c Conversation) proven() (l Conversation) {
	for _, x := range c {
		if x.Data != nil {
			l = append(l, x)
		}
	}
	return l
}

// last is what a glance shows: what happened last, and the last answer that
// another one gave to it.
func (c Conversation) last() []Line {
	n := len(c) - 1
	for n >= 0 && !c[n].begins() {
		n--
	}
	if n < 0 {
		return slices.Clone(c[max(0, len(c)-2):])
	}
	for k := len(c) - 1; k > n; k-- {
		if c[k].Who != c[n].Who {
			return []Line{c[n], c[k]}
		}
	}
	return []Line{c[n]}
}

// Heard is everything that was said about an item, the oldest first. What an
// older version kept apart as felt stands in it as what it was: something that
// happened, with its data.
func (e *Entry) Heard() Conversation {
	c := slices.Clone(e.Lines)
	for _, f := range e.Felt {
		c = append(c, Line{Who: f.Who, Say: f.Say, Kind: f.Kind, Data: &f.Data, At: f.At})
	}
	slices.SortStableFunc(c, func(a, b Line) int { return int(a.At/1000 - b.At/1000) })
	return c
}
