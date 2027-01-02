package rules

import (
	"strings"
	"testing"
)

// pair is A and B in the works, both adopted: B uses the result of A. Each has two conditions.
func pair(t *testing.T) *State {
	t.Helper()
	s := load(t, `{"words":{
 "A":{"ask":"データの形式","answers":[{"name":"案","said":"決める"}],"accept":[{"id":"c1","name":"保存できる"}]},
 "B":{"ask":"画面","answers":[{"name":"案","said":"出す"}],"accept":[{"id":"c1","name":"一覧が出る"},{"id":"c2","name":"色が合う"}]}},
"sent":{"A":{"answer":"案","at":10,"state":"working"},"B":{"answer":"案","at":20,"state":"working"}},
"runs":{},"order":{"ids":["A","B"]},"goals":{},"entries":[{"id":"A","at":1},{"id":"B","at":1,"after":["A"]}]}`)
	done(t, s, work(s, "A", "begin", 1000))
	done(t, s, work(s, "B", "begin", 2000))
	return s
}

// say lets the work on an item hand something over.
func say(s *State, id, kind, to, text, note string, at int64) Command {
	return s.Work(Operation{Do: "beat", ID: id, T: at, Talk: []Line{{Who: "flow", Say: text, Kind: "good", Pass: &Pass{To: []string{to}, Kind: kind, Note: note}}}})
}

// proves writes that conditions of an item were verified.
func proves(s *State, id string, at int64, accept ...int) {
	r := s.Runs[id]
	for _, n := range accept {
		r.List = append(r.List, Run{Accept: n, Want: "出る", Got: "出る", At: at})
	}
	s.Runs[id] = r
}

// handed brings an item to the acceptance.
func handed(t *testing.T, s *State, id string, at int64) {
	t.Helper()
	c := work(s, id, "finish", at)
	done(t, s, c)
	s.keep(t, c)
	status(t, s, id, "受け入れ")
}

// keep takes over what a command writes to the items, which done leaves out.
func (s *State) keep(t *testing.T, c Command) {
	t.Helper()
	n, err := s.after(c.Writes)
	if err != nil {
		t.Fatal(err)
	}
	s.Entries, s.Sent, s.Events, s.beside = n.Entries, n.Sent, n.Events, nil
}

// c2: what was decided arrives with the next operation, once.
func TestWhatOneWorkDecidedReachesTheOtherOnce(t *testing.T) {
	s := pair(t)
	done(t, s, say(s, "A", ToUse, "B", "保存の形式が決まりました", "ブランチ a の format.json", 3000))
	c := work(s, "B", "next", 4000)
	if len(c.Passed) != 1 || c.Passed[0] != (Passed{"A", "データの形式", "flow", ToUse, "保存の形式が決まりました", "ブランチ a の format.json", 3000}) {
		t.Fatalf("%+v", c.Passed)
	}
	done(t, s, c)
	c = work(s, "B", "beat", 5000)
	if done(t, s, c); len(c.Passed) != 0 {
		t.Errorf("again: %+v", c.Passed)
	}
	// The one that hands over does not get its own word.
	if c := work(s, "A", "beat", 6000); len(c.Passed) != 0 {
		t.Errorf("%+v", c.Passed)
	}
	// It goes with the item when the work ends, and does not come again with the next one.
	proves(s, "B", 6500, 0, 1)
	handed(t, s, "B", 7000)
	if g := s.find("B").Got; len(g) != 1 || g[0].Line != 3000 {
		t.Errorf("%+v", g)
	}
}

// c3: a question reaches the other work, and the one that asks goes on.
func TestAQuestionReachesTheOtherWorkWhileItsOwnGoesOn(t *testing.T) {
	s := pair(t)
	done(t, s, say(s, "B", Asks, "A", "日付の形式は決まりましたか", "", 3000))
	if x := s.Situation("B", 3001); x.Stage != Making || x.Act != Playing {
		t.Errorf("%+v", x)
	}
	c := say(s, "A", Replies, "B", "ISO 8601 にします", "", 4000)
	if len(c.Passed) != 1 || c.Passed[0].Kind != Asks || c.Passed[0].From != "B" {
		t.Errorf("%+v", c.Passed)
	}
	done(t, s, c)
	if c := work(s, "B", "beat", 5000); len(c.Passed) != 1 || c.Passed[0].Say != "ISO 8601 にします" {
		t.Errorf("%+v", c.Passed)
	}
}

func TestAWorkDoesNotWaitForOneThatGoesOn(t *testing.T) {
	s := pair(t)
	refused(t, s.Work(Operation{Do: "wait", ID: "B", Text: "形式の決定", After: []string{"A"}, T: 3000}), "「データの形式」の完了を待たずに進めてください")
}

// c4: after a change, only what was verified again stands.
func TestAChangeHasToBeVerifiedAgainBeforeTheAcceptance(t *testing.T) {
	s := pair(t)
	done(t, s, say(s, "A", ToUse, "B", "形式が決まりました", "format.json", 3000))
	proves(s, "B", 3500, 0, 1)
	done(t, s, say(s, "A", ToRedo, "B", "日付の形式を変えました", "format.json の date", 4000))
	refused(t, work(s, "B", "finish", 5000), "「データの形式」で変わった内容を、まだ確かめていません")
	c := work(s, "B", "beat", 5000)
	if done(t, s, c); len(c.Passed) != 2 || !strings.Contains(c.Text, "使っている内容が変わりました") {
		t.Errorf("%+v", c)
	}
	refused(t, work(s, "B", "finish", 5500), "まだ確かめていません")
	refused(t, s.Work(Operation{Do: "beat", ID: "B", Again: []string{"c9"}, T: 6000}), "条件のIDではありません")
	done(t, s, s.Work(Operation{Do: "beat", ID: "B", Again: []string{"c1"}, T: 6000}))
	refused(t, s.Work(Operation{Do: "beat", ID: "B", Again: []string{"c1"}, T: 6001}), "届いていません")
	refused(t, work(s, "B", "finish", 6500), "一覧が出る")
	if c := work(s, "B", "finish", 6500); strings.Contains(c.Refused, "色が合う") {
		t.Error("it was not touched", c.Refused)
	}
	proves(s, "B", 7000, 0)
	handed(t, s, "B", 8000)
	// A change that comes after that takes it back into the verification.
	c = say(s, "A", ToRedo, "B", "名前も変えました", "format.json の name", 9000)
	if done(t, s, c); !strings.Contains(c.Text, "「画面」は、検証に戻ります") {
		t.Error(c.Text)
	}
	status(t, s, "B", "実装")
	refused(t, s.Do(Press{Do: "step", ID: "B", What: "accept", T: 9500}), "")
	done(t, s, work(s, "B", "begin", 10000, "検証"))
	done(t, s, s.Work(Operation{Do: "beat", ID: "B", Again: []string{"none"}, T: 11000}))
	handed(t, s, "B", 12000)
}

// c5: the acceptances keep their order.
func TestTheItemWhoseResultIsUsedIsAcceptedFirst(t *testing.T) {
	s := pair(t)
	proves(s, "A", 3000, 0)
	proves(s, "B", 3000, 0, 1)
	handed(t, s, "B", 4000)
	if x := s.Situation("B", 4001); x.Act != Holding || !strings.Contains(x.For, "データの形式") {
		t.Errorf("%+v", x)
	}
	refused(t, s.Do(Press{Do: "step", ID: "B", What: "accept", T: 5000}), "先に、「データの形式」を受け入れてください")
	handed(t, s, "A", 6000)
	c := s.Do(Press{Do: "step", ID: "A", What: "accept", T: 7000})
	done(t, s, c)
	s.keep(t, c)
	if x := s.Situation("B", 7001); x.Act != Yours {
		t.Errorf("%+v", x)
	}
	c = s.Do(Press{Do: "step", ID: "B", What: "accept", T: 8000})
	done(t, s, c)
	status(t, s, "A", "完了")
	status(t, s, "B", "完了")
}

// c6: what was verified with a result that was sent back does not stand.
func TestWhatUsesAResultThatWasSentBackIsVerifiedAgain(t *testing.T) {
	s := pair(t)
	proves(s, "A", 3000, 0)
	proves(s, "B", 3000, 0, 1)
	handed(t, s, "A", 4000)
	handed(t, s, "B", 4000)
	c := s.Do(Press{Do: "step", ID: "A", What: "refuse", Text: "日付が違う", T: 5000})
	if !strings.Contains(c.Text, "「画面」は、検証に戻ります") {
		t.Error(c.Text)
	}
	done(t, s, c)
	s.Events = map[string]*Events{"A": {List: map[string]Event{"x": {At: 5000, Kind: SentBack, Of: "A", By: Person}}}}
	s.keep(t, c)
	status(t, s, "B", "実装")
	refused(t, s.Do(Press{Do: "step", ID: "B", What: "accept", T: 5500}), "")
	done(t, s, work(s, "B", "begin", 5600, "検証"))
	proves(s, "B", 5700, 0, 1)
	refused(t, work(s, "B", "finish", 5800), "「データの形式」が差し戻されています")
	done(t, s, work(s, "A", "begin", 6000))
	done(t, s, say(s, "A", ToUse, "B", "日付を直しました", "format.json", 7000))
	// What was verified before the repair came does not count.
	refused(t, work(s, "B", "finish", 7500), "一覧が出る")
	done(t, s, work(s, "B", "beat", 7600))
	proves(s, "B", 8000, 0, 1)
	handed(t, s, "B", 9000)
}

// c8: the person is asked once whether to go on without the other item.
func TestWorkWhoseFormerStoppedAsksThePersonOnce(t *testing.T) {
	s := pair(t)
	s.find("A").Merged = &Merged{Into: "A", Kind: "out", Why: "不要", At: 3000}
	delete(s.Doing, "A")
	wait := Operation{Do: "wait", ID: "B", Text: "形式の決定", After: []string{"A"}, T: 4000}
	done(t, s, s.Work(wait))
	x := s.Situation("B", 4001)
	if x.Act != Yours || !strings.Contains(s.Doing["B"].Wait.Text, "「データの形式」の作業が終わらないため、続けるかを判断") {
		t.Errorf("%+v %+v", x, s.Doing["B"].Wait)
	}
	// Whoever goes on does so without that one, and is not held up by it again.
	c := s.Resume("B", "", 5000)
	written(t, c, "items/B", `{"after":[],"asked":5000,"stage":"実装の開始"}`)
	done(t, s, c)
	done(t, s, work(s, "B", "beat", 5000))
	wait.T = 6000
	s.keep(t, c)
	refused(t, s.Work(wait), "確認済みです")
	if l := s.before("B"); len(l) != 0 {
		t.Error(l)
	}
}

// c9: a single conversation does one after the other, and the next one is not shown as stopped.
func TestWhatOneConversationDoesNextIsNotShownAsStopped(t *testing.T) {
	s := load(t, waitingFor)
	refused(t, s.Work(Operation{Do: "begin", ID: "B", Queue: []string{"A"}, T: 50}), "queue の「A」が正しくありません")
	c := s.Work(Operation{Do: "begin", ID: "B", Queue: []string{"C", "D"}, T: 50})
	done(t, s, c)
	far := int64(50 + 24*60*60*1000)
	for id, former := range map[string]string{"C": "要望の受付", "D": "使い方の説明"} {
		x := s.Situation(id, far)
		if x.Act != Holding || !strings.Contains(x.For, "「"+former+"」の次に始める") {
			t.Errorf("%s: %+v", id, x)
		}
	}
	if x := s.Situation("B", 51); x.Act != Playing {
		t.Errorf("%+v", x)
	}
	proves(s, "B", 55, 0)
	c = work(s, "B", "finish", 60)
	if done(t, s, c); !strings.Contains(c.Text, "続けて、「使い方の説明」（C）の作業を begin で始めてください。") {
		t.Error(c.Text)
	}
	done(t, s, work(s, "C", "begin", 70))
	if x := s.Situation("C", 71); x.Act != Playing {
		t.Errorf("%+v", x)
	}
}

func TestOnlyWhatCanBeUsedIsHandedOver(t *testing.T) {
	s := pair(t)
	refused(t, say(s, "A", ToUse, "B", "決まりました", "", 3000), "note に")
	refused(t, say(s, "A", "give", "B", "決まりました", "x", 3000), "kind は")
	refused(t, say(s, "A", ToUse, "A", "決まりました", "x", 3000), "渡す相手")
	refused(t, say(s, "A", ToUse, "Z", "決まりました", "x", 3000), "渡す相手")
	refused(t, say(s, "A", ToUse, "B", "決まりました", strings.Repeat("長", 201), 3000), "200文字以内")
	s.Sent["B"].State = "done"
	refused(t, say(s, "A", ToUse, "B", "決まりました", "x", 3000), "終わっているため")
}

// back is B, handed in, after A, whose result it uses, was sent back.
func back(t *testing.T) *State {
	t.Helper()
	s := pair(t)
	proves(s, "A", 3000, 0)
	proves(s, "B", 3000, 0, 1)
	handed(t, s, "A", 4000)
	handed(t, s, "B", 4000)
	c := s.Do(Press{Do: "step", ID: "A", What: "refuse", Text: "日付が違う", T: 5000})
	done(t, s, c)
	s.Events = map[string]*Events{"A": {List: map[string]Event{"x": {At: 5000, Kind: SentBack, Of: "A", By: Person}}}}
	s.keep(t, c)
	done(t, s, work(s, "A", "begin", 5100))
	done(t, s, work(s, "B", "begin", 5100, "検証"))
	return s
}

func TestOnlyARepairThatReachedItCounts(t *testing.T) {
	// A check that fails repairs nothing.
	s := back(t)
	r := s.Runs["A"]
	r.List = append(r.List, Run{Accept: 0, Want: "出る", Got: "出ない", At: 6000})
	s.Runs["A"] = r
	proves(s, "B", 6500, 0, 1)
	refused(t, work(s, "B", "finish", 7000), "差し戻されています")
	// Nor does what went to another one.
	name := "一覧の印刷"
	s.Words["C"] = &Words{Ask: &name, Answers: s.Words["B"].Answers, Accept: s.Words["B"].Accept}
	s.Entries = append(s.Entries, &Entry{ID: "C", After: []string{"A"}})
	s.Sent["C"] = &Status{Answer: "案", At: 20, State: "working"}
	done(t, s, say(s, "A", ToUse, "C", "印刷の形式が決まりました", "print.json", 7100))
	refused(t, work(s, "B", "finish", 7200), "差し戻されています")
	// Handed in again, it is repaired from its last check on, and the acceptance changes nothing about that.
	proves(s, "A", 8000, 0)
	handed(t, s, "A", 8100)
	refused(t, work(s, "B", "finish", 8200), "一覧が出る")
	proves(s, "B", 8300, 0, 1)
	done(t, s, s.Do(Press{Do: "step", ID: "A", What: "accept", T: 9000}))
	handed(t, s, "B", 9100)
}

func TestWhatIsWithdrawnHoldsNothingUp(t *testing.T) {
	s := back(t)
	s.find("A").Merged = &Merged{Into: "A", Kind: "out", Why: "不要", At: 6000}
	handed(t, s, "B", 7000)
}

func TestNothingHandedOverIsLost(t *testing.T) {
	// It comes with the end of a work too.
	s := pair(t)
	s.Sent["B"].State = "open"
	s.Doing["B"] = &Work{Steps: []string{"要望の確認", "案の作成"}, At: 2000, Beat: 2000}
	done(t, s, say(s, "A", ToUse, "B", "形式が決まりました", "format.json", 3000))
	if c := work(s, "B", "end", 4000); len(c.Passed) != 1 {
		t.Errorf("%+v", c)
	}
	// It stays where the person asks for another plan of the item it came from.
	s = pair(t)
	done(t, s, say(s, "A", ToRedo, "B", "形式を変えました", "format.json", 3000))
	c := s.Do(Press{Do: "step", ID: "A", What: "redo", Text: "別の形で", T: 4000})
	done(t, s, c)
	s.keep(t, c)
	if c := work(s, "B", "beat", 5000); len(c.Passed) != 1 || c.Passed[0].Kind != ToRedo {
		t.Errorf("%+v", c.Passed)
	}
	// What reached a work stays where the person sends its own item back.
	s = pair(t)
	done(t, s, say(s, "A", ToRedo, "B", "形式を変えました", "format.json", 3000))
	s.Doing["B"].Got = []Got{{From: "A", Line: 3000, At: 3100, Open: true}}
	c = s.Do(Press{Do: "step", ID: "B", What: "redo", Text: "別の形で", T: 4000})
	done(t, s, c)
	s.keep(t, c)
	if g := s.find("B").Got; len(g) != 1 || !g[0].Open {
		t.Errorf("%+v", g)
	}
	// What the page ends reads nothing.
	s = pair(t)
	proves(s, "B", 2500, 0, 1)
	done(t, s, say(s, "A", Asks, "B", "幅は足りますか", "", 3000))
	c = s.Work(Operation{Do: "finish", ID: "B", T: 4000, Page: true})
	done(t, s, c)
	s.keep(t, c)
	if len(c.Passed) != 0 || len(s.find("B").Got) != 0 || len(s.passed("B")) != 1 {
		t.Errorf("%+v %+v", c.Passed, s.find("B").Got)
	}
	// An open change holds the item, even once its line is gone.
	s = pair(t)
	s.Doing["B"].Got = []Got{{From: "A", Line: 2500, At: 2600, Open: true}}
	proves(s, "B", 3000, 0, 1)
	refused(t, work(s, "B", "finish", 4000), "まだ確かめていません")
}

func TestNeitherWaitsForTheOneThatUsesItsResult(t *testing.T) {
	s, n := pair(t), pair(t)
	n.Doing["A"].Wait = &Wait{Text: "画面の確認", At: 3000, After: []string{"B"}}
	if l := strings.Join(s.Broken(n, []string{"doing/A"}), "\n"); !strings.Contains(l, "お互いに待つと") {
		t.Error(l)
	}
}

// Once repaired, what uses it is looked at like any other: an item without results does not pass as sound.
func TestWhatWasNeverVerifiedIsFoundAfterARepairToo(t *testing.T) {
	s := back(t)
	proves(s, "A", 6000, 0)
	handed(t, s, "A", 6100)
	proves(s, "B", 6500, 0, 1)
	handed(t, s, "B", 7000)
	if l := s.Unsound(); len(l) != 0 {
		t.Error(l)
	}
	r := s.Runs["B"]
	r.List = nil
	s.Runs["B"] = r
	if l := s.Unsound(); len(l) != 1 || !strings.Contains(l[0], "B：") {
		t.Error(l)
	}
}
