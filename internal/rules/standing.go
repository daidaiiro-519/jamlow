package rules

import (
	"strings"
	"unicode/utf8"
)

// The states of a work that goes on. Every screen and the local app read them
// from here, so that none of them counts the minutes for itself.
const (
	Yours   = "you"  // only the person can go on
	Holding = "hold" // it waits for something else, such as a check on GitHub
	Playing = "play" // somebody is at it
	Silent  = "stop" // no word came for too long
)

// Ahead is how far ahead a word can be announced, in minutes: a work that
// stopped while it waited has to be found the same hour.
const Ahead = 60

// awaited is how long the name of what is waited for can be: it stands in one
// line with who waits and until when.
const awaited = 20

// Stands is where a work is at a moment. Since is when it got there, or for a
// silent one when the next word was due. Until is when that word is announced
// for. Asked tells that the person has asked for a silent one to go on.
type Stands struct {
	State string `json:"state"`
	Since int64  `json:"since"`
	Until int64  `json:"until,omitempty"`
	Asked bool   `json:"asked,omitempty"`
}

// asks is what only the person can do. A wait with a time is for something else.
func (w *Work) asks() *Wait {
	if w == nil || w.Wait == nil || w.Wait.Until > 0 {
		return nil
	}
	return w.Wait
}

// planned is the time that Claude announced its next word for.
func (w *Work) planned() int64 {
	if w.Wait != nil && w.Wait.Until > 0 {
		return w.Wait.Until
	}
	return w.Until
}

// Due is when a word of the work was last written or announced for.
func (w *Work) Due() int64 { return max(w.Beat, w.planned()) }

// Stands tells how the work is now. asked is when the person last let it go on:
// what it had asked of them before is done, and the silence counts from then.
func (w *Work) Stands(now, asked int64) Stands {
	last := w.Beat
	if ask := w.asks(); ask != nil {
		if asked <= ask.At {
			return Stands{State: Yours, Since: ask.At}
		}
		last = max(last, asked)
	}
	s := Stands{State: Playing, Since: last}
	if w.Wait != nil && w.Wait.Until > 0 {
		s.State = Holding
	}
	// A word that came after the announced time leaves only the usual silence.
	if until := w.planned(); until > last {
		s.Until = until
	}
	if due := max(last, s.Until); now-due > Quiet {
		s.State, s.Since, s.Asked = Silent, due, asked > due && now-asked <= Quiet
	}
	return s
}

// announced is when the next word comes, out of the minutes Claude expects.
func (o Operation) announced() (int64, string) {
	switch {
	case o.Minutes == 0:
		return 0, ""
	case o.Do != "begin" && o.Do != "next" && o.Do != "beat" && o.Do != "wait":
		return 0, "予定（minutes）は、begin、next、beat、wait のときだけ指定できます。"
	case o.Minutes < 1 || o.Minutes > Ahead:
		return 0, "予定（minutes）は、1〜60分で指定してください。それより長くかかるときは、予定の時刻に更新します。"
	}
	return o.T + o.Minutes*60000, ""
}

// waits is the wait that the operation writes down, or what is wrong with it.
func (o Operation) waits(until int64) (*Wait, string) {
	text := trim(o.Text)
	if until == 0 {
		if text == "" {
			return nil, "必要な操作（text）を入力してください。"
		}
		return &Wait{Text: text, At: o.T}, ""
	}
	// The page adds 待ち itself.
	if text = trim(strings.TrimSuffix(text, "待ち")); text == "" || utf8.RuneCountInString(text) > awaited {
		return nil, "待つ物（text）は、「GitHubの検査」のように、1〜20文字の名前で書いてください。"
	}
	return &Wait{Text: text, At: o.T, Until: until}, ""
}

// Merging is the only step of a work on a finished item: what was accepted is not in the product yet.
const Merging = "マージ"

// merges tells whether these steps only bring what was accepted into the product.
func merges(steps []string) bool { return len(steps) == 1 && steps[0] == Merging }

// Merges tells whether the work only brings what was accepted into the product:
// any other that is left on a finished item is over.
func (w *Work) Merges() bool { return w != nil && merges(w.Steps) }
