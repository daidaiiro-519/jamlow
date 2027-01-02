package rules

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// What came back about a delivered item is read from what is stored anyway: the
// wishes sent from it and what the person undid after the acceptance.
const (
	// OfEcho is added to the word of Live by the rules alone, never by Claude.
	OfEcho = "echo"
	// heard is for how long after the acceptance somebody listens, and shownOf
	// how many items are told of.
	heard   = 7 * day
	shownOf = 3
	// Unheard is what is told where nothing came back: that is no proof of anything.
	Unheard = "反応の記録がまだない"
)

// Echo is what came back about one delivered item.
type Echo struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Wishes []string `json:"wishes,omitempty" jsonschema:"ids of the wishes that the person sent from it after the acceptance"`
	Said   []string `json:"said,omitempty" jsonschema:"what came back, in the words of the person. Without it nothing came back yet: never say then that the aim was reached"`
	at     int64
}

// Echoes are those of the last days, the ones with something to tell first.
type Echoes struct {
	List []Echo `json:"list"`
	Rest int    `json:"rest,omitempty" jsonschema:"how many more delivered items there are: tell only the number"`
	// Loose are wishes sent since that name no item.
	Loose []string `json:"loose,omitempty" jsonschema:"wishes that came meanwhile and name no item: where one is about something delivered, tell it as it is, without naming an item"`
}

// echoes are what came back since the last look back, within a week after an
// acceptance, and which of the items looked back at now have nothing yet. What
// was told before is not told again, nor as if nothing had come.
func (s *State) echoes(d *Due, t int64) *Echoes {
	since, x, back := t-heard, &Echoes{}, s.reactions()
	if s.Playback != nil {
		since = s.Playback.At
	}
	for _, e := range s.Entries {
		at := s.delivered(e)
		if len(at) == 0 {
			continue
		}
		o, any := Echo{ID: e.ID, Title: s.title(e.ID)}, false
		add := func(when int64, said string) bool {
			if when > t || !slices.ContainsFunc(at, func(a int64) bool { return when > a && when <= a+heard }) {
				return false
			}
			if any = true; when <= since {
				return false
			}
			o.at, o.Said = max(o.at, when), append(o.Said, cut(said, looks))
			return true
		}
		for _, w := range s.Wishes {
			if (w.Of == e.ID || slices.Contains(back[e.ID], w.ID)) && w.Off == 0 && add(w.At, first(w.Said, w.Name)) {
				o.Wishes = append(o.Wishes, w.ID)
			}
		}
		for _, m := range s.History(e.ID) {
			// A result sent back belongs to what was made since, not to what was delivered.
			if m.Kind == Reopened {
				add(m.At, first(m.Reason, m.Name))
			}
		}
		if len(o.Said) > 0 || !any && slices.Contains(d.Items, e.ID) {
			x.List = append(x.List, o)
		}
	}
	slices.SortStableFunc(x.List, func(a, b Echo) int { return int(b.at/1000 - a.at/1000) })
	if n := len(x.List) - shownOf; n > 0 {
		x.List, x.Rest = x.List[:shownOf], n
	}
	told := map[string]bool{}
	for _, l := range back {
		for _, w := range l {
			told[w] = true
		}
	}
	for _, w := range s.Wishes {
		if s.find(w.Of) == nil && !told[w.ID] && w.Off == 0 && w.At > max(d.from, since) {
			x.Loose = append(x.Loose, w.ID)
		}
	}
	return x
}

// reactions are, for each delivered item, the wishes that another item was made
// from because its aim was not reached. Such a wish names the new item, so that
// only the aim of its plan tells what it came back to.
func (s *State) reactions() map[string][]string {
	l := map[string][]string{}
	for _, e := range s.Entries {
		w := s.Words[e.ID]
		if w == nil || w.Aim == nil || e.Merged != nil && e.Merged.Kind == "out" {
			continue
		}
		for _, b := range w.Aim.Before {
			if b.Lacks != "" {
				l[b.Item] = append(l[b.Item], b.From...)
			}
		}
	}
	return l
}

// Delivered is when the person last accepted an item, 0 where they never did.
func (s *State) Delivered(id string) int64 {
	if e := s.find(id); e != nil {
		if l := s.delivered(e); len(l) > 0 {
			return slices.Max(l)
		}
	}
	return 0
}

// delivered is each time the person accepted an item, also where it was taken
// up again since. An older version kept only the last time.
func (s *State) delivered(e *Entry) (l []int64) {
	if e.Merged != nil {
		return nil
	}
	for _, m := range s.History(e.ID) {
		if m.Kind == Accepted {
			l = append(l, m.At)
		}
	}
	if st := s.Sent[e.ID]; len(l) == 0 && st != nil && st.State == "done" {
		l = append(l, st.DoneAt)
	}
	return l
}

// refs are what the word of Live rests on besides, so that no item without an
// echo can be left out or told as a success. They take what the words of the six
// leave of the letters: a name is shortened sooner than a look back refused.
func (x *Echoes) refs(room int) (l []Ref) {
	for most := 16; most >= 4; most -= 2 {
		if l = x.within(most); lettersOf(l) <= room {
			break
		}
	}
	return l
}

func (x *Echoes) within(most int) (l []Ref) {
	for n, o := range x.List {
		label := "届けた後：" + cut(o.Title, most) + "（" + Unheard + "）"
		if len(o.Said) > 0 {
			label = fmt.Sprintf("届けた後：%s（反応%d件「%s」）", cut(o.Title, most), len(o.Said), cut(strings.TrimSpace(o.Said[len(o.Said)-1]), most))
		}
		if n == len(x.List)-1 && x.Rest > 0 {
			label += fmt.Sprintf("。ほか%d件", x.Rest)
		}
		l = append(l, Ref{Kind: OfEcho, ID: o.ID, Label: label})
	}
	return l
}

func lettersOf(l []Ref) (n int) {
	for _, r := range l {
		n += utf8.RuneCountInString(r.Label)
	}
	return n
}
