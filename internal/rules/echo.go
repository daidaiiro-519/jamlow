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

// echoes are what came back since the last look back about what was delivered
// within a week, and which of the items looked back at now have nothing yet.
func (s *State) echoes(d *Due, t int64) *Echoes {
	since, x := int64(0), &Echoes{}
	if s.Playback != nil {
		since = s.Playback.At
	}
	for _, e := range s.Entries {
		at := s.delivered(e)
		if at == 0 || at < t-heard || at > t {
			continue
		}
		o := Echo{ID: e.ID, Title: s.title(e.ID)}
		add := func(when int64, said string) {
			o.at, o.Said = max(o.at, when), append(o.Said, cut(said, looks))
		}
		for _, w := range s.Wishes {
			if w.Of == e.ID && w.Off == 0 && w.At > max(at, since) {
				o.Wishes = append(o.Wishes, w.ID)
				add(w.At, first(w.Said, w.Name))
			}
		}
		for _, m := range s.History(e.ID) {
			if (m.Kind == SentBack || m.Kind == Reopened) && m.At > max(at, since) {
				add(m.At, first(m.Reason, m.Name))
			}
		}
		if len(o.Said) > 0 || slices.Contains(d.Items, e.ID) {
			x.List = append(x.List, o)
		}
	}
	slices.SortStableFunc(x.List, func(a, b Echo) int { return int(b.at/1000 - a.at/1000) })
	if n := len(x.List) - shownOf; n > 0 {
		x.List, x.Rest = x.List[:shownOf], n
	}
	for _, w := range s.Wishes {
		if s.find(w.Of) == nil && w.Off == 0 && w.At > max(d.from, since) {
			x.Loose = append(x.Loose, w.ID)
		}
	}
	return x
}

// delivered is when the person accepted an item last, also where it was taken
// up again since; 0 where it never was.
func (s *State) delivered(e *Entry) int64 {
	if e.Merged != nil {
		return 0
	}
	for _, m := range slices.Backward(s.History(e.ID)) {
		if m.Kind == Accepted {
			return m.At
		}
	}
	if st := s.Sent[e.ID]; st != nil && st.State == "done" {
		return st.DoneAt
	}
	return 0
}

// refs are what the word of Live rests on besides, so that no item without an
// echo can be left out or told as a success.
func (x *Echoes) refs() (l []Ref) {
	for n, o := range x.List {
		label := "届けた後：" + cut(o.Title, 16) + "（" + Unheard + "）"
		if len(o.Said) > 0 {
			label = fmt.Sprintf("届けた後：%s（反応%d件「%s」）", cut(o.Title, 16), len(o.Said), cut(strings.TrimSpace(o.Said[len(o.Said)-1]), 16))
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
