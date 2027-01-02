package page

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/guide"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// guidedPlan is a plan whose answer changes data and that names the principle it was made by.
func guidedPlan(principles string) string {
	return strings.NewReplacer(
		`"picture":"<p>"}]`, `"picture":"<p>","design":{"patterns":["集約"],"why":"w"}}],"checked":{"blind":[{"none":"文言だけの変更"}]`+principles+`}`,
	).Replace(plan)
}

const byDesign = `,"principles":[{"name":"守る条件は、データを変える所で守る","how":"判定を1か所にした"}]`

func kindsOf(l []Common) (with, without string) {
	for _, x := range l {
		id := strings.TrimSuffix(strings.TrimPrefix(x.File, "principles/"), ".md")
		if x.Text == "" {
			without += id + " "
		} else {
			with += id + " "
		}
	}
	return with, without
}

// Each step gets the principles that belong to it, and no text twice: a step that
// the same member goes on with gets neither its document nor its principles again.
func TestAStepGetsItsPrinciples(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	words := strings.Replace(strings.Replace(guidedPlan(""), `"design":{"patterns":["集約"],"why":"w"}`, `"design":{"none":"文言だけ"}`, 1), `"ask"`, `"aim":{"none":"文言だけの変更"},"ask"`, 1)
	for name, c := range map[string]struct {
		plan string
		want [][2]string
	}{
		"data":  {guidedPlan(byDesign), [][2]string{{"common design security look ", ""}, {"", ""}, {"checking ", "common security look "}}},
		"words": {words, [][2]string{{"common ", ""}, {"", ""}, {"", "common "}}},
	} {
		data := map[string]string{"items": item, "plans": c.plan, "answers": strings.Replace(adopted("P-90", "working", ""), `"step":1`, `"step":0`, 1)}
		for n, want := range c.want {
			do := "next"
			if n == 0 {
				do = "begin"
			}
			r, err := read(t, data).Work(rules.Operation{Do: do, ID: "P-90"}, nil, now)
			if err != nil || r.Refused != "" {
				t.Fatal(name, n, r.Refused, err)
			}
			if with, without := kindsOf(r.Principles); with != want[0] || without != want[1] {
				t.Errorf("%s %d: %q %q", name, n, with, without)
			}
			if name == "data" && n != 1 && !strings.Contains(r.Text, "守る条件は、データを変える所で守る") {
				t.Errorf("%d: the plan's principles are not told: %s", n, r.Text)
			}
			for _, w := range r.Writes {
				if w.Path == "doing/P-90" {
					d := w.Data.(backup.Doc)
					if w.Op == "merge" {
						d = merged(read(t, data).data["doing"]["P-90"], d)
					}
					b, _ := json.Marshal(map[string]any{"id": "P-90", "version": 3, "data": d})
					data["doing"] = string(b)
				}
			}
		}
	}
}

// A plan names the principles it was made by, unless nothing but words change
// or its work began before the principles were given.
func TestAPlanNamesItsPrinciples(t *testing.T) {
	doing := `{"id":"P-90","version":1,"data":{"steps":["案の作成","案の比較"],"step":1,"at":1,"beat":1,"roles":["mix"]%s}}`
	for name, c := range map[string]struct {
		plan, doing string
		asked       bool
	}{
		"named":       {guidedPlan(byDesign), "", false},
		"none":        {guidedPlan(""), "", true},
		"another one": {guidedPlan(`,"principles":[{"name":"早く作る","how":"x"}]`), "", true},
		"older":       {guidedPlan(""), strings.Replace(doing, "%s", "", 1), false},
		"begun now":   {guidedPlan(""), strings.Replace(doing, "%s", `,"kinds":["common"]`, 1), true},
		"words":       {strings.Replace(strings.Replace(guidedPlan(""), `"design":{"patterns":["集約"],"why":"w"}`, `"design":{"none":"文言だけ"}`, 1), `"ask"`, `"aim":{"none":"文言だけの変更"},"ask"`, 1), "", false},
	} {
		p := read(t, map[string]string{"items": strings.Replace(item, `"compared"`, `"was"`, 1), "plans": c.plan, "doing": c.doing})
		if s := p.unprincipled("P-90", p); (s != "") != c.asked {
			t.Errorf("%s: %q", name, s)
		}
	}
}

// An item that was compared long ago is not asked for what its plan was made by,
// but a plan that is made anew is.
func TestAPlanMadeAnewNamesItsPrinciples(t *testing.T) {
	compared := strings.Replace(item, `"at":1`, `"at":1,"compared":{"P-80":1}`, 1)
	for doing, asked := range map[string]bool{
		"": false,
		`{"id":"P-90","version":1,"data":{"steps":["案の作成","案の比較"],"step":1,"at":1,"beat":1,"roles":["mix"],"kinds":["common"]}}`: true,
	} {
		p := read(t, map[string]string{"items": compared, "plans": guidedPlan(""), "doing": doing})
		if s := p.unprincipled("P-90", p); (s != "") != asked {
			t.Errorf("%s: %q", doing, s)
		}
	}
}

// What is stored when a plan is made anew is the plan to be replaced: it does not
// tell which principles the new one needs.
func TestWhoPlansGetsEveryPrinciple(t *testing.T) {
	words := strings.Replace(plan, `"ask"`, `"aim":{"none":"文言だけの変更"},"ask"`, 1)
	p := read(t, map[string]string{"items": item, "plans": words})
	for member, want := range map[string]string{"jam": "common thinking design security look", "flow": "common"} {
		if got := strings.Join(p.guided("P-90")([]string{member}), " "); got != want {
			t.Errorf("%s: %s", member, got)
		}
	}
}

// A design that is added while the same member goes on brings its principles with it.
func TestWhatAPlanGainsIsGivenToo(t *testing.T) {
	doing := `{"id":"P-90","version":1,"data":{"steps":["設計","実装","検証"],"step":0,"at":1800000000000,"beat":1800000000000,"roles":["flow"],"kinds":["common"]}}`
	p := read(t, map[string]string{"items": item, "plans": guidedPlan(byDesign), "doing": doing, "answers": strings.Replace(adopted("P-90", "working", ""), `"step":1`, `"step":0`, 1)})
	r, err := p.Work(rules.Operation{Do: "next", ID: "P-90"}, nil, now)
	if err != nil || r.Refused != "" {
		t.Fatal(r.Refused, err)
	}
	if with, without := kindsOf(r.Principles); with != "design security look " || without != "" {
		t.Errorf("%q %q", with, without)
	}
}

// A result tells what was done by the principles that the plan names.
func TestAResultTellsOfThePrinciples(t *testing.T) {
	run := func(names ...string) backup.Data {
		l := []any{}
		for _, n := range names {
			l = append(l, map[string]any{"name": n, "how": "h"})
		}
		return backup.Data{"runs": {"P-90": backup.Doc{"inside": map[string]any{"principles": l}}}}
	}
	const kinds = `{"id":"P-90","version":1,"data":{"steps":["設計","検証"],"step":1,"at":1,"beat":1,"roles":["live"],"kinds":["common"]}}`
	mine, other := "守る条件は、データを変える所で守る", "物ではなく、目的から考える"
	for name, c := range map[string]struct {
		plan, doing string
		said        []string
		bad         int
	}{
		"kept":               {guidedPlan(byDesign), kinds, []string{mine}, 0},
		"another one":        {guidedPlan(byDesign), kinds, []string{other}, 1},
		"an old plan":        {guidedPlan(""), kinds, []string{other}, 0},
		"an old plan, none":  {guidedPlan(""), kinds, nil, 1},
		"begun before these": {guidedPlan(byDesign), strings.Replace(kinds, `,"kinds":["common"]`, "", 1), nil, 0},
	} {
		p := read(t, map[string]string{"items": item, "plans": c.plan, "doing": c.doing, "answers": adopted("P-90", "working", "")})
		then := run(c.said...)
		then["plans"] = p.data["plans"]
		if l := p.unapplied("P-90", then); len(l) != c.bad {
			t.Errorf("%s: %v", name, l)
		}
	}
	if !guide.Is(mine) || !guide.Is(other) {
		t.Error("the principles were renamed")
	}
}
