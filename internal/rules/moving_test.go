package rules

import (
	"encoding/json"
	"slices"
	"testing"
)

// A widget names every work that waits for the person and every one Claude is at,
// in the order of the backlog, each with its status now.
func TestWhatMoves(t *testing.T) {
	var s State
	err := json.Unmarshal([]byte(`{
"order":{"ids":["P-02","P-01"]},
"entries":[{"id":"P-01","title":"検索"},{"id":"P-02","title":"予約"},{"id":"P-03","title":"貸出"},{"id":"P-04","title":"返却"},{"id":"P-05","title":"延滞"},{"id":"P-06","title":"書評"},{"id":"P-07","title":"終了"},{"id":"H-01","title":"検査","kind":"harness"},{"id":"P-08","title":"前の作業"}],
"words":{"P-01":{"answers":[{"name":"a"}]},"P-02":{"answers":[{"name":"a"}]},"P-03":{"answers":[{"name":"a"}]},"P-04":{"answers":[{"name":"a"}]},"P-05":{"answers":[{"name":"a"}]},"P-07":{"answers":[{"name":"a"}]},"H-01":{"answers":[{"name":"a"}]},"P-08":{"answers":[{"name":"a"}]}},
"sent":{"P-02":{"answer":"a","state":"check","at":1000000},"P-03":{"answer":"a","state":"working","step":1,"at":1000000},"P-04":{"answer":"a","state":"working","step":1,"at":1000000},"P-05":{"answer":"a","state":"working","step":1,"at":1000000},"P-07":{"answer":"a","state":"done","at":1000000},"H-01":{"answer":"a","state":"working","step":1,"at":1000000},"P-08":{"answer":"a","state":"working","step":1,"at":9000000}},
"wishes":[{"id":"W-1","said":"もっと速く","at":1000000},{"id":"W-2","of":"P-06","said":"星も","at":1000000},{"id":"W-3","said":"未着手","at":1000000}],
"goals":{"product":{"text":"g","conds":[{"name":"c","items":[]}],"next":{"text":"n","fresh":true,"conds":[{"name":"d","items":[]}]}},"harness":{"text":"g","conds":[{"name":"c","items":[]}],"done":5}},
"doing":{"P-03":{"steps":["実装"],"step":0,"at":1000000},"P-04":{"steps":["実装"],"step":0,"at":1000000,"wait":{"text":"サインイン","at":1}},"H-01":{"steps":["実装"],"step":0,"at":1000000},"P-08":{"steps":["実装"],"step":0,"at":1000000},"W-1":{"steps":["要望の確認"],"step":0,"at":1000000},"W-2":{"steps":["要望の確認"],"step":0,"at":1000000},"harness":{"steps":["案の作成"],"step":0,"at":1}}}`), &s)
	if err != nil {
		t.Fatal(err)
	}
	s.Entries[0].Compared = map[string]string{}
	for _, id := range s.Uncompared("P-01") {
		s.Entries[0].Compared[id] = s.Mark("P-01") + "-" + s.Mark(id)
	}
	line := func(l []Moving) (out []string) {
		for _, m := range l {
			out = append(out, m.ID+" "+m.Title+" "+m.Status+" "+m.Who+" "+m.To)
		}
		return out
	}
	you, play := s.Moving()
	if got, want := line(you), []string{"P-02 予約 受け入れ待ち live ", "P-01 検索 採用待ち mix ", "P-04 返却 操作待ち flow ", "product 次のゴール案 採用待ち mix goal-product"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if got, want := line(play), []string{"P-03 貸出 実装中 flow ", "P-06 書評 案の作成中 dig ", "H-01 検査 実装中 tune ", "W-1 もっと速く 要望の確認中 dig session", "harness 次のゴール案 案の作成中 tune goal-harness"}; !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	// The step tells who is at work.
	s.Doing["P-03"] = &Work{Steps: []string{"実装", "検証"}, Step: 1, At: 1000000}
	if _, play = s.Moving(); play[0].Who != "live" {
		t.Errorf("%q", line(play))
	}
	// What an earlier press on the goal left waiting is over.
	s.Goals["product"] = Goal{"text": "g", "conds": []any{map[string]any{"name": "c"}}, "lack": map[string]any{"at": 9000000., "said": "速さ"}}
	s.Doing["product"] = &Work{Steps: []string{"案の作成"}, At: 1000000, Wait: &Wait{Text: "サインイン"}}
	you, play = s.Moving()
	if got := append(line(you), line(play)...); slices.ContainsFunc(line(you), func(l string) bool { return l[:3] == "pro" }) || !slices.Contains(line(play), "product 達成条件の追加案 案の作成中 jam goal-product") {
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
		{"product", met(nil), "product プロダクトゴール 達成の判断待ち mix goal-product"},
		{"harness", met(nil), "harness 作り方のゴール 達成の判断待ち tune goal-harness"},
		{"product", met(Goal{"done": 5.}), ""},
		{"product", met(Goal{"lack": map[string]any{"at": 5., "said": "速さ"}}), ""},
		{"product", met(Goal{"conds": []any{map[string]any{"name": "c", "items": []any{}}}}), ""},
	} {
		s := State{Goals: map[string]Goal{c.of: c.goal}}
		you, _ := s.Moving()
		got := ""
		for _, m := range you {
			got += m.ID + " " + m.Title + " " + m.Status + " " + m.Who + " " + m.To
		}
		if got != c.want {
			t.Errorf("%v: %q", c, got)
		}
	}
}

// A wish is looked at before the item it is about may begin: nothing is being built.
func TestAWishAboutAnItemThatWaits(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"entries":[{"id":"P-01","title":"検索"}],"words":{"P-01":{"answers":[{"name":"a"}]}},"sent":{"P-01":{"answer":"a","state":"working","step":0,"at":1000000}},"wishes":[{"id":"W-1","of":"P-01","said":"もっと速く","at":1000000}],"doing":{"W-1":{"steps":["要望の確認"],"step":0,"at":1000000}}}`), &s); err != nil {
		t.Fatal(err)
	}
	you, play := s.Moving()
	if len(you) != 0 || len(play) != 1 || play[0].Status != "要望の確認中" || play[0].Who != "dig" {
		t.Errorf("%+v %+v", you, play)
	}
	// Work on the item itself, in a step of any name, is that look too.
	s.Doing["P-01"] = &Work{Steps: []string{"確認"}, At: 1000000}
	if _, play = s.Moving(); len(play) != 1 || play[0].Who != "dig" {
		t.Errorf("%+v", play)
	}
	delete(s.Doing, "P-01")
	// Without the time of the wish, its work may be of any session before.
	s.Wishes[0].At, s.Wishes[0].Of = 0, ""
	if you, play = s.Moving(); len(you)+len(play) != 0 {
		t.Errorf("%+v %+v", you, play)
	}
}

// The stage shows a remark and its answer, also from a wish about the item.
func TestWhatTheSixSaidLast(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"entries":[{"id":"P-01","title":"検索","lines":[{"who":"jam","say":"古い","at":1}]}],"words":{"P-01":{"answers":[{"name":"a"}]}},"sent":{"P-01":{"answer":"a","state":"working","step":0,"at":1000000}},"wishes":[{"id":"W-1","of":"P-01","said":"もっと速く","at":1000000}],"doing":{"P-01":{"steps":["実装"],"step":0,"at":1000000,"lines":[{"who":"flow","to":"live","say":"見て","at":5}]},"W-1":{"steps":["要望の確認"],"step":0,"at":1000000,"lines":[{"who":"dig","say":"どこが遅い？","at":3}]}}}`), &s); err != nil {
		t.Fatal(err)
	}
	_, play := s.Moving()
	if want := []Line{{Who: "dig", Say: "どこが遅い？"}, {Who: "flow", To: "live", Say: "見て"}}; len(play) != 1 || !slices.Equal(play[0].Talk, want) {
		t.Errorf("%+v", play)
	}
	// What happened stays, with the last answer to it.
	s.Doing["P-01"].Lines = Conversation{{Who: "live", Say: "起きたこと", Kind: "bad", Data: &Ref{Kind: OfCheck}, At: 5}, {Who: "flow", Say: "途中", At: 6}, {Who: "flow", Say: "直した", At: 7}}
	if _, play = s.Moving(); !slices.Equal(play[0].Talk, []Line{{Who: "live", Say: "起きたこと"}, {Who: "flow", Say: "直した"}}) {
		t.Errorf("%+v", play[0].Talk)
	}
	if s.Entries[0].Lines[0].At != 1 || s.Doing["P-01"].Lines[0].At != 5 {
		t.Error("the data is as it was")
	}
}
