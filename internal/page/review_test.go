package page

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// spentBy is a backlog with n finished items that used tokens, the first two of them together.
func spentBy(n int, product, goals string) map[string]string {
	items, answers, ids := "", "", []string{}
	for i := range n {
		id := fmt.Sprintf("P-%d", 10+i)
		with := ""
		if i < 2 && n > 1 {
			with = fmt.Sprintf(`,"with":["P-%d"]`, 11-i)
		}
		items += one(id, fmt.Sprintf("機能%d", i), fmt.Sprintf(`,"usage":{"used":%d,"reread":%d%s}`, 1000000*max(i, 1), 900000*max(i, 1), with))
		answers += adopted(id, "done", fmt.Sprintf(`,"doneAt":%d`, t0+int64(i)))
		ids = append(ids, id)
	}
	return map[string]string{"items": items, "plans": planned(ids...), "answers": answers, "product": product, "goals": goals}
}

// found is an item for working better, with more fields after those that are needed.
func found(id, title, more string) string {
	return one(id, title, fmt.Sprintf(`,"improve":{"data":"使用量","proof":{"unit":"%%","rows":[{"name":"読み直し","n":97}]}%s}`, more))
}

// proposing adds such items to a backlog. An answer of "" leaves the item undecided.
func proposing(d map[string]string, answers ...string) map[string]string {
	for i, state := range answers {
		id := fmt.Sprintf("H-%d", 10+i)
		d["items"] += found(id, "改善"+id, "")
		d["plans"] += planned(id)
		if state != "" {
			d["answers"] += adopted(id, state, "")
		}
	}
	return d
}

func reviewed(at int64) string {
	return fmt.Sprintf(`{"id":"review","version":1,"data":{"at":%d}}`, at)
}

func TestTheWorkIsLookedAtAgainAfterFiveItemsOrAGoal(t *testing.T) {
	page := `{"id":"page","version":1,"data":{"version":"0.1.0","at":1}}`
	goal := `{"id":"product","version":1,"data":{"text":"g","at":1,"done":%d,"conds":[{"name":"c","items":[]}]}}`
	for name, c := range map[string]struct {
		data       map[string]string
		want, room int
	}{
		"four":                     {spentBy(4, page, ""), 0, 0},
		"five, two of them as one": {spentBy(5, page, ""), 4, 3},
		"a goal was achieved":      {spentBy(2, page, fmt.Sprintf(goal, t0+9)), 1, 3},
		"looked at already":        {spentBy(6, reviewed(t0+1), ""), 0, 0},
		"one waits":                {proposing(spentBy(9, reviewed(t0+1), ""), ""), 7, 2},
		"three wait":               {proposing(spentBy(9, reviewed(t0+1), ""), "", "", ""), 0, 0},
		"the person decided":       {proposing(spentBy(9, reviewed(t0+1), ""), "working"), 7, 3},
	} {
		r := read(t, c.data).Listed().Review
		if (r == nil) != (c.want == 0) || r != nil && (len(r.Works) != c.want || r.Room != c.room) {
			t.Errorf("%s: %+v", name, r)
		}
		if r != nil && (r.Works[0].Used < r.Works[len(r.Works)-1].Used || r.Works[0].Reread == 0) {
			t.Errorf("%s: %+v", name, r.Works)
		}
	}
}

func TestOtherDataThanTheUsageIsLookedAtToo(t *testing.T) {
	d := spentBy(5, `{"id":"page","version":1,"data":{"version":"0.1.0","at":1}}`, "")
	d["items"] += one("P-90", "止まった機能", fmt.Sprintf(`,"stage":"検証","asked":%d`, t0))
	d["plans"] += planned("P-90")
	d["answers"] += adopted("P-90", "working", fmt.Sprintf(`,"log":[{"at":%d,"said":"差し戻し","reason":"違う"}]`, t0))
	for i := range 3 {
		d["wishes"] += fmt.Sprintf(`{"id":"W-%d","version":1,"data":{"said":"s","at":%d}}`+"\n", i, t0+int64(i*10))
	}
	remark := fmt.Sprintf(`{"id":"R-1","version":1,"data":{"name":"言葉","at":1,"list":[{"wish":"W-0"},{"wish":"W-1"},{"wish":"W-2"}],"fixes":[{"at":%d,"text":"用語集"}]}}`+"\n", t0+5)
	r := with(t, d, remark).Listed().Review
	if r == nil || len(r.Remarks) != 1 || r.Remarks[0] != (Repeated{"言葉", "用語集", 1, 2}) || len(r.Returned) != 1 || r.Returned[0].Feedback != "違う" || len(r.Stopped) != 1 || r.Stopped[0] != (Halted{"P-90", "止まった機能", "検証"}) {
		t.Fatalf("%+v", r)
	}
}

func TestTheEffectIsToldFiveItemsAfterTheChangeCameIntoUse(t *testing.T) {
	for name, c := range map[string]struct {
		n     int
		state string
		run   int64
		want  bool
	}{
		"four":               {4, "working", 0, false},
		"five":               {5, "working", 0, true},
		"checked before":     {5, "working", t0 - 9, true},
		"the change is made": {5, "working", t0 + 1, true},
		"checked since":      {5, "working", t0 + 9, false},
		"handed over":        {5, "check", 0, false},
		"the person says no": {5, "void", 0, false},
	} {
		// The next look at the work is far away.
		d := spentBy(c.n, reviewed(t0+99), "")
		d["items"] += found("H-10", "分割", fmt.Sprintf(`,"since":%d`, t0-1))
		d["plans"] += planned("H-10")
		d["answers"] += adopted("H-10", c.state, "")
		if c.run > 0 {
			d["runs"] = fmt.Sprintf(`{"id":"H-10","version":1,"data":{"list":[{"accept":0,"want":"w","got":"g","by":"b","at":%d}]}}`, c.run)
		}
		r := read(t, d).Listed().Review
		if (r != nil) != c.want || r != nil && (len(r.Effects) != 1 || r.Effects[0].ID != "H-10" || r.Effects[0].Now.Items != 5 || r.Room != 0 || len(r.Works) != 0) {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

func TestAnImprovementIsProposedAsAnItem(t *testing.T) {
	give := func(p *Page, title string, full bool) (Result, error) {
		in := Proposal{Title: title, Kind: "harness", Trouble: "97%が読み直し。", Rank: "減らすため", Improve: backup.Doc{"data": "使用量", "proof": map[string]any{"unit": "%", "rows": []any{map[string]any{"name": "読み直し", "n": 97.0}}}}}
		if full {
			in.Scope = backup.Doc{"change": []any{"会話"}, "keep": []any{"検証"}}
			in.Plan = backup.Doc{"accept": []any{map[string]any{"name": "a", "given": "b", "do": "c", "see": "d"}}, "answers": []any{map[string]any{"name": "a", "out": "b", "said": "c", "picture": "<p>x</p>"}},
				"change": map[string]any{"was": "<p>x</p>", "now": `<p data-scope="会話">x</p>`}}
		}
		return p.Propose(in, t0)
	}
	p := read(t, proposing(spentBy(1, reviewed(t0), ""), "", "void", ""))
	r, err := give(p, "分割", true)
	if err != nil || r.Refused != "" {
		t.Fatal(err, r.Refused)
	}
	if d, _ := r.Writes[0].Data.(backup.Doc); d["improve"] == nil || d["madeAt"] == nil || len(stateOf(r.Writes)) != 2 {
		t.Error(r.Writes)
	}
	if _, err := give(p, "分割", false); err == nil {
		t.Error("without a plan")
	}
	// One the person withdrew does not come again.
	d := proposing(spentBy(1, reviewed(t0), ""))
	d["items"] += one("H-10", "分割", `,"merged":{"into":"H-10","kind":"out","why":"不要","at":5},"improve":{"data":"使用量","proof":{"unit":"%","rows":[{"name":"読み直し","n":97}]}}`)
	d["plans"] += planned("H-10")
	if r, _ := give(read(t, d), "分割", true); r.Refused == "" {
		t.Error("proposed again")
	}
	if r, _ := give(read(t, proposing(spentBy(1, reviewed(t0), ""), "", "", "")), "分割", true); r.Refused == "" {
		t.Error("more than three")
	}
}

func TestAPlanShowsWhatItsRangeNames(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan})
	in := Proposal{Title: "予約", Kind: "product", Trouble: "困る", Rank: "先", Scope: backup.Doc{"change": []any{"入力欄"}, "keep": []any{"一覧"}}, Plan: backup.Doc{
		"accept": []any{map[string]any{"name": "a", "given": "b", "do": "c", "see": "d"}}, "answers": []any{map[string]any{"name": "a", "out": "b", "said": "c", "picture": "<p>x</p>"}}}}
	if _, err := p.Propose(in, t0); err == nil || !strings.Contains(err.Error(), "入力欄") {
		t.Error(err)
	}
	in.Plan["change"] = map[string]any{"was": "<p>x</p>", "now": `<p data-scope="入力欄">x</p>`}
	r, err := p.Propose(in, t0)
	if err != nil || r.Refused != "" {
		t.Fatal(err, r.Refused)
	}
	if d, _ := r.Writes[1].Data.(backup.Doc); d["change"] == nil {
		t.Error(r.Writes[1])
	}
	// A plan written later shows it too, until the person has decided.
	for state, refused := range map[string]bool{"": true, "working": false} {
		d := map[string]string{"items": one("P-90", "検索", `,"scope":{"change":["検索欄"],"keep":[]}`), "plans": planned("P-90")}
		if state != "" {
			d["answers"] = adopted("P-90", state, "")
		}
		r, err := read(t, d).Store([]Change{{Op: "merge", Path: "plans/P-90", Data: backup.Doc{"trouble": "困る"}}}, now0)
		if err != nil || strings.Contains(r.Refused, "（change）がない") != refused {
			t.Errorf("%q: %v %+v", state, err, r)
		}
	}
}

func TestWasteThatComesBackInThreeWorksIsLookedAt(t *testing.T) {
	page := `{"id":"page","version":1,"data":{"version":"0.1.0","at":1}}`
	// Each work used a million tokens. The numbers are read, check, retry, long.
	works := func(product string, l ...[4]int64) map[string]string {
		d := map[string]string{"product": product, "goals": ""}
		for i, w := range l {
			id := fmt.Sprintf("P-%d", 10+i)
			d["items"] += one(id, "機能", fmt.Sprintf(`,"usage":{"used":1000000,"waste":{"read":%d,"check":%d,"retry":%d,"long":%d}}`, w[0], w[1], w[2], w[3]))
			d["plans"] += planned(id)
			d["answers"] += adopted(id, "done", fmt.Sprintf(`,"doneAt":%d`, t0+int64(i)))
		}
		return d
	}
	for name, c := range map[string]struct {
		data map[string]string
		want string
	}{
		"two":                {works(page, [4]int64{50000}, [4]int64{50000}), ""},
		"three":              {works(page, [4]int64{20000, 30000}, [4]int64{40000, 30000}, [4]int64{60000, 30000}), "同じファイルの読み直し 4% 変更のない検査の繰り返し 3%"},
		"not in the last":    {works(page, [4]int64{50000}, [4]int64{50000}, [4]int64{50000}, [4]int64{9000}), ""},
		"hardly any":         {works(page, [4]int64{9000}, [4]int64{9000}, [4]int64{9000}), ""},
		"looked at already":  {works(reviewed(t0+1), [4]int64{50000}, [4]int64{50000}, [4]int64{50000}, [4]int64{50000}), ""},
		"another every time": {works(page, [4]int64{50000}, [4]int64{0, 50000}, [4]int64{0, 0, 50000}), ""},
	} {
		got := []string{}
		if r := read(t, c.data).Listed().Review; r != nil {
			for _, w := range r.Waste {
				got = append(got, fmt.Sprintf("%s %v%%", w.Name, w.Rate))
				if len(w.Works) != 3 || w.Works[0].Items[0] != "P-12" || r.Works[0].Waste == nil {
					t.Errorf("%s: %+v", name, w.Works)
				}
			}
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("%s: %q", name, s)
		}
	}
}

func TestAWorkThatUsedFarMoreThanUsualIsLookedAtOnce(t *testing.T) {
	works := func(heavy, more string) map[string]string {
		d := map[string]string{"product": reviewed(t0 + 100), "goals": "", "wishes": `{"id":"W-1","version":1,"data":{"said":"s","at":1,"of":"P-15"}}`}
		for i := range 6 {
			id, used, build := fmt.Sprintf("P-%d", 10+i), 1000, 8
			usage := ""
			if i == 5 {
				used, build, usage = 2600, 20, heavy
			}
			d["items"] += one(id, "機能", fmt.Sprintf(`,"usage":{"used":%d%s,"talks":[{"id":"aaaaaaaaaaaa","plan":2,"build":%d,"after":0,"checks":7,"runs":1}]}`, used, usage, build))
			d["plans"] += planned(id)
			d["answers"] += adopted(id, "done", fmt.Sprintf(`,"doneAt":%d`, t0+int64(i)))
		}
		d["items"] += more
		return d
	}
	r := read(t, works("", "")).Listed().Review
	if r == nil || len(r.Heavy) != 1 {
		t.Fatalf("%+v", r)
	}
	if h := r.Heavy[0]; h.Items[0] != "P-15" || h.Times != 2.59 || h.Cause != "requests" || h.Now != (Took{2607, 2600, 22, 118, 2, 20, 0, 7, 1}) || h.Usual.Requests != 10 || h.Wishes != 1 {
		t.Errorf("%+v", h)
	}
	if p := r.Heavy[0].Proof; fmt.Sprint(p) != "{回 [{いつもの応答の回数 10} {この作業の応答の回数 22}] }" {
		t.Errorf("%v", p)
	}
	proposed, _ := json.Marshal(r.Heavy[0].Proof)
	for _, f := range read(t, works("", one("H-10", "改善", `,"improve":{"data":"使用量","of":"P-15","proof":`+string(proposed)+`}`))).Listed().Faults {
		if strings.Contains(f, "H-10") {
			t.Error("its proof cannot be stored:", f)
		}
	}
	for cause, want := range map[string]string{"each": "{万トークン [{いつもの1回あたりの量 20.1} {この作業の1回あたりの量 60}] }", "checks": "{万トークン [{いつものGitHubでの検証 0} {この作業のGitHubでの検証 3936}] }", "": "{万トークン [{いつもの使用量 300} {この作業の使用量 900}] }"} {
		if p := proof(cause, Took{Total: 3e6, Each: 201000}, Took{Total: 9e6, Each: 6e5, Checks: 39360000}); fmt.Sprint(p) != want {
			t.Errorf("%s: %v", cause, p)
		}
	}
	// An item done in the same work may have no status: it was never sent, or was put back.
	d := works(`,"with":["P-90"]`, one("P-90", "機能", ""))
	d["items"] = strings.NewReplacer(`"used":2600`, `"used":9000`, `"build":20`, `"build":60`).Replace(d["items"])
	if r := read(t, d).Listed().Review; r == nil || len(r.Heavy) != 1 || !slices.Contains(r.Heavy[0].Items, "P-90") {
		t.Errorf("without a status: %+v", r)
	}
	for name, d := range map[string]map[string]string{
		"it was needed":        works(`,"needed":"移行の対象が多かったため"`, ""),
		"something came of it": works("", found("H-10", "改善", `,"of":"P-15"`)),
	} {
		if r := read(t, d).Listed().Review; r != nil {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

func TestChecksThatWereRunAgainInOneWorkAreLookedAtOnce(t *testing.T) {
	works := func(checks, runs int, more string) map[string]string {
		d := map[string]string{"product": reviewed(t0 + 100), "goals": ""}
		for i := range 6 {
			id, c, n := fmt.Sprintf("P-%d", 10+i), 3000000, 1
			if i == 5 {
				c, n = checks, runs
			}
			d["items"] += one(id, "機能", fmt.Sprintf(`,"usage":{"used":60000000,"talks":[{"id":"aaaaaaaaaaaa","plan":2,"build":8,"after":0,"checks":%d,"runs":%d}]}`, c, n))
			d["plans"] += planned(id)
			d["answers"] += adopted(id, "done", fmt.Sprintf(`,"doneAt":%d`, t0+int64(i)))
		}
		d["items"] += more
		return d
	}
	r := read(t, works(8100000, 4, "")).Listed().Review
	if r == nil || len(r.Heavy) != 1 {
		t.Fatalf("%+v", r)
	}
	if h := r.Heavy[0]; h.Items[0] != "P-15" || h.Times != 2.7 || h.Cause != "checks" || h.Now.Runs != 4 || h.Usual.Checks != 3000000 || fmt.Sprint(h.Proof) != "{万トークン [{いつものGitHubでの検証 300} {この作業のGitHubでの検証 810}] }" {
		t.Errorf("%+v", h)
	}
	for name, d := range map[string]map[string]string{
		"it passed at once":    works(8100000, 1, ""),
		"it used what it does": works(3000000, 4, ""),
		"something came of it": works(8100000, 4, found("H-10", "改善", `,"of":"P-15"`)),
	} {
		if r := read(t, d).Listed().Review; r != nil {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

func TestChecksRepeatedInThreeWorksAreLookedAt(t *testing.T) {
	// Every work ran the check twice, or only once.
	with := func(n, runs int, product string) *Review {
		d := spentBy(n, product, "")
		l := []string{}
		for i := range runs {
			why := ""
			if i > 0 {
				why = `,"why":"main"`
			}
			l = append(l, fmt.Sprintf(`{"name":"画面","round":%d,"at":%d,"took":600%s}`, i+1, t0+int64(i)*1e6, why))
		}
		d["items"] = strings.ReplaceAll(d["items"], `"usage":{`, `"usage":{"time":{"checks":[`+strings.Join(l, ",")+`]},`)
		return read(t, d).Listed().Review
	}
	page := `{"id":"page","version":1,"data":{"version":"0.1.0","at":1}}`
	// The first two items were done in one work.
	r := with(4, 2, page)
	if r == nil || r.Repeats == nil || r.Repeats.Again != 1800 || r.Repeats.By[1] != (rules.Spell{Why: "main", Took: 1800}) || r.Works[0].Time.Again != 600 || r.Room != 3 {
		t.Fatalf("%+v", r)
	}
	// The numbers are written here. Only the cause and what to do about it are left.
	d, _ := json.Marshal(r.Drafts)
	if want := `[{"kind":"harness","trouble":"「mainの取り込み」による検査のやり直しに、1件平均10分。","rank":"検査を待つ時間を減らすため","improve":{"data":"検査の時間","proof":{"unit":"分","rows":[{"name":"検査のやり直し：mainの取り込み","n":10}]}},"accept":[{"name":"検査のやり直しの削減","given":"変更を使い始めた後に、作業を5件終えた","do":"「振り返り」の「使用量」を開く","see":"「mainの取り込み」による検査のやり直しが、1件平均10分から減っている"}]}]`; string(d) != want {
		t.Errorf("%s", d)
	}
	// The page takes every draft as it is, with a cause and a plan beside it.
	slow := rules.Slow{Name: "画面の検査（すべての端末と、すべての幅）", Took: 5100, Usual: 600, Times: 8.5, Proof: &rules.Proof{Unit: "分", Rows: []rules.Figure{{Name: "いつもの時間", N: 10}, {Name: "長くなった時間", N: 85}}}}
	all := drafts(nil, []rules.Slow{slow})
	if all[0].Trouble != "検査「画面の検査（すべての端末と、す…」に、いつもの8.5倍の85分。" {
		t.Error(all[0].Trouble)
	}
	for _, why := range []string{"main", "fix", "again", "local"} {
		d := spentBy(4, page, "")
		checks := `"checks":[{"name":"画面","round":1,"at":1,"took":600},{"name":"画面","round":2,"at":9000000,"took":7530,"why":"` + why + `"}]`
		if why == "local" {
			checks = `"local":{"n":3,"took":7530}`
		}
		d["items"] = strings.ReplaceAll(d["items"], `"usage":{`, `"usage":{"time":{`+checks+`},`)
		r := read(t, d).Listed().Review
		if len(r.Drafts) == 0 || r.Drafts[0].Improve.Proof.Rows[0].N != 125.5 {
			t.Fatalf("%s: %+v", why, r.Drafts)
		}
		all = append(all, r.Drafts...)
	}
	for _, d := range all {
		var improve, accept any
		b, _ := json.Marshal(d.Improve)
		_ = json.Unmarshal(b, &improve)
		b, _ = json.Marshal(d.Accept)
		_ = json.Unmarshal(b, &accept)
		got, err := read(t, spentBy(1, reviewed(t0), "")).Propose(Proposal{Title: "分割", Kind: d.Kind, Trouble: d.Trouble + "全PRが版と変更履歴を変えるため。", Rank: d.Rank, Improve: improve.(map[string]any),
			Scope: backup.Doc{"change": []any{"会話"}, "keep": []any{"検証"}},
			Plan: backup.Doc{"aim": map[string]any{"none": "原因が分かっている改善"}, "checked": map[string]any{"blind": []any{map[string]any{"undone": "試験"}}}, "accept": accept, "answers": []any{map[string]any{"name": "a", "out": "b", "said": "c", "picture": "<p>x</p>"}},
				"change": map[string]any{"was": "<p>x</p>", "now": `<p data-scope="会話">x</p>`}}}, t0)
		if err != nil || got.Refused != "" {
			t.Errorf("%s: %v %s", d.Trouble, err, got.Refused)
		}
	}
	if r = with(4, 1, page); r != nil {
		t.Errorf("without a repeat: %+v", r)
	}
	if r = with(3, 2, page); r != nil {
		t.Errorf("two works: %+v", r)
	}
	if r = with(6, 2, reviewed(t0+5)); r != nil {
		t.Errorf("looked at already: %+v", r)
	}
	// What always takes long is told at every look.
	if r = with(6, 1, page); r == nil || r.Repeats != nil || len(r.Checks) != 1 || r.Checks[0].Took != 600 {
		t.Errorf("%+v", r)
	}
}
