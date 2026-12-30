package rules

import (
	"fmt"
	"testing"
)

func TestAPrincipleIsAddedByThePersonOnly(t *testing.T) {
	s := &State{}
	press := func(id, what string) Command { return s.Do(Press{Do: "principle", ID: id, What: what, T: 9}) }
	if c := press("PR-01", "add"); c.Refused == "" {
		t.Errorf("%+v", c)
	}
	s.Principles = &Principles{List: []Principle{{ID: "PR-01", Name: "色を統一する", Pic: "<svg></svg>", From: "R-01", At: 1}}}
	c := press("PR-01", "add")
	if c.Text != "「色を統一する」を原則に追加します。" || len(c.Writes) != 1 || c.Writes[0].Op != "update" || c.Writes[0].Path != "product/principles" {
		t.Fatalf("%+v", c)
	}
	p := c.Writes[0].Data.(Doc)["list"].([]Principle)[0]
	if p.Added != 9 || p.Off != 0 || p.Pic == "" || p.From != "R-01" || s.Principles.List[0].Added != 0 {
		t.Errorf("%+v", p)
	}
	if p = press("PR-01", "decline").Writes[0].Data.(Doc)["list"].([]Principle)[0]; p.Added != 0 || p.Off != 9 {
		t.Errorf("%+v", p)
	}
	for _, x := range [][2]string{{"PR-02", "add"}, {"PR-01", ""}} {
		if c := press(x[0], x[1]); c.Refused == "" {
			t.Errorf("%v %+v", x, c)
		}
	}
	s.Principles.List[0].Added = 2
	if c := press("PR-01", "add"); c.Refused == "" {
		t.Errorf("%+v", c)
	}
}

func TestThereAreTenPrinciplesAtMost(t *testing.T) {
	s := &State{Principles: &Principles{}}
	for i := range Limit {
		s.Principles.List = append(s.Principles.List, Principle{ID: fmt.Sprintf("PR-%02d", i+1), Name: "原則", At: 1, Added: 2})
	}
	s.Principles.List = append(s.Principles.List, Principle{ID: "PR-11", Name: "まとめた原則", At: 3})
	add := Press{Do: "principle", ID: "PR-11", What: "add", T: 9}
	if c := s.Do(add); c.Refused == "" {
		t.Errorf("%+v", c)
	}
	s.Principles.List[10].With = "PR-04"
	c := s.Do(add)
	if c.Text != "「原則」を、「まとめた原則」に統合します。" {
		t.Fatalf("%+v", c)
	}
	after := &Principles{List: c.Writes[0].Data.(Doc)["list"].([]Principle)}
	if len(after.Active()) != Limit || after.List[3].Into != "PR-11" || after.List[3].Off != 9 || after.List[10].Added != 9 {
		t.Errorf("%+v", after)
	}
}

func TestAPrincipleFromTheSameRemarkChangesTheOneInUse(t *testing.T) {
	for what, want := range map[string]string{"add": "原則「色を決める」を、「色を統一する」に変更します。", "decline": "原則「色を決める」を変更しません。"} {
		s := &State{Principles: &Principles{List: []Principle{{ID: "PR-01", Name: "色を決める", From: "R-01", At: 1, Added: 2}, {ID: "PR-02", Name: "色を統一する", From: "R-01", With: "PR-01", At: 3}}}}
		if c := s.Principle("PR-02", what, 9); c.Text != want {
			t.Errorf("%s: %+v", what, c)
		}
	}
}

func TestAllProposalsAreAddedWithOnePress(t *testing.T) {
	s := &State{Principles: &Principles{Groups: []Group{{"見た目", "そろう"}}, List: []Principle{{ID: "PR-01", At: 1, Added: 2, Group: "見た目"}, {ID: "PR-02", At: 3}, {ID: "PR-03", At: 3, Off: 4}, {ID: "PR-04", At: 3, With: "PR-01"}, {ID: "PR-05", At: 3}}}}
	all := Press{Do: "principle", What: "all", T: 9}
	c := s.Do(all)
	if c.Text != "3件を原則に追加します。" {
		t.Fatalf("%+v", c)
	}
	d := c.Writes[0].Data.(Doc)
	got := []int64{}
	for _, p := range d["list"].([]Principle) {
		got = append(got, p.Added)
	}
	// What was left out and the groups stay as they are; one that changes a principle takes its place.
	if old := d["list"].([]Principle)[0]; old.Off != 9 || old.Into != "PR-04" {
		t.Errorf("%+v", old)
	}
	if _, wrote := d["groups"]; fmt.Sprint(got) != "[2 9 0 9 9]" || wrote || c.Writes[0].Op != "update" {
		t.Errorf("%v %+v", got, d)
	}
	for i := range Limit {
		s.Principles.List = append(s.Principles.List, Principle{ID: fmt.Sprintf("PR-%02d", i+10), At: 1, Added: 2})
	}
	if c = s.Do(all); c.Refused == "" {
		t.Errorf("%+v", c)
	}
	if c = (&State{Principles: &Principles{}}).Do(all); c.Refused == "" {
		t.Errorf("%+v", c)
	}
}
