package rules

import (
	"cmp"
	"slices"
)

// Moving is one work that is not finished, as somebody who only glances at it
// needs to know it: what it is, where it stands and who of the six has it.
type Moving struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Who    string `json:"who"`
	// To is the screen it is done on, where that isn't the one of ID.
	To string `json:"to,omitempty"`
	// Talk is what the six said last about it, for the stage.
	Talk []Line `json:"talk,omitempty"`
}

// Act is the status of work that goes on only once the person has done something.
const Act = "操作待ち"

// Judge is the status of a goal whose conditions are all met.
const Judge = "達成の判断待ち"

// Moving are the works that wait for the person, and those Claude is at, both in
// the order of the backlog. It is the same that the session screen shows, but
// for what only the time tells: work without a word for long is still work.
func (s *State) Moving() (you, play []Moving) {
	l, held := slices.Clone(s.Entries), map[string]bool{}
	place := func(id string) int {
		if n := slices.Index(s.Order.IDs, id); n >= 0 {
			return n
		}
		return len(s.Order.IDs)
	}
	slices.SortStableFunc(l, func(a, b *Entry) int { return place(a.ID) - place(b.ID) })
	for _, e := range l {
		i := s.item(e.ID)
		stage, since := i.Stage(), int64(0)
		if i.status != nil {
			since = i.status.At
		}
		m := Moving{ID: e.ID, Title: i.title, Talk: s.lately(e.ID, e.Lines)}
		who := func(usual string) string {
			if e.Kind == "harness" {
				return "tune"
			}
			return usual
		}
		switch stage {
		case Choosing, Checking:
			m.Status, m.Who = statuses[stage], who(map[string]string{Choosing: "mix", Checking: "live"}[stage])
			you = append(you, m)
			continue
		case Planning:
			m.Status, m.Who = "案の作成中", who("jam")
		case Decided:
			// Not begun yet: what goes on is the look at a wish about it.
			m.Status, m.Who = "要望の確認中", "dig"
		case Making:
			m.Status, m.Who = statuses[Making], who("flow")
		default:
			continue
		}
		work, on := current(i.work, since), map[string]string{Planning: OnPlan, Decided: OnWish, Making: OnBuild}[stage]
		for _, w := range s.waiting(e.ID) {
			held[w.ID] = true
			if work == nil {
				work, on = current(s.Doing[w.ID], w.At), OnWish
			}
		}
		// The step tells who takes it, as on the session screen.
		if work != nil && work.Step >= 0 && work.Step < len(work.Steps) {
			m.Who = who(work.Takers(on)[work.Step])
		}
		start := s.start(e.ID)
		if over := e.Usage != nil && e.Usage.Over != nil && e.Usage.Over.OK == 0; over || start != nil && start.Ask != "" || work != nil && work.Wait != nil {
			m.Status = Act
			you = append(you, m)
		} else if work != nil {
			play = append(play, m)
		}
	}
	for _, w := range s.Wishes {
		d := current(s.Doing[w.ID], w.At)
		// Without the time of the wish, nothing tells whether the work is of a session long gone.
		if d == nil || w.At == 0 || held[w.ID] || w.Done || w.Off > 0 {
			continue
		}
		m := Moving{w.ID, w.Name, "要望の確認中", "dig", "session", s.lately(w.ID, nil)}
		if m.Title == "" {
			m.Title = w.Said
		}
		if d.Wait != nil {
			m.Status = Act
			you = append(you, m)
		} else {
			play = append(play, m)
		}
	}
	for _, k := range []string{"product", "harness"} {
		g, who := s.Goals[k], map[string]string{"product": "mix", "harness": "tune"}[k]
		if g.Usable() && g.next() != nil {
			title := map[string]string{"add": "達成条件の追加案", "change": "ゴールの変更案", "fresh": "次のゴール案"}[g.Sort()]
			if str(g, "text") == "" {
				title = map[string]string{"product": "プロダクトゴール案", "harness": "作り方のゴール案"}[k]
			}
			you = append(you, Moving{k, title, statuses[Choosing], who, "goal-" + k, nil})
		} else if g != nil && s.progress(g).Ripe {
			// Every condition is met: only the person tells whether the goal is achieved.
			you = append(you, Moving{k, s.aim(k).title(), Judge, who, "goal-" + k, nil})
		} else if g != nil && (isSet(g, "done") || isSet(g, "lack")) {
			pressed, _ := g["done"].(float64)
			if lack, _ := g["lack"].(map[string]any); !isSet(g, "done") {
				pressed, _ = lack["at"].(float64)
			}
			d := current(s.Doing[k], int64(pressed))
			m := Moving{k, "次のゴール案", "案の作成中", map[string]string{"product": "jam", "harness": "tune"}[k], "goal-" + k, s.lately(k, nil)}
			if !isSet(g, "done") {
				m.Title = "達成条件の追加案"
			}
			if d != nil && d.Wait != nil {
				m.Status = Act
				you = append(you, m)
			} else {
				play = append(play, m)
			}
		}
	}
	return you, play
}

// lately is what happened last in a work and the last answer to it.
func (s *State) lately(id string, kept Conversation) []Line {
	l := slices.Clone(kept)
	if d := s.Doing[id]; d != nil {
		l = append(l, d.Lines...)
	}
	for _, w := range s.Wishes {
		if d := s.Doing[w.ID]; d != nil && w.Of == id {
			l = append(l, d.Lines...)
		}
	}
	slices.SortStableFunc(l, func(a, b Line) int { return cmp.Compare(a.At, b.At) })
	l = l.last()
	for i := range l {
		l[i].At, l[i].Kind, l[i].Data = 0, "", nil
	}
	return l
}

// current is the work that began after t: one from before belongs to an earlier
// press. The clocks of the phone and of Claude can differ a little.
func current(d *Work, t int64) *Work {
	if d == nil || d.At < t-60000 {
		return nil
	}
	return d
}
