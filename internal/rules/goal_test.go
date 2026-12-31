package rules

import (
	"strings"
	"testing"
)

// aimed is a goal with three conditions: one met by a finished item, one by a survey, and one that waits for item B.
func aimed(t *testing.T) *State {
	s := load(t, two)
	s.Sent = map[string]*Status{"A": {Answer: "即時", State: "done", At: 1, Step: 2}}
	c := func(name string, now any, items ...any) any {
		return map[string]any{"name": name, "items": append([]any{}, items...), "now": now}
	}
	s.Goals = map[string]Goal{"product": {"text": "g", "why": "w", "at": 1.0, "conds": []any{c("返却日の通知", nil, "A"), c("画面の速さ", map[string]any{"level": "good", "left": []any{}}), c("家族のカードの通知", nil, "B")}}}
	return s
}

func TestAGoalIsAchievedOnlyOnceEveryConditionIsMet(t *testing.T) {
	s := aimed(t)
	refused(t, s.Judge("product", "done", "", now), "達成条件が1件、残っています：家族のカードの通知。ゴールは変更していません。")
	s.Sent["B"] = &Status{Answer: "一覧", State: "check", At: 1, Step: 2}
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
			next.Sent["B"] = &Status{Answer: "一覧", State: "done", At: 1, Step: 2}
		}
		s.Goals["product"]["done"], next.Goals["product"]["done"] = was, now
		return strings.Join(s.Broken(next, []string{"goals/product"}), "\n")
	}
	for _, x := range []struct {
		was, now any
		met      bool
		want     string
	}{
		{nil, 5.0, false, "達成条件が1件、残っています：家族のカードの通知。"},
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
