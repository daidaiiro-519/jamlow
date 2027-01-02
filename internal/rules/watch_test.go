package rules

import (
	"strings"
	"testing"
)

// reworked is H, which changed how the work is done and was accepted, and two works after it.
func reworked(t *testing.T) *State {
	t.Helper()
	s := load(t, `{"words":{
 "H":{"ask":"案の保存","answers":[{"name":"案","said":"止めない"}],"accept":[{"id":"c1","name":"保存できる"}]},
 "A":{"ask":"検索","answers":[{"name":"案","said":"探す"}],"accept":[{"id":"c1","name":"出る"}]},
 "B":{"ask":"一覧","answers":[{"name":"案","said":"出す"}],"accept":[{"id":"c1","name":"出る"}]}},
"sent":{"H":{"answer":"案","at":10,"state":"working"},"A":{"answer":"案","at":20,"state":"working"},"B":{"answer":"案","at":20,"state":"working"}},
"runs":{},"order":{"ids":["H","A","B"]},"goals":{},"entries":[{"id":"H","at":1,"kind":"harness"},{"id":"A","at":1},{"id":"B","at":1}]}`)
	done(t, s, work(s, "H", "begin", 1000))
	proves(s, "H", 1500, 0)
	c := s.Work(Operation{Do: "finish", ID: "H", T: 2000, Watch: []Watch{{"flow", "テストを1回で通す"}, {"jam", "止まらずに案を保存"}}})
	done(t, s, c)
	s.keep(t, c)
	return s
}

func approved(t *testing.T, s *State) {
	t.Helper()
	c := s.Do(Press{Do: "step", ID: "H", What: "accept", T: 3000})
	done(t, s, c)
	s.keep(t, c)
}

func saw(s *State, do string, ok bool, at int64) Command {
	return s.Work(Operation{Do: do, ID: "A", T: at, Watched: []Sight{{"H-1", ok, "2回目で通りました", &Ref{Kind: OfCheck, Label: "go test：1回目に1件不合格"}}}})
}

func TestAChangeIsLookedAtInTheNextRealWorkOnce(t *testing.T) {
	s := reworked(t)
	// Before the person accepted the change, nothing is to be looked at.
	if c := work(s, "B", "begin", 2500); c.Refused != "" || len(c.Watch) != 0 {
		t.Fatalf("%+v", c)
	}
	approved(t, s)
	c := work(s, "A", "begin", 4000)
	if len(c.Watch) != 1 || c.Watch[0].ID != "H-1" || c.Watch[0].Say != "テストを1回で通す" || c.Watch[0].Stage != "設計" {
		t.Fatalf("%+v", c.Watch)
	}
	done(t, s, c)
	if c := work(s, "B", "begin", 4500); len(c.Watch) != 0 {
		t.Errorf("handed twice: %+v", c.Watch)
	}
	// Flow takes the design and the building: it can be seen until the last of them.
	c = work(s, "A", "next", 4800)
	if c.Refused != "" || len(c.Watch) != 1 {
		t.Fatalf("asked before it can be seen: %+v", c)
	}
	done(t, s, c)
	if c := work(s, "A", "next", 5000); !strings.Contains(c.Refused, "H-1「テストを1回で通す」") {
		t.Errorf("went on without an answer: %+v", c)
	}
	if c := s.Work(Operation{Do: "next", ID: "A", T: 5000, Watched: []Sight{{ID: "H-1", OK: true, Say: "通りました"}}}); !strings.Contains(c.Refused, "根拠のデータがない") {
		t.Errorf("without a proof: %+v", c)
	}
	c = saw(s, "next", false, 64000)
	if want := "確かめた結果：「テストを1回で通す」できなかった（作業中の検査：go test：1回目に1件不合格。「設計」の開始から1分）"; !strings.Contains(c.Text, want) || len(c.Watch) != 0 {
		t.Fatalf("%q %+v", c.Text, c)
	}
	w := c.Writes[0].Data.(Work)
	if len(w.Lines) != 1 || w.Lines[0].Kind != "bad" || w.Lines[0].Who != "flow" {
		t.Errorf("not said on the stage: %+v", w.Lines)
	}
	done(t, s, c)
	if c := saw(s, "beat", true, 65000); c.Refused == "" {
		t.Error("answered twice")
	}
	// It is kept with the item, and nobody gets it again.
	proves(s, "A", 66000, 0)
	c = work(s, "A", "finish", 67000)
	done(t, s, c)
	s.keep(t, c)
	if l := s.find("A").Watched; len(l) != 1 || *l[0].OK || l[0].Of() != "H" || l[0].Stage != "実装" || l[0].Done != 64000 {
		t.Errorf("%+v", l)
	}
	if c := work(s, "B", "begin", 68000); len(c.Watch) != 0 {
		t.Errorf("%+v", c.Watch)
	}
}

func TestWhatNobodyAnsweredGoesToAnotherWork(t *testing.T) {
	s := reworked(t)
	approved(t, s)
	done(t, s, work(s, "A", "begin", 4000))
	delete(s.Doing, "A")
	if c := work(s, "B", "begin", 5000); len(c.Watch) != 1 {
		t.Errorf("%+v", c)
	}
}

func TestWithNothingToLookAtNothingIsAdded(t *testing.T) {
	s := pair(t)
	c := work(s, "A", "next", 5000)
	if c.Refused != "" || c.Watch != nil || strings.Contains(c.Text, "確かめ") || c.Writes[0].Data.(Work).Watched != nil {
		t.Errorf("%+v", c)
	}
}

func TestWhatToLookAtHasToBeJudged(t *testing.T) {
	for _, l := range [][]Watch{{{"flow", ""}}, {{"me", "保存"}}, {{"flow", strings.Repeat("長", 41)}}, {{"flow", "a"}, {"flow", "b"}, {"flow", "c"}, {"flow", "d"}}} {
		if _, bad := watch(l); bad == "" {
			t.Errorf("%+v", l)
		}
	}
	s := pair(t)
	if c := s.Work(Operation{Do: "next", ID: "A", T: 5000, Watch: []Watch{{"flow", "保存"}}}); c.Refused == "" {
		t.Error("before the finish")
	}
}

func TestTuneTellsItWithTheEndOfTheWork(t *testing.T) {
	s := reworked(t)
	s.find("H").Watch = []Watch{{"tune", "架空の題材を使わない"}}
	approved(t, s)
	c := work(s, "A", "begin", 4000)
	if len(c.Watch) != 1 {
		t.Fatalf("%+v", c)
	}
	done(t, s, c)
	for n := range 2 {
		c = work(s, "A", "next", 5000+int64(n))
		if c.Refused != "" {
			t.Fatal(c.Refused)
		}
		done(t, s, c)
	}
	proves(s, "A", 6000, 0)
	if c = work(s, "A", "finish", 7000); !strings.Contains(c.Refused, "架空の題材を使わない") {
		t.Errorf("%+v", c)
	}
}

func TestAChangeMadeAgainIsLookedAtAgain(t *testing.T) {
	s := reworked(t)
	approved(t, s)
	done(t, s, work(s, "A", "begin", 4000))
	s.Sent["H"].DoneAt = 5000
	s.find("H").Watch = []Watch{{"flow", "変更を2回に分ける"}}
	c := work(s, "B", "begin", 6000)
	if len(c.Watch) != 1 || c.Watch[0].Say != "変更を2回に分ける" {
		t.Fatalf("%+v", c)
	}
	// A work that still held the one before gets it in its place.
	delete(s.Doing, "B")
	c = work(s, "A", "next", 7000)
	if len(c.Watch) != 1 || c.Watch[0].Say != "変更を2回に分ける" {
		t.Errorf("%+v", c)
	}
}

func TestWhatCouldNotBeProvenCanBeTold(t *testing.T) {
	s := reworked(t)
	approved(t, s)
	done(t, s, work(s, "A", "begin", 4000))
	no := func(say string) Command {
		return s.Work(Operation{Do: "beat", ID: "A", T: 5000, Watched: []Sight{{ID: "H-1", Say: say}}})
	}
	if c := no(""); c.Refused == "" {
		t.Error("it has to be said what happened")
	}
	c := no("試す場面がなかった")
	if w := c.Writes[0].Data.(Work); c.Refused != "" || !strings.Contains(c.Text, "できなかった（根拠の記録なし。") || len(w.Lines) != 0 || w.Watched[0].Why != "試す場面がなかった" {
		t.Errorf("%+v", c)
	}
}

func TestAnAnswerIsKeptOnce(t *testing.T) {
	yes, l := true, []Watched{}
	for n := range recalls + 5 {
		l = once(l, []Watched{{ID: "H-1", At: int64(n), OK: &yes}, {ID: "H-1", At: int64(n), OK: &yes}, {ID: "H-2", At: int64(n)}})
	}
	if len(l) != recalls || l[0].At != 5 {
		t.Errorf("%d %+v", len(l), l[0])
	}
}
