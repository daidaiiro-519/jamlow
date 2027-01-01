package main

import (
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
	write(70, `{"op":"update","path":"doing/P-90","data":{"beat":1}}`)
	is("updated", other(77), false)
	is("silent again", other(78), true)
	write(80, `{"op":"set","path":"doing/P-90","data":{"wait":{"text":"公開先を選択する","at":1}}}`)
	is("the person has to act", other(100), false)
	write(100, `{"op":"merge","path":"doing/P-90","data":{"wait":null}}`)
	is("the person has acted", other(108), true)
	write(108, `{"op":"set","path":"doing/P-90","data":{"steps":["実装"],"step":0}}`)
	is("a subagent isn't told", remind([]byte(`{"hook_event_name":"PostToolUse","session_id":"s","agent_id":"a","tool_name":"Bash"}`), start.Add(120*time.Minute)) != "", false)
	write(121, `{"op":"delete","path":"doing/P-90"}`)
	is("over", other(200), false)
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
	details := filepath.Join(top, "details")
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
	write(`{"op":"set","path":"doing/P-90","data":{"steps":["設計","実装","検証"],"step":1,"roles":["tune","flow"]}}`)
	write(`{"op":"merge","path":"doing/P-90","data":{"step":2,"roles":["tune","live"]}}`)
	write(`{"op":"update","path":"doing/P-90","data":{"beat":1}}`)
	s := told("compact", time.Hour)
	if !strings.Contains(s, "P-90（検証）") || !strings.Contains(s, "steps of live") || strings.Contains(s, "steps of flow") || !strings.Contains(s, "steps of tune") {
		t.Error(s)
	}
	for name, s := range map[string]string{"a new conversation": told("startup", 0), "the next day": told("compact", 25*time.Hour)} {
		if s != "" {
			t.Errorf("%s: %s", name, s)
		}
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
