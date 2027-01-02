package rules

import (
	"fmt"
	"reflect"
	"testing"
)

// ran is a run of so many minutes, from that minute on.
func ran(name string, from, took int64) Result {
	return Result{Name: name, From: from * minute, To: (from + took) * minute}
}

// checking has works with these checks, the newest last.
func checking(times ...Time) *State {
	s := finished(len(times))
	for i := range times {
		s.Entries[i].Usage.Time = &times[i]
	}
	return s
}

func TestAChecksReasonIsWhatChangedSinceTheLastRun(t *testing.T) {
	stopped := ran("画面", 40, 2)
	stopped.Cut = true
	got := Time{}.Read([]Commit{
		{Runs: []Result{ran("画面", 1, 9)}}, // Before the work began.
		{Runs: []Result{ran("型", 10, 3), ran("画面", 10, 10)}},
		{Merge: true, Runs: []Result{ran("型", 20, 3), ran("画面", 20, 10), ran("レビュー", 20, 1)}},
		{}, // This change was not checked by itself.
		{Merge: true, Runs: []Result{stopped, ran("画面", 42, 10), ran("画面", 55, 10)}},
	}, 5*minute)
	l := ""
	for _, c := range got.Checks {
		l += fmt.Sprintf("%d%s%d%s ", c.Round, c.Name, c.Took/60, c.Why)
	}
	if want := "1型3 1画面10 2型3main 2画面10main 2レビュー1 3画面2fix 3画面10fix 3画面10again "; l != want {
		t.Errorf("got  %s\nwant %s", l, want)
	}
	// Read a second time nothing is added, and what ran later goes on with what is known.
	again := got.Read([]Commit{{Runs: []Result{ran("型", 10, 3), ran("型", 90, 3)}}}, 5*minute)
	if n := len(again.Checks); n != len(got.Checks)+1 || again.Checks[n-1].Why != "fix" || again.Checks[n-1].Round != 4 {
		t.Errorf("%+v", again.Checks)
	}
}

func TestChecksAtTheSameTimeCountOnce(t *testing.T) {
	first := Time{}.Read([]Commit{{Runs: []Result{ran("型", 0, 3), ran("画面", 1, 10)}}}, 0)
	both := first.Read([]Commit{{Merge: true, Runs: []Result{ran("型", 20, 4), ran("画面", 20, 12)}}}, 0)
	both.Local = &Repeats{2, 120}
	p := checking(first, both).Checking(0)
	if want := []Spell{{"", 660}, {"main", 720}, {"local", 120}}; p.Works[0].Total != 1500 || p.Works[0].Again != 840 || !reflect.DeepEqual(p.Works[0].By, want) {
		t.Errorf("%+v", p.Works[0])
	}
	if p.Works[1].Total != 660 || p.Works[1].Again != 0 || p.Total != 2160 || p.Again != 840 || p.Lasting != nil || p.Untold {
		t.Errorf("%+v", p)
	}
}

func TestChecksThatNobodyCouldReadAreUntold(t *testing.T) {
	p := checking(Time{}, Time{Local: &Repeats{1, 90}}).Checking(0)
	if !p.Untold || p.Total != 90 || p.Again != 90 || !p.Works[1].Untold || p.Works[1].Total != 0 {
		t.Errorf("%+v", p)
	}
	if p = finished(3).Checking(0); len(p.Works) != 0 || p.Total != 0 {
		t.Errorf("%+v", p)
	}
}

func TestRepeatsCountOnceThreeWorksHadThem(t *testing.T) {
	once := Time{}.Read([]Commit{{Runs: []Result{ran("画面", 0, 10)}}}, 0)
	twice := once.Read([]Commit{{Merge: true, Runs: []Result{ran("画面", 20, 10)}}}, 0)
	for name, c := range map[string]struct {
		works []Time
		want  int64
	}{
		"three in a row":           {[]Time{once, twice, twice, twice}, 1800},
		"one of them without":      {[]Time{twice, twice, once, twice}, 0},
		"two":                      {[]Time{twice, twice}, 0},
		"one that nobody can tell": {[]Time{twice, twice, {}, twice}, 1800},
	} {
		got := int64(0)
		if l := checking(c.works...).Checking(0).Lasting; l != nil {
			got = l.Again
			if want := (Proof{Unit: "分", Rows: []Figure{{"検査のやり直し：mainの取り込み", 10}}}); !reflect.DeepEqual(*l.Proof, want) {
				t.Errorf("%s: %+v", name, *l.Proof)
			}
		}
		if got != c.want {
			t.Errorf("%s: %d", name, got)
		}
	}
	// What was looked at before is not told again.
	if p := checking(twice, twice, twice).Checking(1); p.Lasting != nil || len(p.Works) != 2 {
		t.Errorf("%+v", p)
	}
}

func TestACheckIsSlowBesideItsUsualTime(t *testing.T) {
	work := func(runs ...Result) Time { return Time{}.Read([]Commit{{Runs: runs}}, 0) }
	usual := work(ran("画面", 0, 10), ran("型", 0, 3), ran("評価", 0, 1))
	// What never ended took at least this long, and somebody waited for it.
	stopped := ran("画面", 0, 25)
	stopped.Cut = true
	early := ran("画面", 0, 5)
	early.Cut = true
	slow := func(last Time) string {
		s := ""
		for _, c := range checking(usual, usual, usual, usual, usual, last).Checking(0).Slow {
			s += fmt.Sprintf("%s%d/%d=%.1f ", c.Name, c.Took/60, c.Usual/60, c.Times)
			if want := []Figure{{"いつもの" + c.Name, float64(c.Usual) / 60}, {"長くなった" + c.Name, float64(c.Took) / 60}}; !reflect.DeepEqual(c.Proof.Rows, want) {
				t.Errorf("%+v", c.Proof)
			}
		}
		return s
	}
	for _, c := range []struct {
		name string
		last Time
		want string
	}{
		{"twice as long", work(ran("画面", 0, 23), ran("型", 0, 3)), "画面23/10=2.3 "},
		{"less than twice", work(ran("画面", 0, 19)), ""},
		{"nobody waited for the shorter one", work(ran("画面", 0, 23), ran("型", 0, 14)), "画面23/10=2.3 "},
		{"stopped after too long", work(stopped), "画面25/10=2.5 "},
		{"stopped early", work(early), ""},
		{"a small part of the whole", work(ran("評価", 0, 3)), ""},
	} {
		if got := slow(c.last); got != c.want {
			t.Errorf("%s: %q", c.name, got)
		}
	}
	// Nothing is usual before there were five.
	if p := checking(usual, work(ran("画面", 0, 90))).Checking(0); len(p.Slow) != 0 || len(p.Usual) != 0 {
		t.Errorf("%+v", p)
	}
}
