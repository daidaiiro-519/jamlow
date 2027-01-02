package rules

import (
	"fmt"
	"testing"
)

// finished has works of the same size, the newest last.
func finished(n int) *State {
	s := &State{Sent: map[string]*Status{}}
	for i := range n {
		id := fmt.Sprintf("A-%d", i)
		s.Entries = append(s.Entries, &Entry{ID: id, Usage: &Usage{Used: 1000, Talks: []Talk{{ID: "t", Plan: 2, Build: 6, After: 2}}}})
		s.Sent[id] = &Status{State: "done", DoneAt: int64(i + 1)}
	}
	return s
}

func TestAWorkIsComparedWithTheUsualOne(t *testing.T) {
	s := finished(5)
	s.Entries[4].Usage = &Usage{Used: 2600, Talks: []Talk{{ID: "a", Plan: 4, Build: 10}, {ID: "b", Build: 6, After: 3, Checks: 100}}}
	usual, l := s.Loads()
	if usual != (Amount{1000, 1000, 0, 10, 100, 2, 6, 2}) || len(l) != 5 {
		t.Fatalf("%+v %+v", usual, l)
	}
	if n := l[0]; !n.Heavy || n.Times != 2.7 || n.By != "used" || n.Cause != "requests" || n.CauseTimes != 2.3 || n.Build != 16 || n.Checks != 100 || l[1].Heavy {
		t.Errorf("%+v", l)
	}
	// The amount of one request can be what there was more of.
	s.Entries[4].Usage = &Usage{Used: 3000, Talks: []Talk{{ID: "a", Build: 10}}}
	if _, l = s.Loads(); l[0].Cause != "each" || l[0].CauseTimes != 3 {
		t.Errorf("%+v", l[0])
	}
	// Without its tokens the requests are compared.
	s.Entries[4].Usage = &Usage{Talks: []Talk{{ID: "a", Build: 20}}}
	if _, l = s.Loads(); !l[0].Heavy || l[0].By != "requests" || l[0].Times != 2 || l[0].Each != 0 {
		t.Errorf("%+v", l[0])
	}
}

func TestNothingIsUsualBeforeFiveWorks(t *testing.T) {
	s := finished(4)
	s.Entries[3].Usage.Used = 90000
	if usual, l := s.Loads(); usual != (Amount{}) || len(l) != 4 || l[0].Heavy || l[0].Times != 0 || l[0].Cause != "" {
		t.Errorf("%+v %+v", usual, l)
	}
}

func TestItemsOfOneWorkAreOneAmount(t *testing.T) {
	s := finished(7)
	s.Entries[5].Usage = &Usage{Used: 2400, With: []string{"A-6"}, Talks: []Talk{{ID: "a", Build: 24}}}
	s.Entries[6].Usage = &Usage{Used: 2400, With: []string{"A-5"}, Talks: []Talk{{ID: "a", Build: 24}}}
	if _, l := s.Loads(); len(l) != 6 || len(l[0].Items) != 2 || l[0].Used != 1200 || l[0].Requests != 12 || l[0].Heavy {
		t.Errorf("%+v", l)
	}
}

func TestOnlyTheLastTenStandOut(t *testing.T) {
	s := finished(11)
	s.Entries[0].Usage.Used = 9000
	if _, l := s.Loads(); l[10].Heavy || l[10].Times != 9 {
		t.Errorf("%+v", l[10])
	}
	s.Sent["A-5"].State = "check"
	if _, l := s.Loads(); len(l) != 10 || !l[9].Heavy {
		t.Errorf("%+v", l)
	}
}

func TestChecksOutsideTheConversationCountToo(t *testing.T) {
	s := finished(6)
	s.Entries[0].Usage.Talks[0].Checks = 100
	s.Entries[5].Usage = &Usage{Used: 1200, Talks: []Talk{{ID: "a", Build: 11, Checks: 1500, Runs: 4}}}
	usual, l := s.Loads()
	if n := l[0]; usual.Total != 1000 || usual.Checks != 0 || !n.Heavy || n.Times != 2.7 || n.Cause != "checks" || n.CauseTimes != 0 || n.Runs != 4 || n.Part {
		t.Errorf("%+v %+v", usual, n)
	}
	s.Entries[5].Usage = &Usage{Used: 2800, Talks: []Talk{{ID: "a", Build: 22, Checks: 1400}}}
	if _, l = s.Loads(); l[0].Cause != "requests" || !l[0].Also || l[0].Times != 4.2 {
		t.Errorf("%+v", l[0])
	}
	// Where the rest isn't known, it took at least so much.
	s.Entries[5].Usage = &Usage{Talks: []Talk{{ID: "a", Build: 11, Checks: 2500}}}
	if _, l = s.Loads(); !l[0].Heavy || l[0].By != "used" || l[0].Total != 2500 || !l[0].Part || l[0].Cause != "checks" {
		t.Errorf("%+v", l[0])
	}
}

// Checks that were run again can use far more than usual in a work that does
// not stand out as a whole.
func TestChecksThatWereRunAgainStandOut(t *testing.T) {
	s := finished(6)
	for i, e := range s.Entries {
		e.Usage.Talks[0].Checks, e.Usage.Talks[0].Runs = 100, int64(i%2+1)
	}
	last := &s.Entries[5].Usage.Talks[0]
	for _, c := range []struct {
		checks, runs int64
		want         bool
	}{{270, 4, true}, {200, 2, true}, {190, 4, false}, {270, 1, false}} {
		last.Checks, last.Runs = c.checks, c.runs
		if _, l := s.Loads(); l[0].Redone != c.want || l[0].Heavy || l[1].Redone {
			t.Errorf("%+v: %+v", c, l[0])
		}
	}
}
