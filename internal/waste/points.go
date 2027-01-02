package waste

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Turning points stand between the operations in the notes: they tell which work
// the requests belong to, and hold the numbers that nothing else in the cloud
// tells. Nothing but marks, phases and numbers is kept of them.
const (
	stage  = "stage"  // a work begins, or comes into another phase
	total  = "total"  // what the whole conversation has used, up to the end of its last turn
	checks = "checks" // what a check outside the conversation has used, up to now
)

func (o operation) point() bool { return o.Kind == stage || o.Kind == total || o.Kind == checks }

// The phases of the work on an item.
const (
	Plan  = "plan"  // up to the adoption
	Build = "build" // making and checking
	After = "after" // once it waits for acceptance
)

// checked is the line that a check outside the conversation, such as one on
// GitHub, puts into its report: a name of its own and all it has used so far.
var checked = regexp.MustCompile(`<!-- jamlow:usage ([^\s>]{1,120}) (\d{1,12}) -->`)

// points are the turning points in what a tool was given and what it answered.
func (e event) points(key []byte, now int64) (l []operation) {
	if e.Name != "PostToolUse" {
		return nil
	}
	if strings.Contains(e.Tool, "db_write") || strings.HasSuffix(e.Tool, "ArtifactData") {
		Writes(e.Input, func(path, op string, data map[string]any, there bool) {
			o := operation{Start: now, End: now, Kind: stage}
			c, id, _ := strings.Cut(path, "/")
			switch c {
			case "doing":
				if op == "delete" {
					return
				}
				if steps, _ := data["steps"].([]any); steps != nil {
					o.Phase = Plan
					if slices.ContainsFunc(steps, func(s any) bool { t, _ := s.(string); return building.MatchString(t) }) {
						o.Phase = Build
					}
				}
			case "items":
				// A new item has no version yet. What changes one may come as the whole of it too.
				if o.Known = op != "set" || there; !o.Known {
					o.Phase = Plan
				}
			case "answers":
				o.Known = true
				switch data["state"] {
				case "working":
					o.Phase = Build
				case "check", "done":
					o.Phase = After
				case "open", "redo":
					o.Phase = Plan
				}
			case "runs":
				o.Known = true
			default:
				return
			}
			o.Item = item(key, id)
			l = append(l, o)
		})
	}
	if e.Agent == "" && strings.HasSuffix(e.Tool, "__get_session") && own(e.Input["session_id"]) {
		if n := used(e.Response); n > 0 {
			l = append(l, operation{Start: now, End: now, Kind: total, Tokens: n, Turn: mark(key, "turn", e.Prompt)})
		}
	}
	if !e.reports() {
		return l
	}
	texts(e.Response, func(s string) {
		for _, m := range checked.FindAllStringSubmatch(s, -1) {
			n, _ := strconv.ParseInt(m[2], 10, 64)
			l = append(l, operation{Start: now, End: now, Kind: checks, Tokens: n, Target: mark(key, "checks", m[1])})
		}
	})
	return l
}

// reports tells whether an answer can be the comments of a pull request. The
// same line in a file or on a page is only a text about it.
func (e event) reports() bool {
	command, _ := e.Input["command"].(string)
	return strings.Contains(strings.ToLower(e.Tool), "github") || (e.Tool == "Bash" || e.Tool == "PowerShell") && strings.Contains(command, "comments")
}

// building are the names of the steps in which something is made or checked.
var building = regexp.MustCompile(`設計|実装|検証|修正`)

func item(key []byte, id string) string { return mark(key, "item", id) }

// own tells whether an id names this conversation. The cloud writes the same id
// with another beginning in other places.
func own(id any) bool {
	s, _ := id.(string)
	_, asked, _ := strings.Cut(s, "_")
	_, here, _ := strings.Cut(os.Getenv("CLAUDE_CODE_REMOTE_SESSION_ID"), "_")
	return s == "" || asked != "" && asked == here
}

// texts goes through every text of an answer.
func texts(v any, each func(string)) {
	switch v := v.(type) {
	case string:
		each(v)
	case []any:
		for _, x := range v {
			texts(x, each)
		}
	case map[string]any:
		for _, x := range v {
			texts(x, each)
		}
	}
}

// used looks for the total of the conversation in what get_session answered.
func used(v any) (n int64) {
	switch v := v.(type) {
	case string:
		var in any
		if strings.HasPrefix(strings.TrimSpace(v), "{") && json.Unmarshal([]byte(v), &in) == nil {
			return used(in)
		}
	case []any:
		for _, x := range v {
			n = max(n, used(x))
		}
	case map[string]any:
		if _, is := v["cache_read_tokens"].(float64); is {
			for _, k := range []string{"input_tokens", "output_tokens", "cache_read_tokens", "cache_write_tokens"} {
				t, _ := v[k].(float64)
				n += int64(t)
			}
			return n
		}
		for _, x := range v {
			n = max(n, used(x))
		}
	}
	return n
}

// Writes goes through the documents that a tool for the page's database was
// given to write, in the forms of both tools. there says that it was written on
// a version, so that it was not new.
func Writes(v any, each func(path, op string, data map[string]any, there bool)) {
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			Writes(x, each)
		}
	case map[string]any:
		text := func(k string) string { s, _ := v[k].(string); return s }
		path := text("path")
		if c, id := text("collection"), text("doc_id"); path == "" && c != "" && id != "" {
			path = c + "/" + id
		}
		op := text("op")
		if op == "" {
			op = text("db_op")
		}
		if !strings.Contains(path, "/") || op != "set" && op != "merge" && op != "update" && op != "delete" {
			for _, x := range v {
				Writes(x, each)
			}
			return
		}
		data, _ := v["data"].(map[string]any)
		if b, err := os.ReadFile(text("file_path")); data == nil && err == nil {
			_ = json.Unmarshal(b, &data)
		}
		each(path, op, data, v["ifVersion"] != nil || v["if_version"] != nil)
	}
}
