package rules

import (
	"encoding/json"
)

// Press is one operation as a screen or a tool sends it.
type Press struct {
	Do    string              `json:"do"`
	ID    string              `json:"id,omitempty"`
	What  string              `json:"what,omitempty"`
	Name  string              `json:"name,omitempty"`
	Text  string              `json:"text,omitempty"`
	Old   string              `json:"old,omitempty"`
	IDs   []string            `json:"ids,omitempty"`
	Moved []string            `json:"moved,omitempty"`
	Olds  []string            `json:"olds,omitempty"`
	Folds []string            `json:"folds,omitempty"`
	Picks map[string]string   `json:"picks,omitempty"`
	Each  map[string][]string `json:"each,omitempty"`
	T     int64               `json:"t,omitempty"`
	// Zone is where the person is, in minutes east of UTC.
	Zone *int `json:"zone,omitempty"`
	// Via is page where the person presses it there, chat where Claude runs it for them.
	Via string `json:"via,omitempty"`
}

// Do runs one press. Whatever lets other work begin, above all an acceptance,
// also asks Claude for it.
func (s *State) Do(p Press) Command {
	c := s.press(p)
	// The day of an acceptance is that of the person, wherever Claude runs.
	if c.Refused == "" && p.Zone != nil && p.Do == "step" && p.What == "accept" {
		c.Writes[0].Data.(Doc)["zone"] = *p.Zone
	}
	// What resume lets begin is already what it asks for.
	if c.Refused == "" && p.Do != "resume" {
		c.Text += s.begins(c.Writes)
	}
	if c.Refused == "" {
		x := p.event(s, c.Writes)
		c.Event = &x
	}
	return c
}

func (s *State) press(p Press) Command {
	switch p.Do {
	case "adopt":
		return s.Adopt(p.ID, p.Name, p.Text, p.Olds, p.Folds, p.T)
	case "keep":
		return s.Keep(p.ID, p.Old, p.Text, p.T)
	case "mix":
		return s.Mix(p.ID, p.What, p.T)
	case "adoptMix":
		return s.AdoptMix(p.ID, p.Picks, p.Each, p.T)
	case "restore":
		return s.Restore(p.ID, p.T)
	case "step":
		return s.Step(p.ID, p.What, p.Text, p.T)
	case "reorder":
		return s.Reorder(p.IDs, p.Moved, p.T)
	case "correct":
		return s.Correct(p.ID, p.Text)
	case "takeBack":
		return s.TakeBack(p.ID, p.T)
	case "triage":
		return s.Triage(p.ID, p.What, p.T)
	case "hurry":
		return s.Hurry(p.ID, p.T)
	case "goOn":
		return s.GoOn(p.ID, p.T)
	case "resume":
		return s.Resume(p.ID, p.Text, p.T)
	case "renew":
		return s.Renew(p.T)
	case "guard":
		return s.Guard(p.T)
	case "mend":
		return s.Mend(p.Name, p.T)
	case "principle":
		return s.Principle(p.ID, p.What, p.T)
	case "playback":
		return s.Cancel(p.What, p.T)
	case "goal":
		return s.Judge(p.ID, p.What, p.Text, p.T)
	}
	return no("この操作はありません。")
}

// Facts are what a list needs from the rules without a press. Where nothing is
// to be said about an item, it is left out.
type Facts struct {
	Uncompared map[string][]string            `json:"uncompared"`
	Left       map[string][]Run               `json:"left"`
	Clash      map[string]map[string][]string `json:"clash"`
	Folds      map[string][]string            `json:"folds"`
	Mixes      map[string]MixFacts            `json:"mixes"`
	Goals      map[string]Progress            `json:"goals"`
	// Held names the wishes that hold up an item.
	Held map[string][]string `json:"held"`
	// Estimates tells what the work on an item is expected to use, where similar finished items tell it.
	Estimates map[string]Estimated `json:"estimates"`
	// Usual compares the finished works with each other.
	Usual Usual `json:"usual"`
	// Items tells where every item stands.
	Items map[string]Standing `json:"items"`
	// Starts tells when the work on an adopted item can begin.
	Starts map[string]Start `json:"starts"`
	// Proof tells for each condition of an item which of its results stands for it, -1 where none does.
	Proof map[string][]int `json:"proof"`
	// Conditions tells where those of an item are written that took in others.
	Conditions map[string][]Place `json:"conditions"`
	// History tells what happened to each item, the oldest first.
	History map[string][]Moment `json:"history"`
}

// Standing is the stage of an item, and its name for the person.
type Standing struct {
	Stage  string `json:"stage"`
	Status string `json:"status"`
}

// Estimated is a number of tokens, and how many finished items it comes from.
type Estimated struct {
	Tokens int64 `json:"tokens"`
	Items  int   `json:"items"`
}

type MixFacts struct {
	Mixable bool `json:"mixable"`
	Merged  bool `json:"merged"`
}

// Progress is how far a goal has got. Once it is ripe the person is asked
// whether it is achieved; nothing but their press makes it so.
type Progress struct {
	Met  []bool `json:"met"`
	Ripe bool   `json:"ripe"`
}

func (s *State) Facts() Facts {
	f := Facts{map[string][]string{}, map[string][]Run{}, map[string]map[string][]string{}, map[string][]string{}, map[string]MixFacts{}, map[string]Progress{}, map[string][]string{}, map[string]Estimated{}, Usual{}, map[string]Standing{}, map[string]Start{}, map[string][]int{}, map[string][]Place{}, map[string][]Moment{}}
	f.Usual.Amount, f.Usual.Works = s.Loads()
	f.Usual.Time = s.Checking(0)
	for _, w := range s.Wishes {
		if w.Of != "" && f.Held[w.Of] == nil {
			for _, h := range s.waiting(w.Of) {
				f.Held[w.Of] = append(f.Held[w.Of], h.ID)
			}
		}
	}
	for _, e := range s.Entries {
		i := s.item(e.ID)
		f.Items[e.ID] = Standing{i.Stage(), i.Status()}
		if len(i.past) > 0 {
			f.History[e.ID] = i.past
		}
		if b := s.start(e.ID); b != nil {
			f.Starts[e.ID] = *b
		}
		if n, of := s.Estimate(e.ID); of > 0 {
			f.Estimates[e.ID] = Estimated{n, of}
		}
		if l := s.Uncompared(e.ID); len(l) > 0 {
			f.Uncompared[e.ID] = l
		}
		if l := s.Folds(e.ID); len(l) > 0 {
			f.Folds[e.ID] = l
		}
		if w := s.Words[e.ID]; w != nil {
			all, any := map[string][]string{}, len(e.Against) > 0
			for _, p := range w.Answers {
				all[p.Name] = s.Clash(e.ID, p.Name)
				any = any || len(all[p.Name]) > 0
			}
			if any {
				f.Clash[e.ID] = all
			}
		}
		f.Proof[e.ID] = i.proof()
		if len(e.Took) > 0 {
			for _, c := range s.conditions(e.ID) {
				f.Conditions[e.ID] = append(f.Conditions[e.ID], c.Place)
			}
		}
	}
	for id := range s.Runs {
		if l := s.Left(id); len(l) > 0 {
			f.Left[id] = l
		}
	}
	// A result handed over with a condition nobody checked: that one is left too.
	for id, st := range s.Sent {
		if st.State != "check" || s.find(id) == nil {
			continue
		}
		i := s.item(id)
		for _, n := range i.unchecked() {
			f.Left[id] = append(f.Left[id], Run{Accept: n, Rest: "「" + i.conditions[n] + "」の検証"})
		}
	}
	for _, m := range s.Mixes {
		f.Mixes[m.ID] = MixFacts{s.Mixable(m), s.merged(m)}
	}
	for k, g := range s.Goals {
		if g.Usable() {
			f.Goals[k] = s.progress(g)
		}
	}
	return f
}

// Draft is what a goal says about itself, with the names of the conditions its
// draft adds and removes.
type Draft struct {
	Usable  bool     `json:"usable"`
	Sort    string   `json:"sort"`
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

// Call takes {"state":…,"press":…}, or an operation of Claude's as "work", and
// answers with the command, or without a press with the facts. {"goal":…} asks about a goal alone, {"run":…} whether a
// check came out as expected, {"stands":…} where a work is at a moment. Everything that crosses into another language
// does so here, as JSON.
func Call(in []byte) ([]byte, error) {
	var q struct {
		State State      `json:"state"`
		Press *Press     `json:"press"`
		Work  *Operation `json:"work"`
		Goal  Goal       `json:"goal"`
		Run   *Run       `json:"run"`
		// Keep asks for all writes of an operation of the page, with its event.
		Keep *struct {
			Event  Event          `json:"event"`
			Text   string         `json:"text"`
			Writes []Write        `json:"writes"`
			Was    map[string]Doc `json:"was"`
		} `json:"keep"`
		// Touch asks what has to be read before.
		Touch *struct {
			Event  Event   `json:"event"`
			Writes []Write `json:"writes"`
		} `json:"touch"`
		// Rest asks what is left of an operation that stopped halfway.
		Rest *struct {
			Of      string         `json:"of"`
			Pending Pending        `json:"pending"`
			Now     map[string]Doc `json:"now"`
		} `json:"rest"`
		Takes *struct {
			Work
			On string `json:"on"`
		} `json:"takes"`
		Stands *struct {
			Work
			Now   int64 `json:"now"`
			Asked int64 `json:"asked"`
		} `json:"stands"`
	}
	if err := json.Unmarshal(in, &q); err != nil {
		return nil, err
	}
	switch {
	case q.Press != nil:
		return json.Marshal(q.State.Do(*q.Press))
	case q.Work != nil:
		return json.Marshal(q.State.Work(*q.Work))
	case q.Goal != nil:
		return json.Marshal(Draft{q.Goal.Usable(), q.Goal.Sort(), names(q.Goal.Added()), names(q.Goal.Removed())})
	case q.Run != nil:
		return json.Marshal(q.Run.Matches())
	case q.Keep != nil:
		l, err := Kept(q.Keep.Event, q.Keep.Text, q.Keep.Writes, q.Keep.Was, true, nil)
		if err != nil {
			return nil, err
		}
		return json.Marshal(l)
	case q.Touch != nil:
		return json.Marshal(q.Touch.Event.Touched(q.Touch.Writes))
	case q.Rest != nil:
		return json.Marshal(Unfinished(q.Rest.Of, q.Rest.Pending, q.Rest.Now))
	case q.Takes != nil:
		return json.Marshal(q.Takes.Takers(q.Takes.On))
	case q.Stands != nil:
		return json.Marshal(q.Stands.Stands(q.Stands.Now, q.Stands.Asked))
	}
	return json.Marshal(q.State.Facts())
}
