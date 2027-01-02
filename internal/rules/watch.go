package rules

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// A change of how the work is done is not tried with a made-up product. What to
// look at is kept with its item, and reaches the next real work at the stage
// that it is for. That work tells once whether it was so, with the data that proves it.

// watches is how many a change may name, and how many one stage gets at once.
const watches = 3

// Watch is one thing that the change is to bring about, for whoever takes the stage.
type Watch struct {
	Who string `json:"who" jsonschema:"who takes the stage where it can be seen: dig, jam, mix, flow, live or tune"`
	Say string `json:"say" jsonschema:"at most 40 letters: what has to happen in that stage, so that one can tell whether it did"`
}

// Watched is a Watch as it reached a work, and what was seen there.
type Watched struct {
	ID    string `json:"id"`
	Say   string `json:"say"`
	Stage string `json:"stage"`
	At    int64  `json:"at"`
	// OK is there once it was looked at, Got what proves it and Why what Claude said of it.
	OK   *bool  `json:"ok,omitempty"`
	Got  string `json:"got,omitempty"`
	Why  string `json:"why,omitempty"`
	Done int64  `json:"done,omitempty"`
}

// Of is the item whose change it belongs to.
func (x Watched) Of() string { return x.ID[:max(0, strings.LastIndex(x.ID, "-"))] }

// Sight is the answer of Claude to one of them.
type Sight struct {
	ID   string `json:"id" jsonschema:"of watch, as it was returned"`
	OK   bool   `json:"ok" jsonschema:"whether it was so. What cannot be proven by the work is false"`
	Say  string `json:"say" jsonschema:"at most 30 letters: what became of it, said on the stage by who takes it"`
	Data Ref    `json:"data" jsonschema:"what in this work proves it, as in talk"`
}

// watch checks what the next works are to look at.
func watch(l []Watch) ([]Watch, string) {
	if len(l) > watches {
		return nil, fmt.Sprintf("次の作業で確かめること（watch）は、%d件までです。", watches)
	}
	out := []Watch{}
	for _, x := range l {
		x.Say = trim(x.Say)
		if n := utf8.RuneCountInString(x.Say); !slices.Contains(six, x.Who) || n == 0 || n > feels {
			return nil, fmt.Sprintf("次の作業で確かめること（watch）には、担当（who）と、できたかどうかを判断できる内容（say、1〜%d文字）を指定してください。", feels)
		}
		out = append(out, x)
	}
	return out, ""
}

// watching adds to a work what its stage has to look at: what came with an
// accepted change, and what no other work has got.
func (s *State) watching(id string, w *Work, begins bool) {
	if w.Merges() {
		return
	}
	taken := map[string]bool{}
	for _, x := range w.Watched {
		taken[x.ID] = true
	}
	for _, e := range s.Entries {
		for _, x := range e.Watched {
			taken[x.ID] = true
		}
	}
	for _, d := range s.Doing {
		for _, x := range d.Watched {
			taken[x.ID] = true
		}
	}
	on, _ := s.On(id)
	who, room := w.Takers(on)[w.Step], watches
	for _, e := range s.Entries {
		if e.ID == id || e.Merged != nil || s.state(e.ID) != "done" {
			continue
		}
		for n, x := range e.Watch {
			key := fmt.Sprintf("%s-%d", e.ID, n+1)
			if taken[key] || room == 0 || x.Who != who && !(x.Who == tune && begins) {
				continue
			}
			w.Watched, room = append(slices.Clone(w.Watched), Watched{ID: key, Say: x.Say, Stage: w.Steps[w.Step], At: w.Beat}), room-1
		}
	}
}

// unseen are those that nobody has answered yet.
func unseen(l []Watched) (out []Watched) {
	for _, x := range l {
		if x.OK == nil {
			out = append(out, x)
		}
	}
	return out
}

// due are those that cannot be seen any more once the operation is done: whoever
// takes several stages in a row tells it with the last of them, Tune with the end.
func (s *State) due(o Operation, w *Work, l []Watched) []Watched {
	l = unseen(l)
	if o.Page || w == nil || !slices.Contains([]string{"next", "finish", "end"}, o.Do) {
		return nil
	}
	if o.Do != "next" {
		return l
	}
	on, _ := s.On(o.ID)
	later := append(slices.Clone(w.Takers(on)[min(max(w.Step, 0)+1, len(w.Steps)):]), tune)
	return slices.DeleteFunc(l, func(x Watched) bool { return slices.Contains(later, s.taker(x)) })
}

// taker is who looks at it, as its item tells.
func (s *State) taker(x Watched) string {
	for _, e := range s.Entries {
		for n, y := range e.Watch {
			if x.ID == fmt.Sprintf("%s-%d", e.ID, n+1) {
				return y.Who
			}
		}
	}
	return ""
}

// Unseen are those of the work on an item.
func (s *State) Unseen(id string) []Watched {
	if d := s.Doing[id]; d != nil {
		return unseen(d.Watched)
	}
	return nil
}

// Unanswered tells how to answer them.
func Unanswered(l []Watched) string {
	all := []string{}
	for _, x := range l {
		all = append(all, x.ID+"「"+x.Say+"」")
	}
	return "確かめることの結果がありません：" + strings.Join(all, "、") + "。watched に、できたかどうか（ok）と根拠（data）を指定してください。"
}

// sights puts the answers to what the work has to look at. What was said of it
// stands in the conversation as well, under the same rules.
func (s *State) sights(o Operation, w *Work) (l []Watched, said Conversation, text, bad string) {
	if w != nil {
		l = slices.Clone(w.Watched)
	}
	for _, x := range o.Watched {
		n := slices.IndexFunc(l, func(y Watched) bool { return y.ID == x.ID && y.OK == nil })
		if n < 0 {
			return nil, nil, "", x.ID + " は、この作業で確かめることではないか、結果を保存済みです。"
		}
		y, kind, word := &l[n], "good", "できた"
		if !x.OK {
			kind, word = "bad", "できなかった"
		}
		on, _ := s.On(o.ID)
		talk, why := s.spoken(o.ID, []Line{{Who: w.Takers(on)[min(max(w.Step, 0), len(w.Steps)-1)], Say: x.Say, Kind: kind, Data: &x.Data}}, o.T+int64(len(said)))
		if why != "" {
			return nil, nil, "", why
		}
		got, _ := s.label(*talk[0].Data, !x.OK)
		// How long the stage took is known here, and not left to who did the work.
		y.OK, y.Why, y.Done = &x.OK, talk[0].Say, o.T
		y.Got = fmt.Sprintf("%s。「%s」の開始から%d分", got, y.Stage, max(0, o.T-y.At)/60000)
		// The cause is looked for in the stage where it was seen, not where it was handed over.
		y.Stage = w.Steps[min(max(w.Step, 0), len(w.Steps)-1)]
		said, text = append(said, talk...), text+fmt.Sprintf("\n確かめた結果：「%s」%s（%s）", y.Say, word, y.Got)
	}
	return l, said, text, ""
}
