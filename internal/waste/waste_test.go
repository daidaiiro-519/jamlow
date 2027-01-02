package waste

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

const session = "here"

var began = time.UnixMilli(1798425600000)

// work plays the operations of one conversation, five seconds after each other.
type work struct {
	t   *testing.T
	dir string
	now time.Time
	// turn is what the person wrote last.
	turn  string
	agent string
}

func start(t *testing.T) *work {
	t.Helper()
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LocalAppData", cache)
	t.Setenv("HOME", cache)
	return &work{t: t, dir: t.TempDir(), now: began, turn: "1"}
}

func (w *work) file(name, text string) string {
	w.t.Helper()
	path := filepath.Join(w.dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		w.t.Fatal(err)
	}
	// Another time at every change, also where the clock is coarse.
	if err := os.Chtimes(path, w.now, w.now); err != nil {
		w.t.Fatal(err)
	}
	return path
}

func (w *work) event(name, tool string, input map[string]any, response any, failed string) {
	w.t.Helper()
	w.now = w.now.Add(5 * time.Second)
	raw, err := json.Marshal(map[string]any{"hook_event_name": name, "session_id": session, "agent_id": w.agent, "prompt_id": w.turn, "cwd": w.dir, "tool_name": tool, "tool_input": input, "tool_response": response, "error": failed, "duration_ms": 10})
	if err != nil {
		w.t.Fatal(err)
	}
	if err := Record(strings.NewReader(string(raw)), w.now); err != nil {
		w.t.Fatal(err)
	}
}

func (w *work) did(tool string, input map[string]any, response any) {
	w.t.Helper()
	w.event("PostToolUse", tool, input, response, "")
}

func (w *work) read(path string, from, lines int, text string) {
	w.t.Helper()
	w.did("Read", map[string]any{"file_path": path, "offset": from, "limit": lines}, map[string]any{"type": "text", "file": map[string]any{"filePath": path, "content": text, "startLine": from, "numLines": lines, "totalLines": 100}})
}

func (w *work) run(command, out string) {
	w.t.Helper()
	w.did("Bash", map[string]any{"command": command}, map[string]any{"stdout": out, "stderr": ""})
}

func (w *work) wants(want rules.Waste) {
	w.t.Helper()
	if got, _, noted := Of([]string{session}, began.UnixMilli()); got != want || !noted {
		w.t.Errorf("got %+v, want %+v", got, want)
	}
}

// text takes that many tokens.
func text(n int) string { return strings.Repeat("あ", n) }

func TestAFileReadAgainWithoutAChangeIsWaste(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 100, text(100))
	w.wants(rules.Waste{})
	// Read by the answer after it, and by the closing one of the next operation.
	w.read(f, 1, 100, text(100))
	w.wants(rules.Waste{Read: 100})
	w.run("ls", "")
	w.wants(rules.Waste{Read: 200})
	// cat is another way to read the same file.
	w.run("cat a.txt", text(80))
	w.wants(rules.Waste{Read: 300 + 80})
}

func TestOnlyTheLinesReadBeforeAreWaste(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 50, text(50))
	w.read(f, 51, 50, text(50))
	w.wants(rules.Waste{})
	w.read(f, 26, 100, text(100))
	w.wants(rules.Waste{Read: 75})
}

func TestAChangedFileIsReadAgainForAReason(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 100, text(100))
	w.did("Edit", map[string]any{"file_path": f, "old_string": "1", "new_string": "2"}, map[string]any{"originalFile": text(9000)})
	w.file("a.txt", "2")
	w.read(f, 1, 100, text(100))
	w.wants(rules.Waste{})
}

func TestWhatIsReadAgainAfterASummaryIsNeeded(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 100, text(100))
	w.read(f, 1, 100, text(100))
	w.event("PreCompact", "", nil, nil, "")
	w.read(f, 1, 100, text(100))
	w.run("ls", "")
	// The waste from before the summary is no longer read either.
	w.wants(rules.Waste{Read: 100})
}

func TestACheckIsWasteOnlyWithoutAChange(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.run("npm test", text(100)+" 1.2s")
	w.run("git status", "")
	w.did("mcp__memory__memory_list", map[string]any{}, "")
	w.did("mcp__memory__memory_read", map[string]any{"path": "a"}, "")
	w.run("npm test", text(100)+" 1.4s")
	w.wants(rules.Waste{Check: 102})
	// What is written to the memory may be what the next check reads.
	w = start(t)
	w.run("npm test", text(100))
	w.did("mcp__memory__memory_write", map[string]any{"path": "a"}, "")
	w.run("npm test", text(100))
	w.wants(rules.Waste{})
	w = start(t)
	w.run("npm test", text(100))
	w.did("Edit", map[string]any{"file_path": f}, map[string]any{})
	w.run("npm test", text(100))
	// A command that may have changed something, and a word of the person.
	w.run("node build.mjs", "")
	w.run("npm test", text(100))
	w.turn = "2"
	w.run("npm test", text(100))
	w.wants(rules.Waste{})
	// Another answer is news.
	w.run("npm test", text(90)+"NG")
	w.wants(rules.Waste{})
}

func TestAFailureThatIsTriedAgainIsWaste(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	fail := func(tool string, input map[string]any) {
		t.Helper()
		w.event("PostToolUseFailure", tool, input, nil, text(10))
	}
	fail("Edit", map[string]any{"file_path": f, "old_string": "x"})
	w.wants(rules.Waste{})
	w.did("Edit", map[string]any{"file_path": f, "old_string": "1"}, map[string]any{})
	w.wants(rules.Waste{Retry: 20})
	// A failed test, then a change, then the test: this is how work goes.
	w = start(t)
	fail("Bash", map[string]any{"command": "npm test"})
	w.did("Edit", map[string]any{"file_path": f}, map[string]any{})
	w.run("npm test", "ok")
	w.wants(rules.Waste{})
	w = start(t)
	fail("Bash", map[string]any{"command": "npm test"})
	fail("Bash", map[string]any{"command": "npm test"})
	w.wants(rules.Waste{Retry: 20})
	w = start(t)
	fail("mcp__a__store", map[string]any{"id": 1})
	w.did("mcp__a__store", map[string]any{"id": "1"}, "ok")
	w.wants(rules.Waste{Retry: 20})
}

func TestOnlyWhatIsTooLongOfAnOutputIsWaste(t *testing.T) {
	w := start(t)
	w.run("npm run log", text(long))
	w.run("npm run all", text(long+500))
	w.wants(rules.Waste{Long: 500})
	w = start(t)
	w.did("Bash", map[string]any{"command": "x"}, map[string]any{"stdout": strings.Repeat("a", 90000), "persistedOutputPath": "/x"})
	w.wants(rules.Waste{})
}

func TestASubagentReadsForItself(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 100, text(100))
	w.agent = "one"
	w.read(f, 1, 100, text(100))
	w.wants(rules.Waste{})
	w.read(f, 1, 100, text(100))
	w.wants(rules.Waste{Read: 100})
}

func TestOnlyTheWorkOnTheItemCounts(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 100, text(100))
	w.read(f, 1, 100, text(100))
	if got, _, noted := Of([]string{session}, w.now.Add(time.Second).UnixMilli()); noted || got != (rules.Waste{}) {
		t.Error(got, noted)
	}
	since := w.now.Add(time.Second)
	w.read(f, 1, 100, text(100))
	if got, _, noted := Of([]string{session, "none"}, since.UnixMilli()); !noted || got != (rules.Waste{Read: 100}) {
		t.Error(got, noted)
	}
}

func TestNothingThatWasSaidIsNoted(t *testing.T) {
	w := start(t)
	f := w.file("himitsu.txt", "kakushigoto")
	w.turn = "himitsu-turn"
	w.read(f, 1, 1, "kakushigoto")
	w.run("grep kakushigoto himitsu.txt", "kakushigoto")
	w.run("cat himitsu.txt", "kakushigoto")
	w.did("Write", map[string]any{"file_path": f, "content": "kakushigoto"}, map[string]any{"content": "kakushigoto"})
	w.did("mcp__himitsu__send", map[string]any{"text": "kakushigoto"}, "kakushigoto")
	w.event("PostToolUseFailure", "Bash", map[string]any{"command": "himitsu"}, nil, "kakushigoto")
	dir, err := folder()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, session+".jsonl"))
	if err != nil || strings.Contains(string(raw), "himitsu") || strings.Contains(string(raw), "kakushigoto") || strings.Contains(string(raw), "txt") {
		t.Errorf("%v %s", err, raw)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var o map[string]any
		if err := json.Unmarshal([]byte(line), &o); err != nil {
			t.Fatal(err)
		}
		for k, v := range o {
			if s, is := v.(string); is && k != "kind" && len(s) != 12 {
				t.Errorf("%s: %v", k, v)
			}
		}
	}
}

func TestOldNotesAreRemoved(t *testing.T) {
	w := start(t)
	w.run("ls", "")
	dir, err := folder()
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "old.jsonl")
	if err := os.WriteFile(old, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(old, began, began.Add(-kept)); err != nil {
		t.Fatal(err)
	}
	if err := Record(strings.NewReader(`{"session_id":"next","tool_name":"Bash"}`), began.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("an old note stays")
	}
}

func TestLinesThatClaudeNeverSawAreNotWaste(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.read(f, 1, 50, text(50))
	w.did("Read", map[string]any{"file_path": f}, map[string]any{"type": "file_unchanged", "file": map[string]any{"filePath": f}})
	w.read(f, 51, 50, text(50))
	w.wants(rules.Waste{})
	// Only the start of a long output is shown.
	w = start(t)
	w.file("b.txt", "1")
	w.did("Bash", map[string]any{"command": "cat b.txt"}, map[string]any{"stdout": strings.Repeat("a\n", 40000), "persistedOutputPath": "/x"})
	w.read(filepath.Join(w.dir, "b.txt"), 5000, 100, text(100))
	w.wants(rules.Waste{})
	// A picture has no lines.
	w = start(t)
	f = w.file("c.png", "1")
	for range 2 {
		w.did("Read", map[string]any{"file_path": f}, map[string]any{"type": "image", "file": map[string]any{"base64": "aaaa"}})
	}
	w.wants(rules.Waste{Read: picture})
}

func TestACheckAfterAChangeIsNoRetry(t *testing.T) {
	w := start(t)
	f := w.file("a.txt", "1")
	w.event("PostToolUseFailure", "mcp__a__check", map[string]any{}, nil, text(10))
	w.did("Edit", map[string]any{"file_path": f}, map[string]any{})
	w.did("mcp__a__check", map[string]any{}, "ok")
	w.wants(rules.Waste{})
	n := filepath.Join(w.dir, "new.txt")
	w.event("PostToolUseFailure", "Read", map[string]any{"file_path": n}, nil, text(10))
	w.did("Write", map[string]any{"file_path": n}, map[string]any{})
	w.file("new.txt", "1")
	w.read(n, 1, 1, "1")
	w.wants(rules.Waste{})
}

func TestChecksRepeatedWithoutAChangeTellTheirTime(t *testing.T) {
	w := start(t)
	took := func(command string, ms int) {
		w.event("PostToolUse", "Bash", map[string]any{"command": command}, map[string]any{"stdout": "ok", "stderr": ""}, "")
		dir, _ := folder()
		path := filepath.Join(dir, session+".jsonl")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// The time a command takes comes from Claude Code.
		if err := os.WriteFile(path, []byte(strings.Replace(string(raw), `"start":`+fmt.Sprint(w.now.UnixMilli()-10), `"start":`+fmt.Sprint(w.now.UnixMilli()-int64(ms)), 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	took("npm test", 4000)
	took("npm test", 3000) // again, without a change
	w.did("Edit", map[string]any{"file_path": "a.go"}, map[string]any{"ok": true})
	took("npm test", 4000)
	took("sleep 4; gh run list", 4000)
	took("sleep 4; gh run list", 4000) // only waited
	took("gh pr checks --watch", 4000)
	took("gh pr checks --watch", 4000) // the same
	took("ls", 2000)
	took("ls", 2000) // changes nothing, so it is no check
	if _, again, _ := Of([]string{session}, began.UnixMilli()); again != (rules.Repeats{N: 1, Took: 3}) {
		t.Errorf("%+v", again)
	}
}
