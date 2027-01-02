package rules

import (
	"slices"
	"strings"
)

// The six who take turns in a work, in the order of its stages. Each has a
// document of its own in the skill, details/<member>.md. Tune looks back at
// every work once it is time to, and joins in every stage of an item about the
// way of working. Who they are is written once, in internal/format/members.json.
const (
	dig  = "dig"
	jam  = "jam"
	mix  = "mix"
	flow = "flow"
	live = "live"
	tune = "tune"
)

var turns = []string{dig, jam, mix, flow, live}

// What a work is about decides who takes a stage whose name says nothing.
const (
	OnWish  = "wish"
	OnGoal  = "goal"
	OnPlan  = "plan"
	OnBuild = "build"
)

var usually = map[string]string{OnWish: dig, OnGoal: jam, OnPlan: jam, OnBuild: flow}

// takes tells by the name of a stage who takes it. 「実装案の検証」 is a check,
// so what is done comes before what it is done to.
var takes = []struct {
	who   string
	names []string
}{
	{dig, []string{"要望", "調査"}},
	{live, []string{"検証", "検査", "テスト", "受け入れ"}},
	{mix, []string{"比較"}},
	{flow, []string{"設計", "実装", "修正"}},
	{jam, []string{"案"}},
	{flow, []string{"変更", Merging}},
}

// Takers are who takes each step, and the session on the page shows the same
// ones at work. Where the name of a step says nothing, whoever took the step
// before goes on.
func (w Work) Takers(on string) []string {
	l, who := make([]string, len(w.Steps)), usually[on]
	for k, step := range w.Steps {
		for _, t := range takes {
			if slices.ContainsFunc(t.names, func(n string) bool { return strings.Contains(step, n) }) {
				who = t.who
				break
			}
		}
		l[k] = who
	}
	return l
}

// Arrives names whose documents belong to the step w is at: the one who takes
// it, where somebody else took the step before, and everyone whose stage was
// left out, so that a small change misses none of them.
func (w Work) Arrives(on string) []string {
	// Nobody designs or verifies anything any more while it is only merged.
	if w.Step < 0 || w.Step >= len(w.Steps) || merges(w.Steps) {
		return nil
	}
	who, l := w.Takers(on), []string{}
	if w.Step == 0 || who[w.Step] != who[w.Step-1] {
		l = append(l, who[w.Step])
	}
	for _, m := range w.needs(on, who) {
		// Whoever was left out comes before the next one in the order, or with the last step.
		at := slices.IndexFunc(who, func(x string) bool { return slices.Index(turns, x) > slices.Index(turns, m) })
		if at < 0 {
			at = len(who) - 1
		}
		if at == w.Step {
			l = append(l, m)
		}
	}
	slices.SortFunc(l, func(a, b string) int { return slices.Index(turns, a) - slices.Index(turns, b) })
	return l
}

// needs are those of the work whose stage is missing among its steps.
func (w Work) needs(on string, who []string) []string {
	all := []string{dig, jam, mix}
	switch {
	case on == OnGoal:
		return nil
	case on != OnPlan && slices.ContainsFunc(who, func(x string) bool { return x == flow || x == live }):
		all = []string{flow, live}
		if who[0] == live {
			// It was built before, and is only verified again.
			all = []string{live}
		}
	}
	return slices.DeleteFunc(all, func(x string) bool { return slices.Contains(who, x) })
}

// Reads names whose documents the step w is at rests on, for a conversation
// that has not read them: a new one, or one that was summarised.
func (w Work) Reads(on string) []string {
	l, who := w.Arrives(on), w.Takers(on)
	for w.Step > 0 && w.Step < len(w.Steps) && who[w.Step] == who[w.Step-1] {
		w.Step--
		for _, m := range w.Arrives(on) {
			if !slices.Contains(l, m) {
				l = append(l, m)
			}
		}
	}
	slices.SortFunc(l, func(a, b string) int { return slices.Index(turns, a) - slices.Index(turns, b) })
	return l
}

// roles puts Tune first where the work is about the way of working, or where
// it is time to look back: Tune joins in at the start and stays, so its
// document comes once.
func (s *State) roles(id string, w Work, arrives func(Work, string) []string, joins, looks bool) []string {
	on, way := s.On(id)
	l := arrives(w, on)
	if (way || looks) && joins {
		l = append([]string{tune}, l...)
	}
	return l
}

// Roles names whose documents a conversation that takes up the work reads first.
func (s *State) Roles(id string) []string {
	w := s.Doing[id]
	if w == nil {
		return nil
	}
	return s.roles(id, *w, Work.Reads, true, slices.Contains(w.Roles, tune))
}

// On is what a work is about, and whether that is the way of working.
func (s *State) On(id string) (on string, way bool) {
	if id == "product" || id == "harness" {
		return OnGoal, id == "harness"
	}
	if s.find(id) == nil {
		for _, w := range s.Wishes {
			if w.ID == id && s.find(w.Of) != nil {
				_, way = s.On(w.Of)
			}
		}
		return OnWish, way
	}
	i := s.item(id)
	way = i.entry.Kind == "harness"
	if stage := i.Stage(); stage == Planning || stage == Choosing {
		return OnPlan, way
	}
	return OnBuild, way
}
