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

// The library app has screens, a change that is being tried and a remark made three times.
func learned(t *testing.T, more map[string]string) *Page {
	t.Helper()
	w, r := wishes(3)
	with := map[string]string{
		"items":   strings.Replace(item, `"at":1`, `"at":1767000000000`, 1) + "\n" + strings.NewReplacer("P-90", "P-95", "検索", "予約", `"at":1`, `"at":1811811000000,"madeAt":1811811000000`).Replace(item),
		"plans":   plan + "\n" + strings.NewReplacer("P-90", "P-95", "検索", "予約").Replace(plan),
		"wishes":  w,
		"remarks": r,
		"runs":    `{"id":"P-90","version":1,"data":{"list":[{"accept":0,"label":"操作","act":"開く","want":"s","got":"s","at":1811811600000,"by":"確認","blind":{"none":"文言だけの変更"}}],"inside":{"screens":[{"name":"ホーム","wide":[390]}]}}}`,
		"product": `{"id":"playback","version":1,"data":{"at":1811811600000,"until":1811811600000,"day":"1日","items":["P-90"],"say":[],"next":{"id":"N-01","who":"jam","say":"並べて比べる","measure":"returns","base":1,"at":1811811600000}}}`,
	}
	for k, v := range more {
		with[k] = v
	}
	return read(t, with)
}

func document(t *testing.T, s string) (d backup.Doc) {
	t.Helper()
	if err := json.Unmarshal([]byte(s), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

const looked = `"looked":{"screens":["予約"],"with":["ホーム"],"at":1811811600000,"view":{"alt":"並べた画像","shot":"beside","size":[696,900]}}`
const aim = `"say":"予約した本が、すぐに分かる","from":["W-01"],"scenes":[{"name":"予約が1件のとき","tried":"開くと1件表示された"}]`
const uses = `"blind":[{"none":"文言だけの変更"}],"uses":[{"id":"N-01","how":"ホームと並べた"},{"id":"R-01","how":"文字を16pxにした"}],"principles":[{"name":"物ではなく、目的から考える","how":"予約の有無が見える案にした"}]`

func checkedPlan(c string) string {
	return plan + "\n" + strings.Replace(strings.NewReplacer("P-90", "P-95", "検索", "予約").Replace(plan), `"ask"`, `"aim":{`+aim+`},"checked":{`+c+`},"ask"`, 1)
}

func TestAPlanIsNotShownBeforeItWasChecked(t *testing.T) {
	for name, c := range map[string]struct {
		plans string
		names []string
	}{
		"nothing":   {"", []string{"目的と使う場面", "今の画面との比較", "N-01「並べて比べる」", "R-01「文字の小ささ」"}},
		"no uses":   {checkedPlan(looked), []string{"N-01「並べて比べる」、R-01「文字の小ささ」"}},
		"one use":   {checkedPlan(looked + `,"uses":[{"id":"N-01","how":"ホームと並べた"}]`), []string{"：R-01「文字の小ささ」"}},
		"no screen": {checkedPlan(uses), []string{"今の画面との比較"}},
		"all":       {checkedPlan(looked + "," + uses), nil},
		"no change": {checkedPlan(`"none":"画面は変わらない",` + uses), nil},
	} {
		more := map[string]string{}
		if c.plans != "" {
			more["plans"] = c.plans
		}
		p := learned(t, more)
		if s := p.List("P-95")[0].Status; s != "案の作成" {
			t.Fatal(name, s)
		}
		r, err := p.Compared("P-95", []string{"P-90"}, now0)
		if err != nil {
			t.Fatal(name, err)
		}
		if c.names == nil {
			if n, _ := p.with(r.Writes); r.Refused != "" || n.List("P-95")[0].Status != "採用" {
				t.Errorf("%s: %+v", name, r)
			}
			continue
		}
		for _, x := range c.names {
			if !strings.Contains(r.Refused, x) || len(r.Writes) > 0 {
				t.Errorf("%s: %q is not told: %+v", name, x, r)
			}
		}
	}
}

func TestEveryWayToShowAPlanIsChecked(t *testing.T) {
	// Without another unfinished item nothing has to be compared, and the plan is seen as soon as it is stored.
	p := learned(t, map[string]string{"items": strings.Replace(item, `"at":1`, `"at":1767000000000`, 1), "plans": ""})
	d := document(t, plan)["data"].(map[string]any)
	change := []Change{{Op: "set", Path: "plans/P-90", Data: d}}
	if r, err := p.Store(change, now0); err != nil || !strings.Contains(r.Refused, "足りない確認") {
		t.Errorf("%+v %v", r, err)
	}
	d["checked"] = map[string]any(document(t, "{"+looked+","+uses+"}"))
	for _, c := range []struct{ aim, lacks string }{
		{"{}", "目的と使う場面"},
		{`{"say":"予約した本が、すぐに分かる"}`, "目的と使う場面"},
		{`{"say":"予約した本が、すぐに分かる","scenes":[{"name":"予約が1件のとき","tried":"開いた"},{"name":"予約がないとき"}]}`, "使う場面の確認：完成イメージをその場面で操作し、aim の scenes の tried に、操作と結果を書く：「予約がないとき」"},
		{`{"say":"予約した本が、すぐに分かる","from":["W-77"],"scenes":[{"name":"予約が1件のとき","tried":"開いた"}]}`, "W-77 は、要望ではない"},
		{`{"none":"文言だけの変更"}`, ""},
		{"{" + aim + "}", ""},
	} {
		d["aim"] = map[string]any(document(t, c.aim))
		if r, err := p.Store(change, now0); err != nil || (r.Refused == "") != (c.lacks == "") || !strings.Contains(r.Refused, c.lacks) {
			t.Errorf("%s: %+v %v", c.aim, r, err)
		}
	}
	p = learned(t, map[string]string{"items": "", "plans": "", "runs": "", "product": ""})
	in := Proposal{Title: "予約", Kind: "product", Trouble: "x", Rank: "y", Plan: backup.Doc{"accept": d["accept"], "answers": d["answers"]}}
	if r, err := p.Propose(in, now); err != nil || !strings.Contains(r.Refused, "R-01") || strings.Contains(r.Refused, "今の画面") {
		t.Errorf("a product without a screen: %+v %v", r, err)
	}
	// A new plan that the person asked for is seen with the end of the work.
	p = learned(t, map[string]string{
		"items":   strings.Replace(item, `"at":1`, `"at":1767000000000`, 1),
		"plans":   plan,
		"answers": `{"id":"P-90","version":9,"data":{"answer":"一覧","at":1811811600000,"state":"redo","was":"open","miss":"小さい","step":0,"log":[]}}`,
		"doing":   `{"id":"P-90","version":1,"data":{"steps":["案の作成","案の比較"],"step":1,"at":1811811600000,"beat":1811811600000}}`,
	})
	if r, err := p.Work(rules.Operation{Do: "end", ID: "P-90"}, nil, now); err != nil || !strings.Contains(r.Refused, "足りない確認") {
		t.Errorf("%+v %v", r, err)
	}
}

func TestAPictureIsComparedAgainAfterAChange(t *testing.T) {
	p := learned(t, map[string]string{"plans": checkedPlan(looked + "," + uses)})
	d := merged(p.data["plans"]["P-95"], document(t, `{"answers":[{"name":"一覧","out":"o","said":"一覧で予約","picture":"<b>新しい絵</b>"}]}`))
	change := []Change{{Op: "set", Path: "plans/P-95", Data: d}}
	if r, err := p.Store(change, now0); err != nil || !strings.Contains(r.Refused, "もう一度比べて") {
		t.Errorf("%+v %v", r, err)
	}
	// The picture of what changes counts too, not only those of the answers.
	c := merged(p.data["plans"]["P-95"], document(t, `{"change":{"was":"<p>前</p>","now":"<p>別の絵</p>"}}`))
	if r, err := p.Store([]Change{{Op: "set", Path: "plans/P-95", Data: c}}, now0); err != nil || !strings.Contains(r.Refused, "もう一度比べて") {
		t.Errorf("%+v %v", r, err)
	}
	d["checked"] = map[string]any(document(t, "{"+strings.Replace(looked, "1811811600000", "1811811700000", 1)+","+uses+"}"))
	if r, err := p.Store(change, now0); err != nil || strings.Contains(r.Refused, "もう一度比べて") || !strings.Contains(r.Refused, "もう一度操作して") {
		t.Errorf("the scenes were tried on the old picture: %+v %v", r, err)
	}
	d["aim"] = map[string]any(document(t, `{"say":"空きがすぐに分かる","scenes":[{"name":"混んだ日","tried":"新しい絵で予約した"}]}`))
	if r, err := p.Store(change, now0); err != nil || r.Refused != "" {
		t.Errorf("%+v %v", r, err)
	}
}

func TestWhoMakesThePlanLearnsWhatWasLearned(t *testing.T) {
	p := learned(t, map[string]string{"plans": ""})
	r, err := p.Work(rules.Operation{Do: "begin", ID: "P-95"}, nil, now)
	if err != nil || r.Refused != "" || len(r.Known) > 0 {
		t.Fatalf("before the plan is made: %+v %v", r, err)
	}
	n, err := p.with(r.Writes)
	if err != nil {
		t.Fatal(err)
	}
	r, err = n.Work(rules.Operation{Do: "next", ID: "P-95"}, nil, now)
	if b, _ := json.Marshal(r.Known); err != nil || string(b) != `[{"id":"N-01","say":"並べて比べる"},{"id":"R-01","say":"文字の小ささ","count":3}]` {
		t.Errorf("%s %+v %v", b, r, err)
	}
	delete(n.data, "remarks")
	if _, err = n.Work(rules.Operation{Do: "next", ID: "P-95"}, nil, now); err == nil || !strings.Contains(err.Error(), "remarks") {
		t.Error("the remarks were not asked for:", err)
	}
}

func TestThePlanStartsFromWhatThePersonWroteBefore(t *testing.T) {
	w, _ := wishes(3)
	for i := range 9 {
		for k := range 3 {
			w += fmt.Sprintf(`{"id":"W-%d%d","version":1,"data":{"said":"題名%d-%d","at":%d,"of":"P-%d"}}`+"\n", i+1, k, i+1, k, 1767100000000+i*1000000+k*1000, i+1+10)
		}
	}
	items := strings.Replace(item, `"at":1`, `"at":1767000000000`, 1) + "\n" + strings.NewReplacer("P-90", "P-95", "検索", "予約", `"at":1`, `"at":1811811000000,"madeAt":1811811000000,"from":[{"wish":"W-01"}]`).Replace(item)
	past := []string{}
	for i := range 9 {
		id := fmt.Sprintf("P-%d", i+11)
		items += "\n" + strings.NewReplacer("P-90", id, "検索", "一覧"+id).Replace(item)
		past = append(past, id)
	}
	p := learned(t, map[string]string{"plans": "", "wishes": w, "items": items})
	r, err := p.Work(rules.Operation{Do: "begin", ID: "P-95", Past: past[:1]}, nil, now)
	if err != nil || r.Refused == "" {
		t.Errorf("before the plan is made: %+v %v", r, err)
	}
	r, _ = p.Work(rules.Operation{Do: "begin", ID: "P-95"}, nil, now)
	n, err := p.with(r.Writes)
	if err != nil {
		t.Fatal(err)
	}
	get := func(past ...string) string {
		t.Helper()
		r, err := n.Work(rules.Operation{Do: "next", ID: "P-95", Past: past}, nil, now)
		if err != nil || r.Refused != "" {
			t.Fatalf("%+v %v", r, err)
		}
		l := []string{}
		for _, a := range r.Asked {
			l = append(l, a.ID+a.Said)
		}
		return strings.Join(l, " ")
	}
	// The first and the last of each, the newest first, and its own before them in time.
	if s := get("P-11", "P-12"); s != "W-22題名2-2 W-20題名2-0 W-12題名1-2 W-10題名1-0 W-01字が小さい" {
		t.Error(s)
	}
	if s := get(past...); strings.Count(s, "題名") != 10 || !strings.HasPrefix(s, "W-92") || strings.Contains(s, "W-91") {
		t.Error(s)
	}
	if s := get(); s != "W-01字が小さい" {
		t.Error(s)
	}
	// What others wrote on GitHub is not what the person wrote.
	n.rules.Wishes[slices.IndexFunc(n.rules.Wishes, func(w *rules.Wish) bool { return w.ID == "W-12" })].Issue = &rules.Issue{URL: "https://example.com/1"}
	if s := get("P-11"); s != "W-11題名1-1 W-10題名1-0 W-01字が小さい" {
		t.Error(s)
	}
	if r, _ := n.Work(rules.Operation{Do: "next", ID: "P-95", Past: []string{"P-11", "P-77"}}, nil, now); !strings.Contains(r.Refused, "P-77") {
		t.Errorf("%+v", r)
	}
}

// The library app keeps one design pattern, and somebody works on two other items.
func designed(t *testing.T, design string) *Page {
	t.Helper()
	l := strings.NewReplacer("P-90", "P-95", "検索", "予約").Replace(plan)
	two := func(id, design string) string {
		return strings.Replace(strings.Replace(l, "P-95", id, 1), `"picture"`, design+`"picture"`, 1)
	}
	items := strings.Replace(item, `"at":1`, `"at":1767000000000`, 1)
	for _, id := range []string{"P-95", "P-96", "P-97"} {
		items += "\n" + strings.NewReplacer("P-90", id, "検索", "予約"+id, `"at":1`, `"at":1811811000000,"madeAt":1811811000000`).Replace(item)
	}
	answer := func(id string) string {
		return `{"id":"` + id + `","version":1,"data":{"answer":"` + field(array(document(t, l)["data"].(map[string]any), "answers")[0], "name") + `","at":1811811600000,"state":"working","step":0,"log":[]}}`
	}
	return learned(t, map[string]string{
		"items":   items,
		"plans":   plan + "\n" + two("P-95", design) + "\n" + two("P-96", `"design":{"patterns":[{"name":"集約","how":"本で判定する"}],"data":[{"name":"books の loans","holds":"借りたとき"}]},`) + "\n" + two("P-97", ""),
		"answers": answer("P-96") + "\n" + answer("P-97"),
		"product": `{"id":"structure","version":1,"data":{"at":1811811600000,"patterns":[{"art":1,"name":"集約","note":"本で判定","rows":[{"name":"本","note":"book.go"},{"name":"棚"}]}]}}`,
	})
}

func TestThePatternsArriveBeforeThePlanAndTheMaking(t *testing.T) {
	p := designed(t, "")
	look := func(r Result) string { b, _ := json.Marshal([]any{r.Patterns, r.Designs}); return string(b) }
	r, err := p.Work(rules.Operation{Do: "begin", ID: "P-95", Steps: []string{"案の作成", "案の比較"}}, nil, now)
	if err != nil || r.Refused != "" {
		t.Fatalf("%+v %v", r, err)
	}
	s := look(r)
	for _, want := range []string{`{"name":"集約","note":"本で判定","in":["本：book.go","棚"]}`, `"id":"P-96"`, "books の loans", `"id":"P-97"`, `"said"`} {
		if !strings.Contains(s, want) {
			t.Errorf("%s is missing: %s", want, s)
		}
	}
	// What is not adopted and has no design tells nothing yet.
	if strings.Contains(s, `"id":"P-95"`) || strings.Contains(s, `"id":"P-90"`) {
		t.Error(s)
	}
	for id, want := range map[string]bool{"P-96": false, "P-97": true} {
		r, err := p.Work(rules.Operation{Do: "begin", ID: id, Steps: []string{"設計", "実装", "検証"}}, nil, now)
		if err != nil || r.Refused != "" || len(r.Patterns) != 1 || !strings.Contains(look(r), id) || strings.Contains(r.Text, "設計がありません") != want {
			t.Errorf("%s: %+v %v", id, r, err)
		}
	}
	// An item that was merged into another one is not made.
	p.data["items"]["P-96"]["merged"] = map[string]any{"into": "P-97", "kind": "in", "why": "x", "at": 1}
	if l := p.designs(); len(l) != 1 || l[0].ID != "P-97" {
		t.Errorf("%+v", l)
	}
	// A product without patterns keeps its way.
	delete(p.data, "product")
	if r, err = p.Work(rules.Operation{Do: "begin", ID: "P-97", Steps: []string{"設計", "実装", "検証"}}, nil, now); err != nil || r.Patterns != nil || r.Designs != nil || strings.Contains(r.Text, "設計がありません") {
		t.Errorf("%+v %v", r, err)
	}
}

func TestAPlanWithoutItsDesignIsNotShown(t *testing.T) {
	ok := `"design":{"patterns":[{"name":"集約","how":"本で判定する"}]},`
	for _, c := range []struct {
		design, aim string
		want        bool
	}{{"", `{"say":"空きが分かる"}`, true}, {`"design":{"data":[{"name":"a","holds":"b"}]},`, `{"say":"空きが分かる"}`, true}, {ok, `{"say":"空きが分かる"}`, false}, {`"design":{"none":"余白だけ"},`, `{"say":"空きが分かる"}`, false}, {"", `{"none":"文言だけの変更"}`, false}} {
		p := designed(t, c.design)
		d := p.data["plans"]["P-95"]
		d["aim"] = map[string]any(document(t, c.aim))
		d["answers"] = d["answers"].([]any)[:1]
		if got := strings.Contains(strings.Join(p.unchecked(d), "\n"), "設計："); got != c.want {
			t.Errorf("%s %s: %v", c.design, c.aim, got)
		}
		delete(p.data, "product")
		if s := p.undesigned(d); s != "" {
			t.Error(s)
		}
	}
}
