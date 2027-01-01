package waste

import (
	"math"
	"path/filepath"
	"slices"
)

// Share is what one conversation did for one item.
type Share struct {
	// Talk is a mark of the conversation.
	Talk string
	// Requests are how often Claude was asked, by phase.
	Plan, Build, After int64
	// Used is worked out from the totals of the conversation, and 0 where they don't
	// tell it yet.
	Used int64
	// Untold says that a total looked up now would tell what it used.
	Untold bool
	// Checks is what checks outside the conversation used for it.
	Checks int64
	// Runs is how many of them there were.
	Runs int64
	// Spans are when it was worked on, for the numbers in the conversation's log.
	Spans []Span
	// reached is the phase it came to last.
	reached int
}

// Span is a time with its end not included. An end of 0 is still open.
type Span struct{ From, To int64 }

// Has tells whether a time belongs to the work.
func (s Share) Has(at int64) bool {
	return slices.ContainsFunc(s.Spans, func(p Span) bool { return at >= p.From && (p.To == 0 || at < p.To) })
}

// Requests are all of them together.
func (s Share) Requests() int64 { return s.Plan + s.Build + s.After }

// Shared counts what a conversation did for an item. from are the wishes it was
// made from, and about those that were said about it. ok is false where the notes
// hold nothing about the item.
func Shared(session, id string, from, about []string) (s Share, ok bool) {
	dir, err := folder()
	if err != nil {
		return s, false
	}
	key, err := secret(filepath.Join(dir, "key"))
	if err != nil {
		return s, false
	}
	ids := map[string]bool{item(key, id): true}
	for _, w := range from {
		ids[item(key, w)] = true
	}
	wishes := map[string]bool{}
	for _, w := range about {
		wishes[item(key, w)] = true
	}
	s, ok = share(lines(session), ids, wishes)
	s.Talk = mark(key, "talk", session)
	return s, ok
}

// reading is a total of the conversation, and the requests that it covers: all of
// them, and those for the item.
type reading struct{ tokens, all, mine int64 }

// split gives the item its part of the totals. What came between two of them is
// shared out by the requests, so that the parts of all works add up to the last
// total. The requests after it took about as much each as those before.
func split(l []reading, mine int64) int64 {
	used, was := 0.0, reading{}
	for _, n := range l {
		used += float64(n.tokens-was.tokens) / float64(n.all-was.all) * float64(n.mine-was.mine)
		was = n
	}
	if was.mine == 0 {
		return 0
	}
	return int64(math.Round(used / float64(was.mine) * float64(mine)))
}

// part is a stretch of a conversation that belongs to one work.
type part struct {
	mine  bool
	phase string
	from  int64
}

func share(l []operation, ids, wishes map[string]bool) (s Share, ok bool) {
	slices.SortStableFunc(l, func(a, b operation) int { return int(a.End - b.End) })
	// What came before the first turning point led up to it.
	now, begun, known := part{}, false, map[string]bool{}
	turn := func(o operation) part {
		n := part{phase: now.phase, mine: ids[o.Item] || wishes[o.Item], from: o.End}
		switch {
		case n.mine && !now.mine && o.Phase == "":
			n.phase = s.last()
		case wishes[o.Item] && o.Phase == Plan && s.last() != Plan:
			// A wish about an item in the works is looked at as a part of that work.
			n.phase = s.last()
		case o.Phase != "":
			n.phase = o.Phase
		}
		if n.phase == "" {
			n.phase = Plan
		}
		return n
	}
	counts := func(o operation) bool { return o.Kind == stage && (!o.Known || known[o.Item]) }
	for _, o := range l {
		if counts(o) {
			now, begun = turn(o), true
			now.from = 0
			break
		}
	}
	if !begun {
		return s, false
	}
	if now.mine {
		s.Spans = append(s.Spans, Span{})
	}
	talks, reports := map[string]int64{}, map[string]int64{}
	all, mine := int64(0), int64(0) // the requests until now
	turns := map[string][2]int64{}  // and those before each turn
	totals, before := []reading{}, int64(0)
	for _, o := range l {
		switch o.Kind {
		case total:
			t := turns[o.Turn]
			if t[0] > 0 {
				// Looked up again in one turn, or after the count began anew, the later one holds.
				for len(totals) > 0 && (totals[len(totals)-1].all >= t[0] || totals[len(totals)-1].tokens > o.Tokens) {
					totals = totals[:len(totals)-1]
				}
				totals = append(totals, reading{o.Tokens, t[0], t[1]})
			}
			continue
		case checks:
			if now.mine {
				reports[o.Target] = max(reports[o.Target], o.Tokens)
			}
			continue
		case stage:
			if !counts(o) {
				continue
			}
			known[o.Item] = true
			was := now
			now = turn(o)
			if was.mine && !now.mine {
				s.Spans[len(s.Spans)-1].To = o.End
			}
			if !was.mine && now.mine {
				s.Spans = append(s.Spans, Span{From: o.End})
			}
			if now.mine {
				ok = true
				s.phases(now.phase, 0)
			}
			continue
		case forget:
			continue
		}
		end, there := talks[o.Agent]
		talks[o.Agent] = max(end, o.End)
		if _, is := turns[o.Turn]; !is && o.Agent == "" {
			turns[o.Turn], before = [2]int64{all, mine}, mine
		}
		if there && o.Start-end < pause {
			continue
		}
		all++
		if now.mine {
			mine++
			s.phases(now.phase, 1)
		}
	}
	for _, n := range reports {
		s.Checks += n
		s.Runs++
	}
	s.Used = split(totals, mine)
	s.Untold = s.Used == 0 && before > 0
	return s, ok
}

// last is the phase that the work has reached.
func (s *Share) last() string {
	switch {
	case s.reached == 3:
		return After
	case s.reached == 2:
		return Build
	}
	return Plan
}

func (s *Share) phases(phase string, n int64) {
	switch phase {
	case After:
		s.After, s.reached = s.After+n, 3
	case Build:
		s.Build, s.reached = s.Build+n, 2
	default:
		s.Plan, s.reached = s.Plan+n, 1
	}
}
