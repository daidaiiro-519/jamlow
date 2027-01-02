package page

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

func wishes(n int) (all, remark string) {
	list := []string{}
	for i := range n {
		id := fmt.Sprintf("W-%02d", i+1)
		all += fmt.Sprintf(`{"id":"%s","version":1,"data":{"said":"字が小さい","at":%d}}`+"\n", id, 1767000000000+i)
		list = append(list, `{"wish":"`+id+`"}`)
	}
	return all, `{"id":"R-01","version":1,"data":{"name":"文字の小ささ","at":1767000000001,"list":[` + strings.Join(list, ",") + `]}}`
}

func principles(list string) string {
	return `{"id":"principles","version":3,"data":{"list":[` + list + `]}}`
}

func with(t *testing.T, sent map[string]string, remark string) *Page {
	t.Helper()
	files := slices.DeleteFunc(rows(t, sent), func(f File) bool { return f.Collection == "remarks" })
	if remark != "" {
		files = append(files, File{"remarks", rows(t, map[string]string{"product": remark})[1].Path})
	}
	p, err := Read(files)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const used = `{"id":"PR-01","name":"文字は14px以上にする","short":"文字","text":"本文も注記も14px以上にする。","at":1767000000001,"added":1767000000002}`
const proposed = `{"id":"PR-02","name":"色を統一する","short":"色","text":"色は決めた名前で書く。","from":"R-01","at":1767000000003}`

func TestThreeEqualRemarksAreProposedOnce(t *testing.T) {
	two, r2 := wishes(2)
	three, r3 := wishes(3)
	if l := with(t, map[string]string{"items": item, "wishes": two}, r2).Listed(); l.Propose != nil || l.Note != "" {
		t.Errorf("%+v", l)
	}
	if l := with(t, map[string]string{"items": item, "wishes": three}, r3).Listed(); l.Propose == nil || l.Propose.ID != "R-01" || l.Propose.Count != 3 || l.Propose.With {
		t.Errorf("%+v", l)
	}
	for _, list := range []string{used + "," + proposed, strings.Replace(proposed, `"at":3`, `"at":1767000000003,"off":4`, 1), strings.Replace(proposed, `"at":3`, `"at":1767000000003,"added":4`, 1)} {
		if l := with(t, map[string]string{"items": item, "wishes": three, "product": principles(list)}, r3).Listed(); l.Propose != nil {
			t.Errorf("%s %+v", list, l.Propose)
		}
	}
	l := with(t, map[string]string{"items": item, "product": principles(used + "," + proposed)}, "").Listed()
	if len(l.Principles) != 1 || l.Principles[0].ID != "PR-01" || l.Principles[0].Text == "" || l.Note == "" {
		t.Errorf("%+v", l)
	}
	ten := []string{}
	for i := range rules.Limit {
		ten = append(ten, strings.Replace(used, "PR-01", fmt.Sprintf("PR-%02d", i+10), 1))
	}
	if l := with(t, map[string]string{"items": item, "wishes": three, "product": principles(strings.Join(ten, ","))}, r3).Listed(); l.Propose == nil || !l.Propose.With {
		t.Errorf("%+v", l)
	}
	// The eleventh is stored only as one that is merged with another.
	p := with(t, map[string]string{"items": item, "wishes": three, "product": principles(strings.Join(ten, ","))}, r3)
	next := func(with backup.Doc) string {
		list := p.data["product"]["principles"]["list"].([]any)
		d := backup.Doc{"id": "PR-30", "name": "色を統一する", "short": "色", "aim": "色で迷わない", "first": "好みより、統一を優先する", "scenes": []any{"一覧", "詳細", "通知"}, "from": "R-01", "at": float64(1767000000003)}
		for k, v := range with {
			d[k] = v
		}
		r, err := p.Store([]Change{{"set", "product/principles", backup.Doc{"list": append(list[:len(list):len(list)], map[string]any(d))}}}, now0)
		if err != nil {
			t.Fatal(err)
		}
		return r.Refused
	}
	if s := next(nil); !strings.Contains(s, "統合案") {
		t.Error(s)
	}
	if s := next(backup.Doc{"with": "PR-10"}); s != "" {
		t.Error(s)
	}
	if s := next(backup.Doc{"with": "PR-99"}); !strings.Contains(s, "PR-99") {
		t.Error(s)
	}
	// Claude does not add one by itself.
	if s := next(backup.Doc{"with": "PR-10", "added": float64(1767000000005)}); !strings.Contains(s, "人が画面で行う") {
		t.Error(s)
	}
}

func TestAResultTellsOfEveryPrinciple(t *testing.T) {
	inside := func(kept ...any) []Change {
		return []Change{{"set", "runs/P-90", backup.Doc{"list": []any{map[string]any{"accept": float64(0), "label": "操作", "act": "検索した", "want": "s", "got": "s", "at": float64(1767000000005), "by": "実際の操作", "blind": map[string]any{"none": "文言だけの変更"}}},
			"inside": map[string]any{"parts": []any{"page"}, "how": []any{map[string]any{"name": "検索"}}, "tech": []any{}, "made": []any{map[string]any{"name": "検索の画面"}}, "principles": append([]any{}, kept...)}}}}
	}
	sent := map[string]string{"items": item, "plans": plan, "product": principles(used + "," + proposed)}
	line := map[string]any{"id": "PR-01", "how": "検索の画面も14px以上にした"}
	for _, x := range []struct {
		kept []any
		want string
	}{{[]any{}, "PR-01「文字は14px以上にする」への対応がない"}, {[]any{line}, ""}, {[]any{line, map[string]any{"id": "PR-02", "how": "x"}}, "PR-02 は、使用中の原則ではない"}} {
		r, err := read(t, sent).Store(inside(x.kept...), now0)
		if err != nil || (x.want == "") != (r.Refused == "") || !strings.Contains(r.Refused, x.want) {
			t.Errorf("%s: %+v %v", x.want, r, err)
		}
	}
	// What was accepted before the principle stays as it is.
	sent["answers"] = `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1767000000001,"state":"done"}}`
	if r, err := read(t, sent).Store(inside([]any{}...), now0); err != nil || r.Refused != "" {
		t.Errorf("%+v %v", r, err)
	}
	files := []File{}
	for _, f := range rows(t, map[string]string{"items": item, "plans": plan}) {
		if f.Collection != "product" {
			files = append(files, f)
		}
	}
	p, err := Read(files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Store(inside(line), now0); err == nil {
		t.Error("the principles were not read")
	}
}

func TestAnItemWaitsForAcceptanceOnlyWithEveryPrinciple(t *testing.T) {
	answer := `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1767000000001,"state":"working","step":1}}`
	run := `{"id":"P-90","version":1,"data":{"list":[{"accept":0,"label":"操作","act":"検索した","want":"s","got":"s","at":1767000000001,"by":"実際の操作","blind":{"none":"文言だけの変更"}}]%s}}`
	inside := `,"inside":{"parts":["page"],"how":[{"name":"検索"}],"tech":[],"made":[{"name":"検索の画面"}],"principles":[{"id":"PR-01","how":"14px以上にした"}]}`
	for _, with := range []string{"", inside} {
		p := read(t, map[string]string{"items": item, "plans": plan, "answers": answer, "runs": fmt.Sprintf(run, with), "product": principles(used)})
		r, err := p.Store([]Change{{"merge", "answers/P-90", backup.Doc{"state": "check", "doneAt": float64(1767000000002)}}}, now0)
		if err != nil || (with == "") != strings.Contains(r.Refused, "受け入れを依頼する") || (with != "") != (r.Refused == "") {
			t.Errorf("%q: %+v %v", with, r, err)
		}
	}
}

func TestAPrincipleThatDidNotPreventTheRemarkIsProposedAgain(t *testing.T) {
	said, remark := wishes(4) // at …000 to …003
	in := func(id, more string) string {
		return `{"id":"` + id + `","name":"文字は14px以上にする","short":"文字","text":"本文も注記も14px以上にする。","from":"R-01","at":1767000000000` + more + `}`
	}
	list := func(l string) Listed {
		return with(t, map[string]string{"items": item, "wishes": said, "product": principles(l)}, remark).Listed()
	}
	for _, x := range []struct {
		why, list string
		count     int
	}{
		{"nothing since", in("PR-01", `,"added":1767000000003`), 0},
		{"two since", in("PR-01", `,"added":1767000000001`), 2},
		{"the change waits", in("PR-01", `,"added":1767000000001`) + "," + in("PR-02", `,"with":"PR-01"`), 0},
		{"left as it is", in("PR-01", `,"added":1767000000001`) + "," + in("PR-02", `,"with":"PR-01","off":1767000000003`), 0},
		{"again after that", in("PR-01", `,"added":1767000000001`) + "," + in("PR-02", `,"with":"PR-01","off":1767000000002`), 1},
		{"changed", in("PR-01", `,"added":1767000000001,"off":1767000000003,"into":"PR-02"`) + "," + in("PR-02", `,"with":"PR-01","added":1767000000003`), 0},
	} {
		l := list(x.list)
		if (x.count == 0) != (l.Propose == nil) || l.Propose != nil && (l.Propose.Count != x.count || l.Propose.Again != "PR-01" || l.Propose.ID != "R-01") {
			t.Errorf("%s: %+v", x.why, l.Propose)
		}
	}
	// A second principle from the same remark takes the place of the first.
	p := with(t, map[string]string{"items": item, "wishes": said, "product": principles(in("PR-01", `,"added":1767000000001`))}, remark)
	for with, want := range map[string]string{"": "変更案", "PR-01": ""} {
		d := map[string]any{"id": "PR-02", "name": "字は14px以上にする", "short": "字", "aim": "色で迷わない", "first": "好みより、統一を優先する", "scenes": []any{"一覧", "詳細", "通知"}, "from": "R-01", "at": float64(1767000000003)}
		if with != "" {
			d["with"] = with
		}
		now := p.data["product"]["principles"]["list"].([]any)
		r, err := p.Store([]Change{{"set", "product/principles", backup.Doc{"list": append(now[:len(now):len(now)], d)}}}, now0)
		if err != nil || (want == "") != (r.Refused == "") || !strings.Contains(r.Refused, want) {
			t.Errorf("%q: %+v %v", with, r, err)
		}
	}
}

func TestRemarksSaidAsOftenAreProposedTogether(t *testing.T) {
	three, r3 := wishes(3)
	r3 += "\n" + strings.NewReplacer(`"id":"R-01"`, `"id":"R-02"`, "文字の小ささ", "色の不一致").Replace(r3)
	r3 += "\n" + strings.Replace(strings.Split(r3, "\n")[0], `"id":"R-01"`, `"id":"R-03"`, 1)
	l := with(t, map[string]string{"items": item, "wishes": three}, r3).Listed()
	if l.Propose == nil || l.Propose.ID != "R-01" || len(l.Propose.More) != 2 || l.Propose.More[0].ID != "R-02" || l.Propose.More[1].Count != 3 {
		t.Fatalf("%+v", l.Propose)
	}
	// No more than there is room for.
	nine := []string{}
	for i := range rules.Limit - 2 {
		nine = append(nine, strings.Replace(strings.Replace(used, "PR-01", fmt.Sprintf("PR-%02d", i+10), 1), "R-01", "R-09", 1))
	}
	l = with(t, map[string]string{"items": item, "wishes": three, "product": principles(strings.Join(nine, ","))}, r3).Listed()
	if l.Propose == nil || l.Propose.With || len(l.Propose.More) != 1 {
		t.Errorf("%+v", l.Propose)
	}
}

func TestAProposalSaysWhatComesFirstAndWhereItDecides(t *testing.T) {
	three, r3 := wishes(3)
	p := with(t, map[string]string{"items": item, "wishes": three, "product": principles(used)}, r3)
	for _, x := range []struct{ field, want string }{{"aim", "aim"}, {"first", "AよりB"}, {"scenes", "3つない"}, {"never", ""}} {
		d := map[string]any{"id": "PR-02", "name": "見るだけで伝わる", "short": "伝わる", "aim": "迷わず進められる", "first": "情報の多さより、見やすさを優先する", "never": "説明で補う", "scenes": []any{"一覧", "詳細", "通知"}, "from": "R-01", "at": float64(1767000000003)}
		delete(d, x.field)
		now := p.data["product"]["principles"]["list"].([]any)
		r, err := p.Store([]Change{{"set", "product/principles", backup.Doc{"list": append(now[:len(now):len(now)], d)}}}, now0)
		if err != nil || (x.want == "") != (r.Refused == "") || !strings.Contains(r.Refused, x.want) {
			t.Errorf("%s: %+v %v", x.field, r, err)
		}
	}
}

// What was dealt with in another place is not proposed again until it is said three times more.
func TestARemarkDealtWithElsewhereIsNotProposed(t *testing.T) {
	said, remark := wishes(6) // at …000 to …005
	for at, want := range map[int]int{5: 0, 3: 0, 2: 3} {
		r := strings.Replace(remark, `"list":`, fmt.Sprintf(`"to":{"as":"doc","name":"docs/DESIGN.md","at":%d},"list":`, 1767000000000+at), 1)
		l := with(t, map[string]string{"items": item, "wishes": said}, r).Listed()
		if (want == 0) != (l.Propose == nil) || l.Propose != nil && l.Propose.Count != want {
			t.Errorf("%d: %+v", at, l.Propose)
		}
	}
	// A principle made from several remarks stands for each of them.
	one := strings.Replace(used, `"at":1767000000001`, `"from":"R-02","also":["R-01"],"at":1767000000001`, 1)
	if l := with(t, map[string]string{"items": item, "wishes": said, "product": principles(strings.Replace(one, `"added":1767000000002`, `"added":1767000000005`, 1))}, remark).Listed(); l.Propose != nil {
		t.Errorf("%+v", l.Propose)
	}
	if l := with(t, map[string]string{"items": item, "wishes": said, "product": principles(one)}, remark).Listed(); l.Propose == nil || l.Propose.Again != "PR-01" || l.Propose.ID != "R-01" || l.Propose.Count != 3 {
		t.Errorf("%+v", l.Propose)
	}
}
