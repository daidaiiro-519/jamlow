package page

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/waste"
)

// noted has the hook tell operations of a conversation, five seconds after each other from t0 on.
type noted struct {
	t    *testing.T
	at   int64
	turn string
}

func cloud(t *testing.T) *noted {
	t.Helper()
	for _, k := range []string{"CLAUDE_CONFIG_DIR", "XDG_CACHE_HOME", "LocalAppData", "HOME"} {
		t.Setenv(k, t.TempDir())
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "cloud")
	t.Setenv("CLAUDE_CODE_REMOTE_SESSION_ID", "cse_abc")
	return &noted{t, t0, "1"}
}

func (n *noted) did(tool, input, response string) {
	n.t.Helper()
	n.at += 5000
	e := fmt.Sprintf(`{"hook_event_name":"PostToolUse","session_id":"cloud","prompt_id":"%s","duration_ms":10,"tool_name":"%s","tool_input":%s,"tool_response":%s}`, n.turn, tool, input, response)
	if err := waste.Record(strings.NewReader(e), time.UnixMilli(n.at)); err != nil {
		n.t.Fatal(err)
	}
}
func (n *noted) looks(times int) {
	n.t.Helper()
	for range times {
		n.did("Bash", `{"command":"ls"}`, `{"stdout":"a"}`)
	}
}
func (n *noted) wrote(path, data string) {
	n.t.Helper()
	n.did("mcp__pages__db_write", fmt.Sprintf(`{"ops":[{"op":"merge","path":"%s","data":%s}]}`, path, data), `{}`)
}
func (n *noted) totals(all int) {
	n.t.Helper()
	n.did("mcp__cloud__get_session", `{"session_id":"session_abc"}`, fmt.Sprintf(`{"usage":{"cache_read_tokens":%d}}`, all))
}

func usageOf(t *testing.T, w []Write, path string) string {
	t.Helper()
	for _, x := range w {
		if x.Path == path {
			d := x.Data.(backup.Doc)["usage"]
			b, _ := json.Marshal(d)
			return string(b)
		}
	}
	return ""
}

func TestTheRequestsOfACloudConversationAreStoredAndCountedOnAfterwards(t *testing.T) {
	n := cloud(t)
	n.wrote("doing/P-90", `{"steps":["案の作成"]}`)
	n.looks(1)
	n.wrote("answers/P-90", `{"state":"working"}`)
	n.looks(6)
	data := map[string]string{"items": one("P-90", "検索", ""), "plans": planned("P-90"), "answers": adopted("P-90", "working", "")}
	p := read(t, data)
	r, err := p.Store([]Change{
		{Op: "set", Path: "runs/P-90", Data: said(t, `{"list":[`+done+`]}`)},
		{Op: "merge", Path: "answers/P-90", Data: backup.Doc{"state": "check", "step": 2.0}},
	}, now0)
	if err != nil || r.Refused != "" {
		t.Fatalf("%v %+v", err, r)
	}
	got := usageOf(t, r.Writes, "items/P-90")
	if !strings.Contains(got, `"plan":3,"build":6,"after":0`) || strings.Contains(got, `"used"`) || !strings.Contains(r.Text, "get_session") {
		t.Fatalf("%s %s", got, r.Text)
	}
	// Accepted in a later turn: the total covers the ten requests of the one before.
	n.wrote("answers/P-90", `{"state":"check"}`)
	n.turn = "2"
	n.totals(1000)
	stored := one("P-90", "検索", `,"usage":`+got)
	data["items"], data["answers"] = stored, adopted("P-90", "done", fmt.Sprintf(`,"doneAt":%d`, t0+9))
	got = usageOf(t, read(t, data).Recounted(), "items/P-90")
	if !strings.Contains(got, `"after":1,"build":7`) || !strings.Contains(got, `"used":1100`) {
		t.Fatal(got)
	}
	// Told once, there is nothing more to tell.
	data["items"] = one("P-90", "検索", `,"usage":`+got)
	if w := read(t, data).Recounted(); len(w) != 0 {
		t.Errorf("%+v", w)
	}
}

func TestAnotherConversationsPartStays(t *testing.T) {
	n := cloud(t)
	n.wrote("doing/P-90", `{"steps":["実装"]}`)
	n.looks(8)
	n.turn = "2"
	n.totals(900)
	with := func(usage string) string {
		return usageOf(t, read(t, map[string]string{"items": one("P-90", "検索", usage), "plans": planned("P-90"), "answers": adopted("P-90", "done", "")}).Recounted(), "items/P-90")
	}
	other := `{"id":"aaaaaaaaaaaa","plan":1,"build":2,"after":0`
	if got := with(`,"usage":{"used":500,"talks":[` + other + `,"used":400}]}`); !strings.Contains(got, `"used":1500`) || strings.Count(got, `"id"`) != 2 {
		t.Error(got)
	}
	// The sum would be too small where one of them isn't known.
	if got := with(`,"usage":{"talks":[` + other + `}]}`); strings.Contains(got, `"used":900,"`) || strings.Count(got, `"used"`) != 1 {
		t.Error(got)
	}
}

// Items done side by side keep one total, also once they are handed over.
func TestItemsDoneTogetherKeepTheirTotal(t *testing.T) {
	n := cloud(t)
	n.wrote("doing/P-90", `{"steps":["実装"]}`)
	n.wrote("doing/P-91", `{"steps":["実装"]}`)
	n.looks(8)
	n.turn = "2"
	n.totals(2500)
	usage := `,"usage":{"with":["P-91"]}`
	p := read(t, map[string]string{"items": one("P-90", "検索", usage) + one("P-91", "通知", ""), "plans": planned("P-90") + planned("P-91"), "answers": adopted("P-90", "done", "") + adopted("P-91", "done", "")})
	for _, id := range []string{"P-90", "P-91"} {
		if got := fmt.Sprint(p.tallied(id)["used"]); got != "2750" {
			t.Errorf("%s: %s", id, got)
		}
	}
}

// An item whose place in the notes holds no work is not one that used nothing.
func TestAnItemThatWasOnlyWrittenHasNoUsage(t *testing.T) {
	n := cloud(t)
	n.wrote("doing/P-92", `{"steps":["実装"]}`)
	n.looks(1)
	n.did("mcp__pages__db_write", `{"ops":[{"op":"set","path":"items/P-90","data":{"title":"検索"}},{"op":"set","path":"items/P-91","data":{"title":"通知"}}]}`, `{}`)
	n.looks(3)
	n.turn = "2"
	n.totals(900)
	p := read(t, map[string]string{"items": one("P-90", "検索", ""), "plans": planned("P-90"), "answers": adopted("P-90", "done", "")})
	if got := usageOf(t, p.Recounted(), "items/P-90"); strings.Contains(got, `"used":0`) {
		t.Error(got)
	}
}

func TestAConversationOnThePCIsMeasuredFromItsLog(t *testing.T) {
	n := cloud(t)
	dir := logs(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "cloud")
	n.wrote("doing/P-90", `{"steps":["実装"]}`)
	n.looks(2)
	n.wrote("doing/P-91", `{"steps":["実装"]}`)
	n.looks(1)
	lay(t, filepath.Join(dir, "cloud.jsonl"), answered("a", t0+6000, 100, 0)+answered("b", t0+22000, 7000, 0))
	p := read(t, map[string]string{"items": one("P-90", "検索", ""), "plans": planned("P-90"), "answers": adopted("P-90", "done", "")})
	if got := usageOf(t, p.Recounted(), "items/P-90"); !strings.Contains(got, `"used":1100`) || !strings.Contains(got, `"reread":1000`) {
		t.Error(got)
	}
}

func TestWorksOfOneConversationAreToldApartAndTheTotalIsAskedFor(t *testing.T) {
	n := cloud(t)
	n.wrote("doing/P-90", `{"steps":["実装"]}`)
	n.looks(9)
	n.wrote("answers/P-90", `{"state":"check"}`)
	n.turn = "2"
	n.looks(1)
	data := library()
	data["items"], data["plans"] = one("P-90", "検索", ""), planned("P-90")
	data["answers"] = adopted("P-90", "done", fmt.Sprintf(`,"doneAt":%d`, t0+9))
	top, in := repo(t, filepath.Join(t.TempDir(), "book"), "book"), Saving{Visibility: "private"}
	s := save(t, all(t, data), top, in, t0)
	if !strings.Contains(s.Text, "P-90：使用量の合計を、まだ取得していません") {
		t.Fatalf("%+v", s)
	}
	// Forgotten then, it is asked for again at the next save, and told once it was looked up.
	n.wrote("doing/P-91", `{"steps":["実装"]}`)
	n.looks(7)
	n.turn = "3"
	n.looks(1)
	n.totals(2100)
	s = save(t, all(t, data), top, in, t0+1)
	if got := usageOf(t, s.Writes, "items/P-90"); strings.Contains(s.Text, "使用量") || !strings.Contains(got, `"used":1`) {
		t.Errorf("%s %+v", got, s)
	}
	data["items"] = one("P-90", "検索", `,"usage":{"unknown":"会話の合計を取得できない環境で実装"}`)
	if s = save(t, all(t, data), top, in, t0+2); strings.Contains(s.Text, "使用量") {
		t.Errorf("%+v", s)
	}
}
