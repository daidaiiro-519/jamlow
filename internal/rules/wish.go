package rules

import (
	"slices"
	"strings"
)

// Outcome is what became of a wish, as one value. It is made by outcome alone;
// home, the list of wishes and Claude's tools read it. A wish without an item
// has nothing to accept, so that it never waits for that.
type Outcome struct {
	// Kind is what it is, State that in words. One with items that are not all finished has the state of the first of them.
	Kind  string `json:"kind"`
	State string `json:"state"`
	// Over tells that nothing more comes of it, Yours that the person has to do something, Accept that it is to accept the result.
	Over   bool `json:"over,omitempty"`
	Yours  bool `json:"yours,omitempty"`
	Accept bool `json:"accept,omitempty"`
	// Items are those made from it. Turn is the one that stands for it.
	Items []string `json:"items,omitempty"`
	Turn  string   `json:"turn,omitempty"`
}

// What can become of a wish.
const (
	Met       = "met"
	Declined  = "declined"
	Withdrawn = "withdrawn"
	Undecided = "undecided"
	InItem    = "item"
	Handled   = "handled"
	Unsorted  = "unsorted"
)

// outcome is what became of a wish. items are the situations of all items at that moment.
func (s *State) outcome(w *Wish, items map[string]Situation, now int64) Outcome {
	o, live := Outcome{}, []string{}
	gone := func(id string) bool { st := items[id].Stage; return st == Out || st == Replaced }
	for _, e := range s.Entries {
		if slices.ContainsFunc(e.From, func(f Origin) bool { return f.Wish == w.ID }) {
			if o.Items = append(o.Items, e.ID); !gone(e.ID) {
				live = append(live, e.ID)
			}
		}
	}
	// An item that was taken into another one says nothing more about the wish, unless it is all there is.
	if len(live) > 0 {
		o.Items = live
	}
	left := slices.DeleteFunc(slices.Clone(o.Items), func(id string) bool { return items[id].Stage == Finished })
	if len(left) > 0 {
		o.Turn = left[max(0, slices.IndexFunc(left, func(id string) bool { return items[id].Act == Yours }))]
	} else if len(o.Items) > 0 {
		o.Turn = o.Items[0]
	}
	is := func(kind, state string) Outcome {
		o.Kind, o.State = kind, state
		o.Over = kind == Met || kind == Declined || kind == Withdrawn || kind == InItem && gone(o.Turn)
		return o
	}
	own, begun, on := s.handling(w, now)
	if s.find(w.Of) != nil {
		// What goes on with a wish about an item is told there.
		begun, on = nil, false
	}
	switch {
	case w.Off > 0:
		return is(Withdrawn, "取り下げ")
	case w.Done:
		return is(Met, "完了")
	case len(left) > 0:
		x := items[o.Turn]
		o.Yours = x.Act == Yours
		o.Accept = o.Yours && x.Stage == Checking
		return is(InItem, x.Named(x.Act))
	case w.Issue != nil && w.Issue.What == "" && len(o.Items) == 0:
		// What somebody sent on GitHub waits for the person's decision first.
		o.Yours = true
		return is(Undecided, "判断待ち")
	case w.Issue != nil && w.Issue.What != "add" && len(o.Items) == 0:
		return is(Declined, "対応なし")
	case begun != nil:
		o.Yours = own.Act == Yours
		return is(Handled, own.Named(own.Act))
	case len(o.Items) > 0 || w.Note != "" || w.Answered > 0:
		return is(Met, "完了")
	case on:
		return is(Handled, own.Named(own.Act))
	}
	return is(Unsorted, "整理中")
}

// waiting are the wishes about an item that nobody has answered yet.
func (s *State) waiting(id string) []*Wish {
	l := []*Wish{}
	for _, w := range s.Wishes {
		if w.Of == id && !w.Done && w.Answered == 0 && w.Off == 0 {
			l = append(l, w)
		}
	}
	return l
}

// Waiting are the wishes that hold up an item, in the words of the person.
func (s *State) Waiting(id string) string {
	l := []string{}
	for _, w := range s.waiting(id) {
		l = append(l, "「"+cut(strings.TrimSpace(w.Said), 40)+"」（"+w.ID+"）")
	}
	return strings.Join(l, "、")
}

// TakeBack withdraws every wish that holds up an item, which then stands where
// it stood before they were sent.
func (s *State) TakeBack(id string, t int64) Command {
	l := s.waiting(id)
	if len(l) == 0 {
		return no("対応中の要望はありません。")
	}
	c := Command{Text: "「" + s.title(id) + "」への要望を取り消します。"}
	for _, w := range l {
		c.Text += "\n要望：" + w.Said
		c.Writes = append(c.Writes, update("wishes/"+w.ID, Doc{"off": t}))
	}
	return c
}
