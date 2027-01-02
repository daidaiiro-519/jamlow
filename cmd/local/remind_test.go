package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/transport"
)

func TestAWorkWithoutAWordIsToldOnce(t *testing.T) {
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, t.TempDir())
	}
	start := time.UnixMilli(1811811600000)
	op := func(minutes int, tool, input string) string {
		return remind([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","tool_name":"`+tool+`","tool_input":`+input+`}`), start.Add(time.Duration(minutes)*time.Minute))
	}
	other := func(minutes int) bool { return op(minutes, "Bash", `{"command":"ls doing/P-91"}`) != "" }
	write := func(minutes int, ops string) {
		op(minutes, "mcp__claude-artifacts__db_write", `{"slug":"x","ops":[`+ops+`]}`)
	}
	beat := func(minutes int) string {
		return fmt.Sprint(start.Add(time.Duration(minutes) * time.Minute).UnixMilli())
	}
	is := func(what string, got, want bool) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %v", what, got)
		}
	}
	is("no work", other(60), false)
	write(60, `{"op":"update","path":"answers/P-90","data":{"step":1}},{"op":"set","path":"doing/P-90","data":{"steps":["実装"],"step":0}}`)
	is("after 7 minutes", other(67), false)
	if s := op(68, "Bash", `{}`); !strings.Contains(s, "P-90 の作業の状況を、8分間更新していません") || !strings.Contains(s, "talk") {
		t.Error(s)
	}
	is("a second time", other(69), false)
	write(70, `{"op":"update","path":"doing/P-90","data":{"beat":`+beat(70)+`}}`)
	is("updated", other(77), false)
	is("silent again", other(78), true)
	write(80, `{"op":"set","path":"doing/P-90","data":{"wait":{"text":"公開先を選択する","at":1}}}`)
	is("the person has to act", other(100), false)
	write(100, `{"op":"merge","path":"doing/P-90","data":{"wait":null,"beat":`+beat(100)+`}}`)
	is("the person has acted", other(108), true)
	write(108, `{"op":"set","path":"doing/P-90","data":{"steps":["実装"],"step":0}}`)
	is("a subagent isn't told", remind([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","agent_id":"a","tool_name":"Bash"}`), start.Add(120*time.Minute)) != "", false)
	write(121, `{"op":"delete","path":"doing/P-90"}`)
	is("over", other(200), false)
	// The old document written again is no word.
	is("an old time", op(130, "mcp__claude-artifacts__db_write", `{"ops":[{"op":"set","path":"doing/P-92","data":{"steps":["実装"],"step":0,"beat":`+beat(121)+`}}]}`) != "", true)
	// A time for the next word holds until then.
	write(131, `{"op":"set","path":"doing/P-92","data":{"steps":["実装"],"step":0,"beat":`+beat(131)+`,"until":`+beat(160)+`}}`)
	is("announced", other(167), false)
	is("announced, but nothing came", other(168), true)
	write(170, `{"op":"set","path":"doing/P-92","data":{"steps":["実装"],"step":0,"beat":`+beat(170)+`,"wait":{"text":"GitHubの検査","at":1,"until":`+beat(190)+`}}}`)
	is("waits for something else", other(197), false)
	is("and nobody looked", other(198), true)
	write(199, `{"op":"delete","path":"doing/P-92"}`)
	// The other ways to write: from a file, and with the other tool.
	file := filepath.Join(t.TempDir(), "d.json")
	if err := os.WriteFile(file, []byte(`{"steps":["実装"],"step":0,"wait":{"text":"選択する","at":1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	op(200, "mcp__claude-artifacts__db_write_files", `{"files":[{"op":"set","path":"doing/P-91","file_path":"`+filepath.ToSlash(file)+`"}]}`)
	is("a file that waits", other(220), false)
	op(220, "ArtifactData", `{"db_op":"batch","writes":[{"op":"set","collection":"doing","doc_id":"P-91","data":{"step":0}}]}`)
	is("the other tool", other(228), true)
	op(229, "ArtifactData", `{"db_op":"delete","collection":"doing","doc_id":"P-91"}`)
	is("over there too", other(300), false)
}

func TestASummarisedConversationReadsItsDocumentsAgain(t *testing.T) {
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, t.TempDir())
	}
	// The documents lie beside the app.
	top, app := t.TempDir(), transport.App
	t.Cleanup(func() { transport.App = app })
	transport.App = func() (string, error) { return filepath.Join(top, "scripts", "jamlow"), nil }
	details := filepath.Join(top, "details", "members")
	if err := os.MkdirAll(details, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"dig", "jam", "mix", "flow", "live", "tune"} {
		if err := os.WriteFile(filepath.Join(details, m+".md"), []byte("steps of "+m), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	start := time.UnixMilli(1811811600000)
	write := func(op string) {
		remind([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","tool_name":"mcp__claude-artifacts__db_write","tool_input":{"ops":[`+op+`]}}`), start)
	}
	told := func(source string, later time.Duration) string {
		return again([]byte(`{"hook_event_name":"SessionStart","session_id":"s","source":"`+source+`"}`), start.Add(later))
	}
	if s := told("compact", 0); s != "" {
		t.Error("no work:", s)
	}
	write(`{"op":"set","path":"doing/P-90","data":{"steps":["設計","実装","検証"],"step":1,"roles":["tune","flow"],"kinds":["common","design"],"used":["守る条件は、データを変える所で守る"]}}`)
	write(`{"op":"merge","path":"doing/P-90","data":{"step":2,"roles":["tune","live"],"kinds":["common","checking"]}}`)
	write(`{"op":"update","path":"doing/P-90","data":{"beat":1811811600000}}`)
	s := told("compact", time.Hour)
	if !strings.Contains(s, "P-90（検証）") || !strings.Contains(s, "steps of live") || strings.Contains(s, "steps of flow") || !strings.Contains(s, "steps of tune") {
		t.Error(s)
	}
	for _, want := range []string{"common.md\nAIとの共創の原則", "principles/checking.md\n検証の原則", "採用した案で使った原則：守る条件は"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q is lost: %s", want, s)
		}
	}
	if strings.Contains(s, "principles/design.md\n") {
		t.Error("the principles of the step before:", s)
	}
	for name, s := range map[string]string{"a new conversation": told("startup", 0), "the next day": told("compact", 25*time.Hour)} {
		if s != "" {
			t.Errorf("%s: %s", name, s)
		}
	}
	// Claude Code cuts what is longer than 10,000 characters: what does not fit is named.
	for _, m := range []string{"jam", "mix"} {
		if err := os.WriteFile(filepath.Join(details, m+".md"), []byte("steps of "+m+strings.Repeat("案", 4000)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"op":"set","path":"doing/P-90","data":{"steps":["案の作成","案の比較"],"step":1,"roles":["jam","mix"],"kinds":["common","thinking","design","security","checking","look"]}}`)
	s = told("compact", 0)
	if n := len([]rune(s)); n >= 10000 || !strings.Contains(s, "steps of mix") {
		t.Error(n, s[:200])
	}
	if at := strings.Index(s, "次のファイルも読む："); at < 0 || !strings.Contains(s[at:], "design.md") || strings.Contains(s[at:], "mix.md") {
		t.Error("what did not fit is not named:", s[len(s)-600:])
	}
	// Many works, each with many principles, leave room for the documents of the first.
	for n := range 30 {
		write(fmt.Sprintf(`{"op":"set","path":"doing/Q-%02d","data":{"steps":["検証"],"step":0,"roles":["live"],"kinds":["newer"],"used":["%s"]}}`, n+10, strings.TrimSuffix(strings.Repeat(`守る条件は、データを変える所で守る","`, 20), `","`)))
	}
	s = told("compact", 0)
	if n := len([]rune(s)); n >= 10000 || !strings.Contains(s, "ほかにも作業中のアイテムが25件") || !strings.Contains(s, "steps of live") {
		t.Error(n, s)
	}
	// Those that are only counted still get the documents of who does them.
	write(`{"op":"set","path":"doing/Z-99","data":{"steps":["実装"],"step":0,"roles":["flow"]}}`)
	if s = told("compact", 0); strings.Contains(s, "Z-99") || !strings.Contains(s, "steps of flow") && !strings.Contains(s, "flow.md") {
		t.Error(s)
	}
	write(`{"op":"delete","path":"doing/Z-99"}`)
	for n := range 30 {
		write(fmt.Sprintf(`{"op":"delete","path":"doing/Q-%02d"}`, n+10))
	}
	// A work that an earlier version began doesn't say whose documents it needs.
	write(`{"op":"set","path":"doing/P-90","data":{"steps":["検証"],"step":0}}`)
	if s := told("compact", 0); !strings.Contains(s, "list の going の files") {
		t.Error(s)
	}
	write(`{"op":"delete","path":"doing/P-90"}`)
	if s := told("compact", 0); s != "" {
		t.Error("over:", s)
	}
}

// What nobody could see from the page is asked for before it happens.
func TestAWorkThatWillBeSilentIsAskedForItsTime(t *testing.T) {
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, t.TempDir())
	}
	start := time.UnixMilli(1811811600000)
	at := func(minutes int) time.Time { return start.Add(time.Duration(minutes) * time.Minute) }
	write := func(minutes int, more string) {
		remind([]byte(fmt.Sprintf(`{"hook_event_name":"PostToolUse","session_id":"s","tool_name":"mcp__claude-artifacts__db_write","tool_input":{"ops":[{"op":"set","path":"doing/P-90","data":{"steps":["検証"],"step":0,"beat":%d%s}}]}}`, at(minutes).UnixMilli(), more)), at(minutes))
	}
	stop := func(minutes int, more string) bool {
		return ends([]byte(`{"hook_event_name":"Stop","session_id":"s"`+more+`}`), at(minutes)) != ""
	}
	run := func(minutes int, tool, input string) bool {
		return ahead([]byte(`{"hook_event_name":"PreToolUse","session_id":"s","tool_name":"`+tool+`","tool_input":`+input+`}`), at(minutes)) != ""
	}
	is := func(what string, got, want bool) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %v", what, got)
		}
	}
	is("no work", stop(0, "") || run(0, "Agent", `{}`), false)
	write(0, "")
	is("the reply goes on because of a hook", stop(1, `,"stop_hook_active":true`), false)
	is("the reply ends", stop(1, ""), true)
	is("and ends again", stop(2, ""), false)
	is("a short command", run(2, "Bash", `{"timeout":300000}`), false)
	is("a command behind", run(2, "Bash", `{"timeout":600000,"run_in_background":true}`), false)
	is("another tool", run(2, "Read", `{}`), false)
	is("a long command", run(2, "Bash", `{"timeout":600000}`), true)
	is("another that began with it", run(2, "Agent", `{}`), true)
	is("once more", run(3, "Bash", `{"timeout":600000}`), false)
	write(3, "")
	is("asked anew after a write", stop(4, "") && run(4, "Agent", `{}`), true)
	write(5, fmt.Sprintf(`,"until":%d`, at(20).UnixMilli()))
	is("with a time", stop(6, "") || run(6, "Agent", `{}`), false)
	is("the time has passed", stop(21, ""), true)
	write(22, fmt.Sprintf(`,"wait":{"text":"GitHubの検査","at":1,"until":%d}`, at(40).UnixMilli()))
	is("waits for something else", stop(23, ""), false)
	write(24, `,"wait":{"text":"サインインする","at":1}`)
	is("waits for the person", stop(25, "") || run(25, "Agent", `{}`), false)
	write(26, "")
	is("left alone for a day", stop(26+24*60, ""), false)
}

func TestTheLookBackComesBeforeTheEndOfTheWork(t *testing.T) {
	now := time.UnixMilli(1811811600000)
	op := func(tool, input, said string) {
		remind([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","tool_name":"`+tool+`","tool_input":`+input+`,"tool_response":`+said+`}`), now)
	}
	list := func(said string) { op("mcp__plugin_jamlow_jamlow__list", `{}`, said) }
	write := func(ops string) { op("mcp__claude-artifacts__db_write", `{"ops":[`+ops+`]}`, `{}`) }
	stop := func(again string) string {
		return ends([]byte(`{"hook_event_name":"Stop","session_id":"s","stop_hook_active":`+again+`}`), now)
	}
	begin, wait := `{"op":"set","path":"doing/P-91","data":{"steps":["検証"],"step":0}}`, `{"op":"merge","path":"doing/P-91","data":{"wait":{"text":"GitHubの検査","at":1,"until":`+fmt.Sprint(now.Add(time.Hour).UnixMilli())+`}}}`
	const due = `{"items":[],"review":{"room":3}}`
	told := func(s string) bool { return strings.Contains(s, "振り返りが、まだです") }
	for name, c := range map[string]struct {
		do   func()
		want bool
	}{
		"nothing to look at":            {func() { list(`{"items":[]}`) }, false},
		"due, as an object":             {func() { list(due) }, true},
		"due, as text":                  {func() { list(`[{"type":"text","text":` + fmt.Sprintf("%q", due) + `}]`) }, true},
		"the work ends unverified":      {func() { list(due); write(begin) }, true},
		"the work waits for something":  {func() { list(due); write(begin); write(wait) }, false},
		"the work is over":              {func() { list(due); write(begin); write(wait); write(`{"op":"delete","path":"doing/P-91"}`) }, true},
		"looked back":                   {func() { list(due); write(`{"op":"merge","path":"product/review","data":{"at":1}}`) }, false},
		"looked back in another thread": {func() { list(due); list(`{"items":[]}`) }, false},
		"another tool says review":      {func() { op("Bash", `{}`, due) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
				t.Setenv(k, t.TempDir())
			}
			c.do()
			if s := stop("false"); told(s) != c.want {
				t.Error(s)
			}
			if told(stop("true")) || told(stop("false")) {
				t.Error("a second time")
			}
		})
	}
}

// A work that is being built goes on with the scope and the conditions that the
// person adopted, as they were read last.
func TestASummarisedConversationKeepsWhatWasAdopted(t *testing.T) {
	dir := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, filepath.Join(dir, "home"))
	}
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := call(ctx, "connect", []string{"--page", mine}, nil, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	args := []string{"--files"}
	for name, text := range map[string]string{
		"items":   `{"id":"P-90","version":1,"data":{"title":"本の検索","kind":"product","trouble":"t","rank":"r","at":1,"scope":{"change":["検索の欄"],"keep":["本の並び順"]},"took":[{"id":"P-91","accept":[0]}]}}` + "\n" + `{"id":"P-91","version":1,"data":{"title":"著者の検索","kind":"product","trouble":"t","rank":"r","at":1}}`,
		"plans":   `{"id":"P-90","version":1,"data":{"ask":"本の検索","trouble":"t","accept":[{"name":"題名で探せる","given":"本がある","do":"題名を入れる","see":"その本だけが出る"}],"answers":[{"name":"一覧","out":"o","said":"s","picture":"<p>"}]}}` + "\n" + `{"id":"P-91","version":1,"data":{"ask":"著者の検索","trouble":"t","accept":[{"name":"著者で探せる","given":"本がある","do":"著者を入れる","see":"その人の本が出る"}],"answers":[{"name":"一覧","out":"o","said":"s","picture":"<p>"}]}}`,
		"answers": `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1,"state":"working","log":[]}}`,
		"runs":    "", "mixes": "", "order": "", "goals": "", "wishes": "", "events": "", "doing": "", "product": "", "remarks": "",
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, name+"="+path)
	}
	if err := call(ctx, "list", args, nil, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	start := time.UnixMilli(1811811600000)
	write := func(roles string) string {
		remind([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","tool_name":"mcp__claude-artifacts__db_write","tool_input":{"ops":[{"op":"set","path":"doing/P-90","data":{"steps":["設計","実装","検証"],"step":1,"roles":[`+roles+`]}}]}}`), start)
		return again([]byte(`{"hook_event_name":"SessionStart","session_id":"s","source":"compact"}`), start)
	}
	s := write(`"flow"`)
	for _, want := range []string{"変更する範囲：検索の欄", "変更しない範囲：本の並び順", "条件1「題名で探せる」", "その本だけが出る", "条件2「著者で探せる」"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q is lost: %s", want, s)
		}
	}
	if s = write(`"jam"`); strings.Contains(s, "採用した範囲") {
		t.Error("nothing is adopted yet:", s)
	}
	// Where the file is gone, the list tells it.
	if err := os.Remove(filepath.Join(dir, "plans")); err != nil {
		t.Fatal(err)
	}
	if s = write(`"flow"`); !strings.Contains(s, "list に ids を指定して") {
		t.Error(s)
	}
}
