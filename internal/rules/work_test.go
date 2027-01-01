package rules

import (
	"testing"
)

func working() *State {
	name := "検索"
	return &State{
		Words: map[string]*Words{"A": {Ask: &name, Answers: []Plan{{Name: "一覧", Said: "一覧"}}}},
		Sent:  map[string]*Status{"A": {Answer: "一覧", At: 1, State: "working"}, "B": {Answer: "x", State: "done"}, "C": {Answer: "x", State: "done"}, "E": {Answer: "x", State: "check"}},
		Entries: []*Entry{
			{ID: "A", Title: &name, Scope: &Scope{Change: []string{"検索欄", "本の詳細"}, Keep: []string{"貸出の画面"}}, Usage: &Usage{From: []string{"B", "C", "D", "E"}}},
			{ID: "B", Usage: &Usage{Used: 3000000}},
			{ID: "C", Usage: &Usage{Used: 2000000, With: []string{"B"}}},
			{ID: "D"},
			// Not accepted yet: more work may follow.
			{ID: "E", Usage: &Usage{Used: 9000000}},
		},
	}
}

func TestAnEstimateComesOnlyFromWhatWasMeasured(t *testing.T) {
	s := working()
	if n, of := s.Estimate("A"); n != 2000000 || of != 2 {
		t.Errorf("%d from %d", n, of)
	}
	s.find("A").Usage.From = []string{"D"}
	if n, of := s.Estimate("A"); n != 0 || of != 0 {
		t.Errorf("%d from %d", n, of)
	}
	if n, of := s.Estimate("D"); n != 0 || of != 0 {
		t.Errorf("%d from %d", n, of)
	}
}

func TestTheWorkGoesOnOnceThePersonLetsIt(t *testing.T) {
	s := working()
	if c := s.Do(Press{Do: "goOn", ID: "A", T: 5}); c.Refused == "" {
		t.Errorf("%+v", c)
	}
	s.find("A").Usage.Over = &Excess{To: 4000000, Why: "w", At: 3}
	c := s.Do(Press{Do: "goOn", ID: "A", T: 5})
	if u := c.Writes[0].Data.(Doc)["usage"].(Usage); c.Text != "「検索」を、見込みを超えて続行します。" || u.Over.OK != 5 || len(u.From) != 4 || s.find("A").Usage.Over.OK != 0 {
		t.Errorf("%+v", c)
	}
	s.Sent["A"].Step = 1
	c = s.Do(Press{Do: "resume", ID: "A", Text: "実装", T: 6})
	if c.Text != "「検索」の作業を再開してください。\n止まった段階：実装" || c.Writes[0].Data.(Doc)["asked"] != int64(6) || c.Writes[0].Data.(Doc)["stage"] != "実装" {
		t.Errorf("%+v", c)
	}
	if c := s.Do(Press{Do: "resume", ID: "C", T: 6}); c.Refused == "" {
		t.Errorf("%+v", c)
	}
}
