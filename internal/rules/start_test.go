package rules

import (
	"strings"
	"testing"
)

// waitingFor is two adopted items, B and C, that wait for A, whose result waits to be accepted.
const waitingFor = `{"words":{
 "A":{"ask":"公開","answers":[{"name":"案","said":"公開する"}],"accept":[{"name":"開ける"}]},
 "B":{"ask":"要望の受付","answers":[{"name":"案","said":"受け付ける"}],"accept":[{"name":"届く"}]},
 "C":{"ask":"使い方の説明","answers":[{"name":"案","said":"説明する"}],"accept":[{"name":"読める"}]},
 "D":{"ask":"色の変更","answers":[{"name":"案","said":"変える"}],"accept":[{"name":"青い"}]}},
"sent":{"A":{"answer":"案","at":10,"state":"check","step":2},"B":{"answer":"案","at":20,"state":"working","step":0},"C":{"answer":"案","at":30,"state":"working","step":0},"D":{"answer":"案","at":40,"state":"working","step":0}},
"runs":{"A":{"list":[{"accept":0,"want":"出る","got":"出る"}]}},"order":{"ids":["C","B"]},"goals":{},"entries":[
 {"id":"A","at":1},{"id":"B","at":1,"after":["A"]},{"id":"C","at":1,"after":["A"]},{"id":"D","at":1}]}`

// accepted is the press that completes A.
var accepted = Press{Do: "step", ID: "A", What: "accept", T: 60}

func began(t *testing.T, s *State, id string, on int, ask string, at int64) {
	t.Helper()
	b := s.Facts().Starts[id]
	if len(b.On) != on || !strings.Contains(b.Ask, ask) || (ask == "") != (b.Ask == "") || b.At != at {
		t.Errorf("%s: %+v", id, b)
	}
}

func TestAnAcceptanceLetsTheWorkBeginThatWaitedForIt(t *testing.T) {
	s := load(t, waitingFor)
	began(t, s, "B", 1, "", 20)
	began(t, s, "D", 0, "", 40)
	if l := s.Facts().Starts["B"].Line; l != "「公開」の完了後に開始" {
		t.Error(l)
	}
	refused(t, work(s, "B", "begin", 50), "「公開」の完了後に開始")
	c := s.Do(accepted)
	// Both at once, and nothing of the one that never waited.
	if want := "「公開」を受け入れます。\n開始の条件がそろった2件の実装を、並行で開始してください：「使い方の説明」、「要望の受付」"; c.Text != want {
		t.Errorf("%s", c.Text)
	}
	done(t, s, c)
	began(t, s, "B", 0, "", 60)
	done(t, s, work(s, "B", "begin", 70))
	done(t, s, work(s, "C", "begin", 70))
	status(t, s, "B", "実装中")
	status(t, s, "C", "実装中")
	if _, is := s.Facts().Starts["B"]; is {
		t.Error("it has begun")
	}
}

func TestWorkThatWaitsForTwoBeginsWithTheLast(t *testing.T) {
	s := load(t, waitingFor)
	s.find("B").After, s.find("C").After = []string{"A", "D"}, nil
	if c := s.Do(accepted); c.Text != "「公開」を受け入れます。" {
		t.Error(c.Text)
	}
	s.Sent["D"].State = "done"
	if c := s.Do(accepted); !strings.HasSuffix(c.Text, "「要望の受付」の実装を開始してください。") {
		t.Error(c.Text)
	}
}

func TestWhatIsNeverCompletedAsksThePerson(t *testing.T) {
	s := load(t, waitingFor)
	s.find("A").Merged = &Merged{Into: "A", Kind: "out", Why: "不要", At: 80}
	began(t, s, "B", 0, "「公開」が取り下げになりました", 80)
	refused(t, work(s, "B", "begin", 90), "開始の条件がそろっていません")
	c := s.Resume("B", "", 90)
	if c.Text != "「要望の受付」の実装を開始してください。" {
		t.Error(c.Text)
	}
	written(t, c, "items/B", `{"after":[],"asked":90,"stage":"開始の操作"}`)
	n, _ := s.after(c.Writes)
	s.Entries = n.Entries
	done(t, s, work(s, "B", "begin", 100))

	// Taken in by another item, it is completed with that one.
	s.find("A").Merged = &Merged{Into: "D", Kind: "in", At: 80}
	if b := s.Facts().Starts["C"]; b.Line != "「色の変更」の完了後に開始" {
		t.Errorf("%+v", b)
	}
	s.Sent["D"].State, s.Sent["D"].DoneAt = "done", 95
	began(t, s, "C", 0, "", 95)
}

func TestWhatOnlyThePersonDecidesIsAskedOfThem(t *testing.T) {
	s := load(t, waitingFor)
	s.find("B").Until = "試す人が決まったら、「開始する」を押してください。"
	began(t, s, "B", 1, "", 20)
	if c := s.Do(accepted); strings.Contains(c.Text, "要望の受付") {
		t.Error(c.Text)
	}
	done(t, s, s.Do(accepted))
	began(t, s, "B", 0, "試す人", 60)
	written(t, s.Resume("B", "", 90), "items/B", `{"after":[],"asked":90,"stage":"開始の操作","until":""}`)
}

func TestAnAdoptionSaysWhatItWaitsFor(t *testing.T) {
	s := load(t, waitingFor)
	s.Sent["B"] = nil
	delete(s.Sent, "B")
	if c := s.Adopt("B", "案", "", nil, nil, 50); !strings.HasSuffix(c.Text, "\n開始の条件：「公開」の完了後に開始") {
		t.Error(c)
	}
	if c := s.Adopt("D", "案", "", nil, nil, 50); strings.Contains(c.Text, "開始の条件") {
		t.Error(c.Text)
	}
}

func TestItemsThatWaitForEachOtherAreFound(t *testing.T) {
	s := load(t, waitingFor)
	if l := s.Circle("B"); l != nil {
		t.Error(l)
	}
	s.find("A").After = []string{"B"}
	if l := s.Circle("B"); strings.Join(l, " ") != "B A" {
		t.Error(l)
	}
	s.find("D").After = []string{"D"}
	if l := s.Circle("D"); strings.Join(l, " ") != "D" {
		t.Error(l)
	}
	if l := s.Circle("C"); l != nil {
		t.Error("it only waits for a circle", l)
	}
}

func TestACircleThroughWhatAnItemTookInIsFound(t *testing.T) {
	s := load(t, waitingFor)
	// D waits for A, because of B that it took in, and A waits for D.
	s.find("B").Merged = &Merged{Into: "D", Kind: "in", At: 50}
	if l := s.Circle("D"); l != nil {
		t.Error(l)
	}
	s.find("A").After = []string{"D"}
	began(t, s, "D", 1, "", 40)
	if l := s.Circle("D"); strings.Join(l, " ") != "D A" {
		t.Error(l)
	}
}

func TestAWishAboutWaitingWorkKeepsItWaiting(t *testing.T) {
	s := load(t, waitingFor)
	s.Wishes = []*Wish{{ID: "W", Of: "B", Said: "赤にしてほしい"}}
	// The wish can be looked at, but nothing is built, and B still waits for A.
	refused(t, work(s, "B", "begin", 50, "設計", "実装", "検証"), "「公開」の完了後に開始")
	c := work(s, "B", "begin", 50, "要望の確認", "案の作成")
	if done(t, s, c); len(c.Writes) != 1 {
		t.Error(c.Writes)
	}
	began(t, s, "B", 1, "", 20)
	c = s.Do(accepted)
	if want := "「公開」を受け入れます。\n開始の条件がそろった「使い方の説明」の実装を開始してください。"; c.Text != want {
		t.Error(c.Text)
	}
	done(t, s, c)
	if c := s.Do(Press{Do: "takeBack", ID: "B", T: 70}); !strings.HasSuffix(c.Text, "「要望の受付」の実装を開始してください。") {
		t.Error(c.Text)
	}
}

func TestWaitingWorkIsNotHandedOver(t *testing.T) {
	s := load(t, waitingFor)
	s.Runs["B"] = s.Runs["A"]
	refused(t, work(s, "B", "finish", 50), "「公開」の完了後に開始")
}

func TestWhatIsCompletedAgainLetsTheWorkBegin(t *testing.T) {
	s := load(t, waitingFor)
	done(t, s, s.Do(accepted))
	done(t, s, s.Do(Press{Do: "step", ID: "A", What: "redo", Text: "色が違う", T: 70}))
	began(t, s, "B", 1, "", 20)
	if c := s.Do(Press{Do: "step", ID: "A", What: "undone", T: 80}); !strings.Contains(c.Text, "そろった2件の実装") {
		t.Error(c)
	}
}

func TestAnItemWaitsForWhatItTookInWaitedFor(t *testing.T) {
	s := load(t, waitingFor)
	s.find("B").Until = "試す人が決まったら、「開始する」を押してください。"
	s.find("B").Merged = &Merged{Into: "D", Kind: "in", At: 50}
	began(t, s, "D", 1, "", 40)
	written(t, s.Resume("D", "", 90), "items/B", `{"after":[],"until":""}`)
	// What it waited for itself is a part of it now: no circle.
	s = load(t, waitingFor)
	s.find("A").Merged = &Merged{Into: "B", Kind: "in", At: 50}
	began(t, s, "B", 0, "", 20)
	if l := s.Circle("B"); l != nil {
		t.Error(l)
	}
}
