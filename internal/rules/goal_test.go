package rules

import (
	"strings"
	"testing"
)

// aimed is a goal with three conditions: one met by a finished item, one by a survey, and one that waits for item B.
func aimed(t *testing.T) *State {
	s := load(t, two)
	s.Sent = map[string]*Status{"A": {Answer: "即時", State: "done", At: 1}}
	c := func(name string, now any, items ...any) any {
		return map[string]any{"name": name, "items": append([]any{}, items...), "now": now}
	}
	s.Goals = map[string]Goal{"product": {"text": "g", "why": "w", "at": 1.0, "conds": []any{c("返却日の通知", nil, "A"), c("画面の速さ", map[string]any{"level": "good", "left": []any{}}), c("家族のカードの通知", nil, "B")}}}
	return s
}

func TestAGoalIsAchievedOnlyOnceEveryConditionIsMet(t *testing.T) {
	s := aimed(t)
	refused(t, s.Judge("product", "done", "", now), "達成条件が1件、残っています：家族のカードの通知（残り1件：通知の改善）。ゴールは変更していません。")
	s.Sent["B"] = &Status{Answer: "一覧", State: "check", At: 1}
	refused(t, s.Judge("product", "done", "", now), "家族のカードの通知")
	s.Sent["B"].State = "done"
	c := s.Judge("product", "done", "", now)
	done(t, s, c)
	if g := c.Writes[0].Data.(Goal); g["done"] != int64(now) {
		t.Fatalf("%+v", g)
	}
	s.Goals["product"] = c.Writes[0].Data.(Goal)
	refused(t, s.Judge("product", "done", "", now), "すでに達成と判断されています")
	if g := s.Judge("product", "undo", "", now).Writes[0].Data.(Goal); g["done"] != nil {
		t.Fatalf("%+v", g)
	}
	// The draft of the first goal has nothing that could be achieved.
	s.Goals["harness"] = Goal{"next": map[string]any{"fresh": true, "text": "g", "conds": []any{map[string]any{"name": "c", "items": []any{}}}}}
	refused(t, s.Judge("harness", "done", "", now), "達成を判断するゴールがありません")
}

func TestClaudeCannotStoreThatAGoalIsAchieved(t *testing.T) {
	broken := func(was, now any, met bool) string {
		s, next := aimed(t), aimed(t)
		if met {
			next.Sent["B"] = &Status{Answer: "一覧", State: "done", At: 1}
		}
		s.Goals["product"]["done"], next.Goals["product"]["done"] = was, now
		return strings.Join(s.Broken(next, []string{"goals/product"}), "\n")
	}
	for _, x := range []struct {
		was, now any
		met      bool
		want     string
	}{
		{nil, 5.0, false, "達成条件が1件、残っています：家族のカードの通知（残り1件：通知の改善）。"},
		{nil, 5.0, true, "人の操作（press の goal）だけで保存できます"},
		{5.0, nil, true, "人の操作（press の goal）だけで変更できます"},
		{5.0, 6.0, true, "人の操作（press の goal）だけで変更できます"},
		{nil, nil, false, ""}, {5.0, 5.0, false, ""},
	} {
		if got := broken(x.was, x.now, x.met); (got == "") != (x.want == "") || !strings.Contains(got, x.want) {
			t.Errorf("%v → %v: %q, want %q", x.was, x.now, got, x.want)
		}
	}
	// The first goal of a product is written by Claude, but not as an achieved one.
	s, next := aimed(t), aimed(t)
	delete(s.Goals, "product")
	next.Goals["product"]["done"] = 5.0
	if got := s.Broken(next, []string{"goals/product"}); len(got) != 1 {
		t.Error(got)
	}
}

// A condition is met only where nothing is left, whoever asks and whatever was counted before.
func TestAConditionWithSomethingLeftIsNeverMet(t *testing.T) {
	left := func(l ...any) map[string]any { return map[string]any{"level": "part", "left": append([]any{}, l...)} }
	bare, of := map[string]any{"text": "実際の端末で確認"}, func(id string) any { return map[string]any{"text": "通知", "item": id} }
	for _, x := range []struct {
		say      string
		items    []any
		now      any
		level    string
		done, of int
		left     string
	}{
		{"finished, nothing left", []any{"A"}, left(), Good, 1, 1, ""},
		{"finished, without a survey", []any{"A"}, nil, Good, 1, 1, ""},
		{"finished, something left without an item", []any{"A"}, left(bare), Part, 1, 2, "実際の端末で確認"},
		{"what is left is the finished item", []any{"A"}, left(of("A")), Good, 1, 1, ""},
		{"one finished, one not, one without an item", []any{"A", "B"}, left(of("B"), bare), Part, 1, 3, "通知の改善、実際の端末で確認"},
		{"done by an item of another condition", []any{"A"}, left(of("B")), Part, 1, 2, "通知"},
		{"done by an item nobody knows", []any{"A"}, left(of("Z")), Part, 1, 2, "通知"},
		{"no items, good", nil, map[string]any{"level": "good", "left": []any{}}, Good, 0, 0, ""},
		{"no items, good but something left", nil, map[string]any{"level": "good", "left": []any{bare}}, Part, 0, 1, "実際の端末で確認"},
		{"no items, nothing found yet", nil, map[string]any{"level": "none", "left": []any{}}, None, 0, 0, ""},
		{"neither items nor a survey", nil, nil, Part, 0, 0, ""},
		{"nothing begun", []any{"B"}, map[string]any{"level": "none", "left": []any{}}, None, 0, 1, "通知の改善"},
		{"begun since the survey", []any{"A", "B"}, map[string]any{"level": "none", "left": []any{}}, Part, 1, 2, "通知の改善"},
		{"unknown item", []any{"Z"}, left(bare), Part, 0, 1, "実際の端末で確認"},
		{"left to an unknown item of its own", []any{"A", "Z"}, left(of("Z")), Part, 1, 2, "通知"},
		{"an item with plans but without an entry", []any{"A", "X"}, left(of("X")), Part, 1, 2, "通知"},
	} {
		s := aimed(t)
		s.Words["X"] = s.Words["A"]
		r := s.reach(map[string]any{"items": x.items, "now": x.now})
		for _, id := range r.Items {
			if s.find(id) == nil {
				t.Errorf("%s: %s is in no list", x.say, id)
			}
		}
		if r.Level != x.level || r.Name != levels[x.level] || r.Done != x.done || r.Of != x.of || strings.Join(r.names(), "、") != x.left {
			t.Errorf("%s: %+v", x.say, r)
		}
		if r.Met() && len(r.Left) > 0 || r.Done+len(r.Left) != r.Of {
			t.Errorf("%s: contradicts itself: %+v", x.say, r)
		}
	}
	// An item that was withdrawn does not count.
	s := aimed(t)
	s.find("B").Merged = &Merged{Into: "B", Kind: "out"}
	if r := s.reach(map[string]any{"items": []any{"A", "B"}}); !r.Met() || r.Of != 1 {
		t.Errorf("%+v", r)
	}
}

// With something left that is no item, nobody is asked, no way leads to the judgement, and Claude is told what to settle.
func TestWhatIsLeftKeepsAGoalFromBeingJudged(t *testing.T) {
	s := aimed(t)
	s.Sent["B"] = &Status{Answer: "一覧", State: "done", At: 1, DoneAt: 1}
	cond := conds(s.Goals["product"])[2].(map[string]any)
	if s.judging(product, now) == nil || len(s.Remains()) > 0 {
		t.Fatal("everything is met")
	}
	cond["now"] = map[string]any{"level": "part", "left": []any{map[string]any{"text": "実際の端末で確認"}}}
	if w := s.judging(product, now); w != nil {
		t.Errorf("asked: %+v", w)
	}
	refused(t, s.Judge("product", "done", "", now), "家族のカードの通知（残り1件：実際の端末で確認）")
	if l := s.Remains(); len(l) != 1 || l[0].Goal != product || l[0].Cond != "家族のカードの通知" || l[0].Left[0] != "実際の端末で確認" {
		t.Errorf("%+v", l)
	}
	// As long as an item is to be finished, that comes first.
	s.Sent["B"].State = "check"
	if l := s.Remains(); len(l) > 0 {
		t.Errorf("%+v", l)
	}
	s.Sent["B"].State = "done"
	cond["now"] = map[string]any{"level": "part", "left": []any{}}
	if w := s.judging(product, now); w == nil || w.Turn != ToJudge {
		t.Errorf("not asked: %+v", w)
	}
	// A goal that was judged achieved stays so, whatever comes to light.
	cond["now"] = map[string]any{"level": "part", "left": []any{map[string]any{"text": "実際の端末で確認"}}}
	s.Goals["product"]["done"] = 5.0
	for _, r := range s.progress(s.Goals["product"]).Conds {
		if !r.Met() {
			t.Errorf("%+v", r)
		}
	}
}
