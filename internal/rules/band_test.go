package rules

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestEachStageBringsTheDocumentOfWhoeverTakesIt(t *testing.T) {
	for _, c := range []struct {
		name, on, steps string
		want            []string // one for each step
	}{
		{"before the adoption", OnPlan, "要望の確認 案の作成 案の比較", []string{"dig", "jam", "mix"}},
		{"after it", OnBuild, "設計 実装 検証", []string{"flow", "", "live"}},
		{"a small plan", OnPlan, "案の作成 案の比較", []string{"dig jam", "mix"}},
		{"a small plan without a comparison", OnPlan, "要望の確認 案の作成", []string{"dig", "jam mix"}},
		{"a small change", OnBuild, "実装 検証", []string{"flow", "live"}},
		{"a small change that names no check", OnBuild, "文言の変更 保存", []string{"flow", "live"}},
		{"a wish without an item", OnWish, "要望の確認 案の作成", []string{"dig", "jam mix"}},
		{"only verified again", OnBuild, "検証 画像の保存", []string{"live", ""}},
		{"found in the verification", OnBuild, "検証 修正 検証", []string{"live", "flow", "live"}},
		{"looked into first", OnBuild, "調査 実装 検証", []string{"dig", "flow", "live"}},
		{"a plan that was tried", OnPlan, "案の作成 実装案の検証 案の比較", []string{"dig jam", "live", "mix"}},
		{"a goal", OnGoal, "要望の確認 案の作成 画面に追加", []string{"dig", "jam", ""}},
	} {
		w := Work{Steps: strings.Fields(c.steps)}
		for ; w.Step < len(w.Steps); w.Step++ {
			if got := strings.Join(w.Arrives(c.on), " "); got != c.want[w.Step] {
				t.Errorf("%s, %s: %q instead of %q", c.name, w.Steps[w.Step], got, c.want[w.Step])
			}
			// Whoever is shown at work is among those a new conversation reads.
			if who := w.Takers(c.on)[w.Step]; !slices.Contains(w.Reads(c.on), who) {
				t.Errorf("%s, %s: a new conversation does not read %s", c.name, w.Steps[w.Step], who)
			}
		}
	}
	w := Work{Steps: []string{"設計", "実装", "検証"}, Step: 1}
	if got := w.Reads(OnBuild); !slices.Equal(got, []string{"flow"}) {
		t.Errorf("taken up while building: %v", got)
	}
}

func TestTuneJoinsInWhereTheWayOfWorkingChanges(t *testing.T) {
	plan := map[string]*Words{}
	s := &State{Entries: []*Entry{{ID: "H-01", Kind: "harness"}, {ID: "P-01", Kind: "product"}}, Words: plan, Doing: map[string]*Work{}, Wishes: []*Wish{{ID: "W-01", Of: "H-01"}, {ID: "W-02", Of: "harness"}}}
	for id, want := range map[string][]string{"H-01": {"tune", "dig"}, "P-01": {"dig"}, "W-01": {"tune", "dig"}, "W-02": {"dig"}, "harness": {"tune", "dig"}, "product": {"dig"}} {
		c := s.Work(Operation{Do: "begin", ID: id, T: 1})
		if c.Refused != "" || !slices.Equal(c.Roles, want) {
			t.Errorf("%s: %v %s", id, c.Roles, c.Refused)
		}
	}
	s.Doing["H-01"] = &Work{Steps: []string{"要望の確認", "案の作成", "案の比較"}, At: 1, Beat: 1}
	if c := s.Work(Operation{Do: "next", ID: "H-01", T: 2}); !slices.Equal(c.Roles, []string{"jam"}) {
		t.Errorf("next: %v %s", c.Roles, c.Refused)
	}
	if got := s.Roles("H-01"); !slices.Equal(got, []string{"tune", "dig"}) {
		t.Errorf("taken up in a new conversation: %v", got)
	}
	// A plan that is tried keeps its documents through the verification, also after the conversation was summarised.
	s.Doing["P-01"] = &Work{Steps: []string{"案の作成", "実装案の検証", "案の比較"}, At: 1, Beat: 1}
	c := s.Work(Operation{Do: "next", ID: "P-01", T: 2})
	kept, _ := json.Marshal(c.Writes[0].Data)
	if !strings.Contains(string(kept), `"roles":["live"]`) {
		t.Errorf("kept with the work: %s", kept)
	}
	if c := s.Work(Operation{Do: "beat", ID: "H-01", T: 2}); c.Roles != nil {
		t.Errorf("the same step brought %v again", c.Roles)
	}
}

// Once it is time to look back, the document of Tune comes with any work, and
// that of a product keeps it in a new conversation.
func TestTuneLooksBackAtEveryKindOfWork(t *testing.T) {
	s := &State{Entries: []*Entry{{ID: "P-01", Kind: "product"}, {ID: "H-01", Kind: "harness"}}, Words: map[string]*Words{}, Doing: map[string]*Work{}}
	for _, id := range []string{"P-01", "H-01"} {
		c := s.Work(Operation{Do: "begin", ID: id, T: 1, Looks: true})
		if c.Refused != "" || !slices.Equal(c.Roles, []string{"tune", "dig"}) {
			t.Errorf("%s: %v %s", id, c.Roles, c.Refused)
		}
	}
	s.Doing["P-01"] = &Work{Steps: []string{"要望の確認", "案の作成", "案の比較"}, At: 1, Beat: 1, Roles: []string{"tune", "dig"}}
	c := s.Work(Operation{Do: "next", ID: "P-01", T: 2})
	if w := c.Writes[0].Data.(Work); !slices.Equal(c.Roles, []string{"jam"}) || !slices.Equal(w.Roles, []string{"tune", "jam"}) {
		t.Errorf("next: %v, kept %v", c.Roles, w.Roles)
	}
	if got := s.Roles("P-01"); !slices.Equal(got, []string{"tune", "dig"}) {
		t.Errorf("taken up in a new conversation: %v", got)
	}
}
