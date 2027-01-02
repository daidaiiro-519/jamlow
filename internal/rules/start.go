package rules

import (
	"fmt"
	"slices"
	"strings"
)

// Start tells when the work on an adopted item can begin: at once, since At, but
// where only the person can say so (Ask). It never waits for another item.
type Start struct {
	// Ask is what only the person can decide: nothing else lets it begin.
	Ask string `json:"ask,omitempty"`
	// Line says what it waits for.
	Line string `json:"line,omitempty"`
	At   int64  `json:"at"`
}

// Ready tells that nothing is waited for any more.
func (b Start) Ready() bool { return b.Ask == "" }

// start is nil for an item that is not adopted, or whose work has begun. What
// was sent back counts from then.
func (s *State) start(id string) *Start {
	e, own := s.find(id), s.item(id)
	if st := own.state(); e == nil || own.Stage() != Making || st != "working" && st != "stopped" || own.begun() {
		return nil
	}
	b := &Start{At: max(own.status.At, own.status.Since)}
	if own.work != nil && own.work.Wait != nil && own.work.Wait.Begin {
		b.At = max(b.At, own.work.Wait.At)
	}
	if e.Stage == Released {
		b.At = max(b.At, e.Asked)
	}
	_, since := s.behind(own)
	b.At = max(b.At, since)
	for _, x := range s.parts(id) {
		if x.Until != "" && !strings.Contains(b.Ask, x.Until) {
			b.Ask += x.Until
		}
	}
	b.Line = b.Ask
	return b
}

// parts are an item and those that it took in: what holds for them holds for it too.
func (s *State) parts(id string) (l []*Entry) {
	for _, e := range s.Entries {
		if o := s.final(e.ID); o != nil && o.ID == id {
			l = append(l, e)
		}
	}
	return l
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

// free tells that the work on an adopted item can begin: nothing is waited for, and no wish about it is open.
func (s *State) free(id string) bool {
	b := s.start(id)
	return b != nil && b.Ready() && len(s.waiting(id)) == 0
}

// opened are the adopted items that these writes let begin, in the order of the backlog.
func (s *State) opened(writes []Write) (l []string) {
	next, err := s.after(writes)
	if err != nil {
		return nil
	}
	for _, e := range s.ordered() {
		if s.start(e.ID) != nil && !s.free(e.ID) && next.free(e.ID) {
			l = append(l, e.ID)
		}
	}
	return l
}

// begins asks Claude for the work that these writes let begin. Several go on
// side by side.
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

// Circle names the items that use the result of each other, so that none could be accepted first.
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
		// What the items that it took in use, it uses too.
		for _, p := range s.parts(e.ID) {
			for _, x := range p.After {
				// What it took in is a part of it now.
				if o := s.final(x); o != nil && o.ID == e.ID && (p.ID != e.ID || x != e.ID) {
					continue
				}
				if l := walk(x, append(slices.Clone(way), e.ID)); l != nil {
					return l
				}
			}
		}
		return nil
	}
	return walk(id, nil)
}
