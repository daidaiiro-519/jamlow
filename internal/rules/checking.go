package rules

import (
	"cmp"
	"math"
	"slices"
)

// Why a check ran once more. The first run of each check has no reason.
const (
	byMain  = "main"  // only main was taken in since the run before
	byFix   = "fix"   // the work itself was changed
	byAgain = "again" // nothing was changed
	byLocal = "local" // nothing was changed, and it ran in the conversation
)

// Time is how long the checks of a work took. Checks is empty where nobody
// could read the results on GitHub.
type Time struct {
	Checks []Check `json:"checks,omitempty"`
	// Local are the checks in the conversations that were repeated without a change.
	Local *Repeats `json:"local,omitempty"`
}

// Check is one run on GitHub. Those of one commit have the same round.
type Check struct {
	Name  string `json:"name"`
	Round int64  `json:"round"`
	At    int64  `json:"at"`
	Took  int64  `json:"took"` // in seconds
	Why   string `json:"why,omitempty"`
	// Cut says that it was stopped before its end: it would have taken at least
	// this long. So it says nothing about what is usual, but it can be too slow.
	Cut bool `json:"cut,omitempty"`
}

// Repeats are how many there were, and the seconds they took.
type Repeats struct {
	N    int64 `json:"n"`
	Took int64 `json:"took"`
}

// Commit is one commit of a pull request and what ran on it.
type Commit struct {
	// Merge says that it only takes in another branch.
	Merge bool     `json:"merge"`
	Runs  []Result `json:"runs"`
}

// Result is a run as GitHub tells it, with its times in milliseconds.
type Result struct {
	Name string `json:"name"`
	From int64  `json:"from"`
	To   int64  `json:"to"`
	Cut  bool   `json:"cut"`
}

// most is how many runs of a work are kept.
const most = 300

// Read adds what ran since then on the commits of one pull request, the oldest
// first. A round of work after the first one goes on with what is known.
func (t Time) Read(pull []Commit, since int64) Time {
	done, round := map[string]bool{}, int64(0)
	known := slices.Clone(t.Checks)
	for _, c := range known {
		round = max(round, c.Round)
		done[c.Name] = done[c.Name] || !c.Cut
	}
	why := ""
	for _, c := range pull {
		if c.Merge && why == "" {
			why = byMain
		} else if !c.Merge {
			why = byFix
		}
		if len(c.Runs) == 0 {
			continue
		}
		runs := slices.Clone(c.Runs)
		slices.SortStableFunc(runs, func(a, b Result) int { return cmp.Compare(a.From, b.From) })
		here, none := map[string]bool{}, true
		for _, r := range runs {
			if r.From < since || r.To <= r.From || slices.ContainsFunc(t.Checks, func(k Check) bool { return k.Name == r.Name && k.At == r.From }) {
				continue
			}
			if none {
				round, none = round+1, false
			}
			k := Check{Name: r.Name, Round: round, At: r.From, Took: max(1, (r.To-r.From+500)/1000), Cut: r.Cut}
			if here[r.Name] {
				k.Why = byAgain
			} else if done[r.Name] {
				k.Why = why
			}
			if !r.Cut {
				here[r.Name] = true
			}
			known = append(known, k)
		}
		for n := range here {
			done[n] = true
		}
		why = ""
	}
	t.Checks = known[max(0, len(known)-most):]
	return t
}

// Spell is how long something took, by its reason: empty for the first run.
type Spell struct {
	Why  string `json:"why,omitempty"`
	Took int64  `json:"took"`
}

// Pace is how long the checks of one work took, in seconds. Checks that ran at
// the same time count once.
type Pace struct {
	Items []string `json:"items"`
	Total int64    `json:"total"`
	// Again is the part of Total that was for checks that had run before.
	Again int64   `json:"again"`
	By    []Spell `json:"by,omitempty"`
	Slow  []Slow  `json:"slow,omitempty"`
	// Untold says that the results on GitHub could not be read.
	Untold bool `json:"untold,omitempty"`
	// Proof is what an improvement rests on, counted here so that its effect is
	// later told by the same number.
	Proof  *Proof `json:"proof,omitempty" jsonschema:"the proof of the improvement: put it in improve.proof as it is, and add rest"`
	doneAt int64
	time   *Time
}

// Slow is a check that took much longer than it usually does.
type Slow struct {
	Name  string  `json:"name"`
	Took  int64   `json:"took"`
	Usual int64   `json:"usual"`
	Times float64 `json:"times"`
	Proof *Proof  `json:"proof,omitempty" jsonschema:"the proof of the improvement: put it in improve.proof as it is, and add rest"`
}

// Paces are the last works together, and each of them, the newest first.
type Paces struct {
	Pace
	Works []Pace `json:"works"`
	// Usual is how long each check usually takes, the longest first.
	Usual []Slow `json:"usual,omitempty"`
	// Lasting are the last works where each of them repeated checks.
	Lasting *Pace `json:"lasting,omitempty"`
}

// Checking is the one place that tells which time was spent on checks for
// nothing, by the same measure as the tokens: what comes back in work after
// work, and what took twice as long as usual. Works that ended until then
// only tell what is usual.
func (s *State) Checking(since int64) (p Paces) {
	p.Works = []Pace{}
	told := map[string]bool{}
	for _, e := range s.Entries {
		if st := s.Sent[e.ID]; e.Usage != nil && e.Usage.Time != nil && st != nil && st.State == "done" && e.Merged == nil {
			p.Works = append(p.Works, e.Usage.Time.pace(append([]string{e.ID}, slices.DeleteFunc(slices.Clone(e.Usage.With), func(w string) bool { return w == e.ID })...), st.DoneAt))
		}
	}
	slices.SortStableFunc(p.Works, func(a, b Pace) int { return cmp.Compare(b.doneAt, a.doneAt) })
	// Items done in one work may each tell it: it counts once.
	p.Works = slices.DeleteFunc(p.Works, func(w Pace) bool {
		again := told[w.Items[0]]
		for _, id := range w.Items {
			told[id] = true
		}
		return again
	})
	usual, whole := p.usual()
	for i := range p.Works {
		p.Works[i].slow(usual, whole)
	}
	p.Works = slices.DeleteFunc(p.Works, func(w Pace) bool { return w.doneAt <= since })
	p.Works = p.Works[:min(len(p.Works), recent)]
	p.Pace = together(p.Works)
	seen := slices.DeleteFunc(slices.Clone(p.Works), func(w Pace) bool { return w.Total == 0 })
	if len(seen) >= lasting && !slices.ContainsFunc(seen[:lasting], func(w Pace) bool { return float64(w.Again) < telling*float64(w.Total) }) {
		l := together(seen[:lasting])
		l.Proof = l.repeated()
		p.Lasting = &l
	}
	return p
}

// lasting is in how many works in a row something has to come back, and telling
// the part of a work from which on it counts.
const (
	lasting = 3
	telling = 0.01
)

// usual is how long each check takes in the last works, and how long all
// checks of one work do.
func (p *Paces) usual() (usual map[string]int64, whole float64) {
	usual = map[string]int64{}
	each, all := map[string][]float64{}, []float64{}
	for _, w := range p.Works[:min(len(p.Works), recent)] {
		for _, c := range w.time.Checks {
			if !c.Cut {
				each[c.Name] = append(each[c.Name], float64(c.Took))
			}
		}
		if w.Total > 0 {
			all = append(all, float64(w.Total))
		}
	}
	for name, l := range each {
		if m := int64(math.Round(median(l))); m > 0 {
			usual[name] = m
			p.Usual = append(p.Usual, Slow{Name: name, Took: m, Usual: m, Times: 1})
		}
	}
	slices.SortFunc(p.Usual, func(a, b Slow) int { return cmp.Or(cmp.Compare(b.Took, a.Took), cmp.Compare(a.Name, b.Name)) })
	return usual, median(all)
}

// slow finds the checks that made the work wait: the longest of a round, where
// it took twice as long as usual and that is a part of the whole that counts.
// One that was stopped after such a time counts too: somebody stopped it
// because it did not end, and by then the time was spent.
func (w *Pace) slow(usual map[string]int64, whole float64) {
	longest := map[int64]Check{}
	for _, c := range w.time.Checks {
		if c.Took > longest[c.Round].Took {
			longest[c.Round] = c
		}
	}
	for _, c := range longest {
		if u := usual[c.Name]; u > 0 && float64(c.Took) >= much*float64(u) && float64(c.Took-u) >= share*whole {
			w.Slow = append(w.Slow, Slow{c.Name, c.Took, u, times(float64(c.Took), float64(u)), &Proof{Unit: "分", Rows: []Figure{{"いつもの" + c.Name, inMinutes(u, 1)}, {"長くなった" + c.Name, inMinutes(c.Took, 1)}}}})
		}
	}
	slices.SortFunc(w.Slow, func(a, b Slow) int { return cmp.Or(cmp.Compare(b.Took, a.Took), cmp.Compare(a.Name, b.Name)) })
}

// pace adds up what ran. Where several checks ran at once, the time belongs to
// the one that was needed most: a first run before a repeated one.
func (t *Time) pace(items []string, doneAt int64) Pace {
	w := Pace{Items: items, Untold: len(t.Checks) == 0, doneAt: doneAt, time: t}
	spans, was := [][2]int64{}, int64(0)
	for _, why := range []string{"", byMain, byFix, byAgain} {
		for _, c := range t.Checks {
			if c.Why == why {
				spans = append(spans, [2]int64{c.At, c.At + c.Took*1000})
			}
		}
		now := spanned(spans)
		w.add(why, now-was)
		was = now
	}
	if t.Local != nil {
		w.add(byLocal, t.Local.Took)
	}
	return w
}

func (w *Pace) add(why string, took int64) {
	if took <= 0 {
		return
	}
	w.Total += took
	if why != "" {
		w.Again += took
	}
	if i := slices.IndexFunc(w.By, func(s Spell) bool { return s.Why == why }); i >= 0 {
		w.By[i].Took += took
	} else {
		w.By = append(w.By, Spell{why, took})
	}
}

// together is several works as one, the first runs before the longest repeats.
func together(l []Pace) (all Pace) {
	all.Items, all.Untold = []string{}, true
	for _, w := range l {
		all.Items = append(all.Items, w.Items...)
		all.Untold = all.Untold && w.Untold
		for _, s := range w.By {
			all.add(s.Why, s.Took)
		}
		all.Slow = append(all.Slow, w.Slow...)
	}
	slices.SortStableFunc(all.By, func(a, b Spell) int {
		if (a.Why == "") != (b.Why == "") {
			return cmp.Compare(a.Why, b.Why)
		}
		return cmp.Compare(b.Took, a.Took)
	})
	slices.SortStableFunc(all.Slow, func(a, b Slow) int { return cmp.Compare(b.Took, a.Took) })
	return all
}

// reasons are the names of why a check ran once more, as the page tells them.
var reasons = map[string]string{byMain: "mainの取り込み", byFix: "修正の後", byAgain: "同じコミットの再実行", byLocal: "変更のない検査の繰り返し"}

// repeated is how long one work repeated checks by each reason, the longest last.
func (w *Pace) repeated() *Proof {
	p := Proof{Unit: "分"}
	for _, s := range w.By {
		if s.Why != "" {
			p.Rows = append(p.Rows, Figure{"検査のやり直し：" + reasons[s.Why], inMinutes(s.Took, lasting)})
		}
	}
	slices.Reverse(p.Rows)
	return &p
}

// inMinutes is the mean of so many works, with one digit.
func inMinutes(seconds, works int64) float64 {
	return math.Round(float64(seconds)/float64(works)/6) / 10
}

// spanned is how many seconds these spans cover. What overlaps counts once.
func spanned(spans [][2]int64) (n int64) {
	l, end := slices.Clone(spans), int64(0)
	slices.SortFunc(l, func(a, b [2]int64) int { return cmp.Compare(a[0], b[0]) })
	for _, s := range l {
		if from := max(s[0], end); s[1] > from {
			n, end = n+s[1]-from, s[1]
		}
	}
	return (n + 500) / 1000
}
