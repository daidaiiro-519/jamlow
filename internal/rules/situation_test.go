package rules

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Every screen lists the same works, in the order of the backlog, each with where it stands.
func TestWhatMoves(t *testing.T) {
	var s State
	err := json.Unmarshal([]byte(`{
"order":{"ids":["P-02","P-01"]},
"entries":[{"id":"P-01","title":"検索"},{"id":"P-02","title":"予約"},{"id":"P-03","title":"貸出"},{"id":"P-04","title":"返却"},{"id":"P-05","title":"延滞"},{"id":"P-06","title":"書評"},{"id":"P-07","title":"終了"},{"id":"H-01","title":"検査","kind":"harness"},{"id":"P-08","title":"前の作業"}],
"words":{"P-01":{"answers":[{"name":"a"}]},"P-02":{"answers":[{"name":"a"}]},"P-03":{"answers":[{"name":"a"}]},"P-04":{"answers":[{"name":"a"}]},"P-05":{"answers":[{"name":"a"}]},"P-07":{"answers":[{"name":"a"}]},"H-01":{"answers":[{"name":"a"}]},"P-08":{"answers":[{"name":"a"}]}},
"runs":{},"sent":{"P-02":{"answer":"a","state":"check","at":1000000},"P-03":{"answer":"a","state":"working","step":1,"at":1000000},"P-04":{"answer":"a","state":"working","step":1,"at":1000000},"P-05":{"answer":"a","state":"working","step":1,"at":1000000},"P-07":{"answer":"a","state":"done","at":1000000},"H-01":{"answer":"a","state":"working","step":1,"at":1000000},"P-08":{"answer":"a","state":"working","step":1,"at":9000000}},
"wishes":[{"id":"W-1","said":"もっと速く","at":1000000},{"id":"W-2","of":"P-06","said":"星も","at":1000000},{"id":"W-3","said":"未着手","at":1000000}],
"goals":{"product":{"text":"g","conds":[{"name":"c","items":[]}],"next":{"text":"n","fresh":true,"conds":[{"name":"d","items":[]}]}},"harness":{"text":"g","conds":[{"name":"c","items":[]}],"done":5}},
"doing":{"P-03":{"steps":["実装"],"step":0,"beat":1000000,"at":1000000},"P-04":{"steps":["実装"],"step":0,"beat":1000000,"at":1000000,"wait":{"text":"サインイン","at":1}},"H-01":{"steps":["実装"],"step":0,"beat":1000000,"at":1000000},"P-08":{"steps":["実装"],"step":0,"beat":1000000,"at":1000000},"W-1":{"steps":["要望の確認"],"step":0,"beat":1000000,"at":1000000},"W-2":{"steps":["要望の確認"],"step":0,"beat":1000000,"at":1000000},"harness":{"steps":["案の作成"],"step":0,"at":1}}}`), &s)
	if err != nil {
		t.Fatal(err)
	}
	s.Entries[0].Compared = map[string]string{}
	for _, id := range s.Uncompared("P-01") {
		s.Entries[0].Compared[id] = s.Mark("P-01") + "-" + s.Mark(id)
	}
	line := func() (out []string) {
		for _, m := range s.Works(1000000) {
			out = append(out, strings.Join([]string{m.ID, m.Title, m.Status, m.State, m.Who, m.Task, m.For}, " "))
		}
		return out
	}
	if got, want := line(), []string{
		"P-02 予約 受け入れ 操作待ち live 結果の受け入れ 結果を確認し、受け入れるか、差し戻すかを判断",
		"P-01 検索 採用 操作待ち mix 案の採用 案を比較し、採用する案を判断",
		"P-03 貸出 実装 作業中 flow 実装 ",
		"P-04 返却 実装 操作待ち flow 実装 サインイン",
		"P-05 延滞 実装 待機中 flow 実装 これから実装を開始",
		"P-06 書評 案の作成 作業中 dig 要望の確認 ",
		"H-01 検査 実装 作業中 tune 実装 ",
		"P-08 前の作業 実装 待機中 flow 実装 これから実装を開始",
		"W-1 もっと速く  作業中 dig 要望の確認 ",
		"W-3 未着手  待機中 dig 要望の確認 これから要望を確認",
		"product 次のゴール案  操作待ち mix ゴール案の採用 内容を確認し、採用するかを判断",
		"harness 次のゴール案の作成  停止中 tune 案の作成 ",
	}; !slices.Equal(got, want) {
		t.Errorf("%s", strings.Join(got, "\n"))
	}
	// The step tells who is at work.
	s.Doing["P-03"] = &Work{Steps: []string{"実装", "検証"}, Step: 1, At: 1000000, Beat: 1000000}
	if x := s.Works(1000000)[2]; x.Who != "live" || !x.Checks {
		t.Errorf("%+v", x)
	}
	// What an earlier press on the goal left waiting is over.
	s.Goals["product"] = Goal{"text": "g", "conds": []any{map[string]any{"name": "c"}}, "lack": map[string]any{"at": 9000000., "said": "速さ"}}
	s.Doing["product"] = &Work{Steps: []string{"案の作成"}, At: 1000000, Wait: &Wait{Text: "サインイン"}}
	if got := line(); !slices.Contains(got, "product 達成条件の追加案の作成  作業中 dig 要望の確認 ") {
		t.Errorf("%q", got)
	}
}

// A goal whose conditions are all met waits for the person until they judge it.
func TestAGoalToJudge(t *testing.T) {
	met := func(more Goal) Goal {
		g := Goal{"text": "g", "conds": []any{map[string]any{"name": "c", "items": []any{}, "now": map[string]any{"level": "good", "left": []any{}}}}}
		return g.with(more)
	}
	for _, c := range []struct {
		of   string
		goal Goal
		want string
	}{
		{"product", met(nil), "product プロダクトゴール 操作待ち 達成の判断 mix goal"},
		{"harness", met(nil), "harness 作り方のゴール 操作待ち 達成の判断 tune goal"},
		{"product", met(Goal{"done": 5.}), ""},
		{"product", met(Goal{"lack": map[string]any{"at": 5., "said": "速さ"}}), ""},
		{"product", met(Goal{"conds": []any{map[string]any{"name": "c", "items": []any{}}}}), ""},
	} {
		s := State{Goals: map[string]Goal{c.of: c.goal}}
		got := ""
		for _, m := range s.Works(5) {
			if m.Act == Yours {
				got += m.ID + " " + m.Title + " " + m.State + " " + m.Turn + " " + m.Who + " " + m.To
			}
		}
		if got != c.want {
			t.Errorf("%v: %q", c, got)
		}
	}
}

// A wish is looked at before the item it is about may begin: nothing is being built.
func TestAWishAboutAnItemThatWaits(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"entries":[{"id":"P-01","title":"検索"}],"words":{"P-01":{"answers":[{"name":"a"}]}},"sent":{"P-01":{"answer":"a","state":"working","step":0,"beat":1000000,"at":1000000}},"wishes":[{"id":"W-1","of":"P-01","said":"もっと速く","at":1000000}],"doing":{"W-1":{"steps":["要望の確認"],"step":0,"beat":1000000,"at":1000000}}}`), &s); err != nil {
		t.Fatal(err)
	}
	if l := s.Works(1000000); len(l) != 1 || l[0].Task != "要望の確認" || l[0].Act != Playing || l[0].Who != "dig" {
		t.Errorf("%+v", l)
	}
	// Work on the item itself, in a step of any name, is that look too.
	s.Doing["P-01"] = &Work{Steps: []string{"確認"}, At: 1000000, Beat: 1000000}
	if s.item("P-01").begun() {
		t.Error("begun")
	}
	delete(s.Doing, "P-01")
	// Without the time of the wish, its work may be of any session before.
	s.Wishes[0].At, s.Wishes[0].Of, s.Wishes[0].Note = 0, "", "答え"
	if l := s.Works(1000000); len(l) != 1 || l[0].ID != "P-01" || l[0].Act != Holding {
		t.Errorf("%+v", l)
	}
}

// The stage shows a remark and its answer, also from a wish about the item.
func TestWhatTheSixSaidLast(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"entries":[{"id":"P-01","title":"検索","lines":[{"who":"jam","say":"古い","at":1}]}],"words":{"P-01":{"answers":[{"name":"a"}]}},"sent":{"P-01":{"answer":"a","state":"working","step":0,"beat":1000000,"at":1000000}},"wishes":[{"id":"W-1","of":"P-01","said":"もっと速く","at":1000000}],"doing":{"P-01":{"steps":["実装"],"step":0,"beat":1000000,"at":1000000,"lines":[{"who":"flow","to":"live","say":"見て","at":5}]},"W-1":{"steps":["要望の確認"],"step":0,"beat":1000000,"at":1000000,"lines":[{"who":"dig","say":"どこが遅い？","at":3}]}}}`), &s); err != nil {
		t.Fatal(err)
	}
	if want := []Line{{Who: "dig", Say: "どこが遅い？"}, {Who: "flow", To: "live", Say: "見て"}}; !slices.Equal(s.Talk("P-01"), want) {
		t.Errorf("%+v", s.Talk("P-01"))
	}
	// What happened stays, with the last answer to it.
	s.Doing["P-01"].Lines = Conversation{{Who: "live", Say: "起きたこと", Kind: "bad", Data: &Ref{Kind: OfCheck}, At: 5}, {Who: "flow", Say: "途中", At: 6}, {Who: "flow", Say: "直した", At: 7}}
	if !slices.Equal(s.Talk("P-01"), []Line{{Who: "live", Say: "起きたこと"}, {Who: "flow", Say: "直した"}}) {
		t.Errorf("%+v", s.Talk("P-01"))
	}
	if s.Entries[0].Lines[0].At != 1 || s.Doing["P-01"].Lines[0].At != 5 {
		t.Error("the data is as it was")
	}
}

// Every pair of a stage and an act is either in the table or refused with a reason.
func TestEverySituation(t *testing.T) {
	acts := []string{"", Yours, Silent, Playing, Holding}
	want := map[string]string{Planning: "-yyyy", Choosing: "-y---", Making: "-yyyy", Checking: "-y--y", Finished: "yyyyy", Out: "y----", Replaced: "y----", "": "-yyyy"}
	if len(want) != len(possible) {
		t.Error("a stage is missing")
	}
	for stage, row := range want {
		for n, act := range acts {
			x := Situation{Stage: stage, Act: act, For: "検査"}
			if act == Yours {
				x.Turn = ToAct
			}
			got, why := stand(x)
			if (why == "") != (row[n] == 'y') || why == "" && got.State != ActName(act) {
				t.Errorf("%q %q: %+v %q", stage, act, got, why)
			}
		}
	}
	for _, x := range []Situation{{Stage: "実装中", Act: Playing}, {Stage: Making, Act: "busy"}, {Stage: Making, Act: Holding}, {Stage: Making, Act: Yours, Turn: ToAct}, {Stage: Making, Act: Yours, For: "サインイン"}, {Stage: Making, Act: Playing, Turn: ToAct}} {
		if _, why := stand(x); why == "" {
			t.Errorf("%+v is possible", x)
		}
	}
}

// stands tells in one line where an item is.
func stands(s *State, id string, t int64) string {
	x := s.Situation(id, t)
	return fmt.Sprintf("%s・%s：%s", x.Status, x.State, x.For)
}

func TestWhatWasNotBegunIsNotAtWork(t *testing.T) {
	s := load(t, waitingFor)
	is := func(at int64, want string) {
		t.Helper()
		if got := stands(s, "B", at); got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
	is(50, "実装・待機中：これから実装を開始")
	is(20+Quiet, "実装・待機中：これから実装を開始")
	is(21+Quiet, "実装・停止中：これから実装を開始")
	done(t, s, work(s, "B", "begin", 70))
	is(71, "実装・作業中：")
	is(71+Quiet, "実装・停止中：")
}

// What a wait is for decides how long it is none of a stop.
func TestAWaitThatNoTimeEnds(t *testing.T) {
	s := load(t, waitingFor)
	s.Sent["D"].At = 1
	done(t, s, work(s, "D", "begin", 50))
	done(t, s, s.Work(Operation{Do: "wait", ID: "D", Text: "効果を確認", Count: 2, T: 55}))
	hour := 60 * minute
	if got := stands(s, "D", 5*hour); got != "実装・待機中：2件の完了後に効果を確認（あと2件）" {
		t.Error(got)
	}
	done(t, s, s.Do(accepted))
	if got := stands(s, "D", 5*hour); got != "実装・待機中：2件の完了後に効果を確認（あと1件）" {
		t.Error(got)
	}
	s.Sent["C"].State, s.Sent["C"].DoneAt = "done", 5*hour
	if got := stands(s, "D", 5*hour+Quiet); got != "実装・待機中：2件が完了済み・これから効果を確認" {
		t.Error(got)
	}
	if got := stands(s, "D", 5*hour+Quiet+1); got != "実装・停止中：2件が完了済み・これから効果を確認" {
		t.Error(got)
	}
	s.Sent["C"].State = "working"
	done(t, s, s.Work(Operation{Do: "wait", ID: "D", Text: "検証", After: []string{"C"}, T: 60}))
	if got := stands(s, "D", 5*hour); got != "実装・待機中：「使い方の説明」の完了後に検証" {
		t.Error(got)
	}
	refused(t, s.Work(Operation{Do: "wait", ID: "D", Text: "検証", After: []string{"C"}, Count: 2, T: 60}), "どれか1つだけ")
	refused(t, s.Work(Operation{Do: "wait", ID: "D", Count: 2, T: 60}), "待つ物（text）が必要")
}

// Nobody stores what cannot be true together, whichever way it comes.
func TestWhatContradictsIsNotStored(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*State)
		want   string
	}{
		"begun again":          {func(s *State) { s.Doing["B"].Wait = &Wait{Text: "実装の開始", At: now, Begin: true} }, "開始の前に戻すことはできません"},
		"two waits":            {func(s *State) { s.Doing["B"].Wait = &Wait{Text: "検査", At: now, Until: now + 5, Count: 2} }, "どれか1つだけ"},
		"a wait for nothing":   {func(s *State) { s.Doing["B"].Wait = &Wait{At: now, Until: now + 5} }, "待つ物（text）が必要"},
		"nothing of that name": {func(s *State) { s.Doing["B"].Wait = &Wait{Text: "検証", At: now, After: []string{"P-99"}} }, "待つアイテム「P-99」"},
		"made without a work":  {func(s *State) { delete(s.Doing, "B") }, "「実装」の段階には、作業の状況が必要です"},
	} {
		s, n := compared(load(t, two)), compared(load(t, two))
		for _, x := range []*State{s, n} {
			done(t, x, x.Adopt("B", "一覧", "", nil, nil, now))
			done(t, x, work(x, "B", "begin", now+1))
		}
		c.change(n)
		if bad := strings.Join(s.Broken(n, []string{"doing/B"}), "\n"); !strings.Contains(bad, c.want) {
			t.Errorf("%s: %q", name, bad)
		}
	}
}

// Two that wait for each other would wait for ever, and no time makes them stop.
func TestNoneWaitsForItself(t *testing.T) {
	s, n := load(t, waitingFor), load(t, waitingFor)
	for _, x := range []*State{s, n} {
		done(t, x, work(x, "D", "begin", 50))
	}
	// Only what is really waited for counts, not whose result is used.
	s.find("A").After, n.find("A").After = []string{"D"}, []string{"D"}
	for _, x := range []*State{s, n} {
		for id, on := range map[string]string{"B": "D", "C": "B"} {
			done(t, x, work(x, id, "begin", 50))
			x.Doing[id].Wait = &Wait{Text: "検証", At: 55, After: []string{on}}
		}
	}
	for on, bad := range map[string]bool{"A": false, "B": true, "C": true} {
		n.Doing["D"].Wait = &Wait{Text: "検証", At: 55, After: []string{on}}
		if l := strings.Join(s.Broken(n, []string{"doing/D"}), "\n"); strings.Contains(l, "お互いに待つと") != bad {
			t.Errorf("%s: %q", on, l)
		}
	}
}

// A result without a check for every condition goes back to the verification, which nobody has begun.
func TestAResultThatLacksACheck(t *testing.T) {
	s := load(t, waitingFor)
	delete(s.Runs, "A")
	if got := stands(s, "A", 11); got != "実装・待機中：これから検証" {
		t.Error(got)
	}
}

// What fits no stage is refused whoever asks for it, the person too: a screen can be an old one.
func TestAPressThatFitsNoStage(t *testing.T) {
	s := compared(load(t, two))
	refused(t, s.Resume("B", "実装", now), "再開する作業がありません")
	done(t, s, s.Adopt("B", "一覧", "", nil, nil, now))
	refused(t, s.Adopt("B", "一覧", "", nil, nil, now+1), "採用済みで、「実装」の段階です")
	s.Sent["B"].State = "done"
	refused(t, s.Adopt("B", "一覧", "", nil, nil, now+1), "採用済みで、「完了」の段階です")
}

// A plan that was compared says why it is made again, and no time makes it stop.
func TestAPlanToCompareAgainSaysWhy(t *testing.T) {
	s := compared(load(t, two))
	s.Words["A"].Accept[0].Name = "1分以内に届く"
	if got := stands(s, "B", now+1000*minute); got != "案の作成・待機中：「通知の追加」の変更後の比べ直し" {
		t.Error(got)
	}
}
