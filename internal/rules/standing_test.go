package rules

import (
	"strings"
	"testing"
)

const minute = int64(60000)

func TestHowAWorkStands(t *testing.T) {
	person := &Wait{Text: "サインインする", At: 5 * minute}
	check := &Wait{Text: "GitHubの検査", At: 0, Until: 20 * minute}
	for _, c := range []struct {
		name       string
		w          Work
		now, asked int64
		want       Stands
	}{
		{"at work", Work{}, 10, 0, Stands{State: Playing}},
		{"no word for too long", Work{}, 11, 0, Stands{State: Silent}},
		{"announced", Work{Until: 15 * minute}, 25, 0, Stands{State: Playing, Until: 15 * minute}},
		{"announced, but nothing came", Work{Until: 15 * minute}, 26, 0, Stands{State: Silent, Since: 15 * minute, Until: 15 * minute}},
		{"a word after the announced time", Work{Beat: 18 * minute, Until: 15 * minute}, 27, 0, Stands{State: Playing, Since: 18 * minute}},
		{"waits for something else", Work{Wait: check}, 30, 0, Stands{State: Holding, Until: 20 * minute}},
		{"nobody looked again", Work{Wait: check}, 31, 0, Stands{State: Silent, Since: 20 * minute, Until: 20 * minute}},
		{"asked to go on", Work{Wait: check}, 36, 34 * minute, Stands{State: Silent, Since: 20 * minute, Until: 20 * minute, Asked: true}},
		{"asked too long ago", Work{Wait: check}, 46, 34 * minute, Stands{State: Silent, Since: 20 * minute, Until: 20 * minute}},
		{"waits for the person", Work{Wait: person}, 300, 0, Stands{State: Yours, Since: 5 * minute}},
		{"the person has done it", Work{Wait: person}, 50, 40 * minute, Stands{State: Holding, Since: 40 * minute, Asked: true}},
		{"and nothing came of it", Work{Wait: person}, 51, 40 * minute, Stands{State: Silent, Since: 40 * minute}},
	} {
		got := c.w.Stands(c.now*minute+map[bool]int64{true: 1}[c.want.State == Silent], c.asked)
		if got.Turns = 0; got != c.want {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

func TestAWaitWithATimeIsNotForThePerson(t *testing.T) {
	s := compared(load(t, two))
	done(t, s, s.Adopt("B", "一覧", "", nil, nil, now))
	done(t, s, s.Work(Operation{Do: "begin", ID: "B", T: now + 1, Minutes: 12}))
	if d := s.Doing["B"]; d.Until != now+1+12*minute {
		t.Fatalf("%+v", d)
	}
	done(t, s, work(s, "B", "next", now+2))
	if d := s.Doing["B"]; d.Until != 0 {
		t.Fatalf("%+v", d)
	}
	c := s.Work(Operation{Do: "wait", ID: "B", Text: "GitHubの検査待ち", T: now + 3, Minutes: 15})
	done(t, s, c)
	if d := s.Doing["B"]; d.Wait == nil || d.Wait.Text != "GitHubの検査" || d.Wait.Until != now+3+15*minute || !strings.Contains(c.Text, "GitHubの検査待ち（15分後") {
		t.Fatalf("%+v %s", d, c.Text)
	}
	if s.find("B").holds(s.Doing["B"]) {
		t.Error("the person is asked for nothing")
	}
	if x := s.Situation("B", now+4); x.Act != Holding || x.For != "GitHubの検査" {
		t.Errorf("%+v", x)
	}
	for minutes, why := range map[int64]string{-1: "1〜60分", 61: "1〜60分"} {
		refused(t, s.Work(Operation{Do: "beat", ID: "B", T: now + 4, Minutes: minutes}), why)
	}
	refused(t, s.Work(Operation{Do: "finish", ID: "B", T: now + 4, Minutes: 5}), "beat、wait のとき")
	refused(t, s.Work(Operation{Do: "wait", ID: "B", T: now + 4, Minutes: 5, Text: "GitHubの検査が終わるまで結果を保存できない状態"}), "1〜20文字")
	done(t, s, work(s, "B", "beat", now+5))
	if d := s.Doing["B"]; d.Wait != nil || d.Until != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestAnAcceptedItemIsWatchedUntilItIsMerged(t *testing.T) {
	s := compared(load(t, two))
	done(t, s, s.Adopt("B", "一覧", "", nil, nil, now))
	refused(t, work(s, "B", "begin", now+1, Merging), "受け入れていないため")
	done(t, s, work(s, "B", "begin", now+1, "実装", "検証"))
	checked(s, "B", 0)
	checked(s, "B", 1)
	done(t, s, work(s, "B", "finish", now+2))
	done(t, s, s.Step("B", "accept", "", now+3))
	refused(t, work(s, "B", "begin", now+4), "完了しているため")
	refused(t, work(s, "B", "begin", now+4, "実装", "検証"), "完了しているため")
	c := work(s, "B", "begin", now+4, Merging)
	if done(t, s, c); len(c.Roles) > 0 {
		t.Errorf("documents for a merge: %v", c.Roles)
	}
	done(t, s, s.Work(Operation{Do: "wait", ID: "B", Text: "前のマージ", T: now + 5, Minutes: 10}))
	status(t, s, "B", "完了")
	c = s.Resume("B", Merging, now+30*minute)
	if c.Refused != "" {
		t.Error(c.Refused)
	}
	done(t, s, work(s, "B", "end", now+31*minute))
	if s.Doing["B"] != nil {
		t.Errorf("%+v", s.Doing["B"])
	}
	status(t, s, "B", "完了")
	refused(t, s.Resume("B", Merging, now+32*minute), "作業中ではありません")
}
