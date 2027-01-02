package page

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// One operation for each step is enough: the status and the work are written together.
func TestTheWorkIsWrittenWithTheStatus(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	const runs = `{"list":[{"accept":0,"label":"操作","act":"開く","want":"表示される","got":"表示される","at":1811811600000,"by":"確認","blind":{"none":"文言だけの変更"}}],"inside":{"parts":["page"],"how":[{"name":"検索"}],"tech":[],"made":[{"name":"検索の画面"}],"principles":[{"name":"物ではなく、目的から考える","how":"検索の結果が見える"}]}}`
	data := map[string]string{"items": item, "plans": plan, "answers": adopted("P-90", "working", "")}
	data["answers"] = strings.Replace(data["answers"], `"step":1`, `"step":0`, 1)
	do := func(o rules.Operation, result string) (Result, string) {
		t.Helper()
		var d backup.Doc
		if result != "" {
			if err := json.Unmarshal([]byte(result), &d); err != nil {
				t.Fatal(err)
			}
		}
		p := read(t, data)
		r, err := p.Work(o, d, now)
		if err != nil {
			t.Fatal(err)
		}
		// The database takes them in, so that the next one starts from there.
		for _, w := range r.Writes {
			c, id, _ := strings.Cut(w.Path, "/")
			if w.Op == "delete" {
				data[c] = ""
				continue
			}
			b, _ := json.Marshal(map[string]any{"id": id, "version": 3, "data": w.Data})
			if w.Op == "merge" {
				b, _ = json.Marshal(map[string]any{"id": id, "version": 3, "data": merged(p.data[c][id], w.Data.(backup.Doc))})
			}
			data[c] = string(b)
		}
		return r, read(t, data).List()[0].Status
	}
	for _, x := range []struct {
		do, result, status, paths, refused string
	}{
		{"next", "", "実装", "", "先に begin"},
		{"begin", "", "実装", "doing/P-90", ""},
		{"next", "", "実装", "doing/P-90", ""},
		{"next", "", "実装", "doing/P-90", ""},
		{"finish", "", "実装", "", "検証結果がない条件"},
		{"finish", `{"list":[]}`, "実装", "", "1件以上"},
		{"finish", strings.Replace(runs, `"got":"表示される",`, "", 1), "実装", "", "実際の結果"},
		{"finish", strings.Replace(runs, `"物ではなく、`, `"`, 1), "実装", "", "使った共通の原則の名前"},
		{"finish", runs, "受け入れ", "runs/P-90 answers/P-90 doing/P-90 items/P-90", ""},
		{"begin", "", "受け入れ", "", "「受け入れ」の段階は、「作業中」にできません"},
	} {
		r, status := do(rules.Operation{Do: x.do, ID: "P-90"}, x.result)
		paths := []string{}
		for _, w := range stateOf(r.Writes) {
			paths = append(paths, w.Path)
		}
		if status != x.status || strings.Join(paths, " ") != x.paths || x.refused == "" && r.Refused != "" || !strings.Contains(r.Refused, x.refused) {
			t.Errorf("%s: %s %v %s", x.do, status, paths, r.Refused)
		}
	}
	if data["doing"] != "" {
		t.Error(data["doing"])
	}
	if _, err := read(t, data).Work(rules.Operation{Do: "begin", ID: "P-90"}, backup.Doc{"list": []any{}}, now); err == nil {
		t.Error("a result before the end")
	}
}

func TestWorkThatCannotBeIsNotStored(t *testing.T) {
	const doing = `{"steps":["設計","実装"],"step":0,"at":1811811600000,"beat":1811811600000}`
	one := func(path, s string) []Change {
		var d backup.Doc
		if err := json.Unmarshal([]byte(s), &d); err != nil {
			t.Fatal(err)
		}
		return []Change{{"set", path, d}}
	}
	for name, x := range map[string]struct {
		state string
		docs  []Change
		want  string
	}{
		"finished":   {"done", one("doing/P-90", doing), "完了しているため"},
		"unknown":    {"working", one("doing/P-99", doing), "アイテムも要望もありません"},
		"too far":    {"working", one("doing/P-90", strings.Replace(doing, `"step":0`, `"step":2`, 1)), "段階（steps）の数"},
		"to be done": {"working", one("doing/P-90", doing), ""},
	} {
		p := read(t, map[string]string{"items": item, "plans": plan, "answers": adopted("P-90", x.state, "")})
		r, err := p.Store(x.docs, now0)
		if err != nil || (x.want == "") != (r.Refused == "") || !strings.Contains(r.Refused, x.want) {
			t.Errorf("%s: %+v %v", name, r, err)
		}
	}
}

func TestAGoalIsNotStoredAsAchieved(t *testing.T) {
	const goal = `{"text":"読みたい本が見つかる","why":"w","at":1811811600000,"conds":[{"name":"検索の通知","items":["P-90"]}],"log":[]}`
	for _, x := range []struct {
		op, state, want string
		data            backup.Doc
	}{
		{"merge", "working", "達成条件が1件、残っています：検索の通知", backup.Doc{"done": 1811811600000.0}},
		{"merge", "done", "人の操作（press の goal）だけで保存できます", backup.Doc{"done": 1811811600000.0}},
		{"merge", "working", "", backup.Doc{"why": "変更"}},
	} {
		p := read(t, map[string]string{"items": item, "plans": plan, "answers": adopted("P-90", x.state, ""), "goals": `{"id":"product","version":1,"data":` + goal + `}`})
		r, err := p.Store([]Change{{x.op, "goals/product", x.data}}, now0)
		if err != nil || (x.want == "") != (r.Refused == "") || !strings.Contains(r.Refused, x.want) || r.Refused != "" && len(r.Writes) > 0 {
			t.Errorf("%s %v: %+v %v", x.state, x.data, r, err)
		}
	}
}
