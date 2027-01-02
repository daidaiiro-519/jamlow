package waste

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// wrote is Claude writing one document of the page's database.
func (w *work) wrote(path, op, data string) {
	w.t.Helper()
	var d map[string]any
	if err := json.Unmarshal([]byte(data), &d); err != nil {
		w.t.Fatal(err)
	}
	w.did("mcp__pages__db_write", map[string]any{"slug": "s", "ops": []any{map[string]any{"op": op, "path": path, "data": d}}}, map[string]any{"committed": true})
}

func (w *work) looks(n int) {
	w.t.Helper()
	for range n {
		w.run("ls", "a")
	}
}

// totals is what the cloud tells about a conversation, up to its last ended turn.
func (w *work) totals(id string, n int) {
	w.t.Helper()
	w.did("mcp__cloud__get_session", map[string]any{"session_id": id}, []any{map[string]any{"type": "text", "text": fmt.Sprintf(`{"external_metadata":{"usage":{"input_tokens":1,"output_tokens":9,"cache_read_tokens":%d,"cache_write_tokens":0}}}`, n-10)}})
}

func shared(t *testing.T, id string, from, about []string) Share {
	t.Helper()
	s, ok := Shared(session, id, from, about)
	if !ok || len(s.Talk) != 12 {
		t.Errorf("%s: %+v", id, s)
	}
	return s
}

func phases(s Share) string { return fmt.Sprint(s.Plan, s.Build, s.After) }

func TestTheRequestsOfEveryPhaseAreCounted(t *testing.T) {
	w := start(t)
	w.looks(3) // Looking around before the item is there belongs to its plan.
	w.wrote("items/P-1", "set", `{"title":"検索"}`)
	w.looks(2)
	w.wrote("answers/P-1", "merge", `{"state":"working"}`)
	w.looks(4)
	w.wrote("doing/P-1", "merge", `{"beat":1}`) // Still at it: nothing turns.
	w.wrote("answers/P-1", "merge", `{"state":"check"}`)
	w.looks(1)
	if s := shared(t, "P-1", nil, nil); phases(s) != "7 6 1" || s.Used != 0 || s.Requests() != 14 {
		t.Errorf("%+v", s)
	}
	if _, ok := Shared(session, "P-2", nil, nil); ok {
		t.Error("another item")
	}
}

func TestOperationsAtOnceAreOneRequest(t *testing.T) {
	w := start(t)
	w.wrote("doing/P-1", "set", `{"steps":["実装"]}`)
	for range 3 {
		w.now = w.now.Add(-4990 * time.Millisecond) // Each ten milliseconds after the one before.
		w.run("ls", "a")
	}
	if s := shared(t, "P-1", nil, nil); s.Requests() != 1 {
		t.Errorf("%+v", s)
	}
}

func TestOtherWorkIsNotCounted(t *testing.T) {
	w := start(t)
	w.wrote("doing/P-1", "set", `{"steps":["実装"]}`)
	w.looks(2)
	w.wrote("answers/P-9", "merge", `{"state":"done"}`) // Pressed for another one that wasn't worked on here.
	w.looks(1)
	w.wrote("doing/P-2", "set", `{"steps":["案の作成"]}`)
	w.looks(5)
	w.wrote("doing/P-1", "merge", `{"beat":2}`)
	w.looks(1)
	one, two := shared(t, "P-1", nil, nil), shared(t, "P-2", nil, nil)
	if phases(one) != "0 7 0" || phases(two) != "6 0 0" {
		t.Errorf("%+v %+v", one, two)
	}
	if at := began.Add(40 * time.Second).UnixMilli(); one.Has(at) || !two.Has(at) || !one.Has(began.UnixMilli()) || !one.Has(w.now.Add(time.Hour).UnixMilli()) {
		t.Errorf("%+v %+v", one.Spans, two.Spans)
	}
}

func TestTheTotalOfTheCloudIsSharedOut(t *testing.T) {
	t.Setenv("CLAUDE_CODE_REMOTE_SESSION_ID", "cse_abc")
	w := start(t)
	w.wrote("doing/P-1", "set", `{"steps":["実装"]}`)
	w.looks(9)
	w.turn = "2"
	w.looks(4)
	w.totals("session_other", 90000)
	w.totals("session_abc", 1000)
	// Ten requests until the turn began used 1,000. There are sixteen now.
	if s := shared(t, "P-1", nil, nil); s.Used != 1600 || s.Requests() != 16 {
		t.Errorf("%+v", s)
	}
}

func TestWorksOfOneConversationAddUpToItsTotal(t *testing.T) {
	t.Setenv("CLAUDE_CODE_REMOTE_SESSION_ID", "cse_abc")
	w := start(t)
	w.wrote("doing/P-1", "set", `{"steps":["実装"]}`)
	w.looks(9)
	w.turn = "2"
	w.totals("session_abc", 1000)
	w.totals("session_abc", 1000) // Looked up twice: nothing is counted twice.
	w.looks(4)
	w.wrote("doing/P-2", "set", `{"steps":["実装"]}`)
	w.looks(11)
	if s := shared(t, "P-2", nil, nil); s.Used != 0 || s.Untold {
		t.Errorf("within one turn no total can tell it: %+v", s)
	}
	w.turn = "3"
	w.looks(1)
	if s := shared(t, "P-2", nil, nil); s.Used != 0 || !s.Untold {
		t.Errorf("%+v", s)
	}
	w.totals("session_abc", 3000)
	one, two := shared(t, "P-1", nil, nil), shared(t, "P-2", nil, nil)
	// The two requests since the last total are told as much as those before them.
	last := float64(two.Used) * float64(two.Requests()-2) / float64(two.Requests())
	if sum := float64(one.Used) + last; sum < 2998 || sum > 3002 || one.Used <= 1000 || two.Untold {
		t.Errorf("%v %+v %+v", sum, one, two)
	}
}

func TestAWishLeadsToTheItemMadeFromIt(t *testing.T) {
	w := start(t)
	w.wrote("wishes/W-1", "set", `{"said":"s"}`)
	w.wrote("doing/W-1", "set", `{"steps":["案の作成"]}`)
	w.looks(2)
	w.wrote("items/P-1", "set", `{"title":"検索"}`)
	w.wrote("answers/P-1", "merge", `{"state":"working"}`)
	w.wrote("doing/W-2", "set", `{"steps":["案の作成"]}`) // Said about it while it is made.
	w.looks(2)
	if s := shared(t, "P-1", []string{"W-1"}, []string{"W-2"}); phases(s) != "6 3 0" {
		t.Errorf("%+v", s)
	}
}

func TestAReportOfACheckTellsWhatItUsed(t *testing.T) {
	w := start(t)
	w.wrote("doing/P-1", "set", `{"steps":["検証"]}`)
	report := func(name string, n int) string { return fmt.Sprintf("結果\n<!-- jamlow:usage %s %d -->", name, n) }
	w.run("gh api comments", report("app-1", 100))
	w.run("gh api comments", report("app-1", 700)) // The same check, further on.
	w.did("mcp__github__read", map[string]any{}, map[string]any{"list": []any{map[string]any{"body": report("app-2", 20)}}})
	w.run("cat result.md", report("app-3", 5000)) // Texts about a check are no reports.
	w.did("Read", map[string]any{"file_path": "/a.md"}, map[string]any{"content": report("app-4", 5000)})
	if s := shared(t, "P-1", nil, nil); s.Checks != 720 || s.Runs != 2 {
		t.Errorf("%+v", s)
	}
}

func TestEveryFormOfWritingIsUnderstood(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.json")
	if err := os.WriteFile(file, []byte(`{"state":"check"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]string{
		"operations": `{"ops":[{"op":"merge","path":"answers/P-1","data":{"state":"check"}}]}`,
		"files":      `{"files":[{"op":"merge","path":"answers/P-1","file_path":"` + filepath.ToSlash(file) + `"}]}`,
		"one":        `{"db_op":"merge","collection":"answers","doc_id":"P-1","data":{"state":"check"}}`,
	} {
		var v any
		if err := json.Unmarshal([]byte(in), &v); err != nil {
			t.Fatal(err)
		}
		got := []string{}
		Writes(v, func(path, op string, data map[string]any, _ bool) {
			got = append(got, fmt.Sprint(path, op, data["state"]))
		})
		if strings.Join(got, " ") != "answers/P-1mergecheck" {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestTurningPointsHoldNoNames(t *testing.T) {
	t.Setenv("CLAUDE_CODE_REMOTE_SESSION_ID", "cse_abc")
	w := start(t)
	w.wrote("items/himitsu", "set", `{"title":"himitsu"}`)
	w.totals("session_abc", 1000)
	w.run("gh api comments", "<!-- jamlow:usage himitsu 5 -->")
	dir, _ := folder()
	raw, err := os.ReadFile(filepath.Join(dir, session+".jsonl"))
	if err != nil || strings.Contains(string(raw), "himitsu") || strings.Count(string(raw), "\n") != 6 {
		t.Errorf("%v %s", err, raw)
	}
}

// A change that comes as the whole item is no new item: it has a version.
func TestAnItemThatIsThereIsNotPlannedAgain(t *testing.T) {
	for version, known := range map[string]bool{"": false, `,"ifVersion":3`: true, `,"if_version":"3"`: true} {
		e := event{Name: "PostToolUse", Tool: "mcp__pages__db_write_files"}
		if err := json.Unmarshal([]byte(`{"files":[{"op":"set","path":"items/P-1"`+version+`}]}`), &e.Input); err != nil {
			t.Fatal(err)
		}
		if l := e.points([]byte("k"), 1); len(l) != 1 || l[0].Known != known || (l[0].Phase == Plan) == known {
			t.Errorf("%s: %+v", version, l)
		}
	}
}
