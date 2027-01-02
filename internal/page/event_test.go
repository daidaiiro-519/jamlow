package page

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// last is the event that an operation added to those of before.
func (l *shelf) last(had map[string]string) (id string, x rules.Event) {
	l.t.Helper()
	for k, s := range l.events() {
		if had[k] != "" {
			continue
		}
		if id != "" {
			l.t.Fatal("two events of one operation: ", id, k)
		}
		id = k
		if err := json.Unmarshal([]byte(s), &x); err != nil {
			l.t.Fatal(err)
		}
	}
	if id == "" {
		l.t.Fatal("no event")
	}
	return id, x
}

// Every operation of the person and of Claude leaves one event: what it was,
// when, by whom, and what it changed from what to what.
func TestEveryOperationLeavesOneEvent(t *testing.T) {
	type step struct{ name, kind, of string }
	built := func(l *shelf) {
		l.fine(l.press(adopting("P-01")))
		l.fine(l.work("begin", "P-01"))
		l.fine(l.verify("P-01", l.result("P-01")))
	}
	adopted := func(l *shelf) { l.fine(l.press(adopting("P-01"))) }
	near := func(l *shelf) {
		s := l.page().rules
		l.data["mixes"]["M-01"] = stored(t, fmt.Sprintf(`{"ids":["P-02","P-03"],"kind":"near","name":"n","shared":"s","why":"w","at":1790000000001,"marks":{"P-02":"%s","P-03":"%s"}}`, s.Mark("P-02"), s.Mark("P-03")))
	}
	mixed := func(l *shelf) { near(l); l.fine(l.press(rules.Press{Do: "mix", ID: "M-01", What: "mix"})) }
	own := func(l *shelf) {
		l.data["product"]["principles"] = stored(t, `{"list":[{"id":"PR-01","name":"待たせない","short":"s","aim":"a","at":1790000000001}]}`)
	}
	goal := func(l *shelf) {
		l.data["goals"]["product"]["next"] = stored(t, `{"text":"次のゴール","at":1790000000005,"conds":[{"name":"返却できる","items":[]}]}`)
	}
	issue := func(l *shelf) {
		l.data["wishes"]["W-09"] = stored(t, `{"said":"検索が遅い","name":"検索の速度","at":1790000000001,"issue":{"url":"https://github.com/example/library/issues/1","trouble":"待つ"}}`)
	}
	press := func(p rules.Press) func(*shelf) string { return func(l *shelf) string { return l.press(p) } }
	work := func(o rules.Operation) func(*shelf) string {
		return func(l *shelf) string {
			r, err := l.page().Work(o, nil, l.at)
			if err != nil {
				t.Fatal(err)
			}
			return l.takes(r)
		}
	}
	is := func(what string) rules.Press { return rules.Press{Do: "step", ID: "P-01", What: what, Text: "理由"} }
	for _, x := range []struct {
		step
		before func(*shelf)
		do     func(*shelf) string
	}{
		{step{"採用", "adopt", "P-01"}, nil, press(adopting("P-01"))},
		{step{"受け入れ", "accept", "P-01"}, built, press(is("accept"))},
		{step{"差し戻し", "refuse", "P-01"}, built, press(is("refuse"))},
		{step{"採用前に戻す", "reopen", "P-01"}, adopted, press(is("reopen"))},
		{step{"新しい案を依頼", "redo", "P-01"}, adopted, press(is("redo"))},
		{step{"新しい案の依頼を取り消し", "undone", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.press(is("redo"))) }, press(is("undone"))},
		{step{"採用理由を更新", "why", "P-01"}, adopted, press(is("why"))},
		{step{"取り下げ", "keep", "P-02"}, nil, press(rules.Press{Do: "keep", ID: "P-02", Text: "不要"})},
		{step{"まとめて検討", "mix", "P-02"}, near, press(rules.Press{Do: "mix", ID: "M-01", What: "mix"})},
		{step{"別々に検討", "apart", "P-02"}, near, press(rules.Press{Do: "mix", ID: "M-01", What: "apart"})},
		{step{"まとめた検討を取り消し", "unmix", "P-02"}, mixed, press(rules.Press{Do: "mix", ID: "M-01", What: "undo"})},
		{step{"採用", "adopt", "P-02"}, mixed, press(rules.Press{Do: "adoptMix", ID: "M-01", Picks: map[string]string{"P-02": "一覧", "P-03": "メール"}})},
		{step{"優先順位の変更", "reorder", ""}, nil, press(rules.Press{Do: "reorder", IDs: []string{"P-03", "P-01", "P-02"}, Moved: []string{"P-03"}})},
		{step{"整理の修正を依頼", "correct", "P-01"}, nil, press(rules.Press{Do: "correct", ID: "P-01", Text: "2つに分ける"})},
		{step{"要望の追加", "add", "W-09"}, issue, press(rules.Press{Do: "triage", ID: "W-09", What: "add"})},
		{step{"要望の見送り", "decline", "W-09"}, issue, press(rules.Press{Do: "triage", ID: "W-09", What: "decline"})},
		{step{"脆弱性の検査を開始", "guard", ""}, nil, press(rules.Press{Do: "guard"})},
		{step{"原則の追加", "principle-add", ""}, own, press(rules.Press{Do: "principle", ID: "PR-01", What: "add"})},
		{step{"原則の見送り", "principle-decline", ""}, own, press(rules.Press{Do: "principle", ID: "PR-01", What: "decline"})},
		{step{"ゴールの採用", "goal-adopt", "product"}, goal, press(rules.Press{Do: "goal", ID: "product", What: "adopt"})},
		{step{"実装を依頼", "resume", "P-01"}, adopted, press(rules.Press{Do: "resume", ID: "P-01", Text: "実装"})},
		{step{"設計を開始", "begin", "P-01"}, adopted, work(rules.Operation{Do: "begin", ID: "P-01"})},
		{step{"実装を開始", "next", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.work("begin", "P-01")) }, work(rules.Operation{Do: "next", ID: "P-01"})},
		{step{"操作を依頼：画面で確認する", "wait", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.work("begin", "P-01")) }, work(rules.Operation{Do: "wait", ID: "P-01", Text: "画面で確認する"})},
		{step{"GitHubの検査待ち", "wait", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.work("begin", "P-01")) }, work(rules.Operation{Do: "wait", ID: "P-01", Text: "GitHubの検査", Minutes: 15})},
		{step{"受け入れを依頼", "finish", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.work("begin", "P-01")) }, func(l *shelf) string { return l.verify("P-01", l.result("P-01")) }},
		{step{"検証結果を保存", "store", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.work("begin", "P-01")) }, func(l *shelf) string { return l.store("set", "runs/P-01", `{"list":[`+l.result("P-01")+`]}`) }},
		{step{"条件「予約の通知の条件2」の検証に失敗", "store", "P-01"}, func(l *shelf) { adopted(l); l.fine(l.work("begin", "P-01")) }, func(l *shelf) string {
			return l.store("set", "runs/P-01", `{"list":[`+strings.Replace(l.result("P-01"), `"got":"予約の通知の条件2"`, `"got":"届かない"`, 1)+`]}`)
		}},
		{step{"アイテムを更新", "store", "P-02"}, nil, func(l *shelf) string { return l.store("merge", "items/P-02", `{"rank":"先に必要なため"}`) }},
		{step{"アイテムを追加", "propose", "P-04"}, nil, func(l *shelf) string {
			r, err := l.page().Propose(Proposal{Title: "返却の記録", Kind: "product", Trouble: "忘れる", Rank: "r"}, l.at)
			if err != nil {
				t.Fatal(err)
			}
			return l.takes(r)
		}},
		{step{"重複と矛盾を照合", "compare", "P-04"}, func(l *shelf) {
			l.data["items"]["P-04"] = stored(t, strings.ReplaceAll(fmt.Sprintf(`{"title":"返却の記録","kind":"product","trouble":"x","rank":"r","at":%d}`, l.at), "x", "忘れる"))
			l.data["plans"]["P-04"] = stored(t, strings.ReplaceAll(l.plan("P-01", func(a []any) []any { return a }), "予約の通知", "返却の記録"))
		}, func(l *shelf) string {
			r, err := l.page().Compared("P-04", []string{"P-01", "P-02", "P-03"}, l.at)
			if err != nil {
				t.Fatal(err)
			}
			return l.takes(r)
		}},
	} {
		t.Run(x.name, func(t *testing.T) {
			l := newShelf(t)
			l.t = t
			if x.before != nil {
				x.before(l)
			}
			had, at := l.events(), l.at
			l.fine(x.do(l))
			_, e := l.last(had)
			claude := x.kind == "store" || x.kind == "propose" || x.kind == "compare" || slices.Contains([]string{"begin", "next", "wait", "finish"}, x.kind)
			if e.Kind != x.kind || e.Of != x.of || e.At != at || (e.By == rules.Claude) != claude || (e.Via == "chat") == claude || e.Mark == "" {
				t.Fatalf("%+v", e)
			}
			if len(e.Changes) == 0 || !slices.ContainsFunc(e.Changes, func(c rules.Changed) bool {
				return slices.ContainsFunc(c.Fields, func(f rules.Field) bool { return fmt.Sprint(f.Was) != fmt.Sprint(f.Now) })
			}) {
				t.Fatalf("nothing before and after: %+v", e.Changes)
			}
			if x.of != "" {
				if h := l.page().rules.History(x.of); strings.HasPrefix(x.of, "P-") && (len(h) == 0 || h[len(h)-1].Name != x.name) {
					t.Fatalf("%+v", h)
				}
			}
			if b := l.page().bypassed(); len(b) > 0 {
				t.Fatal(b)
			}
		})
	}
}

// The time of the next word is no operation of its own, no more than the word itself.
func TestALongOperationLeavesNoEvent(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-01")))
	l.fine(l.work("begin", "P-01"))
	had := len(l.events())
	r, err := l.page().Work(rules.Operation{Do: "beat", ID: "P-01", Minutes: 20}, nil, l.at)
	if err != nil {
		t.Fatal(err)
	}
	l.fine(l.takes(r))
	if now := len(l.events()); now != had || l.data["doing"]["P-01"]["until"] == nil {
		t.Fatal(had, now, l.data["doing"]["P-01"])
	}
}

// What is decided for two items by one press stands in the history of both.
func TestOneOperationIsToldToEveryItemItDecides(t *testing.T) {
	l := newShelf(t)
	l.data["items"]["P-02"]["against"] = []any{map[string]any{"id": "P-01", "plan": "一覧"}}
	l.fine(l.press(adopting("P-01")))
	p := adopting("P-02")
	p.Olds = []string{"P-01"}
	l.fine(l.press(p))
	h := l.page().rules.History("P-01")
	if x := h[len(h)-1]; x.Kind != rules.Voided || x.Said != "「貸出期限の通知」の採用により無効" {
		t.Fatalf("%+v", h)
	}
}

func TestAnEventIsNeverChangedByClaude(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-01")))
	for _, op := range []string{"merge", "set"} {
		l.refuses(l.store(op, "events/P-01", `{"list":{}}`), "events")
	}
	l.refuses(l.store("delete", "events/P-01", ""), "events")
}

// The status and how often an item was sent back come from the kinds. Other
// words, in the events and in what is shown, change neither.
func TestTheWordsDecideNothing(t *testing.T) {
	l := newShelf(t)
	l.fine(l.press(adopting("P-01")))
	l.fine(l.work("begin", "P-01"))
	l.fine(l.verify("P-01", l.result("P-01")))
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "refuse", Text: "遅い"}))
	status, back := l.status("P-01"), len(l.page().rules.Returns("P-01"))
	for _, x := range object(l.data["events"]["P-01"], "list") {
		x.(map[string]any)["said"], x.(map[string]any)["reason"] = "別の文", "差し戻し"
	}
	if s, n := l.status("P-01"), len(l.page().rules.Returns("P-01")); s != status || n != back || n != 1 {
		t.Fatal(s, n, status, back)
	}
}

// What is changed in the database without an operation is named at the next look.
func TestAChangeWithoutAnEventIsFound(t *testing.T) {
	begin := func() *shelf {
		l := newShelf(t)
		l.fine(l.press(adopting("P-01")))
		l.fine(l.work("begin", "P-01"))
		return l
	}
	for _, x := range []struct {
		name, want string
		do         func(*shelf)
	}{
		{"ステータス", "「予約の通知」の採用と受け入れの記録", func(l *shelf) { l.data["answers"]["P-01"]["state"] = "done" }},
		{"削除", "「予約の通知」の採用と受け入れの記録", func(l *shelf) { delete(l.data["answers"], "P-01") }},
		{"イベント", "「予約の通知」のイベント", func(l *shelf) {
			for _, x := range object(l.data["events"]["P-01"], "list") {
				x.(map[string]any)["reason"] = "別の理由"
			}
		}},
		{"アイテム", "「貸出期限の通知」のアイテムの内容", func(l *shelf) { l.data["items"]["P-02"]["trouble"] = "別の課題" }},
	} {
		l := begin()
		if b := l.page().Listed().Broken; len(b) > 0 {
			t.Fatal(b)
		}
		x.do(l)
		if b := strings.Join(l.page().bypassed(), "\n"); !strings.Contains(b, x.want) {
			t.Errorf("%s: %q", x.name, b)
		}
	}
	// Looking at something, the lines of the six and the usage are no operations.
	l := begin()
	l.data["answers"]["P-01"]["seen"] = json.Number("1790000000005")
	l.data["items"]["P-01"]["usage"] = map[string]any{"used": json.Number("5")}
	l.data["items"]["P-01"]["lines"] = []any{}
	if b := l.page().bypassed(); len(b) > 0 {
		t.Fatal(b)
	}
	// Once the person has said that it is right, store takes it over.
	l.data["items"]["P-02"]["rank"] = "別の理由"
	l.fine(l.store("merge", "items/P-02", `{"rank":"別の理由"}`))
	if b := l.page().bypassed(); len(b) > 0 {
		t.Fatal(b)
	}
}

// Opening the notice of a goal only keeps when that was. What the goal says is
// still found when it was changed directly.
func TestOpeningTheNoticeOfAGoalIsNoChange(t *testing.T) {
	l := newShelf(t)
	l.fine(l.store("merge", "goals/product", `{"next":{"text":"予約を、電話なしで終えられる状態にする。","why":"電話の時間に限りがある","at":1790000000001,"conds":[{"name":"予約を、画面だけで終えられる","items":[]}]}}`))
	l.data["goals"]["product"]["seen"] = json.Number("1790000000005")
	if b := l.page().bypassed(); len(b) > 0 {
		t.Fatal(b)
	}
	l.data["goals"]["product"]["next"].(map[string]any)["text"] = "別のゴール"
	if b := strings.Join(l.page().bypassed(), "\n"); !strings.Contains(b, "プロダクトゴール（goals/product）を、操作を使わずに直接変更した跡") {
		t.Fatal(b)
	}
	// An event of 0.63.1 or before has the time somebody looked in its mark.
	goal := rules.Doc{"text": "予約を、電話なしで終えられる状態にする。", "seen": json.Number("1790000000005")}
	whole := rules.MarkOf("plans/x", goal)
	before := map[string]*rules.Events{"product": {List: map[string]rules.Event{"1": {At: 1, Changes: []rules.Changed{{Path: "goals/product", To: whole}}}}}}
	all := func(string) bool { return true }
	if b := rules.Bypassed(before, map[string]rules.Doc{"goals/product": goal}, all); len(b) > 0 {
		t.Fatal(b)
	}
}

// A page that was used before there were events keeps its whole history: read
// as it is, moved on its own with the first operation, or all at once.
func TestTheHistoryOfBeforeStays(t *testing.T) {
	log := `"log":[{"at":1790000000001,"said":"予約の通知を一覧にする","reason":"見やすい"},{"at":1790000000002,"said":"差し戻し","reason":"遅い"},{"at":1790000000003,"said":"採用理由を更新","reason":"早い"},{"at":1790000000004,"said":"採用前に戻す"},{"at":1790000000005,"said":"予約の通知をメールで送る","reason":""}]`
	begin := func() *shelf {
		l := newShelf(t)
		l.data["events"] = map[string]backup.Doc{}
		l.data["answers"]["P-01"] = stored(t, `{"answer":"メール","at":1790000000005,"since":1790000000005,"state":"working","step":0,`+log+`}`)
		l.data["answers"]["P-02"] = stored(t, `{"answer":"一覧","at":1790000000006,"state":"working","step":0,"reason":"1件だけ"}`)
		return l
	}
	told := func(l *shelf, id string) string {
		s := []string{}
		for _, m := range l.page().rules.History(id) {
			if m.At < 1798000000000 {
				s = append(s, fmt.Sprint(m.At, m.Kind, m.Said, m.Reason))
			}
		}
		return strings.Join(s, "\n")
	}
	l := begin()
	first, second := told(l, "P-01"), told(l, "P-02")
	if want := "1790000000001adopt予約の通知を一覧にする見やすい\n1790000000002refuse遅い\n1790000000003why早い\n1790000000004reopen\n1790000000005adopt予約の通知をメールで送る"; first != want || second != "1790000000006adopt貸出期限の通知を一覧にする1件だけ" {
		t.Fatal(first, second)
	}
	if l.page().Listed().Move == "" {
		t.Fatal("the move is not asked for")
	}
	l.fine(l.press(rules.Press{Do: "step", ID: "P-01", What: "reopen"}))
	if s := told(l, "P-01"); s != first || len(object(l.data["events"]["P-01"], "list")) != 6 {
		t.Fatal(s)
	}
	l = begin()
	m, err := l.page().Move(t.TempDir(), l.at)
	if err != nil || !strings.Contains(m.Text, "6件") {
		t.Fatal(m.Text, err)
	}
	for _, call := range m.Calls {
		for _, w := range call {
			c, id, _ := strings.Cut(w.Path, "/")
			b, err := os.ReadFile(w.File)
			if err != nil {
				t.Fatal(err)
			}
			l.data[c][id] = stored(t, string(b))
		}
	}
	if s, n := told(l, "P-01"), told(l, "P-02"); s != first || n != second || l.page().Listed().Move != "" {
		t.Fatal(s, n)
	}
	l.data["plans"]["P-03"]["trouble"] = "別の課題"
	if b := l.page().bypassed(); len(b) != 1 || !strings.Contains(b[0], "「通知の一覧」の案") {
		t.Fatal(b)
	}
}

// The page writes one document at a time. Wherever that stops, the page that is
// opened next finds what is left: the state and the event are the same as if it
// had not stopped, and there is one event only.
func TestAnOperationThatStoppedHalfwayIsFinished(t *testing.T) {
	type docs map[string]rules.Doc
	full := func(d docs) string { b, _ := json.Marshal(d); return string(b) }
	take := func(d docs, w rules.Write) docs {
		n := maps.Clone(d)
		b, err := json.Marshal(w.Data)
		if err != nil {
			t.Fatal(err)
		}
		switch x := stored(t, string(b)); {
		case w.Op == "delete":
			delete(n, w.Path)
		case w.Op == "set":
			n[w.Path] = rules.Doc(x)
		default:
			n[w.Path] = rules.Doc(merged(backup.Doc(n[w.Path]), x))
		}
		return n
	}
	for name, x := range map[string]struct {
		before func(*shelf)
		p      rules.Press
	}{
		"採用": {nil, adopting("P-01")},
		"矛盾する採用の変更": {func(l *shelf) {
			l.data["items"]["P-02"]["against"] = []any{map[string]any{"id": "P-01", "plan": "一覧"}}
			l.fine(l.press(adopting("P-01")))
		}, rules.Press{Do: "adopt", ID: "P-02", Name: "一覧", Olds: []string{"P-01"}}},
		"今までの履歴の移動": {func(l *shelf) {
			l.data["answers"]["P-01"] = stored(t, `{"answer":"メール","at":1790000000001,"since":1790000000001,"state":"working","step":0,"log":[{"at":1790000000001,"said":"予約の通知をメールで送る"}]}`)
		}, rules.Press{Do: "step", ID: "P-01", What: "reopen"}},
		"受け入れ": {func(l *shelf) {
			l.fine(l.press(adopting("P-01")))
			l.fine(l.work("begin", "P-01"))
			l.fine(l.verify("P-01", l.result("P-01")))
		}, rules.Press{Do: "step", ID: "P-01", What: "accept"}},
	} {
		l := newShelf(t)
		if x.before != nil {
			x.before(l)
		}
		p := l.page()
		x.p.T, x.p.Via = l.at, "page"
		c := p.rules.Do(x.p)
		if c.Refused != "" {
			t.Fatal(name, c.Refused)
		}
		start := docs(p.documents())
		writes, err := rules.Kept(*c.Event, c.Text, c.Writes, start, true, nil)
		if err != nil {
			t.Fatal(err)
		}
		whole := start
		for _, w := range writes {
			whole = take(whole, w)
		}
		for stop := 1; stop <= len(writes); stop++ {
			now := start
			for _, w := range writes[:stop] {
				now = take(now, w)
			}
			for range 2 {
				for path, d := range now {
					of, is := strings.CutPrefix(path, "events/")
					if !is || d["pending"] == nil {
						continue
					}
					var n rules.Pending
					b, _ := json.Marshal(d["pending"])
					if err := json.Unmarshal(b, &n); err != nil {
						t.Fatal(err)
					}
					if n.Text != c.Text {
						t.Error(name, "what Claude is to be told is lost")
					}
					for _, w := range rules.Unfinished(of, n, now) {
						now = take(now, w)
					}
				}
			}
			if full(now) != full(whole) {
				t.Errorf("%s, stopped after %d of %d:\n%s\n%s", name, stop, len(writes), full(now), full(whole))
			}
		}
	}
}

// What the event says nothing of is still a part of the operation: it is
// finished too, but never over what somebody changed since.
func TestWhatTheEventLeavesOutIsFinishedToo(t *testing.T) {
	was := map[string]rules.Doc{
		"items/P-01":   {"title": "貸出", "seen": 1.0},
		"items/P-02":   {"title": "予約"},
		"product/seen": {"at": 1.0},
	}
	writes := []rules.Write{
		{Op: "update", Path: "items/P-02", Data: rules.Doc{"title": "予約の一覧"}},
		{Op: "update", Path: "items/P-01", Data: rules.Doc{"seen": 2.0}},
		{Op: "set", Path: "product/seen", Data: rules.Doc{"at": 2.0}},
	}
	kept, err := rules.Kept(rules.Event{At: 5, Kind: "wish", By: "person", Of: "P-02"}, "", writes, was, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	var note struct{ Pending rules.Pending }
	b, _ := json.Marshal(kept[0].Data)
	if err := json.Unmarshal(b, &note); err != nil {
		t.Fatal(err)
	}
	left := func(now map[string]rules.Doc) (l []string) {
		for _, w := range rules.Unfinished("P-02", note.Pending, now) {
			l = append(l, w.Path)
		}
		return l
	}
	if l := left(was); !slices.Equal(l, []string{"items/P-02", "items/P-01", "product/seen", "events/P-02"}) {
		t.Error("lost: ", l)
	}
	gone := maps.Clone(was)
	delete(gone, "items/P-01")
	if l := left(gone); slices.Contains(l, "items/P-01") {
		t.Error("a document that was deleted since is written")
	}
}

// The work that an adoption makes comes with it, but never back after the item went on without it.
func TestAnEndedWorkDoesNotComeBack(t *testing.T) {
	was := map[string]rules.Doc{"answers/P-01": {"answer": "一覧", "state": "open", "at": 1.0}}
	writes := []rules.Write{
		{Op: "set", Path: "answers/P-01", Data: rules.Doc{"answer": "一覧", "state": "working", "at": 5.0}},
		{Op: "set", Path: "doing/P-01", Data: rules.Doc{"steps": []string{"実装"}, "step": 0, "at": 5.0, "beat": 5.0}},
	}
	kept, err := rules.Kept(rules.Event{At: 5, Kind: "adopt", By: "person", Of: "P-01"}, "", writes, was, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	var note struct{ Pending rules.Pending }
	b, _ := json.Marshal(kept[0].Data)
	if err := json.Unmarshal(b, &note); err != nil {
		t.Fatal(err)
	}
	for state, want := range map[string]bool{"working": true, "check": false, "done": false} {
		now := map[string]rules.Doc{"answers/P-01": {"answer": "一覧", "state": state, "at": 5.0}}
		if state == "done" {
			now["answers/P-01"]["doneAt"] = 9.0
		}
		got := slices.ContainsFunc(rules.Unfinished("P-01", note.Pending, now), func(w rules.Write) bool { return w.Path == "doing/P-01" })
		if got != want {
			t.Errorf("%s: %v", state, got)
		}
	}
}

// What an older version stored gets the work it told only by a number, once.
func TestTheWorkOfAnOlderVersionIsMovedOnce(t *testing.T) {
	said := func(id, more string) string {
		return fmt.Sprintf(`{"id":"%s","version":2,"data":{"answer":"一覧","at":%d,"state":"working"%s}}`+"\n", id, t0, more)
	}
	d := map[string]string{
		"items":   one("P-90", "検索", "") + one("P-91", "通知", "") + found("H-10", "分割", fmt.Sprintf(`,"since":%d`, t0+2)) + one("P-92", "印刷", ""),
		"plans":   planned("P-90", "P-91", "H-10", "P-92"),
		"answers": said("P-90", `,"step":0`) + said("P-91", `,"step":1`) + said("H-10", `,"step":1`) + said("P-92", `,"step":2`),
		"doing":   fmt.Sprintf(`{"id":"P-92","version":1,"data":{"steps":["検証"],"step":0,"at":%d,"beat":%d}}`, t0+1, t0+1),
		"events":  `{"id":"P-90","version":1,"data":{"list":{}}}`,
	}
	p := read(t, d)
	if l := p.Listed(); !strings.Contains(l.Move, "3件に、作業の状況がありません") {
		t.Error(l.Move)
	}
	m, err := p.Move(t.TempDir(), t0+5)
	if err != nil || len(m.Calls) != 1 || len(m.Calls[0]) != 3 {
		t.Fatalf("%+v %v", m, err)
	}
	writes := []Write{}
	for _, f := range m.Calls[0] {
		b, err := os.ReadFile(f.File)
		if err != nil {
			t.Fatal(err)
		}
		writes = append(writes, Write{Op: "set", Path: f.Path, Data: stored(t, string(b))})
	}
	n, err := p.with(writes)
	if err != nil {
		t.Fatal(err)
	}
	if left := n.Listed().Move; left != "" {
		t.Error(left)
	}
	for id, want := range map[string]string{
		"P-90": "実装 待機中：これから実装を開始", "P-91": "実装 作業中", "P-92": "実装 作業中", "H-10": "実装 待機中：5件の完了後に効果を確認（あと5件）",
	} {
		if x := n.rules.Situation(id, t0+5); x.Status+" "+x.Says() != want {
			t.Errorf("%s: %s %s", id, x.Status, x.Says())
		}
	}
	if len(n.bad) > 0 {
		t.Error(n.bad)
	}
}
