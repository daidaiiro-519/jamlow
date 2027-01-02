package rules

import (
	"math"
	"slices"
)

// Scope is what the work on an item changes, and what it leaves as it is.
type Scope struct {
	Change []string `json:"change"`
	Keep   []string `json:"keep"`
}

// Usage is what the work on an item uses, in tokens. Nothing in it is guessed:
// the estimate is worked out from the finished items in From.
type Usage struct {
	From []string `json:"from,omitempty"`
	// Start is the total of the conversation when the work began, where it can't be measured from its log.
	Start int64 `json:"start,omitempty"`
	Used  int64 `json:"used,omitempty"`
	// Reread is the part of Used that only read the same conversation again.
	Reread int64 `json:"reread,omitempty"`
	// Waste is about what of Used was read for nothing. It is absent where nothing was noted.
	Waste *Waste `json:"waste,omitempty"`
	// Time is how long the checks took.
	Time *Time    `json:"time,omitempty"`
	With []string `json:"with,omitempty"`
	Why  string   `json:"why,omitempty"`
	Over *Excess  `json:"over,omitempty"`
	// Talks are the conversations that worked on it, with how often Claude was asked in each.
	Talks []Talk `json:"talks,omitempty"`
	// Needed is why it had to use far more than other work, where nothing is to be improved.
	Needed string `json:"needed,omitempty"`
	// Unknown is why nobody can tell what it used.
	Unknown string `json:"unknown,omitempty"`
}

// Talk is what one conversation did for an item: the requests by phase, and the
// tokens where they are known.
type Talk struct {
	// ID is a mark, so that a conversation that goes on is not counted twice.
	ID     string `json:"id"`
	Plan   int64  `json:"plan"`
	Build  int64  `json:"build"`
	After  int64  `json:"after"`
	Used   int64  `json:"used,omitempty"`
	Reread int64  `json:"reread,omitempty"`
	// Checks is what checks outside the conversation used, such as those on GitHub.
	Checks int64 `json:"checks,omitempty"`
	// Runs is how many of them there were.
	Runs int64 `json:"runs,omitempty"`
}

// Waste is what was read for nothing, in tokens and by kind.
type Waste struct {
	Read  int64 `json:"read"`
	Check int64 `json:"check"`
	Retry int64 `json:"retry"`
	Long  int64 `json:"long"`
}

// WasteKinds are the names of the kinds on the page.
var WasteKinds = [4]string{"同じファイルの読み直し", "変更のない検査の繰り返し", "失敗した操作のやり直し", "長すぎる出力の読み込み"}

// Each is the tokens of every kind, in the order of WasteKinds.
func (w Waste) Each() [4]int64 { return [4]int64{w.Read, w.Check, w.Retry, w.Long} }

// Add puts the waste of a second round of work to that of the first.
func (w Waste) Add(o Waste) Waste {
	return Waste{w.Read + o.Read, w.Check + o.Check, w.Retry + o.Retry, w.Long + o.Long}
}

// Excess asked the person whether the work goes on, up to version 0.22. Work is
// no longer stopped for its size.
type Excess struct {
	To  int64  `json:"to"`
	Why string `json:"why"`
	At  int64  `json:"at"`
	OK  int64  `json:"ok,omitempty"`
}

// Estimate is the mean of what the similar finished items used, and how many they are.
func (s *State) Estimate(id string) (tokens int64, count int) {
	e := s.find(id)
	if e == nil || e.Usage == nil {
		return 0, 0
	}
	sum := 0.0
	for _, f := range e.Usage.From {
		if o := s.find(f); f != id && o != nil && s.state(f) == "done" && o.Usage != nil && o.Usage.Used > 0 {
			sum += float64(o.Usage.Used) / float64(len(o.Usage.With)+1)
			count++
		}
	}
	if count == 0 {
		return 0, 0
	}
	return int64(math.Round(sum / float64(count))), count
}

// open tells whether the work on an item is still ahead or going on.
func (s *State) open(id string) bool {
	e, st := s.find(id), s.state(id)
	return e != nil && e.Merged == nil && (st == "" || st == "open" || st == "working" || st == "redo")
}

// GoOn lets the work use more than was estimated.
func (s *State) GoOn(id string, t int64) Command {
	e := s.find(id)
	if !s.open(id) || e.Usage == nil || e.Usage.Over == nil || e.Usage.Over.OK > 0 {
		return no("使用量の確認は、終了しています。")
	}
	u := *e.Usage
	over := *u.Over
	over.OK = t
	u.Over = &over
	return Command{Text: "「" + s.title(id) + "」を、見込みを超えて続行します。", Writes: []Write{update("items/"+id, Doc{"usage": u})}}
}

// Released is the stage of work that the person let begin before its conditions were met: nothing had stopped.
const Released = "開始の操作"

// held is what the item, or a wish about it, asks of the person, and nil where nothing waits for them.
func (s *State) held(id string) *Wait {
	e, since := s.find(id), int64(0)
	if st := s.item(id).status; st != nil {
		since = st.At
	}
	if e == nil {
		return nil
	}
	works := []*Work{current(s.Doing[id], since)}
	if works[0] == nil {
		for _, w := range s.waiting(id) {
			works = append(works, current(s.Doing[w.ID], w.At))
		}
	}
	if n := slices.IndexFunc(works, e.holds); n >= 0 {
		return works[n].Wait
	}
	return nil
}

// Resume asks for the work on an item to go on from the stage where it stopped,
// or to begin where it has not, whatever it waited for.
func (s *State) Resume(id, stage string, t int64) Command {
	// Handed over, it is in the works again while a wish about it or a check of a condition is left.
	merging := s.state(id) == "done" && s.Doing[id].Merges()
	if !merging && !s.open(id) && !(s.state(id) == "check" && s.item(id).Stage() != Checking) {
		return no("このアイテムは、作業中ではありません。")
	}
	if !merging && s.item(id).Stage() == Choosing {
		return no("「" + s.title(id) + "」は、採用する案の判断を待っているため、再開する作業がありません。")
	}
	say := "「" + s.title(id) + "」の作業を再開してください。"
	d := Doc{"asked": t, "stage": "実装の開始"}
	if b := s.start(id); b != nil {
		// Whoever lets it begin does not wait for anything any more, and it had not stopped.
		if !b.Ready() {
			d["stage"] = Released
		}
		all := []Write{}
		for _, e := range s.parts(id) {
			x := Doc{}
			if e.ID == id {
				x = d
			}
			if len(e.After) > 0 {
				x["after"] = []string{}
			}
			if e.Until != "" {
				x["until"] = ""
			}
			if len(x) > 0 {
				all = append(all, update("items/"+e.ID, x))
			}
		}
		return Command{Text: "「" + s.title(id) + "」の実装を開始してください。", Writes: all}
	}
	if w := s.held(id); w != nil {
		// The clock of a phone can be behind: the answer always comes after what was asked.
		d["asked"] = max(t, w.At+1)
		say = "「" + s.title(id) + "」で頼まれた操作が終わりました。作業を再開してください。"
	}
	if stage != "" {
		say, d["stage"] = say+"\n止まった段階："+stage, stage
	}
	return Command{Text: say, Writes: []Write{update("items/"+id, d)}}
}
