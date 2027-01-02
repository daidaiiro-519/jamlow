package rules

import (
	"strings"
	"testing"
)

// waitingFor is two adopted items, B and C, that use the result of A, which waits to be accepted.
const waitingFor = `{"words":{
 "A":{"ask":"公開","answers":[{"name":"案","said":"公開する"}],"accept":[{"name":"開ける"}]},
 "B":{"ask":"要望の受付","answers":[{"name":"案","said":"受け付ける"}],"accept":[{"name":"届く"}]},
 "C":{"ask":"使い方の説明","answers":[{"name":"案","said":"説明する"}],"accept":[{"name":"読める"}]},
 "D":{"ask":"色の変更","answers":[{"name":"案","said":"変える"}],"accept":[{"name":"青い"}]}},
"sent":{"A":{"answer":"案","at":10,"state":"check"},"B":{"answer":"案","at":20,"state":"working"},"C":{"answer":"案","at":30,"state":"working"},"D":{"answer":"案","at":40,"state":"working"}},
"runs":{"A":{"list":[{"accept":0,"want":"出る","got":"出る"}]}},"order":{"ids":["C","B"]},"goals":{},"entries":[
 {"id":"A","at":1},{"id":"B","at":1,"after":["A"]},{"id":"C","at":1,"after":["A"]},{"id":"D","at":1}]}`

// accepted is the press that completes A.
var accepted = Press{Do: "step", ID: "A", What: "accept", T: 60}

func began(t *testing.T, s *State, id string, ask string, at int64) {
	t.Helper()
	b := s.Facts(now).Starts[id]
	if !strings.Contains(b.Ask, ask) || (ask == "") != (b.Ask == "") || b.At != at || b.Ready() != (ask == "") {
		t.Errorf("%s: %+v", id, b)
	}
}

// JP-116 c1, c10: the data is what was written before, when the work had to wait.
func TestWorkBeginsWithoutWaitingForTheItemWhoseResultItUses(t *testing.T) {
	s := load(t, waitingFor)
	began(t, s, "B", "", 20)
	began(t, s, "D", "", 40)
	c := work(s, "B", "begin", 50)
	if c.Uses[0] != (Tie{"A", "公開", "受け入れ"}) || len(c.UsedBy) != 0 {
		t.Errorf("%+v %+v", c.Uses, c.UsedBy)
	}
	if done(t, s, c); len(c.Writes) != 1 || c.Writes[0].Path != "doing/B" {
		t.Errorf("%+v", c.Writes)
	}
	status(t, s, "B", "実装")
	if x := s.Situation("B", 51); x.Act != Playing {
		t.Errorf("%+v", x)
	}
	if _, is := s.Facts(now).Starts["B"]; is {
		t.Error("it has begun")
	}
	// The acceptance of A starts nothing that could begin before.
	if c := s.Do(accepted); c.Text != "「公開」を受け入れます。" {
		t.Error(c.Text)
	}
	// Nor does what becomes of A keep it from beginning.
	s.find("A").Merged = &Merged{Into: "A", Kind: "out", Why: "不要", At: 80}
	began(t, s, "C", "", 30)
}

func TestWhatOnlyThePersonDecidesIsAskedOfThem(t *testing.T) {
	s := load(t, waitingFor)
	s.find("B").Until = "試す人が決まったら、「開始する」を押してください。"
	began(t, s, "B", "試す人", 20)
	refused(t, work(s, "B", "begin", 50), "人が開始を決めるまで始められません")
	if x := s.Situation("B", 50); x.Act != Yours {
		t.Errorf("%+v", x)
	}
	s.Runs["B"] = s.Runs["A"]
	refused(t, work(s, "B", "finish", 50), "人が開始を決めるまで始められません")
	delete(s.Runs, "B")
	c := s.Resume("B", "", 90)
	if c.Text != "「要望の受付」の実装を開始してください。" {
		t.Error(c.Text)
	}
	// It still uses the result of A.
	written(t, c, "items/B", `{"asked":90,"stage":"開始の操作","until":""}`)
	n, _ := s.after(c.Writes)
	s.Entries = n.Entries
	done(t, s, work(s, "B", "begin", 100))
}

func TestAnAdoptionSaysWhatItWaitsFor(t *testing.T) {
	s := load(t, waitingFor)
	delete(s.Sent, "B")
	if c := s.Adopt("B", "案", "", nil, nil, 50); strings.Contains(c.Text, "開始の条件") {
		t.Error(c)
	}
	s.find("B").Until = "試す人が決まってから"
	if c := s.Adopt("B", "案", "", nil, nil, 50); !strings.Contains(c.Text, "\n開始の条件：試す人が決まってから") {
		t.Error(c)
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
		t.Error("it only uses a circle", l)
	}
}

func TestACircleThroughWhatAnItemTookInIsFound(t *testing.T) {
	s := load(t, waitingFor)
	// D uses A, because of B that it took in, and A uses D.
	s.find("B").Merged = &Merged{Into: "D", Kind: "in", At: 50}
	if l := s.Circle("D"); l != nil {
		t.Error(l)
	}
	s.find("A").After = []string{"D"}
	if l := s.Circle("D"); strings.Join(l, " ") != "D A" {
		t.Error(l)
	}
}

func TestAWishAboutAdoptedWorkComesBeforeItsBuilding(t *testing.T) {
	s := load(t, waitingFor)
	s.Wishes = []*Wish{{ID: "W", Of: "B", Said: "赤にしてほしい"}}
	c := work(s, "B", "begin", 50, "要望の確認", "案の作成")
	if done(t, s, c); len(c.Writes) != 1 {
		t.Error(c.Writes)
	}
	if c := s.Do(Press{Do: "takeBack", ID: "B", T: 70}); !strings.HasSuffix(c.Text, "「要望の受付」の実装を開始してください。") {
		t.Error(c.Text)
	}
}

func TestAnItemTakesOverWhatItTookIn(t *testing.T) {
	s := load(t, waitingFor)
	s.find("B").Until = "試す人が決まったら、「開始する」を押してください。"
	s.find("B").Merged = &Merged{Into: "D", Kind: "in", At: 50}
	began(t, s, "D", "試す人", 40)
	if l := s.before("D"); strings.Join(l, " ") != "A" {
		t.Error(l)
	}
	written(t, s.Resume("D", "", 90), "items/B", `{"until":""}`)
	// What it used itself is a part of it now: no circle.
	s = load(t, waitingFor)
	s.find("A").Merged = &Merged{Into: "B", Kind: "in", At: 50}
	began(t, s, "B", "", 20)
	if l := s.Circle("B"); l != nil {
		t.Error(l)
	}
}
