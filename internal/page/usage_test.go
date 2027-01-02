package page

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/waste"
)

const t0 = int64(1798425600000)

func one(id, title, more string) string {
	return fmt.Sprintf(`{"id":"%s","version":4,"data":{"title":"%s","kind":"product","trouble":"a","rank":"r","at":%d%s}}`+"\n", id, title, t0, more)
}
func planned(ids ...string) (s string) {
	for _, id := range ids {
		s += strings.ReplaceAll(plan, "P-90", id) + "\n"
	}
	return s
}
func adopted(id, state, more string) string {
	return fmt.Sprintf(`{"id":"%s","version":2,"data":{"answer":"一覧","at":%d,"state":"%s","step":1%s}}`+"\n", id, t0, state, more)
}

// logs is the folder where Claude Code keeps what every answer used.
func logs(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "here")
	dir := filepath.Join(home, "projects", "-app")
	if err := os.MkdirAll(filepath.Join(dir, "here", "subagents"), 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}
func answered(id string, at, in, out int64) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":"%s","message":{"id":"%s","usage":{"input_tokens":%d,"output_tokens":%d,"cache_creation_input_tokens":0,"cache_read_input_tokens":1000}}}`+"\n", time.UnixMilli(at).UTC().Format(time.RFC3339Nano), id, in, out)
}
func lay(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestWhatTheWorkUsedIsMeasured(t *testing.T) {
	dir := logs(t)
	// Before the work, one answer on two lines, and one of a subagent.
	lay(t, filepath.Join(dir, "here.jsonl"), answered("a", t0-1, 5, 5)+answered("b", t0+1, 10, 1)+answered("b", t0+1, 10, 90)+"not json \"usage\"\n")
	lay(t, filepath.Join(dir, "here", "subagents", "agent-1.jsonl"), answered("c", t0+2, 100, 100))
	// Another conversation counts only where it worked on the same item.
	lay(t, filepath.Join(dir, "other.jsonl"), answered("d", t0+3, 7000, 0))
	lay(t, filepath.Join(dir, "same.jsonl"), `{"text":"doing/P-90"}`+"\n"+answered("e", t0+3, 0, 700))
	if n, again := measured("P-90", t0); n != 1100+1200+1700 || again != 3000 {
		t.Error(n, again)
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "none")
	if n, _ := measured("P-90", t0); n != 0 {
		t.Error(n)
	}
}

func TestAMissingTotalIsLookedUpLater(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LocalAppData", t.TempDir())
	t.Setenv("CLAUDE_CODE_SESSION_ID", "cloud")
	event := `{"hook_event_name":"PostToolUse","session_id":"cloud","tool_name":"Bash","tool_input":{"command":"ls"},"tool_response":{"stdout":"a"}}`
	if err := waste.Record(strings.NewReader(event), time.UnixMilli(t0+1)); err != nil {
		t.Fatal(err)
	}
	p := read(t, map[string]string{"items": one("P-90", "検索", ""), "plans": planned("P-90"), "answers": adopted("P-90", "working", "")})
	give := func(more ...Change) Result {
		t.Helper()
		r, err := p.Store(append([]Change{
			{Op: "set", Path: "runs/P-90", Data: said(t, `{"list":[`+done+`]}`)},
			{Op: "merge", Path: "answers/P-90", Data: backup.Doc{"state": "check"}},
		}, more...), now0)
		if err != nil || r.Refused != "" {
			t.Fatalf("%v %+v", err, r)
		}
		return r
	}
	if r := give(); !strings.Contains(r.Text, "get_session") {
		t.Errorf("%+v", r)
	}
	if r := give(Change{Op: "merge", Path: "items/P-90", Data: backup.Doc{"usage": map[string]any{"used": 1500000.0}}}); strings.Contains(r.Text, "get_session") {
		t.Errorf("%+v", r)
	}
}

const done = `{"accept":0,"label":"操作","act":"開く","want":"s","got":"s","at":1798425600009,"by":"確認","blind":{"none":"文言だけの変更"}}`

func TestAnItemIsHandedOverWithWhatItUsedAndWhatStayedAsItIs(t *testing.T) {
	dir := logs(t)
	lay(t, filepath.Join(dir, "here.jsonl"), answered("b", t0+1, 3000000, 0))
	base := map[string]string{
		"items":   one("P-90", "検索", `,"scope":{"change":["検索欄"],"keep":["貸出の画面"]},"usage":{"from":["P-91"]}`) + one("P-91", "通知", `,"usage":{"used":4000000,"with":["P-92"]}`) + one("P-92", "印刷", ""),
		"plans":   planned("P-90", "P-91", "P-92"),
		"answers": adopted("P-90", "working", "") + adopted("P-91", "done", "") + adopted("P-92", "working", ""),
		"doing":   fmt.Sprintf(`{"id":"P-90","version":1,"data":{"steps":["実装"],"step":0,"at":%d,"beat":%d}}`, t0, t0),
	}
	p := read(t, base)
	if u := p.List("P-90")[0].Usage; u == nil || u.Estimate != 2000000 || u.Items != 1 || u.SoFar != 3001000 {
		t.Errorf("%+v", u)
	}
	if u := p.List()[1].Usage; u == nil || u.Used != 2000000 {
		t.Errorf("%+v", u)
	}
	give := func(inside string, more ...Change) Result {
		t.Helper()
		r, err := p.Store(append([]Change{
			{Op: "set", Path: "runs/P-90", Data: said(t, `{"list":[`+done+`]`+inside+`}`)},
			{Op: "merge", Path: "answers/P-90", Data: backup.Doc{"state": "check"}},
		}, more...), now0)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := give(""); !strings.Contains(r.Refused, "変更しない範囲の「貸出の画面」") || !strings.Contains(r.Refused, "実績（約300万トークン）が見込み（約200万トークン）を超えている") {
		t.Errorf("%+v", r)
	}
	kept := `,"inside":{"parts":["page"],"how":[{"name":"a"}],"tech":[],"made":[{"name":"a","art":1}],"keeps":[{"name":"貸出の画面","note":"変更の前後の画像を比べ、差がない"}]}`
	r := give(kept, Change{Op: "merge", Path: "items/P-90", Data: backup.Doc{"usage": map[string]any{"why": "条件の追加"}}})
	if r.Refused != "" || len(stateOf(r.Writes)) != 4 || r.Writes[3].Op != "delete" || r.Writes[3].Path != "doing/P-90" {
		t.Fatalf("%+v", r)
	}
	if u := r.Writes[2].Data.(backup.Doc)["usage"].(map[string]any); r.Writes[2].Path != "items/P-90" || u["used"] != int64(3001000) || u["why"] != "条件の追加" {
		t.Errorf("%+v", r.Writes[2])
	}
	// Without a log nothing is guessed: the item says that nothing was measured.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	if r = give(kept); r.Refused != "" || len(stateOf(r.Writes)) != 4 || fmt.Sprint(r.Writes[3].Data) != "map[usage:map[time:map[]]]" {
		t.Errorf("%+v", r)
	}
	// What Claude read elsewhere is kept as it is.
	r = give(kept, Change{Op: "merge", Path: "items/P-90", Data: backup.Doc{"usage": map[string]any{"used": 1500000.0}}})
	if r.Refused != "" || r.Writes[2].Data.(backup.Doc)["usage"].(map[string]any)["used"] != 1500000.0 {
		t.Errorf("%+v", r)
	}
}

func TestAnImprovementIsCountedWhenItComesIntoUse(t *testing.T) {
	dir := logs(t)
	lay(t, filepath.Join(dir, "here.jsonl"), answered("b", t0+1, 3000000, 0))
	d := map[string]string{"items": found("H-10", "分割", ""), "plans": planned("H-10"), "answers": adopted("H-10", "working", "")}
	r, err := read(t, d).Store([]Change{{Op: "merge", Path: "items/H-10", Data: backup.Doc{"improve": map[string]any{"since": float64(t0 + 2)}}}}, now0)
	if err != nil || r.Refused != "" || object(r.Writes[0].Data.(backup.Doc), "usage")["used"] != int64(3001000) {
		t.Fatalf("%v %+v", err, r)
	}
	// What the conversation does until the effect can be told belongs to other items.
	d["items"] = strings.Replace(found("H-10", "分割", fmt.Sprintf(`,"since":%d`, t0+2)), `"improve"`, `"usage":{"used":3001000},"improve"`, 1)
	lay(t, filepath.Join(dir, "here.jsonl"), answered("b", t0+1, 3000000, 0)+answered("c", t0+3, 9000000, 0))
	p := read(t, d)
	if u := p.List("H-10")[0].Usage; u == nil || u.SoFar != 3001000 {
		t.Errorf("%+v", u)
	}
	r, err = p.Store([]Change{{Op: "set", Path: "runs/H-10", Data: said(t, `{"list":[`+done+`]}`)}, {Op: "merge", Path: "answers/H-10", Data: backup.Doc{"state": "check"}}}, now0)
	if err != nil || r.Refused != "" || len(stateOf(r.Writes)) != 2 {
		t.Errorf("%v %+v", err, r)
	}
}

func TestWorkThatNoLongerMovesIsNamed(t *testing.T) {
	at := func(id string, beat int64, more string) string {
		return fmt.Sprintf(`{"id":"%s","version":1,"data":{"steps":["設計","実装"],"step":1,"at":%d,"beat":%d%s}}`+"\n", id, t0, t0+beat*60000, more)
	}
	p := read(t, map[string]string{
		"items":   one("P-90", "検索", fmt.Sprintf(`,"asked":%d`, t0+20*60000)) + one("P-91", "通知", "") + one("P-92", "印刷", "") + one("P-93", "集計", "") + one("P-94", "地図", "") + one("P-95", "予約", fmt.Sprintf(`,"usage":{"over":{"to":9,"why":"w","at":%d}}`, t0)) + one("P-96", "返却", fmt.Sprintf(`,"asked":%d`, t0+20*60000)),
		"plans":   planned("P-90", "P-91", "P-92", "P-93", "P-94", "P-95", "P-96"),
		"answers": adopted("P-90", "working", "") + adopted("P-91", "working", "") + adopted("P-92", "working", "") + adopted("P-93", "working", "") + adopted("P-94", "working", `,"note":"検証環境で確認できます"`) + adopted("P-95", "working", "") + adopted("P-96", "working", ""),
		"doing":   at("P-90", 6, "") + at("P-91", 25, "") + at("P-92", 1, fmt.Sprintf(`,"wait":{"text":"カードで選択してください。","at":%d}`, t0+18*60000)) + at("P-95", 29, "") + at("P-96", 9, fmt.Sprintf(`,"wait":{"text":"サインインしてください。","at":%d}`, t0+10*60000)),
	})
	got := ""
	for _, s := range p.Stopped(t0 + 30*60000) {
		got += fmt.Sprintf("%s %s %d %s %v\n", s.ID, s.Stage, s.Minutes, s.Wait, s.Asked)
	}
	if want := "P-90 実装 24  true\nP-92 実装 12 カードで選択してください。 false\nP-93 実装 30  false\nP-94 実装 30  false\nP-95 実装 30 使用量が見込みを超えます。続行する場合は、ボタンを押してください。 false\nP-96 実装 21  true\n"; got != want {
		t.Errorf("%s", got)
	}
}

// What waits for something other than the person is no stop until its time has
// passed, and accepted work that is still to be merged is watched as well.
func TestWorkWithATimeIsNotNamedBeforeIt(t *testing.T) {
	at := func(id, steps, more string) string {
		return fmt.Sprintf(`{"id":"%s","version":1,"data":{"steps":["%s"],"step":0,"at":%d,"beat":%d%s}}`+"\n", id, steps, t0, t0, more)
	}
	until := func(minutes int64) int64 { return t0 + minutes*60000 }
	p := read(t, map[string]string{
		"items":   one("P-90", "検索", "") + one("P-91", "通知", "") + one("P-92", "印刷", "") + one("P-93", "集計", ""),
		"plans":   planned("P-90", "P-91", "P-92", "P-93"),
		"answers": adopted("P-90", "working", "") + adopted("P-91", "working", "") + adopted("P-92", "done", "") + adopted("P-93", "done", fmt.Sprintf(`,"doneAt":%d`, t0)),
		// The last was left from just before the acceptance.
		"doing": at("P-93", "検証", "") + at("P-90", "実装", fmt.Sprintf(`,"wait":{"text":"GitHubの検査","at":%d,"until":%d}`, t0, until(20))) + at("P-91", "検証", fmt.Sprintf(`,"until":%d`, until(25))) + at("P-92", "マージ", fmt.Sprintf(`,"wait":{"text":"前のマージ","at":%d,"until":%d}`, t0, until(15))),
	})
	for minutes, want := range map[int64]string{25: "", 26: "P-92 ", 31: "P-90 P-92 ", 36: "P-90 P-91 P-92 "} {
		got := ""
		for _, s := range p.Stopped(until(minutes)) {
			if got += s.ID + " "; s.Wait != "" || s.Minutes < 10 {
				t.Errorf("%+v", s)
			}
		}
		if got != want {
			t.Errorf("after %d minutes: %s", minutes, got)
		}
	}
}

// What could begin and did not is named like work that stopped; also where it uses the result of another item.
func TestAdoptedWorkThatDoesNotBeginIsNamed(t *testing.T) {
	still := func(id string) string {
		return strings.Replace(adopted(id, "working", ""), `"step":1`, `"step":0`, 1)
	}
	p := read(t, map[string]string{
		"items":   one("P-90", "検索", "") + one("P-91", "通知", `,"after":["P-90"]`) + one("P-92", "印刷", "") + one("P-93", "集計", `,"until":"試す人が決まったら押してください。"`),
		"plans":   planned("P-90", "P-91", "P-92", "P-93"),
		"answers": adopted("P-90", "check", "") + still("P-91") + still("P-92") + still("P-93"),
	})
	got := ""
	for _, s := range p.Stopped(t0 + 30*60000) {
		got += fmt.Sprintf("%s %s %d %s %v\n", s.ID, s.Stage, s.Minutes, s.Wait, s.Asked)
	}
	if want := "P-90 検証 30  false\nP-91 実装 30  false\nP-92 実装 30  false\nP-93 実装 30 試す人が決まったら押してください。 false\n"; got != want {
		t.Errorf("%s", got)
	}
	if l := p.List("P-91"); l[0].Waits != "" || l[0].Status != "実装" {
		t.Errorf("%+v", l)
	}
	if l := p.List("P-93"); l[0].Waits != "試す人が決まったら押してください。" {
		t.Errorf("%+v", l)
	}
}

// The work on a wish about an item goes under the id of the wish.
func TestAStoppedWishIsNamedByItsOwnID(t *testing.T) {
	p := read(t, map[string]string{
		"items":   one("P-90", "検索", fmt.Sprintf(`,"asked":%d`, t0+20*60000)),
		"plans":   planned("P-90"),
		"answers": adopted("P-90", "check", ""),
		"wishes":  fmt.Sprintf(`{"id":"W-1","version":1,"data":{"said":"色を変えてほしい","at":%d,"of":"P-90"}}`, t0),
		"doing":   fmt.Sprintf(`{"id":"W-1","version":1,"data":{"steps":["要望の確認","案の作成"],"step":0,"at":%d,"beat":%d}}`, t0, t0+6*60000),
	})
	if l := p.Stopped(t0 + 30*60000); len(l) != 1 || l[0].ID != "W-1" || l[0].Title != "検索" || l[0].Stage != "要望の確認" || l[0].Minutes != 24 || !l[0].Asked {
		t.Errorf("%+v", l)
	}
}

func said(t *testing.T, s string) (d backup.Doc) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAMergeIntoDataTheListsDoNotHoldAsksForNewLists(t *testing.T) {
	p := with(t, spentBy(5, "", ""), "")
	r, err := p.Store([]Change{{"merge", "doing/P-90", backup.Doc{"step": 1.0, "beat": 2.0}}}, now0)
	if err != nil || !strings.Contains(r.Refused, "doing/P-90 は、渡された一覧にありません") {
		t.Fatalf("%v %+v", err, r)
	}
}

func TestAnItemIsHandedOverWithWhatWasReadForNothing(t *testing.T) {
	dir := logs(t)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LocalAppData", cache)
	t.Setenv("HOME", cache)
	file := filepath.Join(cache, "a.txt")
	lay(t, file, "1")
	reads := func(session string, at int64) {
		t.Helper()
		for i := range int64(2) {
			raw := fmt.Sprintf(`{"hook_event_name":"PostToolUse","session_id":"%s","tool_name":"Read","tool_input":{"file_path":%q},"tool_response":{"file":{"content":"ああああああああああ","startLine":1,"numLines":1}}}`, session, file)
			if err := waste.Record(strings.NewReader(raw), time.UnixMilli(at+i*5000)); err != nil {
				t.Fatal(err)
			}
		}
	}
	d := map[string]string{
		"items":   one("P-90", "検索", ""),
		"plans":   planned("P-90"),
		"answers": adopted("P-90", "working", ""),
		"doing":   fmt.Sprintf(`{"id":"P-90","version":1,"data":{"steps":["実装"],"step":0,"at":%d,"beat":%d}}`, t0, t0),
	}
	given := func(d map[string]string) any {
		t.Helper()
		r, err := read(t, d).Store([]Change{{Op: "set", Path: "runs/P-90", Data: said(t, `{"list":[`+done+`]}`)}, {Op: "merge", Path: "answers/P-90", Data: backup.Doc{"state": "check"}}}, now0)
		if err != nil || r.Refused != "" {
			t.Fatalf("%v %+v", err, r)
		}
		for _, w := range r.Writes {
			if w.Path == "items/P-90" {
				return object(w.Data.(backup.Doc), "usage")["waste"]
			}
		}
		return nil
	}
	if w := given(d); w != nil {
		t.Error("nothing was noted", w)
	}
	// In the cloud there is no log of the conversation. The notes are enough.
	reads("here", t0+1)
	if w, _ := given(d).(map[string]any); w["read"] != int64(10) || w["check"] != int64(0) {
		t.Errorf("%+v", w)
	}
	// On a PC, another conversation about the same item counts too, and no other.
	lay(t, filepath.Join(dir, "here.jsonl"), answered("b", t0+1, 3000000, 0))
	lay(t, filepath.Join(dir, "same.jsonl"), `{"text":"doing/P-90"}`+"\n")
	lay(t, filepath.Join(dir, "other.jsonl"), "{}\n")
	reads("same", t0+1)
	reads("other", t0+1)
	if w, _ := given(d).(map[string]any); w["read"] != int64(20) {
		t.Errorf("%+v", w)
	}
	// A second round of work adds to the first one.
	d["items"] = one("P-90", "検索", `,"usage":{"used":1000,"waste":{"read":5,"check":7,"retry":0,"long":0}}`)
	if w, _ := given(d).(map[string]any); w["read"] != int64(25) || w["check"] != int64(7) {
		t.Errorf("%+v", w)
	}
}
