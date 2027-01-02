package waste

import (
	"slices"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// long is where an output becomes too long: Claude Code warns there.
const long = 10000

// pause tells two requests apart. Operations of one request follow each other
// at once, while Claude takes longer than this to answer.
const pause = 1000

// seen is what the conversation still holds of a target.
type seen struct {
	state string
	// at is how many changes there were, its own included.
	at     int
	failed int // the place of a failed attempt, or -1
	parts  [][2]int64
}

// cost is the wasted part of one operation.
type cost struct {
	kind   *int64
	tokens int64
}

// attempt is a failed operation, and how many changes there were by then.
type attempt struct{ place, at int }

// talk is one conversation: the main one, or that of a subagent.
type talk struct {
	end      int64
	requests int64
	last     map[string]*seen
	tried    map[string]attempt
	open     []int // operations whose output is still being read
}

// Of sums up what these conversations read for nothing since then. It is counted
// as Claude Code counts the usage: what once came back is read again with every
// later request, until the conversation is summarized. noted is false where there
// are no notes, which is not the same as no waste. again are the commands that
// ran once more without a change.
func Of(sessions []string, since int64) (w rules.Waste, again rules.Repeats, noted bool) {
	took := int64(0)
	for _, s := range sessions {
		noted = sum(lines(s), since, &w, func(o operation) { again.N, took = again.N+1, took+o.End-o.Start }) || noted
	}
	again.Took = (took + 500) / 1000
	return w, again, noted
}

func sum(l []operation, since int64, w *rules.Waste, again func(operation)) (noted bool) {
	l = slices.DeleteFunc(l, operation.point)
	// Those that ran at the same time are noted in the order they ended.
	slices.SortStableFunc(l, func(a, b operation) int { return int(a.End - b.End) })
	talks, costs, at, changes, turn := map[string]*talk{}, make([]cost, len(l)), make([]int64, len(l)), 0, ""
	close := func(t *talk) {
		for _, i := range t.open {
			if c := costs[i]; c.kind != nil && l[i].End >= since {
				*c.kind += c.tokens * (t.requests - at[i] + 1)
			}
		}
		t.open = nil
	}
	for i, o := range l {
		t := talks[o.Agent]
		if t == nil {
			t = &talk{last: map[string]*seen{}, tried: map[string]attempt{}}
			talks[o.Agent] = t
		}
		if o.Kind == forget {
			// What is read again after a summary is needed.
			close(t)
			t.last, t.tried = map[string]*seen{}, map[string]attempt{}
			continue
		}
		noted = noted || o.End >= since
		if o.Start-t.end >= pause || t.requests == 0 {
			t.requests++
		}
		t.end, at[i] = max(t.end, o.End), t.requests
		t.open = append(t.open, i)
		if o.Turn != turn {
			// The person may have changed something before writing again.
			turn = o.Turn
			changes++
		}
		was := t.last[o.Target]
		switch {
		case o.Kind == read:
			if again := repeated(o, was); again > 0 {
				costs[i] = cost{&w.Read, again}
			}
		case o.Kind != edit && was != nil && was.at == changes:
			if was.failed >= 0 {
				costs[was.failed] = cost{&w.Retry, l[was.failed].Tokens}
			} else if was.state == o.State && !o.Failed {
				costs[i] = cost{&w.Check, o.Tokens}
				if o.Ran && o.End >= since {
					again(o)
				}
			}
		}
		if o.Try != "" {
			// Another try after a change is a check, except where the change of a file itself had failed.
			if a, is := t.tried[o.Try]; is && (o.Kind == edit || a.at == changes) {
				costs[a.place] = cost{&w.Retry, l[a.place].Tokens}
			}
			delete(t.tried, o.Try)
		}
		if costs[i].kind == nil && o.Tokens > long {
			costs[i] = cost{&w.Long, o.Tokens - long}
		}
		if o.Kind == act || o.Kind == edit && !o.Failed {
			changes++
		}
		if o.Failed && o.Try != "" {
			t.tried[o.Try] = attempt{i, changes}
		}
		if o.Kind == edit || o.Kind == read && (o.Failed || o.To == 0) {
			continue
		}
		now := &seen{state: o.State, at: changes, failed: -1}
		if o.Failed {
			now.failed = i
		}
		if o.Kind == read {
			if was != nil && was.state == o.State {
				now.parts = was.parts
			}
			now.parts = append(now.parts, [2]int64{o.From, o.To})
		}
		t.last[o.Target] = now
	}
	for _, t := range talks {
		close(t)
	}
	return noted
}

// repeated is the part of an output that the conversation held already.
func repeated(o operation, was *seen) int64 {
	if was == nil || o.Failed || o.To == 0 || o.State == "" || was.state != o.State {
		return 0
	}
	s := [2]int64{o.From, o.To}
	left := [][2]int64{s}
	for _, p := range was.parts {
		rest := [][2]int64{}
		for _, x := range left {
			if a := [2]int64{x[0], min(x[1], p[0])}; a[0] < a[1] {
				rest = append(rest, a)
			}
			if b := [2]int64{max(x[0], p[1]), x[1]}; b[0] < b[1] {
				rest = append(rest, b)
			}
		}
		left = rest
	}
	fresh := int64(0)
	for _, x := range left {
		fresh += x[1] - x[0]
	}
	all := s[1] - s[0]
	if all <= 0 {
		return 0
	}
	return int64(float64(o.Tokens) * float64(all-fresh) / float64(all))
}
