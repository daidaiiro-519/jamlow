package rules

// Left is one thing that a condition still lacks: an item that is not finished,
// or what a survey found and nobody has made an item of.
type Left struct {
	Text string `json:"text"`
	Item string `json:"item,omitempty"`
}

// Reach is how far one condition of a goal has got (達成状況), as one value. It
// is made by reach alone, so that only what can be true together ever exists:
// a condition is met only where nothing is left, and Of is always what is done
// and what is left together. Every screen, the widget and Claude's tools read
// it; none of them counts again.
type Reach struct {
	// Level is how far it is, Name that in words.
	Level string `json:"level"`
	Name  string `json:"name"`
	Done  int    `json:"done"`
	Of    int    `json:"of"`
	// Items are those that count, finished or not.
	Items []string `json:"items"`
	Left  []Left   `json:"left"`
}

// How far a condition can be.
const (
	Good = "good"
	Part = "part"
	None = "none"
)

var levels = map[string]string{Good: "達成", Part: "途中", None: "未着手"}

// Met tells whether the condition is met.
func (r Reach) Met() bool { return r.Level == Good }

// names are what is left, in words.
func (r Reach) names() (l []string) {
	for _, x := range r.Left {
		l = append(l, x.Text)
	}
	return l
}

// reach is how far a condition has got. An item that was withdrawn or replaced
// no longer counts, and what a survey left counts until an item of the
// condition takes it or Claude takes it away. Where there is neither, the
// survey alone decides.
func (s *State) reach(cond any) Reach {
	o, _ := cond.(map[string]any)
	now, _ := o["now"].(map[string]any)
	r := Reach{Items: []string{}, Left: []Left{}}
	own := map[string]bool{}
	for _, x := range list(o, "items") {
		id, _ := x.(string)
		i := s.item(id)
		// The list holds only items with an entry, so nothing else can stand in a condition.
		if i.entry == nil {
			continue
		}
		own[id] = true
		switch i.Stage() {
		case Out, Replaced:
			continue
		case Finished:
			r.Done++
		default:
			r.Left = append(r.Left, Left{s.title(id), id})
		}
		r.Items = append(r.Items, id)
	}
	for _, x := range list(now, "left") {
		d, _ := x.(map[string]any)
		l := Left{str(d, "text"), str(d, "item")}
		if own[l.Item] {
			continue
		}
		// An item of another condition does what is left here: it is left until that one is finished.
		if i := s.item(l.Item); i.entry == nil {
			l.Item = ""
		} else if st := i.Stage(); st == Finished || st == Out || st == Replaced {
			continue
		}
		r.Left = append(r.Left, l)
	}
	r.Of = r.Done + len(r.Left)
	level := str(now, "level")
	switch {
	case len(r.Left) == 0 && (r.Of > 0 || level == Good):
		r.Level = Good
	case r.Done == 0 && level == None:
		r.Level = None
	default:
		r.Level = Part
	}
	r.Name = levels[r.Level]
	return r
}

// Progress is how far a goal has got, condition by condition. Next are those of
// its draft. Once it is ripe the person is asked whether it is achieved;
// nothing but their press makes it so.
type Progress struct {
	Conds []Reach `json:"conds"`
	Next  []Reach `json:"next,omitempty"`
	Ripe  bool    `json:"ripe"`
}

func (s *State) reaches(cs []any) []Reach {
	l := []Reach{}
	for _, c := range cs {
		l = append(l, s.reach(c))
	}
	return l
}

func (s *State) progress(g Goal) Progress {
	p := Progress{Conds: s.reaches(conds(g)), Ripe: len(conds(g)) > 0 && g.next() == nil && !isSet(g, "done") && !isSet(g, "lack")}
	for n, r := range p.Conds {
		p.Ripe = p.Ripe && r.Met()
		if isSet(g, "done") {
			// The person judged it achieved. What comes to light later does not take that back.
			r.Level, r.Name, r.Done, r.Of, r.Left = Good, levels[Good], len(r.Items), len(r.Items), []Left{}
			p.Conds[n] = r
		}
	}
	if cs := conds(g.next()); len(cs) > 0 {
		p.Next = s.reaches(cs)
	}
	return p
}

// Remain is what keeps a goal from being judged although every item for it is
// finished: nobody has made an item of it.
type Remain struct {
	Goal string   `json:"goal"`
	Cond string   `json:"cond"`
	Left []string `json:"left"`
}

// Open are the conditions of the goals in use that are not reached, although
// nothing is left to do for them: somebody has to look how far they are.
func (s *State) Open() (l []string) {
	for _, k := range []string{product, harness} {
		g := s.Goals[k]
		if g == nil || isSet(g, "done") {
			continue
		}
		for n, r := range s.reaches(conds(g)) {
			if len(r.Left) == 0 && r.Level == Part {
				l = append(l, name(conds(g)[n]))
			}
		}
	}
	return l
}

// Remains are those of the goals in use. While an item is still to be finished there are none.
func (s *State) Remains() (l []Remain) {
	for _, k := range []string{product, harness} {
		g := s.Goals[k]
		if g == nil || !whole(g) || g.next() != nil || isSet(g, "done") || isSet(g, "lack") {
			continue
		}
		own, open := []Remain{}, false
		for n, r := range s.reaches(conds(g)) {
			for _, x := range r.Left {
				open = open || x.Item != ""
			}
			if len(r.Left) > 0 {
				own = append(own, Remain{k, name(conds(g)[n]), r.names()})
			}
		}
		if !open {
			l = append(l, own...)
		}
	}
	return l
}
