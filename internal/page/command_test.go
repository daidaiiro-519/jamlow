package page

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/tools"
)

// at is a product with one item at each place of its way.
func at(t *testing.T, name string) *Page {
	t.Helper()
	two := strings.Replace(plan, `"answers":[`, `"answers":[{"name":"地図","out":"o","said":"地図で検索","picture":"<p>"},`, 1)
	done := `{"id":"P-90","version":1,"data":{"list":[{"accept":0,"want":"s","got":"s"}]}}`
	adopted := func(state string) string {
		return `{"id":"P-90","version":9,"data":{"answer":"一覧","at":1,"state":"` + state + `","log":[]}}`
	}
	doing := func(step string) string {
		return `{"id":"P-90","version":1,"data":{"steps":["設計","実装","検証"],"step":` + step + `,"at":1,"beat":1}}`
	}
	other := strings.NewReplacer("P-90", "P-91", "検索", "予約")
	with := map[string]map[string]string{
		"空":     {},
		"案なし":   {"items": item},
		"案1つ":   {"items": item, "plans": plan},
		"案2つ":   {"items": item, "plans": two},
		"採用済み":  {"items": item, "plans": two, "answers": adopted("working"), "doing": `{"id":"P-90","version":1,"data":{"steps":["設計","実装","検証"],"step":0,"at":1,"beat":1,"wait":{"text":"実装の開始","at":1,"begin":true}}}`},
		"実装中":   {"items": item, "plans": two, "answers": adopted("working"), "doing": doing("1")},
		"検証中":   {"items": item, "plans": two, "answers": adopted("working"), "doing": doing("2")},
		"受け入れ前": {"items": item, "plans": two, "answers": adopted("check"), "runs": done},
		"完了":    {"items": item, "plans": two, "answers": adopted("done"), "runs": done},
		"待つ":    {"items": strings.Replace(item, `"at":1`, `"at":1,"until":"鍵を用意する"`, 1), "plans": two, "answers": adopted("working")},
		"2件":    {"items": item + "\n" + other.Replace(item), "plans": two + "\n" + other.Replace(two)},
	}[name]
	return read(t, with)
}

// Each command begins at the stage of its member, and nowhere else. Where it
// does not fit, it tells the stage and the command that does.
func TestEveryCommandAtEveryStage(t *testing.T) {
	stages := []string{"空", "案なし", "案1つ", "案2つ", "採用済み", "実装中", "検証中", "受け入れ前", "完了"}
	// 始: it begins there. What is not 始 is the command it names instead.
	table := map[string][]string{
		"dig":  {"始", "始", "始", "始", "/flow", "/flow", "/flow", "/live", "始"},
		"jam":  {"始", "始", "始", "始", "/flow", "/flow", "/flow", "/live", "始"},
		"mix":  {"/jam", "/jam", "/jam", "始", "/flow", "/flow", "/flow", "/live", "/live"},
		"flow": {"/jam", "/jam", "/jam", "/mix", "始", "始", "始", "/live", "/live"},
		"live": {"/jam", "/jam", "/jam", "/mix", "/flow", "/flow", "始", "始", "始"},
		"tune": {"始", "始", "始", "始", "始", "始", "始", "始", "始"},
	}
	if len(table) != len(tools.Names()) {
		t.Fatal(tools.Names())
	}
	for name, row := range table {
		for k, want := range row {
			p, ids := at(t, stages[k]), []string{"P-90"}
			if stages[k] == "空" {
				ids = nil
			}
			b, why := p.Commanded(name, ids)
			if why != "" {
				t.Fatal(name, why)
			}
			all, _ := json.Marshal(b)
			if b.Until == "" || b.First == "" || b.Say == "" {
				t.Errorf("/%s %s: %s", name, stages[k], all)
			}
			if stages[k] == "空" {
				if starts := !strings.Contains(b.Say, "始めない"); starts != (want == "始") || !starts && !strings.Contains(b.Say, want) {
					t.Errorf("/%s %s: %s", name, stages[k], b.Say)
				}
				continue
			}
			if want == "始" {
				if len(b.Fits) != 1 || len(b.Others) != 0 || b.Fits[0].Say == "" {
					t.Errorf("/%s %s does not begin: %s", name, stages[k], all)
				}
				continue
			}
			if len(b.Fits) != 0 || len(b.Others) != 1 || !slices.Contains(b.Others[0].Next, want) || b.Others[0].Status == "" || b.Others[0].Say == "" {
				t.Errorf("/%s %s, not %s: %s", name, stages[k], want, all)
			}
		}
	}
	if _, why := at(t, "空").Commanded("sing", nil); !strings.Contains(why, "/jam") {
		t.Error(why)
	}
	for _, same := range []string{"/jam", "jamlow:jam", "ジャム"} {
		if b, _ := at(t, "空").Commanded(same, nil); b == nil || b.Name != "jam" {
			t.Error(same)
		}
	}
}

func TestACommandSaysWhereItGoesOnAndEnds(t *testing.T) {
	for _, x := range []struct {
		name, stage string
		ids         []string
		want        string
	}{
		{"jam", "案2つ", []string{"P-90"}, "採用するかどうかを聞く"},
		{"dig", "案なし", []string{"P-90"}, "案は作らずに"},
		{"mix", "案1つ", []string{"P-90"}, "1つしかない"},
		{"flow", "実装中", nil, "「実装」の段階の途中なので、begin をやり直さず"},
		{"flow", "案2つ", []string{"P-90"}, "作らない"},
		{"flow", "待つ", []string{"P-90"}, "鍵を用意する"},
		{"live", "受け入れ前", nil, "作り直しはしない"},
		{"live", "案なし", []string{"P-90"}, "/jam で案を仕上げ"},
		{"jam", "採用済み", []string{"P-90"}, "案を見直すか"},
		{"mix", "2件", nil, "名前と段階を並べて"},
		{"jam", "空", nil, "何に困っているか"},
		{"tune", "空", nil, "usage.md"},
		{"flow", "空", nil, "/jam"},
		{"jam", "案なし", []string{"P-77"}, "見つからない"},
	} {
		b, _ := at(t, x.stage).Commanded(x.name, x.ids)
		if s, _ := json.Marshal(b); !strings.Contains(string(s), x.want) {
			t.Errorf("/%s %s: no %q in %s", x.name, x.stage, x.want, s)
		}
	}
}

// A command never does what only the person decides.
func TestACommandDecidesNothing(t *testing.T) {
	for _, name := range tools.Names() {
		p := at(t, "案2つ")
		_, _ = p.Commanded(name, nil)
		if p.rules.Situation("P-90", 0).Stage != rules.Choosing {
			t.Error(name)
		}
	}
}

// The commands that are offered at a stage are commands that begin there.
func TestTheCommandsOfferedFit(t *testing.T) {
	for _, stage := range []string{"案なし", "案1つ", "案2つ", "採用済み", "実装中", "検証中", "受け入れ前", "完了"} {
		p := at(t, stage)
		x, n := p.rules.Situation("P-90", 0), 0
		if w := p.rules.Words["P-90"]; w != nil {
			n = len(w.Answers)
		}
		next := commandsAt(x.Stage, n)
		if len(next) == 0 {
			t.Error(stage, "offers nothing")
		}
		for _, c := range next {
			if fits, say := p.fits(strings.TrimPrefix(c, "/"), "P-90", x); !fits {
				t.Errorf("%s offers %s, which does not begin: %s", stage, c, say)
			}
		}
	}
}

// Every operation that the rules know is one that the tool takes.
func TestEveryPressOfTheRulesIsDescribed(t *testing.T) {
	b, err := os.ReadFile("../rules/call.go")
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(b), "switch p.Do {")
	body, _, _ = strings.Cut(body, "この操作はありません")
	known := regexp.MustCompile(`case "(\w+)":`).FindAllStringSubmatch(body, -1)
	if len(known) < 10 {
		t.Fatal(known)
	}
	for _, m := range known {
		if _, values, _ := tools.Missing(rules.Press{Do: m[1]}); slices.Contains(values, "do") {
			t.Error(m[1], "is not in tools.json")
		}
	}
}
