package rules

import (
	"strings"
	"testing"
)

func asked() *State {
	return &State{
		Entries: []*Entry{{ID: "LB-01", Kind: "product"}, {ID: "LB-02", Kind: "product"}, {ID: "H-07", Kind: "harness"}},
		Words:   map[string]*Words{"LB-03": {}},
		Wishes: []*Wish{
			{ID: "W-01", Said: "自分の要望"},
			{ID: "W-02", Name: "ダークモード", Art: 2, Said: "Please add a dark mode.", Issue: &Issue{URL: "https://github.com/a/b/issues/3", Trouble: "夜に画面が明るすぎる。", Ja: "ダークモードを追加してほしいです。", Lang: "英語"}},
		},
	}
}

func TestAWishFromGitHubGoesIntoTheBacklogOnlyByThePerson(t *testing.T) {
	s := asked()
	c := s.Do(Press{Do: "triage", ID: "W-02", What: "add", T: 9})
	if c.Refused != "" || len(c.Writes) != 2 || c.Writes[1].Path != "items/LB-04" || !strings.Contains(c.Text, "issues/3") {
		t.Fatalf("%+v", c)
	}
	d := c.Writes[1].Data.(Doc)
	if d["title"] != "ダークモード" || d["trouble"] != "夜に画面が明るすぎる。" || d["from"].([]Origin)[0].Wish != "W-02" {
		t.Errorf("%+v", d)
	}
	if is := c.Writes[0].Data.(Doc)["issue"].(Issue); is.What != "add" || is.At != 9 || is.Ja == "" {
		t.Errorf("%+v", is)
	}
	if c = s.Do(Press{Do: "triage", ID: "W-02", What: "decline", T: 9}); c.Refused != "" || len(c.Writes) != 1 {
		t.Errorf("%+v", c)
	}
	s.Wishes[1].Issue.What = "decline"
	for _, id := range []string{"W-01", "W-02", "W-09"} {
		if c = s.Do(Press{Do: "triage", ID: id, What: "add", T: 9}); c.Refused == "" {
			t.Errorf("%s: %+v", id, c)
		}
	}
}

// The usual prefix gives way only to one that more items have.
func TestANewItemKeepsTheSeriesMostItemsHave(t *testing.T) {
	s := &State{Entries: []*Entry{{ID: "P-01", Kind: "product"}, {ID: "LB-01", Kind: "product"}}}
	if id := s.NextID("product"); id != "P-02" {
		t.Error(id)
	}
	s.Entries = append(s.Entries, &Entry{ID: "LB-02", Kind: "product"})
	if id := s.NextID("product"); id != "LB-03" {
		t.Error(id)
	}
}

func TestClaudeDoesNotDecideAboutAWishFromGitHub(t *testing.T) {
	for name, change := range map[string]func(s *State){
		"decides": func(s *State) { s.Wishes[1].Issue.What = "add" },
		"told":    func(s *State) { s.Wishes[1].Issue.Told = 5 },
		"twice": func(s *State) {
			s.Wishes = append([]*Wish{{ID: "W-03", Issue: &Issue{URL: s.Wishes[1].Issue.URL}}}, s.Wishes...)
		},
		"": func(s *State) { s.Wishes[1].Name = "暗い配色" },
	} {
		n := asked()
		change(n)
		if bad := asked().Broken(n, []string{"wishes/W-02"}); (name != "") != (len(bad) == 1) {
			t.Errorf("%s: %q", name, bad)
		}
	}
}
