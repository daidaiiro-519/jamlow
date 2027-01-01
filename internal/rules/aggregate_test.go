package rules

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// checked stores a good result for these conditions.
func checked(s *State, id string, conditions ...int) {
	r := s.Runs[id]
	for _, n := range conditions {
		r.List = append(r.List, Run{Accept: n, Want: "出る", Got: "出る", At: now + 100})
	}
	if s.Runs == nil {
		s.Runs = map[string]struct {
			List []Run `json:"list"`
		}{}
	}
	s.Runs[id] = r
}

// done stores what a command writes, as the database does.
func done(t *testing.T, s *State, c Command) {
	t.Helper()
	if c.Refused != "" {
		t.Fatal(c.Refused)
	}
	n, err := s.after(c.Writes)
	if err != nil {
		t.Fatal(err)
	}
	s.Sent = n.Sent
	if s.Doing == nil {
		s.Doing = map[string]*Work{}
	}
	for _, w := range c.Writes {
		id, is := strings.CutPrefix(w.Path, "doing/")
		if !is {
			continue
		}
		delete(s.Doing, id)
		if w.Op == "set" {
			d := w.Data.(Work)
			s.Doing[id] = &d
		}
	}
}

func status(t *testing.T, s *State, id, want string) {
	t.Helper()
	if got := s.item(id).Status(); got != want {
		t.Errorf("%s: %s, want %s", id, got, want)
	}
}

func work(s *State, id, do string, at int64, steps ...string) Command {
	return s.Work(Operation{Do: do, ID: id, Steps: steps, T: at})
}

func TestTheStatusFollowsTheWork(t *testing.T) {
	s := compared(load(t, two))
	status(t, s, "B", "採用待ち")
	refused(t, work(s, "B", "begin", now), "採用待ちのため")
	refused(t, work(s, "B", "finish", now), "実装中ではない")
	done(t, s, s.Adopt("B", "一覧", "", nil, nil, now))
	status(t, s, "B", "実装待ち")
	refused(t, work(s, "B", "next", now), "先に begin")
	done(t, s, work(s, "B", "begin", now+1))
	status(t, s, "B", "実装中")
	if d := s.Doing["B"]; strings.Join(d.Steps, "") != "設計実装検証" || d.Step != 0 || d.At != now+1 {
		t.Fatalf("%+v", d)
	}
	done(t, s, work(s, "B", "next", now+2))
	done(t, s, s.Work(Operation{Do: "wait", ID: "B", Text: "公開先を選択する", T: now + 3}))
	if d := s.Doing["B"]; d.Step != 1 || d.Wait == nil || d.Wait.At != now+3 {
		t.Fatalf("%+v", d)
	}
	refused(t, s.Work(Operation{Do: "wait", ID: "B", Text: " "}), "必要な操作")
	done(t, s, work(s, "B", "beat", now+4))
	done(t, s, work(s, "B", "next", now+5))
	if d := s.Doing["B"]; d.Step != 2 || d.Wait != nil || d.Beat != now+5 || d.At != now+1 {
		t.Fatalf("%+v", d)
	}
	refused(t, work(s, "B", "next", now+6), "最後の段階")
	refused(t, work(s, "B", "end", now+6), "実装中です")
	refused(t, work(s, "B", "finish", now+6), "検証結果がない条件があります：見える、消える")
	checked(s, "B", 0)
	refused(t, work(s, "B", "finish", now+6), "検証結果がない条件があります：消える")
	s.Runs["B"] = struct {
		List []Run `json:"list"`
	}{append(s.Runs["B"].List, Run{Accept: 1, Want: "消える", Got: "残る", At: now + 101})}
	refused(t, work(s, "B", "finish", now+6), "検証が終わっていない条件")
	checked(s, "B", 1)
	done(t, s, work(s, "B", "finish", now+7))
	status(t, s, "B", "受け入れ待ち")
	if s.Doing["B"] != nil {
		t.Error("the work goes on after the result")
	}
	refused(t, work(s, "B", "begin", now+8), "受け入れ待ちのため")
	done(t, s, s.Step("B", "refuse", "遅い", now+9))
	status(t, s, "B", "実装中")
	done(t, s, work(s, "B", "begin", now+10, "修正", "検証"))
	done(t, s, work(s, "B", "finish", now+11))
	done(t, s, s.Step("B", "accept", "", now+12))
	status(t, s, "B", "完了")
	refused(t, work(s, "B", "begin", now+13), "完了しているため")
}

// What the six say goes with the work, and stays with the item when the work ends.
func TestTheSixTellWhatHappened(t *testing.T) {
	s := compared(load(t, two))
	done(t, s, s.Adopt("B", "一覧", "", nil, nil, now))
	say := func(do string, t int64, l ...Line) Command { return s.Work(Operation{Do: do, ID: "B", Talk: l, T: t}) }
	on := &Ref{Kind: OfAdopt, ID: "B"}
	done(t, s, say("begin", now+1, Line{Who: "jam", To: "flow", Say: " 一覧で決定！ ", Kind: "good", Data: on}, Line{Who: "flow", To: "jam", Say: "作る"}))
	if l := s.Doing["B"].Lines; len(l) != 2 || l[0].Say != "一覧で決定！" || l[0].At != now+1 || l[1].At <= l[0].At {
		t.Fatalf("%+v", l)
	}
	for why, l := range map[string][]Line{
		"3つまで":             {{Who: "dig", Say: "a"}, {Who: "dig", Say: "a"}, {Who: "dig", Say: "a"}, {Who: "dig", Say: "a"}},
		"別の2体":             {{Who: "dig", To: "dig", Say: "a"}},
		"dig、jam、mix":      {{Who: "you", Say: "a"}},
		"1〜30文字":           {{Who: "dig", Say: strings.Repeat("長", 31)}},
		"sad か joy":        {{Who: "dig", Say: "a", Look: "angry"}},
		"終えるとき":            {{Who: "dig", Say: "a", Look: "joy", Kind: "good", Data: on}},
		"作業中の検査の結果（check）": {{Who: "dig", Say: "a"}},
		"good（良かった）":       {{Who: "dig", Say: "a", Data: on}},
		"data）があるセリフだけ":    {{Who: "dig", Say: "a", Kind: "see", Data: on}, {Who: "jam", Say: "a", Kind: "see"}},
		"X-1 にアイテムがありません":  {{Who: "dig", Say: "a", Kind: "see", Data: &Ref{Kind: OfAdopt, ID: "X-1"}}},
		"失敗した検証がありません":     {{Who: "dig", Say: "a", Kind: "bad", Data: &Ref{Kind: OfResult, ID: "B"}}},
		"label に1〜60文字":    {{Who: "dig", Say: "a", Kind: "bad", Data: &Ref{Kind: OfCheck, ID: "B"}}},
	} {
		refused(t, say("beat", now+2, l...), why)
	}
	for n := range int64(30) {
		done(t, s, say("beat", now+10+n, Line{Who: "live", To: "flow", Say: "1件、出てしまう", Kind: "bad", Data: &Ref{Kind: OfCheck, Label: "320pxの幅で1件はみ出した"}}, Line{Who: "flow", Say: "直す"}))
	}
	// The answers are forgotten first, but never the one just given, and a failure is sad by itself.
	if l := s.Doing["B"].Lines; len(l) != remembered || l[remembered-1].Say != "直す" || l[remembered-2].At != now+39 || l[remembered-3].Kind != "bad" || l[0].Kind != "bad" || l[0].Look != "sad" || l[0].Data.ID != "B" {
		t.Fatalf("%d %+v", len(l), l)
	}
	checked(s, "B", 0)
	checked(s, "B", 1)
	end := say("finish", now+50, Line{Who: "live", Say: "使ってみて！", Kind: "good", Data: &Ref{Kind: OfResult, ID: "B"}})
	n, err := s.after(end.Writes)
	if err != nil || end.Refused != "" {
		t.Fatal(err, end.Refused)
	}
	if l := n.find("B").Lines; len(l) != remembered || l[remembered-1].Say != "使ってみて！" || l[remembered-2].Kind != "bad" {
		t.Fatalf("%+v", l)
	}
	if c := work(s, "A", "begin", now); c.Refused == "" && !strings.Contains(c.Text, "talk") {
		t.Error(c.Text)
	}
}

func TestAnAcceptanceNeedsTheResultOfEveryCondition(t *testing.T) {
	s := load(t, two)
	s.Sent["B"] = &Status{Answer: "一覧", State: "check", Step: 2}
	status(t, s, "B", "実装中")
	refused(t, s.Step("B", "accept", "", now), "見える、消える")
	checked(s, "B", 0)
	refused(t, s.Step("B", "accept", "", now), "：消える")
	checked(s, "B", 1)
	status(t, s, "B", "受け入れ待ち")
	// The conditions taken in from another item count as its own.
	s.Entries[1].Took = []Taken{{ID: "A", Accept: []int{0}}}
	status(t, s, "B", "実装中")
	refused(t, s.Step("B", "accept", "", now), "：届く")
	checked(s, "B", 2)
	done(t, s, s.Step("B", "accept", "", now))
}

func TestANewPlanTakenBackLeavesTheStatusAsItWas(t *testing.T) {
	reason := "遅い"
	for want, st := range map[string]Status{
		"実装待ち":   {State: "working"},
		"実装中":    {State: "working", Step: 1},
		"受け入れ待ち": {State: "check", Step: 2},
		"完了":     {State: "done", Step: 2},
	} {
		s := load(t, two)
		checked(s, "A", 0)
		st.Answer, st.At = "即時", now-9
		s.Sent["A"] = &st
		done(t, s, s.Step("A", "redo", "別の案", now))
		status(t, s, "A", "案の作成待ち")
		done(t, s, s.Step("A", "undone", "", now+1))
		status(t, s, "A", want)
	}
	// Sent back, it stays in the works with the words of the person.
	s := load(t, two)
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "working", Miss: reason, Log: []Past{{now - 5, "差し戻し", &reason}}}
	done(t, s, s.Step("A", "redo", "別の案", now))
	done(t, s, s.Step("A", "undone", "", now+1))
	if status(t, s, "A", "実装中"); s.Sent["A"].Miss != reason {
		t.Error(s.Sent["A"].Miss)
	}
	// One stored before the state was noted.
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "redo", Step: 1}
	done(t, s, s.Step("A", "undone", "", now+1))
	status(t, s, "A", "実装中")
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "redo", Step: 2, DoneAt: now - 8, Log: []Past{{now - 8, "受け入れ", nil}}}
	done(t, s, s.Step("A", "undone", "", now+1))
	status(t, s, "A", "完了")
}

func TestADecisionEndsTheWorkBeforeIt(t *testing.T) {
	for _, what := range []string{"redo", "reopen", "why"} {
		s := load(t, two)
		s.Sent["A"] = &Status{Answer: "即時", At: now, State: "working", Step: 1}
		s.Doing = map[string]*Work{"A": {Steps: []string{"実装"}, At: now, Beat: now}}
		c := s.Step("A", what, "別の理由", now+1)
		if ends := slices.ContainsFunc(c.Writes, func(w Write) bool { return w.Op == "delete" && w.Path == "doing/A" }); ends == (what == "why") {
			t.Errorf("%s: %+v", what, c)
		}
	}
}

func TestWhatClaudeWritesKeepsTheStatusTrue(t *testing.T) {
	base := func() *State {
		s := compared(load(t, two))
		s.Wishes = []*Wish{{ID: "W-01"}, {ID: "W-02", Done: true}}
		return s
	}
	for name, c := range map[string]struct {
		was  *Status
		next func(*State)
		path string
		want string
	}{
		"a finished item":           {&Status{Answer: "即時", State: "done"}, at("A", 0, "実装"), "doing/A", "完了しているため"},
		"an item to be accepted":    {&Status{Answer: "即時", State: "check"}, func(s *State) { checked(s, "A", 0); at("A", 0, "実装")(s) }, "doing/A", "受け入れ待ちのため"},
		"a plan not adopted":        {nil, at("A", 0, "実装"), "doing/A", "採用待ちのため"},
		"building without adoption": {&Status{Answer: "即時", State: "redo"}, at("A", 0, "案の作成", "実装"), "doing/A", "案を採用していないため"},
		"nothing of that name":      {nil, at("P-99", 0, "実装"), "doing/P-99", "アイテムも要望もありません"},
		"a finished wish":           {nil, at("W-02", 0, "要望の確認"), "doing/W-02", "対応済み"},
		"a step too far":            {&Status{Answer: "即時", State: "working"}, at("A", 5, "実装"), "doing/A", "段階（steps）の数"},
		"an adoption":               {nil, sent("A", "working"), "answers/A", "press の adopt"},
		"an acceptance":             {&Status{Answer: "即時", State: "check"}, sent("A", "done"), "answers/A", "press"},
		"done at once":              {&Status{Answer: "即時", State: "working"}, sent("A", "done"), "answers/A", "press"},
		"a result without checks":   {&Status{Answer: "即時", State: "working"}, sent("A", "check"), "answers/A", "検証結果がない条件"},
		"work after an adoption":    {&Status{Answer: "即時", State: "working"}, at("A", 1, "設計", "実装"), "doing/A", ""},
		"a new plan":                {&Status{Answer: "即時", State: "redo"}, at("A", 0, "案の作成", "実装案の比較"), "doing/A", ""},
		"the new plan is there":     {&Status{Answer: "即時", State: "redo"}, sent("A", "open"), "answers/A", ""},
		"a wish":                    {nil, at("W-01", 0, "要望の確認"), "doing/W-01", ""},
		"a goal":                    {nil, at("product", 0, "案の作成"), "doing/product", ""},
	} {
		s, n := base(), base()
		if c.was != nil {
			a, b := *c.was, *c.was
			s.Sent["A"], n.Sent["A"] = &a, &b
		}
		c.next(n)
		bad := strings.Join(s.Broken(n, []string{c.path}), "\n")
		if c.want == "" && bad != "" || !strings.Contains(bad, c.want) {
			t.Errorf("%s: %q", name, bad)
		}
	}
}

func at(id string, step int, steps ...string) func(*State) {
	return func(s *State) { s.Doing = map[string]*Work{id: {Steps: steps, Step: step, At: now, Beat: now}} }
}

func sent(id, state string) func(*State) {
	return func(s *State) { s.Sent[id] = &Status{Answer: "即時", State: state} }
}

func TestAWishAndAGoalHaveNoStatusToWrite(t *testing.T) {
	s := load(t, two)
	s.Wishes = []*Wish{{ID: "W-01"}}
	for _, id := range []string{"W-01", "product"} {
		done(t, s, work(s, id, "begin", now))
		done(t, s, work(s, id, "next", now+1))
		done(t, s, work(s, id, "end", now+2))
		refused(t, work(s, id, "finish", now+3), "アイテムが見つかりません")
	}
	if len(s.Doing) != 0 || len(s.Sent) != 0 {
		t.Errorf("%+v %+v", s.Doing, s.Sent)
	}
	b, err := Call([]byte(`{"state":{"entries":[]},"work":{"do":"begin","id":"product","t":5}}`))
	if err != nil || !json.Valid(b) || !strings.Contains(string(b), `"doing/product"`) {
		t.Errorf("%s %v", b, err)
	}
}

func TestAnUncheckedResultCanStillBeFinished(t *testing.T) {
	for _, st := range []string{"check", "stopped"} {
		s := compared(load(t, two))
		s.Sent["B"] = &Status{Answer: "一覧", At: now - 9, State: st, Step: 2, DoneAt: now - 5}
		if st == "check" {
			if l := s.Facts().Left["B"]; len(l) != 2 || l[0].Rest != "「見える」の検証" {
				t.Errorf("%+v", l)
			}
		}
		done(t, s, work(s, "B", "begin", now))
		if s.Sent["B"].State != "working" {
			t.Error(s.Sent["B"].State)
		}
		checked(s, "B", 0, 1)
		done(t, s, work(s, "B", "finish", now+1))
		status(t, s, "B", "受け入れ待ち")
	}
}

func TestANewPlanCanBeAdoptedOnceItIsDone(t *testing.T) {
	for _, end := range []func(*State) Command{
		func(s *State) Command { return work(s, "A", "end", now+3) },
		func(s *State) Command { return Command{Writes: s.Planned("A")} },
	} {
		s := compared(load(t, two))
		s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "working", Step: 1}
		done(t, s, s.Step("A", "redo", "別の案", now))
		done(t, s, work(s, "A", "begin", now+1))
		done(t, s, end(s))
		status(t, s, "A", "採用待ち")
		if s.Doing["A"] != nil {
			t.Error("the work goes on after the plan")
		}
		done(t, s, s.Adopt("A", "即時", "", nil, nil, now+4))
	}
	// An item that is being made keeps its work when it is compared again.
	s := compared(load(t, two))
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "working"}
	done(t, s, work(s, "A", "begin", now))
	if w := s.Planned("A"); len(w) > 0 {
		t.Errorf("%+v", w)
	}
}

func TestTheVerificationIsNotedInTheStatus(t *testing.T) {
	s := compared(load(t, two))
	s.Sent["B"] = &Status{Answer: "一覧", At: now - 9, State: "working"}
	for i, want := range []int{1, 1, 2} {
		do := "next"
		if i == 0 {
			do = "begin"
		}
		done(t, s, work(s, "B", do, now+int64(i)))
		if got := s.Sent["B"].Step; got != want {
			t.Errorf("%d: %d, want %d", i, got, want)
		}
	}
}

// Before the state was noted with the request, only the log tells an acceptance.
func TestAnOldRequestTakenBackIsDoneOnlyWhereItWasAccepted(t *testing.T) {
	for want, log := range map[string][]Past{"受け入れ待ち": {}, "完了": {{now - 3, "受け入れ", nil}}, "実装中": {{now - 3, "差し戻し", nil}}} {
		s := load(t, two)
		checked(s, "A", 0)
		s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "redo", Step: 2, DoneAt: now - 5, Log: log}
		done(t, s, s.Step("A", "undone", "", now))
		status(t, s, "A", want)
	}
}

func TestAnInterruptedWorkCountsFromItsFirstDay(t *testing.T) {
	s := compared(load(t, two))
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "working"}
	done(t, s, work(s, "A", "begin", now-8))
	done(t, s, s.Step("A", "redo", "別の案", now))
	done(t, s, s.Step("A", "undone", "", now+1))
	done(t, s, work(s, "A", "begin", now+2))
	if at := s.Doing["A"].At; at != now-9 {
		t.Error(at)
	}
}

func TestWhateverEndsAnItemEndsItsWork(t *testing.T) {
	s := compared(load(t, two))
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "void", Was: "done", By: "B"}
	s.Sent["B"] = &Status{Answer: "一覧", At: now - 9, State: "working"}
	done(t, s, work(s, "B", "begin", now))
	done(t, s, s.Restore("A", now+1))
	if s.Doing["B"] != nil {
		t.Error("restore")
	}
}

// Without an adoption there is nothing to send back, to accept or to take back.
func TestAnItemThatWasNotAdoptedHasNothingToTakeBack(t *testing.T) {
	for _, what := range []string{"redo", "undone", "reopen", "why", "accept", "refuse"} {
		refused(t, load(t, two).Step("A", what, "別の案", now), "まだ採用していません")
	}
}

func TestAWishAboutAResultLeavesTheResult(t *testing.T) {
	s := compared(load(t, two))
	checked(s, "B", 0, 1)
	s.Sent["B"] = &Status{Answer: "一覧", At: now - 9, State: "check", Step: 2, DoneAt: now - 5}
	refused(t, work(s, "B", "finish", now), "結果は保存済み")
	s.Wishes = []*Wish{{ID: "W-1", Of: "B", Said: "色を変えてほしい"}}
	done(t, s, work(s, "B", "begin", now, "要望の確認", "修正案の作成", "検証方法の検討"))
	if s.Sent["B"].State != "check" {
		t.Error(s.Sent["B"].State)
	}
	done(t, s, work(s, "B", "end", now+1))
	// What is built again for the wish is verified again.
	done(t, s, work(s, "B", "begin", now+2, "実装", "検証"))
	refused(t, work(s, "B", "finish", now+3), "要望の対応中")
	s.Wishes = nil
	status(t, s, "B", "実装中")
	done(t, s, work(s, "B", "finish", now+4))
	status(t, s, "B", "受け入れ待ち")
}

func TestARequestForANewPlanStandsUntilTheWorkOnIt(t *testing.T) {
	s := compared(load(t, two))
	s.Sent["A"] = &Status{Answer: "即時", At: now - 9, State: "working", Step: 1}
	done(t, s, s.Step("A", "redo", "別の案", now))
	if w := s.Planned("A"); len(w) > 0 {
		t.Errorf("%+v", w)
	}
}

func TestWorkBegunAgainLeavesTheVerification(t *testing.T) {
	s := compared(load(t, two))
	s.Sent["B"] = &Status{Answer: "一覧", At: now - 9, State: "working", Step: 2, DoneAt: now - 5}
	done(t, s, work(s, "B", "begin", now))
	if s.Sent["B"].Step != 1 || s.Doing["B"].At != now-5 {
		t.Errorf("%+v %+v", s.Sent["B"], s.Doing["B"])
	}
	done(t, s, work(s, "B", "begin", now+1, "検証"))
	if s.Sent["B"].Step != 2 {
		t.Error(s.Sent["B"].Step)
	}
}
