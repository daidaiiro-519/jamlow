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
	// Steps and Step are where it is, and Roles whose documents it goes on with.
	Steps []string `json:"steps,omitempty"`
	Step  int      `json:"step,omitempty"`
	Roles []string `json:"roles,omitempty"`
	// Given is what the last look back handed to it.
	Given string `json:"given,omitempty"`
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
	return fmt.Sprintf("Jamlow：%s の作業の状況を、%d分間更新していません。次の操作の前に doing/<ID> を読み、段階が進んでいれば work の next、同じ段階が続いていれば work の beat で更新してください。その間に起きたことがあれば、talk（根拠のデータがある、6体の会話）で伝えます。doing/<ID> がなければ、画面で作業が終わっているので、更新は不要です。", strings.Join(late, "、"), int(soon.Minutes()))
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
	at, roles, handed := []string{}, []string{}, ""
	for _, id := range slices.Sorted(maps.Keys(all)) {
		w := all[id]
		if w.Step < 0 || w.Step >= len(w.Steps) || now.UnixMilli()-w.Beat > day.Milliseconds() {
			continue
		}
		at = append(at, id+"（"+w.Steps[w.Step]+"）")
		if w.Given != "" {
			handed += id + " には、前の振り返りから「" + w.Given + "」を引き継いでいます。"
		}
		for _, m := range w.Roles {
			if !slices.Contains(roles, m) {
				roles = append(roles, m)
			}
		}
	}
	if len(at) == 0 {
		return ""
	}
	said := fmt.Sprintf("Jamlow：会話が要約されました。作業中の %s は、次の担当の文書に従い、今の段階の続きから進めてください。begin はやり直しません。", strings.Join(at, "、")) + handed
	if len(roles) == 0 {
		said += "担当の文書は、list の going の files にあります。"
	}
	for _, m := range roles {
		if text, err := os.ReadFile(transport.Role(m)); err == nil {
			said += "\n\n" + transport.Role(m) + "\n" + string(text)
		}
	}
	return said
}

// day is how long after its last word a work still counts as the conversation's own.
const day = 24 * time.Hour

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
				w.Steps, w.Step, w.Roles, w.Given = all[id].Steps, all[id].Step, all[id].Roles, all[id].Given
			}
			for k, to := range map[string]*[]string{"steps": &w.Steps, "roles": &w.Roles} {
				if v, is := data[k].([]any); is {
					*to = nil
					for _, x := range v {
						name, _ := x.(string)
						*to = append(*to, name)
					}
				}
			}
			if n, is := data["step"].(float64); is {
				w.Step = int(n)
			}
			if g, is := data["given"].(map[string]any); is {
				w.Given, _ = g["say"].(string)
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
