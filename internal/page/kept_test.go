package page

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// shelf is the backlog of an app for a library, as the database holds it. What
// an operation writes is taken in, so that the next one starts from there.
type shelf struct {
	t    *testing.T
	data backup.Data
	at   int64
}

func stored(t *testing.T, s string) (d backup.Doc) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber() // As the lists are read.
	if err := dec.Decode(&d); err != nil {
		t.Fatal(err, s)
	}
	return d
}

func newShelf(t *testing.T) *shelf {
	l := &shelf{t, backup.Data{"product": {}}, now}
	for _, c := range append(slices.Clone(Needs), "doing", "remarks") {
		l.data[c] = map[string]backup.Doc{}
	}
	l.data["wishes"]["W-01"] = stored(t, `{"said":"予約した本が届いたら知りたい","at":1790000000001}`)
	l.data["goals"]["product"] = stored(t, `{"text":"読みたい本を、待たずに借りられる","why":"w","at":1790000000001,"conds":[{"name":"予約できる","items":["P-01"]}]}`)
	for n, x := range []struct{ id, title string }{{"P-01", "予約の通知"}, {"P-02", "貸出期限の通知"}, {"P-03", "通知の一覧"}} {
		l.data["items"][x.id] = stored(t, fmt.Sprintf(`{"title":"%s","kind":"product","trouble":"見落とす","rank":"r","at":%d}`, x.title, 1798400000000+n))
		accept := []string{}
		for k := 1; k <= 3; k++ {
			accept = append(accept, fmt.Sprintf(`{"name":"%sの条件%d","given":"g","do":"d","see":"s"}`, x.title, k))
		}
		l.data["plans"][x.id] = stored(t, fmt.Sprintf(`{"ask":"%s","trouble":"見落とす","accept":[%s],"answers":[{"name":"一覧","out":"o","said":"%sを一覧にする","picture":"<p>"},{"name":"メール","out":"o","said":"%sをメールで送る","picture":"<p>"}],"checked":{"blind":[{"none":"文言だけの変更"}]},"aim":{"none":"目的は確認済み"},"pick":{"name":"一覧","why":"w"}}`, x.title, strings.Join(accept, ","), x.title, x.title))
	}
	l.compare()
	return l
}

func (l *shelf) page() *Page {
	l.t.Helper()
	p := &Page{data: l.data, versions: map[string]any{}}
	if err := p.ready(); err != nil {
		l.t.Fatal(err)
	}
	if len(p.bad) > 0 {
		l.t.Fatal(p.bad)
	}
	return p
}

// takes stores the writes of a result, unless it was refused.
func (l *shelf) takes(r Result) string {
	l.t.Helper()
	if r.Refused != "" {
		return r.Refused
	}
	n := backup.Data{}
	for c, docs := range l.data {
		n[c] = maps.Clone(docs)
	}
	for _, w := range r.Writes {
		c, id, _ := strings.Cut(w.Path, "/")
		if w.Op == "delete" {
			delete(n[c], id)
			continue
		}
		b, err := json.Marshal(w.Data)
		if err != nil {
			l.t.Fatal(err)
		}
		d := stored(l.t, string(b))
		if w.Op != "set" {
			d = merged(n[c][id], d)
		}
		n[c][id] = d
	}
	was := l.events()
	l.data = n
	l.at += 1000
	// An operation adds one event at the most, and none of before changes.
	now := l.events()
	for id, x := range was {
		if now[id] != x {
			l.t.Fatalf("an event changed: %s\n%s\n%s", id, x, now[id])
		}
	}
	added := 0
	for id, x := range now {
		// The history of before comes along, without what it changed.
		if was[id] == "" && strings.Contains(x, `"changes"`) {
			added++
		}
	}
	if added > 1 {
		l.t.Fatalf("%d events of one operation", added)
	}
	return ""
}

// events are all events that were kept, each as it is stored.
func (l *shelf) events() map[string]string {
	all := map[string]string{}
	for of, d := range l.data["events"] {
		for id, x := range object(d, "list") {
			b, _ := json.Marshal(x)
			all[of+"/"+id] = string(b)
		}
	}
	return all
}

func (l *shelf) press(p rules.Press) string { return l.takes(l.page().Press(p, l.at)) }

func (l *shelf) store(op, path, doc string) string {
	l.t.Helper()
	d := backup.Doc{}
	if doc != "" {
		if err := json.Unmarshal([]byte(doc), &d); err != nil {
			l.t.Fatal(err)
		}
	}
	r, err := l.page().Store([]Change{{Op: op, Path: path, Data: d}}, l.at)
	if err != nil {
		l.t.Fatal(err)
	}
	return l.takes(r)
}

// compare marks every item as compared with the others, as they are now.
func (l *shelf) compare() {
	l.t.Helper()
	for _, id := range []string{"P-01", "P-02", "P-03"} {
		if with := l.page().rules.Uncompared(id); len(with) > 0 {
			r, err := l.page().Compared(id, with, l.at)
			if err != nil {
				l.t.Fatal(err)
			}
			l.fine(l.takes(r))
		}
	}
}

// accepts are the names of all conditions, in the order that results count them.
func (l *shelf) accepts(id string) (names []string) {
	for _, c := range l.page().rules.Conditions(id) {
		names = append(names, c.Name)
	}
	return names
}

// result is a check of each condition that is named, where want tells which it was.
func (l *shelf) result(id string, only ...string) string {
	rows := []string{}
	for n, c := range l.accepts(id) {
		if len(only) == 0 || slices.Contains(only, c) {
			rows = append(rows, fmt.Sprintf(`{"accept":%d,"label":"操作","act":"開く","want":"%s","got":"%s","at":%d,"by":"確認","blind":{"none":"文言だけの変更"}}`, n, c, c, l.at))
		}
	}
	return strings.Join(rows, ",")
}

func (l *shelf) work(do, id string) string {
	l.t.Helper()
	r, err := l.page().Work(rules.Operation{Do: do, ID: id}, nil, l.at)
	if err != nil {
		l.t.Fatal(err)
	}
	return l.takes(r)
}

// verify adds results to those of an item and ends the work on it.
func (l *shelf) verify(id, more string) string {
	l.t.Helper()
	old, _ := json.Marshal(values(l.data["runs"][id], "list"))
	list := strings.Trim(strings.Trim(string(old), "[]n ul")+","+more, ",")
	var d backup.Doc
	if err := json.Unmarshal([]byte(`{"list":[`+list+`]}`), &d); err != nil {
		l.t.Fatal(err, list)
	}
	r, err := l.page().Work(rules.Operation{Do: "finish", ID: id}, d, l.at)
	if err != nil {
		l.t.Fatal(err)
	}
	return l.takes(r)
}

func (l *shelf) status(id string) string {
	return l.page().List(id)[0].Status
}

func (l *shelf) fine(why string) {
	l.t.Helper()
	if why != "" {
		l.t.Fatal(why)
	}
}

func (l *shelf) refuses(why, want string) {
	l.t.Helper()
	if !strings.Contains(why, want) || why == "" {
		l.t.Fatalf("want a refusal with %q, got %q", want, why)
	}
}

// plan is the stored plan with its conditions changed.
func (l *shelf) plan(id string, change func([]any) []any) string {
	d := maps.Clone(l.data["plans"][id])
	d["accept"] = change(slices.Clone(values(d, "accept")))
	b, _ := json.Marshal(d)
	return string(b)
}

func condition(name string) map[string]any {
	return map[string]any{"name": name, "given": "g", "do": "d", "see": "s"}
}

func adopting(id string) rules.Press { return rules.Press{Do: "adopt", ID: id, Name: "一覧"} }

// What the person decided changes only by a press, whatever Claude stores.
func TestWhatThePersonDecidedStays(t *testing.T) {
	l := newShelf(t)
	l.data["product"]["principles"] = stored(t, `{"list":[{"id":"PR-01","name":"待たせない","short":"s","aim":"a","at":1790000000001,"added":1790000000002}]}`)
	l.data["product"]["security"] = stored(t, `{"asked":1790000000001,"list":[{"name":"go","version":"1","hit":true,"why":"w","url":"https://example.com/1"}]}`)
	l.data["mixes"]["M-01"] = stored(t, `{"ids":["P-02","P-03"],"kind":"near","name":"n","shared":"s","why":"w","at":1790000000001,"marks":{}}`)
	l.fine(l.press(adopting("P-01")))
	for _, x := range []struct{ op, path, doc, want string }{
		{"merge", "goals/product", `{"text":"別のゴール"}`, "press の goal"},
		{"merge", "goals/product", `{"conds":[{"name":"別の条件","items":[]}]}`, "press の goal"},
		{"delete", "goals/product", "", "press の goal"},
		{"merge", "wishes/W-01", `{"said":"予約できればよい"}`, "新しい要望"},
		{"merge", "wishes/W-01", `{"off":1790000000005}`, "press の takeBack"},
		{"delete", "wishes/W-01", "", "新しい要望"},
		{"merge", "answers/P-01", `{"answer":"メール"}`, "press の adopt"},
		{"merge", "answers/P-01", `{"log":[{"at":1790000000001,"said":"受け入れ"}]}`, "press の adopt か step"},
		{"merge", "answers/P-01", `{"reason":"書き換え"}`, "press の adopt か step"},
		{"merge", "answers/P-01", `{"since":1790000000001}`, "press の adopt か step"},
		{"merge", "answers/P-01", `{"state":"done"}`, "press"},
		{"delete", "answers/P-01", "", "press の adopt"},
		{"merge", "items/P-02", `{"merged":{"into":"P-01","kind":"out","why":"w","at":1790000000005}}`, "keep"},
		{"delete", "items/P-02", "", "アイテムがない：P-02"},
		{"merge", "mixes/M-01", `{"state":"mixed"}`, "press の mix"},
		{"set", "product/principles", `{"list":[{"id":"PR-01","name":"待たせない","short":"s","aim":"別の内容","at":1790000000001,"added":1790000000002}]}`, "press の principle"},
		{"set", "product/principles", `{"list":[]}`, "press の principle"},
		{"merge", "product/security", `{"list":[{"name":"go","version":"1","hit":true,"why":"w","url":"https://example.com/1","merge":1790000000005}]}`, "press の mend"},
	} {
		l.refuses(l.store(x.op, x.path, x.doc), x.want)
	}
	// What is Claude's to write is stored as before.
	for _, x := range []struct{ op, path, doc string }{
		{"merge", "goals/product", `{"conds":[{"name":"予約できる","items":["P-01","P-02"]}],"next":{"text":"次のゴール","at":1790000000005,"conds":[{"name":"返却できる","items":[]}]}}`},
		{"merge", "wishes/W-01", `{"done":true,"doneAt":1790000000005,"note":"n"}`},
		{"merge", "answers/P-01", `{"note":"確認中"}`},
		{"merge", "items/P-02", `{"rank":"先に必要なため"}`},
		{"merge", "product/security", `{"at":1790000000005,"list":[]}`},
	} {
		l.fine(l.store(x.op, x.path, x.doc))
	}
	l.fine(l.press(rules.Press{Do: "principle", ID: "PR-01", What: "end"}))
	l.fine(l.press(rules.Press{Do: "keep", ID: "P-02", Text: "通知は1つで足りるため"}))
	if s := l.status("P-02"); s != "取り下げ" {
		t.Error(s)
	}
}

// Where a plan is adopted, its conditions may become more, never fewer.
func TestAdoptedConditionsAreNotTakenAway(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-01")))
	l.refuses(l.store("set", "plans/P-01", l.plan("P-01", func(a []any) []any { return a[1:] })), "「予約の通知の条件1」")
	l.refuses(l.store("set", "plans/P-01", l.plan("P-01", func(a []any) []any { a[1] = condition("緩い条件"); return a })), "「予約の通知の条件2」")
	l.refuses(l.store("delete", "plans/P-01", ""), "press")
	l.fine(l.work("begin", "P-01"))
	l.fine(l.store("set", "plans/P-01", l.plan("P-01", func(a []any) []any { return append([]any{condition("追加した条件")}, a...) })))
	l.refuses(l.verify("P-01", l.result("P-01", "予約の通知の条件1", "予約の通知の条件2", "予約の通知の条件3")), "：追加した条件。")
	l.fine(l.verify("P-01", l.result("P-01")))
	if s := l.status("P-01"); s != "受け入れ" {
		t.Fatal(s)
	}
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "accept"}))
	l.refuses(l.store("set", "plans/P-01", l.plan("P-01", func(a []any) []any { return append(a, condition("後から")) })), "追加できません")
	// A new plan was asked for: what the person adopted does not come back with fewer conditions.
	l.fine(l.press(adopting("P-02")))
	l.fine(l.press(rules.Press{Do: "step", ID: "P-02", What: "redo", Text: "別の案"}))
	l.fine(l.store("set", "plans/P-02", l.plan("P-02", func(a []any) []any { return a[1:] })))
	l.refuses(l.press(rules.Press{Do: "step", ID: "P-02", What: "undone"}), "採用し直してください")
}

// The older of two items changes while the newer one stands: they are compared
// again before the older one is adopted, as it would be the other way round.
func TestWhatChangedIsComparedWithWhatStands(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-02")))
	l.fine(l.store("set", "plans/P-01", l.plan("P-01", func(a []any) []any { return append(a, condition("後から")) })))
	l.refuses(l.press(adopting("P-01")), "照合していません")
	l.compare()
	l.fine(l.press(adopting("P-01")))
}

// The same plan with one condition changed: only that one is verified again.
func TestOnlyTheChangedConditionIsVerifiedAgain(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-01")))
	l.fine(l.work("begin", "P-01"))
	l.fine(l.work("next", "P-01"))
	l.fine(l.work("next", "P-01"))
	l.fine(l.store("set", "runs/P-01", `{"list":[`+l.result("P-01")+`]}`))
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "reopen", Text: "条件を変える"}))
	// The first one goes and a new one comes in between, so that every place is another.
	l.fine(l.store("set", "plans/P-01", l.plan("P-01", func(a []any) []any { return []any{a[2], condition("変えた条件"), a[1]} })))
	l.refuses(l.press(adopting("P-02")), "照合していません") // P-02 was compared with what P-01 said before.
	l.compare()
	l.fine(l.press(adopting("P-01")))
	if st := l.page().rules.Sent["P-01"]; st.Since >= st.At || l.status("P-01") != "実装" {
		t.Fatalf("%+v", st)
	}
	l.refuses(l.work("finish", "P-01"), "条件があります：変えた条件。")
	l.fine(l.verify("P-01", l.result("P-01", "変えた条件")))
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "accept"}))
	// Another plan begins from nothing.
	l = newShelf(t)
	l.fine(l.press(adopting("P-01")))
	l.fine(l.work("begin", "P-01"))
	l.fine(l.store("set", "runs/P-01", `{"list":[`+l.result("P-01")+`]}`))
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "reopen"}))
	l.fine(l.press(rules.Press{Do: "adopt", ID: "P-01", Name: "メール"}))
	l.fine(l.work("begin", "P-01"))
	l.refuses(l.work("finish", "P-01"), "条件1、予約の通知の条件2、予約の通知の条件3")
}

func TestEverythingIsVerifiedAgainAfterItWasSentBack(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-01")))
	l.fine(l.work("begin", "P-01"))
	l.fine(l.verify("P-01", l.result("P-01")))
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "refuse", Text: "届かない"}))
	l.fine(l.work("begin", "P-01"))
	l.refuses(l.work("finish", "P-01"), "予約の通知の条件1、予約の通知の条件2、予約の通知の条件3")
	l.refuses(l.verify("P-01", l.result("P-01", "予約の通知の条件1")), "：予約の通知の条件2、予約の通知の条件3。")
	l.fine(l.verify("P-01", l.result("P-01")))
	// What went straight to the database is found at the next look.
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "refuse", Text: "届かない"}))
	l.data["answers"]["P-01"]["state"] = "check"
	if b := l.page().Listed().Broken; len(b) != 2 || !strings.Contains(b[0], "P-01：「受け入れ」の段階ですが") || !strings.Contains(b[1], "「予約の通知」の採用と受け入れの記録（answers/P-01）を、操作を使わずに直接変更した跡") {
		t.Fatal(b)
	}
}

// What waited for the person before results had a time to count from stays so.
func TestAResultHandedOverBeforeStays(t *testing.T) {
	l := newShelf(t)
	l.data["runs"]["P-01"] = stored(t, `{"list":[`+l.result("P-01")+`]}`)
	l.data["answers"]["P-01"] = stored(t, fmt.Sprintf(`{"answer":"一覧","at":%d,"state":"check","step":2}`, l.at+500))
	if s := l.status("P-01"); s != "受け入れ" || len(l.page().rules.Unsound()) > 0 {
		t.Fatal(s, l.page().rules.Unsound())
	}
	l.at += 1000
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "accept"}))
}

func TestAContradictionHoldsInBothDirections(t *testing.T) {
	for _, first := range []string{"P-01", "P-02"} {
		l := newShelf(t)
		l.data["items"]["P-02"]["against"] = []any{map[string]any{"id": "P-01", "plan": "一覧"}}
		second := map[string]string{"P-01": "P-02", "P-02": "P-01"}[first]
		l.fine(l.press(adopting(first)))
		l.refuses(l.press(adopting(second)), "矛盾しています")
		if c := l.page().List(second)[0].Clash["一覧"]; !slices.Equal(c, []string{first}) {
			t.Error(first, c)
		}
		p := adopting(second)
		p.Olds = []string{first}
		l.fine(l.press(p))
		if a, b := l.status(first), l.status(second); a != "無効" || b != "実装" {
			t.Error(a, b)
		}
		// Only one of them comes back.
		l.fine(l.press(rules.Press{Do: "restore", ID: first}))
		if a, b := l.status(first), l.status(second); a != "実装" || b != "採用" {
			t.Error(a, b)
		}
		l.fine(l.press(rules.Press{Do: "step", ID: first, What: "redo", Text: "別の案"}))
		l.fine(l.press(adopting(second)))
		l.refuses(l.press(rules.Press{Do: "step", ID: first, What: "undone"}), "矛盾する")
		// Claude does not make two adoptions contradict each other without the person.
		l.fine(l.press(adopting("P-03")))
		l.refuses(l.store("merge", "items/P-03", `{"against":[{"id":"`+second+`"}]}`), "両方とも有効")
	}
}

func TestTheOrderKeepsToTheForm(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(rules.Press{Do: "reorder", IDs: []string{"P-03", "P-01", "P-02"}, Moved: []string{"P-03"}}))
	l.fine(l.store("merge", "order/now", `{"ids":["P-03","P-02","P-01"]}`))
}

// However items are merged, adopted, verified and put back, each result stands
// for its own condition and nothing holds that may not.
func TestNothingBreaksInAnyOrder(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	pick := func(l ...string) string { return l[r.Intn(len(l))] }
	ids, done, kinds := []string{"P-01", "P-02", "P-03"}, 0, map[string]int{}
	for range 25 {
		l, path := newShelf(t), []string{}
		l.data["items"]["P-02"]["against"] = []any{map[string]any{"id": "P-01", "plan": "メール"}}
		l.data["items"]["P-03"]["against"] = []any{map[string]any{"id": "P-02", "plan": "一覧"}}
		l.data["items"]["P-02"]["over"] = []any{map[string]any{"by": "P-01", "kind": "in", "why": "w", "accept": []any{json.Number("1")}}}
		l.data["items"]["P-03"]["over"] = []any{map[string]any{"by": "P-01", "kind": "in", "why": "w", "accept": []any{json.Number("0")}}}
		s := l.page().rules
		l.data["mixes"]["M-01"] = stored(t, fmt.Sprintf(`{"ids":["P-02","P-03"],"kind":"same","into":"P-02","name":"n","shared":"s","why":"w","at":1790000000001,"marks":{"P-02":"%s","P-03":"%s"}}`, s.Mark("P-02"), s.Mark("P-03")))
		l.data["mixes"]["M-02"] = stored(t, fmt.Sprintf(`{"ids":["P-01","P-02"],"kind":"same","into":"P-01","name":"n","shared":"s","why":"w","at":1790000000001,"accept":{"P-02":[2]},"marks":{"P-01":"%s","P-02":"%s"}}`, s.Mark("P-01"), s.Mark("P-02")))
		l.data["events"] = map[string]backup.Doc{}
		for range 45 {
			id, why, op := pick(ids...), "", ""
			had := len(l.events())
			switch p := l.page().rules; r.Intn(9) {
			case 0, 1:
				n := pick("一覧", "メール")
				op, why = "adopt", l.press(rules.Press{Do: "adopt", ID: id, Name: n, Olds: p.Clash(id, n), Folds: p.Folds(id)})
			case 2:
				if op = pick("accept", "refuse", "redo", "undone", "reopen"); p.Sent[id] != nil && p.Sent[id].State == "check" {
					op = pick("accept", "refuse", "refuse", "redo")
				} else if p.Sent[id] != nil && p.Sent[id].State == "redo" {
					op = "undone"
				}
				why = l.press(rules.Press{Do: "step", ID: id, What: op, Text: "x"})
			case 3:
				op, why = "restore", l.press(rules.Press{Do: "restore", ID: id})
			case 4:
				op = pick("mix", "undo", "mix")
				why = l.press(rules.Press{Do: "mix", ID: pick("M-01", "M-02"), What: op})
			case 5:
				op, why = "begin", l.work("begin", id)
			case 6, 7:
				// What counts already is not checked again.
				if l.work("begin", id) != "" {
					continue
				}
				if op, why = "finish", l.work("finish", id); why != "" {
					why = l.verify(id, l.result(id))
				}
			case 8:
				op = "plan"
				why = l.store("set", "plans/"+id, l.plan(id, func(a []any) []any {
					a = append([]any{condition(fmt.Sprintf("%sの条件%d", id, l.at))}, a...)
					return slices.Delete(a, len(a)-1, len(a))
				}))
				l.compare()
			}
			if why != "" {
				continue
			}
			path = append(path, op+" "+id)
			done++
			kinds[op]++
			say := func(what string) { t.Fatalf("%s\n%s", what, strings.Join(path, " → ")) }
			now := l.page().rules
			if b := append(now.Unsound(), l.page().bypassed()...); len(b) > 0 {
				say(strings.Join(b, "\n"))
			}
			if len(l.events()) == had {
				say("イベントが増えない")
			}
			f := now.Facts(l.at)
			for _, x := range ids {
				e, list := l.data["items"][x], array(l.data["runs"][x], "list")
				for n, c := range l.accepts(x) {
					if k := f.Proof[x][n]; k >= 0 && field(list[k], "want") != c {
						say(x + "：別の条件の結果：" + c + "、" + field(list[k], "want"))
					} else if s := f.Items[x].Stage; k < 0 && (s == rules.Checking || s == rules.Finished) {
						say(x + "：結果のない条件：" + c)
					}
				}
				if into := field(object(e, "merged"), "into"); into != "" && !slices.Contains(now.Refs(into), x+"/c2") && field(object(e, "merged"), "kind") == "in" && len(now.Refs(x)) == 0 {
					say(x + "：条件がない")
				}
			}
		}
	}
	for _, k := range []string{"adopt", "accept", "refuse", "redo", "undone", "reopen", "restore", "mix", "undo", "begin", "finish", "plan"} {
		if kinds[k] == 0 {
			t.Error("never done: " + k)
		}
	}
	t.Log(done, kinds)
}

// Three items become one in two steps, and come apart again.
func TestConditionsSurviveTwoMerges(t *testing.T) {
	l := newShelf(t)
	s := l.page().rules
	l.data["mixes"]["M-01"] = stored(t, fmt.Sprintf(`{"ids":["P-02","P-03"],"kind":"same","into":"P-02","name":"n","shared":"s","why":"w","at":1790000000001,"accept":{"P-03":[0,2]},"marks":{"P-02":"%s","P-03":"%s"}}`, s.Mark("P-02"), s.Mark("P-03")))
	l.data["mixes"]["M-02"] = stored(t, fmt.Sprintf(`{"ids":["P-01","P-02"],"kind":"same","into":"P-01","name":"n","shared":"s","why":"w","at":1790000000001,"accept":{"P-02":[1]},"marks":{"P-01":"%s","P-02":"%s"}}`, s.Mark("P-01"), s.Mark("P-02")))
	l.fine(l.press(rules.Press{Do: "mix", ID: "M-01", What: "mix"}))
	l.fine(l.press(rules.Press{Do: "mix", ID: "M-02", What: "mix"}))
	all := []string{"予約の通知の条件1", "予約の通知の条件2", "予約の通知の条件3", "貸出期限の通知の条件2", "通知の一覧の条件1", "通知の一覧の条件3"}
	if got := l.accepts("P-01"); !slices.Equal(got, all) {
		t.Fatal(got)
	}
	l.fine(l.press(adopting("P-01")))
	l.fine(l.work("begin", "P-01"))
	l.fine(l.store("set", "runs/P-01", `{"list":[`+l.result("P-01")+`]}`))
	// An item in the middle goes its own way again: the rest keeps its results.
	l.fine(l.press(rules.Press{Do: "restore", ID: "P-02"}))
	if got := l.accepts("P-01"); !slices.Equal(got, all[:3]) {
		t.Fatal(got)
	}
	l.fine(l.work("finish", "P-01"))
	if got := l.accepts("P-02"); len(got) != 5 {
		t.Fatal(got)
	}
	l.fine(l.press(rules.Press{Do: "restore", ID: "P-03"}))
	if got := l.accepts("P-02"); len(got) != 3 {
		t.Fatal(got)
	}
}
