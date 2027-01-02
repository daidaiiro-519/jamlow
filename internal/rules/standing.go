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
	// Turns is from when on it is another one, if no word comes.
	Turns int64 `json:"turns,omitempty"`
}

// open tells that no time ends the wait, and that the person has nothing to do about it.
func (w *Wait) open() bool { return w.Begin || len(w.After) > 0 || w.Count > 0 }

// wrong tells why there is no such wait: it is for one thing, and says which.
func (w *Wait) wrong() string {
	n := 0
	for _, is := range []bool{w.Until > 0, w.Begin, len(w.After) > 0, w.Count != 0} {
		if is {
			n++
		}
	}
	switch {
	case trim(w.Text) == "":
		return "「" + ActName(Holding) + "」と「" + ActName(Yours) + "」には、待つ物（text）が必要です。"
	case n > 1:
		return "待つ物は、予定の時刻（until）、件数の完了（count）、アイテムの完了（after）、開始（begin）のどれか1つだけを指定できます。"
	case w.Count < 0:
		return "件数（count）は、1以上で指定してください。"
	}
	return ""
}

// asks is what only the person can do.
func (w *Work) asks() *Wait {
	if w == nil || w.Wait == nil || w.Wait.Until > 0 || w.Wait.open() {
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
	last, answered := w.Beat, false
	if ask := w.asks(); ask != nil {
		if asked <= ask.At {
			return Stands{State: Yours, Since: ask.At}
		}
		last, answered = max(last, asked), true
	}
	s := Stands{State: Playing, Since: last}
	if answered {
		// The person has done it, and nobody has gone on yet.
		s.State, s.Asked = Holding, true
	}
	if w.Wait != nil && w.Wait.Until > 0 {
		s.State = Holding
	}
	// A word that came after the announced time leaves only the usual silence.
	if until := w.planned(); until > last {
		s.Until = until
	}
	due := max(last, s.Until)
	if s.Turns = due + Quiet + 1; now >= s.Turns {
		s.State, s.Since, s.Asked, s.Turns = Silent, due, asked > due && now-asked <= Quiet, 0
		if s.Asked {
			s.Turns = asked + Quiet + 1
		}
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
	if o.Count != 0 || len(o.After) > 0 {
		w := &Wait{Text: text, At: o.T, Until: until, After: o.After, Count: o.Count, Since: o.Since}
		if w.Count > 0 && w.Since == 0 {
			w.Since = o.T
		}
		if utf8.RuneCountInString(text) > awaited {
			return nil, "待った後に行うこと（text）は、「効果を確認」のように、1〜20文字で書いてください。"
		}
		return w, w.wrong()
	}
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
