package rules

import (
	"fmt"
	"slices"
	"strings"
)

// Start tells when the work on an adopted item can begin. With neither On nor
// Ask it can begin at once, since At.
type Start struct {
	// On are the items whose completion it waits for. Without them nothing is missing but the work itself.
	On []string `json:"on,omitempty"`
	// Ask is what only the person can decide: nothing else lets it begin.
	Ask string `json:"ask,omitempty"`
	// Line says what it waits for.
	Line string `json:"line,omitempty"`
	At   int64  `json:"at"`
}

// Ready tells that nothing is waited for any more.
func (b Start) Ready() bool { return len(b.On) == 0 && b.Ask == "" }

// start is nil for an item that is not adopted, or whose work has begun.
func (s *State) start(id string) *Start {
	e := s.find(id)
	if e == nil || s.item(id).Stage() != Decided {
		return nil
	}
	b, names, gone := &Start{At: s.Sent[id].At}, "", ""
	for _, x := range e.After {
		o := s.final(x)
		if o == nil || o.ID == id {
			continue
		}
		i := s.item(o.ID)
		switch stage := i.Stage(); stage {
		case Finished:
			b.At = max(b.At, i.status.DoneAt)
		case Out, Replaced:
			gone = "「" + i.title + "」が" + statuses[stage] + "になりました。開始する場合は、「開始する」を押してください。"
			if o.Merged != nil {
				b.At = max(b.At, o.Merged.At)
			}
		default:
			if !slices.Contains(b.On, o.ID) {
				b.On, names = append(b.On, o.ID), names+"「"+i.title+"」"
			}
		}
	}
	switch {
	case len(b.On) > 0:
		b.Line = names + "の完了後に開始"
	case gone != "":
		b.Ask, b.Line = gone, gone
	case e.Until != "":
		b.Ask, b.Line = e.Until, e.Until
	}
	return b
}

// final is the item that stands for another one now: what was taken in is
// completed with the item that took it in.
func (s *State) final(id string) *Entry {
	seen := []string{}
	for {
		e := s.find(id)
		if e == nil || e.Merged == nil || e.Merged.Kind != "in" || slices.Contains(seen, e.Merged.Into) || s.find(e.Merged.Into) == nil {
			return e
		}
		seen, id = append(seen, id), e.Merged.Into
	}
}

// opened are the adopted items that these writes let begin, in the order of the backlog.
func (s *State) opened(writes []Write) (l []string) {
	next, err := s.after(writes)
	if err != nil {
		return nil
	}
	for _, e := range s.Entries {
		if was, now := s.start(e.ID), next.start(e.ID); was != nil && !was.Ready() && now != nil && now.Ready() {
			l = append(l, e.ID)
		}
	}
	place := func(id string) int {
		if n := slices.Index(s.Order.IDs, id); n >= 0 {
			return n
		}
		return len(s.Order.IDs)
	}
	slices.SortStableFunc(l, func(a, b string) int { return place(a) - place(b) })
	return l
}

// begins asks Claude for the work that these writes let begin. Several go on
// side by side: one waits for another only where its conditions say so.
func (s *State) begins(writes []Write) string {
	l := s.opened(writes)
	switch len(l) {
	case 0:
		return ""
	case 1:
		return "\n開始の条件がそろった「" + s.title(l[0]) + "」の実装を開始してください。"
	}
	names := []string{}
	for _, id := range l {
		names = append(names, "「"+s.title(id)+"」")
	}
	return fmt.Sprintf("\n開始の条件がそろった%d件の実装を、並行で開始してください：%s", len(l), strings.Join(names, "、"))
}

// Circle names the items that wait for each other, so that none could begin.
func (s *State) Circle(id string) []string {
	var walk func(at string, way []string) []string
	seen := map[string]bool{}
	walk = func(at string, way []string) []string {
		e := s.final(at)
		if e == nil {
			return nil
		}
		if e.ID == id && len(way) > 0 {
			return way
		}
		if seen[e.ID] {
			return nil
		}
		seen[e.ID] = true
		for _, x := range e.After {
			if l := walk(x, append(slices.Clone(way), e.ID)); l != nil {
				return l
			}
		}
		return nil
	}
	return walk(id, nil)
}
