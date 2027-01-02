package rules

import "testing"

// What became of a wish is decided in one place. One without an item has nothing to accept, and one that was answered is over.
func TestEveryOutcomeOfAWish(t *testing.T) {
	work := &Work{Steps: []string{"要望の確認", "案の作成"}, At: now, Beat: now}
	for _, x := range []struct {
		say               string
		w                 Wish
		items             []string
		work              *Work
		kind, state, turn string
		over, yours       bool
	}{
		{"answered without an item, never said to be done", Wish{Note: "次のゴール案を変更"}, nil, nil, Met, "完了", "", true, false},
		{"an answer about an item", Wish{Of: "A", Answered: 3}, nil, nil, Met, "完了", "", true, false},
		{"done", Wish{Done: true}, []string{"B"}, nil, Met, "完了", "B", true, false},
		{"taken back", Wish{Off: 3, Done: true}, nil, nil, Withdrawn, "取り下げ", "", true, false},
		{"its item is finished", Wish{}, []string{"A"}, nil, Met, "完了", "A", true, false},
		{"one item is finished, one waits for the person", Wish{Note: "x"}, []string{"A", "B"}, nil, InItem, "採用・操作待ち", "B", false, true},
		{"its item was withdrawn", Wish{}, []string{"C"}, nil, InItem, "取り下げ", "C", true, false},
		{"one withdrawn, one finished", Wish{}, []string{"C", "A"}, nil, Met, "完了", "A", true, false},
		{"from GitHub", Wish{Issue: &Issue{}}, nil, nil, Undecided, "判断待ち", "", false, true},
		{"from GitHub, declined", Wish{Issue: &Issue{What: "decline"}}, nil, nil, Declined, "対応なし", "", true, false},
		{"Claude works on it", Wish{Note: "x"}, nil, work, Handled, "作業中", "", false, false},
		{"nobody has looked at it", Wish{}, nil, nil, Handled, "待機中", "", false, false},
		{"about an item that it holds up", Wish{Of: "B"}, nil, nil, Unsorted, "整理中", "", false, false},
	} {
		s := aimed(t)
		x.w.ID, x.w.At, x.w.Said = "W", now, "見たい"
		s.Wishes, s.Doing = []*Wish{&x.w}, map[string]*Work{}
		if x.work != nil {
			s.Doing["W"] = x.work
		}
		s.Entries = append(s.Entries, &Entry{ID: "C", Merged: &Merged{Into: "C", Kind: "out"}})
		for _, id := range x.items {
			s.find(id).From = []Origin{{Wish: "W"}}
		}
		o := s.Facts(now).Wishes["W"]
		if o.Kind != x.kind || o.State != x.state || o.Turn != x.turn || o.Over != x.over || o.Yours != x.yours {
			t.Errorf("%s: %+v", x.say, o)
		}
		if o.Accept {
			t.Errorf("%s: nothing is there to accept: %+v", x.say, o)
		}
		// Home and the session never differ: a wish without an item that is not over is a work there, and one that is over is none.
		shown := false
		for _, n := range s.Works(now) {
			shown = shown || n.ID == "W"
		}
		if x.w.Of == "" && len(x.items) == 0 && x.w.Issue == nil && shown == o.Over {
			t.Errorf("%s: over %v, in the session %v", x.say, o.Over, shown)
		}
	}
}

// A wish waits to be accepted exactly while the result of its item does.
func TestAWishIsAcceptedWithItsItem(t *testing.T) {
	s := aimed(t)
	s.Sent["B"] = &Status{Answer: "一覧", At: now, State: "check", Since: now}
	checked(s, "B", 0, 1)
	s.Wishes, s.find("B").From = []*Wish{{ID: "W", At: now, Said: "見たい"}}, []Origin{{Wish: "W"}}
	if f := s.Facts(now); f.Wishes["W"].Accept != (f.Items["B"].Stage == Checking) || !f.Wishes["W"].Accept {
		t.Errorf("%+v, %+v", f.Wishes["W"], f.Items["B"])
	}
}
