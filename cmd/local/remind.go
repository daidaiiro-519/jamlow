package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/transport"
)

// soon is how long a work goes without a word before Claude is told, a little
// before the page says that nothing moves (rules.Quiet).
const soon = 8 * time.Minute

// going is a work that this conversation has written to the page.
type going struct {
	Beat int64 `json:"beat"`
	// Told says that Claude was reminded since then: once is enough.
	Told bool `json:"told,omitempty"`
	// Waits says that only the person can go on.
	Waits bool `json:"waits,omitempty"`
	// Steps and Step are where it is, for the documents it goes on with.
	Steps []string `json:"steps,omitempty"`
	Step  int      `json:"step,omitempty"`
}

var session = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)

// remind notes which works this conversation writes to the page, as they pass
// by, and tells once when one of them was not updated for some time.
func remind(b []byte, now time.Time) string {
	var e struct {
		Event   string         `json:"hook_event_name"`
		Session string         `json:"session_id"`
		Agent   string         `json:"agent_id"`
		Tool    string         `json:"tool_name"`
		Input   map[string]any `json:"tool_input"`
	}
	if json.Unmarshal(b, &e) != nil || e.Event != "PostToolUse" || !session.MatchString(e.Session) {
		return ""
	}
	path, all := works(e.Session)
	if path == "" {
		return ""
	}
	before := maps.Clone(all)
	if strings.Contains(e.Tool, "db_write") || strings.HasSuffix(e.Tool, "ArtifactData") {
		note(e.Input, all, now.UnixMilli())
	}
	late := []string{}
	if e.Agent == "" {
		for _, id := range slices.Sorted(maps.Keys(all)) {
			if w := all[id]; !w.Told && !w.Waits && now.UnixMilli()-w.Beat >= soon.Milliseconds() {
				late, w.Told = append(late, id), true
				all[id] = w
			}
		}
	}
	if !maps.EqualFunc(before, all, func(a, b going) bool { return reflect.DeepEqual(a, b) }) {
		keep(path, all, now)
	}
	if len(late) == 0 {
		return ""
	}
	return fmt.Sprintf("Jamlow：%s の作業の状況を、%d分間更新していません。次の操作の前に doing/<ID> を読み、段階が進んでいれば work の next、同じ段階が続いていれば work の beat で更新してください。その間の出来事を、talk（6体のセリフ、1〜3つ）で伝えます。doing/<ID> がなければ、画面で作業が終わっているので、更新は不要です。", strings.Join(late, "、"), int(soon.Minutes()))
}

// works are those the conversation has written, and the file that keeps them.
func works(session string) (string, map[string]going) {
	all, dir, err := map[string]going{}, "", error(nil)
	if dir, err = os.UserCacheDir(); err != nil {
		return "", all
	}
	path := filepath.Join(dir, "jamlow", "work", session+".json")
	if had, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(had, &all)
	}
	return path, all
}

// again is what a conversation that was just summarised has to read once more:
// the documents of those who take the steps its works are at.
func again(b []byte, now time.Time) string {
	var e struct {
		Event   string `json:"hook_event_name"`
		Session string `json:"session_id"`
		Source  string `json:"source"`
	}
	if json.Unmarshal(b, &e) != nil || e.Event != "SessionStart" || e.Source != "compact" || !session.MatchString(e.Session) {
		return ""
	}
	_, all := works(e.Session)
	at, roles := []string{}, []string{}
	for _, id := range slices.Sorted(maps.Keys(all)) {
		w := all[id]
		if w.Step < 0 || w.Step >= len(w.Steps) || now.UnixMilli()-w.Beat > day.Milliseconds() {
			continue
		}
		at = append(at, id+"（"+w.Steps[w.Step]+"）")
		for _, m := range (rules.Work{Steps: w.Steps, Step: w.Step}).Reads(about(id, w.Steps)) {
			if !slices.Contains(roles, m) {
				roles = append(roles, m)
			}
		}
	}
	if len(at) == 0 {
		return ""
	}
	said := fmt.Sprintf("Jamlow：会話が要約されました。作業中の %s は、次の担当の文書に従い、今の段階の続きから進めてください。begin はやり直しません。作り方のアイテムなら、%s も読みます。", strings.Join(at, "、"), transport.Role("tune"))
	for _, m := range roles {
		if text, err := os.ReadFile(transport.Role(m)); err == nil {
			said += "\n\n" + transport.Role(m) + "\n" + string(text)
		}
	}
	return said
}

// day is how long after its last word a work still counts as the conversation's own.
const day = 24 * time.Hour

// about tells what a work is about by its name and steps alone.
func about(id string, steps []string) string {
	switch {
	case id == "product" || id == "harness":
		return rules.OnGoal
	case strings.HasPrefix(id, "W-"):
		return rules.OnWish
	case slices.ContainsFunc((rules.Work{Steps: steps}).Takers(rules.OnPlan), func(m string) bool { return m == "flow" || m == "live" }):
		return rules.OnBuild
	}
	return rules.OnPlan
}

// note finds the writes to doing in what a tool for the page's database was given.
func note(v any, all map[string]going, now int64) {
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			note(x, all, now)
		}
	case map[string]any:
		text := func(k string) string { s, _ := v[k].(string); return s }
		id, is := strings.CutPrefix(text("path"), "doing/")
		if !is && text("collection") == "doing" {
			id = text("doc_id")
		}
		op := text("op")
		if op == "" {
			op = text("db_op")
		}
		switch {
		case id == "" || !is && text("collection") != "doing":
			for _, x := range v {
				note(x, all, now)
			}
		case op == "delete":
			delete(all, id)
		case op == "set" || op == "merge" || op == "update":
			data, _ := v["data"].(map[string]any)
			if b, err := os.ReadFile(text("file_path")); data == nil && err == nil {
				_ = json.Unmarshal(b, &data)
			}
			w := going{Beat: now, Waits: op != "set" && all[id].Waits}
			if op != "set" {
				w.Steps, w.Step = all[id].Steps, all[id].Step
			}
			if v, is := data["steps"].([]any); is {
				w.Steps = nil
				for _, x := range v {
					step, _ := x.(string)
					w.Steps = append(w.Steps, step)
				}
			}
			if n, is := data["step"].(float64); is {
				w.Step = int(n)
			}
			if v, there := data["wait"]; there {
				wait, _ := v.(map[string]any)
				w.Waits = wait["text"] != nil
			}
			all[id] = w
		}
	}
}

// keep stores the works of the conversation, and forgets those of old ones.
func keep(path string, all map[string]going, now time.Time) {
	if len(all) == 0 {
		_ = os.Remove(path)
		return
	}
	b, err := json.Marshal(all)
	if err != nil || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	old, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.json"))
	for _, f := range old {
		if s, err := os.Stat(f); err == nil && now.Sub(s.ModTime()) > 30*24*time.Hour {
			_ = os.Remove(f)
		}
	}
	_ = os.WriteFile(path, b, 0o600)
}
