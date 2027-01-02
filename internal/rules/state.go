// Package rules decides what each press on a backlog changes, and when it is
// refused: adopting, accepting, merging and judging the goal. It is given the
// stored data and answers with the words for Claude and the documents to write.
// It knows nothing of a screen, a network or a database, so that the screen and
// the local app can run the same code.
package rules

import (
	"encoding/json"
	"maps"
	"strings"
	"unicode"
)

// Doc is the part of a document that is written.
type Doc map[string]any

// State is the stored data a rule looks at.
type State struct {
	Words   map[string]*Words  `json:"words"`
	Sent    map[string]*Status `json:"sent"`
	Entries []*Entry           `json:"entries"`
	Order   struct {
		IDs []string `json:"ids"`
	} `json:"order"`
	Runs map[string]struct {
		List []Run `json:"list"`
	} `json:"runs"`
	Goals map[string]Goal `json:"goals"`
	Mixes []*Mix          `json:"mixes"`
	// Wishes hold up the item they are about until they are answered.
	Wishes []*Wish `json:"wishes"`
	// Doing is the work going on. Facts say nothing about it.
	Doing map[string]*Work `json:"doing"`
	// Update is the newer version of the page itself.
	Update *Update `json:"update"`
	// Security is what the daily check for vulnerabilities found.
	Security *Security `json:"security"`
	// Principles are those of the product, with the proposals.
	Principles *Principles `json:"principles"`
	// Review is the last look at the data of the work.
	Review *Review `json:"review"`
	// Playback is the last time the six looked back.
	Playback *Playback `json:"playback"`
	// Events tell what happened, by what it happened to.
	Events map[string]*Events `json:"events"`
	beside map[string][]Moment
}

// Words are the plans and conditions of an item.
type Words struct {
	Ask     *string     `json:"ask"`
	Trouble *string     `json:"trouble"`
	Answers []Plan      `json:"answers"`
	Accept  []Condition `json:"accept"`
	// Aim is only what of it says something about items that were delivered before.
	Aim *struct {
		Before []Before `json:"before"`
	} `json:"aim,omitempty"`
}

// Before is an item that was delivered before, and what its aim still lacked:
// that is why this one is made. Without Lacks it lacked nothing. From are the
// wishes that showed it.
type Before struct {
	Item  string   `json:"item"`
	Lacks string   `json:"lacks,omitempty"`
	From  []string `json:"from,omitempty"`
}

// Plan is one way to do an item.
type Plan struct {
	Name string `json:"name"`
	Said string `json:"said"`
}

// Past is the history as it was kept before there were events. Nothing adds to it.
type Past struct {
	At     int64   `json:"at"`
	Said   string  `json:"said"`
	Reason *string `json:"reason,omitempty"`
}

// Status is what became of an item since a plan of it was adopted.
type Status struct {
	Answer string  `json:"answer"`
	At     int64   `json:"at"`
	State  string  `json:"state"`
	Was    string  `json:"was"`
	By     string  `json:"by"`
	Reason *string `json:"reason"`
	Log    []Past  `json:"log"`
	Miss   string  `json:"miss"`
	DoneAt int64   `json:"doneAt"`
	// Since is from when results count: the adoption or the last 差し戻し. One
	// stored before this was kept has none.
	Since int64 `json:"since,omitempty"`
	// Accept are the IDs of the conditions that the person adopted the plan with.
	Accept []string `json:"accept,omitempty"`
	// Zone is where the person was when they accepted it, in minutes east of UTC.
	Zone *int `json:"zone,omitempty"`
}

// Wish is what the person asked for. One that was sent about an item (Of)
// holds it up until Claude has answered it or the person takes it back.
type Wish struct {
	ID       string `json:"id"`
	Of       string `json:"of"`
	Said     string `json:"said"`
	Name     string `json:"name"`
	Art      int    `json:"art"`
	At       int64  `json:"at"`
	Done     bool   `json:"done"`
	Answered int64  `json:"answered"`
	Off      int64  `json:"off"`
	Issue    *Issue `json:"issue"`
	// Note is what Claude answered.
	Note string `json:"note"`
}

// Issue is where a wish of somebody else came from. The person decides (What)
// whether it goes into the backlog, and Claude tells them on GitHub (Told).
type Issue struct {
	URL     string `json:"url"`
	Trouble string `json:"trouble"`
	Ja      string `json:"ja,omitempty"`
	Lang    string `json:"lang,omitempty"`
	What    string `json:"what,omitempty"`
	At      int64  `json:"at,omitempty"`
	Told    int64  `json:"told,omitempty"`
}

// Origin is the wish an item came from.
type Origin struct {
	Wish string  `json:"wish"`
	Part *string `json:"part,omitempty"`
}

// Over says that adopting By takes the item in ("in") or makes it needless.
type Over struct {
	By     string `json:"by"`
	Kind   string `json:"kind"`
	Why    string `json:"why"`
	Accept []int  `json:"accept"`
}

// Taken is an item that was taken in, with the conditions that came with it.
type Taken struct {
	ID     string   `json:"id"`
	What   string   `json:"what"`
	Accept []int    `json:"accept,omitzero"`
	From   []Origin `json:"from,omitempty"`
}

type Merged struct {
	Into string `json:"into"`
	Kind string `json:"kind"`
	Why  string `json:"why"`
	At   int64  `json:"at"`
}

type Entry struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Title   *string  `json:"title"`
	Trouble *string  `json:"trouble"`
	At      int64    `json:"at"`
	MadeAt  *int64   `json:"madeAt"`
	From    []Origin `json:"from"`
	Over    []Over   `json:"over"`
	Against []struct {
		ID   string `json:"id"`
		Plan string `json:"plan"`
	} `json:"against"`
	Merged   *Merged           `json:"merged"`
	Took     []Taken           `json:"took"`
	Scope    *Scope            `json:"scope,omitempty"`
	Usage    *Usage            `json:"usage,omitempty"`
	Improve  *Improve          `json:"improve,omitempty"`
	Compared map[string]string `json:"compared"`
	Lines    Conversation      `json:"lines,omitempty"`
	// Felt is what an older version kept beside the lines, Given the change handed to them.
	Felt  []Felt `json:"felt,omitempty"`
	Given *Given `json:"given,omitempty"`
	// Got is what other works handed over to the one on this item.
	Got []Got `json:"got,omitempty"`
	// Watch is what the next works look at once this change is accepted, Watched what this one saw of others.
	Watch   []Watch   `json:"watch,omitempty"`
	Watched []Watched `json:"watched,omitempty"`
	// After are the items whose result this one uses: it is accepted after them,
	// and begins without waiting. Until is what only the person can decide before it begins.
	After []string `json:"after,omitempty"`
	Until string   `json:"until,omitempty"`
	// Asked is when the person last let the work go on: what it waited for before is done.
	Asked int64 `json:"asked,omitempty"`
	// Stage is where the work stood when the person let it go on.
	Stage string `json:"stage,omitempty"`
}

// holds tells whether the work waits for what only the person can do.
func (e *Entry) holds(w *Work) bool { return w.asks() != nil && e.Asked <= w.Wait.At }

// Mix is a set of items that are better decided together. Near ones stay apart
// and are adopted in one press, the same ones become one item (Into).
type Mix struct {
	ID     string            `json:"id"`
	IDs    []string          `json:"ids"`
	Kind   string            `json:"kind"`
	Name   string            `json:"name"`
	Why    string            `json:"why"`
	Into   string            `json:"into"`
	Accept map[string][]int  `json:"accept"`
	Marks  map[string]string `json:"marks"`
	State  string            `json:"state"`
}

// Run is one check against a condition. Of names the condition; Accept is its
// place when the result was written, which is all that older results have.
type Run struct {
	Accept int    `json:"accept"`
	Of     string `json:"of,omitempty"`
	At     int64  `json:"at,omitempty"`
	Want   string `json:"want"`
	Got    string `json:"got"`
	Rest   string `json:"rest"`
	nth    int    // its place among all results of the item
}

// Write is one document. "set" replaces it, "update" changes the given fields, "delete" takes it away.
type Write struct {
	Op   string `json:"op"`
	Path string `json:"path"`
	Data any    `json:"data,omitempty"`
}

// Command is what a press comes to. The first write goes with the text, the
// others follow from it. With Refused set, nothing is written.
type Command struct {
	Text    string  `json:"text,omitempty"`
	Writes  []Write `json:"writes,omitempty"`
	Refused string  `json:"refused,omitempty"`
	// Roles names the members whose documents the work goes on with from here.
	Roles []string `json:"roles,omitempty"`
	// Handed is what to do otherwise in the stage that begins.
	Handed string `json:"handed,omitempty"`
	// Watch is what the stage that begins has to look at.
	Watch []Watched `json:"watch,omitempty"`
	// Passed is what other works handed over and nobody here has read yet.
	Passed []Passed `json:"passed,omitempty"`
	// Uses are the items whose result the work uses, UsedBy those that use its own.
	Uses   []Tie `json:"uses,omitempty"`
	UsedBy []Tie `json:"usedBy,omitempty"`
	// Event is what the operation was. It is kept with the writes.
	Event *Event `json:"event,omitempty"`
}

func no(why string) Command {
	return Command{Refused: why + "最新の内容を確認してください。"}
}
func update(path string, d any) Write { return Write{"update", path, d} }
func set(path string, d any) Write    { return Write{"set", path, d} }

func (s *State) find(id string) *Entry {
	for _, e := range s.Entries {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// Title is the name of an item as the person reads it.
func (s *State) Title(id string) string { return s.title(id) }

func (s *State) title(id string) string {
	if w := s.Words[id]; w != nil && w.Ask != nil {
		return *w.Ask
	}
	if e := s.find(id); e != nil && e.Title != nil {
		return *e.Title
	}
	return id
}

func (s *State) plan(id, name string) *Plan { return (&Item{words: s.Words[id]}).plan(name) }

// said is an adoption in words.
func (s *State) said(id string) string {
	if st := s.Sent[id]; st != nil {
		if p := s.plan(id, st.Answer); p != nil {
			return p.Said
		}
	}
	return s.title(id)
}

func (s *State) state(id string) string {
	if st := s.Sent[id]; st != nil {
		return st.State
	}
	return ""
}

// stands tells whether an adoption still counts.
func (s *State) stands(id string) bool {
	st := s.Sent[id]
	return st != nil && st.Answer != "" && st.State != "open" && st.State != "void" && st.State != "redo"
}

// after is the state once these writes are stored.
func (s *State) after(writes []Write) (*State, error) {
	n := *s
	n.Sent = map[string]*Status{}
	for id, st := range s.Sent {
		n.Sent[id] = st
	}
	n.Doing = maps.Clone(s.Doing)
	if n.Doing == nil {
		n.Doing = map[string]*Work{}
	}
	n.Entries, n.Wishes = append([]*Entry{}, s.Entries...), append([]*Wish{}, s.Wishes...)
	for _, w := range writes {
		kind, id, _ := strings.Cut(w.Path, "/")
		switch kind {
		case "answers":
			st, err := merged(n.Sent[id], w)
			if err != nil {
				return nil, err
			}
			n.Sent[id] = st
		case "doing":
			if w.Op == "delete" {
				delete(n.Doing, id)
				continue
			}
			d, err := merged(n.Doing[id], w)
			if err != nil {
				return nil, err
			}
			n.Doing[id] = d
		case "items":
			for i, e := range n.Entries {
				if e.ID != id {
					continue
				}
				e, err := merged(e, w)
				if err != nil {
					return nil, err
				}
				e.ID = id
				n.Entries[i] = e
			}
		case "wishes":
			for i, x := range n.Wishes {
				if x.ID != id {
					continue
				}
				x, err := merged(x, w)
				if err != nil {
					return nil, err
				}
				x.ID = id
				n.Wishes[i] = x
			}
		}
	}
	return &n, nil
}

func merged[T any](old *T, w Write) (*T, error) {
	fields := map[string]json.RawMessage{}
	if old != nil && w.Op != "set" {
		if err := again(old, &fields); err != nil {
			return nil, err
		}
	}
	if err := again(w.Data, &fields); err != nil {
		return nil, err
	}
	n := new(T)
	return n, again(fields, n)
}

func again(from, to any) error {
	b, err := json.Marshal(from)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, to)
}

// trim takes away what JavaScript's trim does.
func trim(t string) string {
	return strings.TrimFunc(t, func(r rune) bool { return r == '\ufeff' || unicode.IsSpace(r) && r != '\u0085' })
}
