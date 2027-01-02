package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/page"
	"github.com/daidaiiro-519/jamlow/internal/waste"
)

// hook notes one operation of Claude, where the project has a page. Claude Code
// starts it after every operation: what could not be noted
// is only missing in the sum. It speaks when the skill was taken up, so that the
// last save and the principles are in the conversation without being asked for,
// once when a work on the page was not updated for some time, and with the
// documents of the stage when the conversation was summarised. Once for each
// state of a work it holds something back: a long operation, or the end of the
// reply, that would leave the page without a time for the next word.
func hook(stdin io.Reader, stdout io.Writer) {
	b, err := io.ReadAll(stdin)
	if err != nil {
		return
	}
	// Most operations are short, and wait for this before they run.
	if _, is, slow := starts(b); is && !slow {
		return
	}
	late, event := "", "PostToolUse"
	if c, err := readConnection(); err == nil && c != nil && (c.Page != "" || len(c.Among) > 0) {
		if said := ahead(b, time.Now()); said != "" {
			_ = json.NewEncoder(stdout).Encode(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": said}})
			return
		}
		if said := ends(b, time.Now()); said != "" {
			_ = json.NewEncoder(stdout).Encode(map[string]string{"decision": "block", "reason": said})
			return
		}
		if late = again(b, time.Now()); late != "" {
			event = "SessionStart"
		} else if noted(b) {
			_ = waste.Record(bytes.NewReader(b), time.Now())
			late = remind(b, time.Now())
		}
	}
	if said := strings.TrimSpace(start(b) + "\n\n" + late); said != "" {
		out := map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": event, "additionalContext": said}}
		_ = json.NewEncoder(stdout).Encode(out)
	}
}

// noted tells the events that are no operation apart: a conversation that begins
// or goes on, an operation that is only about to run, and the end of a reply.
func noted(b []byte) bool {
	var e struct {
		Event string `json:"hook_event_name"`
	}
	return json.Unmarshal(b, &e) == nil && e.Event != "SessionStart" && e.Event != "PreToolUse" && e.Event != "Stop"
}

// start is what belongs to the skill of this plugin at the moment it was read.
func start(b []byte) string {
	var e struct {
		Event string `json:"hook_event_name"`
		Tool  string `json:"tool_name"`
		Dir   string `json:"cwd"`
		Input struct {
			Skill string `json:"skill"`
		} `json:"tool_input"`
	}
	if json.Unmarshal(b, &e) != nil || e.Event != "PostToolUse" || e.Tool != "Skill" || e.Input.Skill != "jamlow" && e.Input.Skill != "jamlow:jamlow" {
		return ""
	}
	top, err := project()
	if err != nil {
		return ""
	}
	c, err := readConnection()
	if err != nil || c == nil {
		return ""
	}
	if len(c.Among) == 0 {
		return page.Start(top, c.Page)
	}
	var all []string
	for _, r := range c.Among {
		dir := filepath.Join(top, r.Name)
		said := "リポジトリ " + r.Name + "（" + dir + "）：" + page.Start(dir, r.Page)
		if in, err := filepath.Rel(dir, e.Dir); err == nil && filepath.IsLocal(in) {
			return said
		}
		all = append(all, said)
	}
	return strings.Join(all, "\n\n")
}
