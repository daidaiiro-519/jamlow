// Package waste finds the tokens that a conversation read for nothing. A hook
// notes every operation of Claude: how much came back, whether it failed, and
// marks that tell the same target from another one. Neither the marks nor
// anything else in the notes can be read as what was said or what a file holds.
package waste

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The kinds of operations, by what they can do to the files.
const (
	read   = "read"   // reads one file, which may have changed since
	look   = "look"   // changes nothing
	act    = "act"    // may change something
	edit   = "edit"   // changes a file
	forget = "forget" // the conversation was summarized, and what was read is gone
)

// operation is one line of the notes.
type operation struct {
	Start  int64  `json:"start"`
	End    int64  `json:"end"`
	Kind   string `json:"kind"`
	Tokens int64  `json:"tokens,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	// Marks. Agent is empty for the conversation itself. Same marks mean the same thing.
	Agent  string `json:"agent,omitempty"`
	Turn   string `json:"turn,omitempty"`
	Target string `json:"target,omitempty"`
	// Try is what a corrected attempt has in common with the failed one.
	Try string `json:"try,omitempty"`
	// From and To are the lines that were read, To not included. To is 0 where nothing
	// tells which lines Claude got to see.
	From int64 `json:"from,omitempty"`
	To   int64 `json:"to,omitempty"`
	// State is the state of the file that was read, or what a command answered.
	State string `json:"state,omitempty"`
	// Ran says that it was a command that did something, and not one that only waited.
	Ran bool `json:"ran,omitempty"`
	// Item and Phase are of a turning point: which work goes on from here, and how
	// far it is. Known says that it only counts where the work was begun here.
	Item  string `json:"item,omitempty"`
	Phase string `json:"phase,omitempty"`
	Known bool   `json:"known,omitempty"`
}

// event is what Claude Code hands to a hook.
type event struct {
	Name     string         `json:"hook_event_name"`
	Session  string         `json:"session_id"`
	Agent    string         `json:"agent_id"`
	Prompt   string         `json:"prompt_id"`
	Dir      string         `json:"cwd"`
	Tool     string         `json:"tool_name"`
	Input    map[string]any `json:"tool_input"`
	Response any            `json:"tool_response"`
	Error    string         `json:"error"`
	Stopped  bool           `json:"is_interrupt"`
	Took     int64          `json:"duration_ms"`
}

// kept is how long the notes of a conversation stay after its last operation.
const kept = 30 * 24 * time.Hour

var plain = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)

func folder() (string, error) {
	dir, err := os.UserCacheDir()
	return filepath.Join(dir, "jamlow", "operations"), err
}

// Record notes the operation that a hook tells about.
func Record(r io.Reader, now time.Time) error {
	var e event
	if err := json.NewDecoder(r).Decode(&e); err != nil {
		return err
	}
	dir, err := folder()
	if err != nil {
		return err
	}
	if !plain.MatchString(e.Session) {
		return fmt.Errorf("session_id: %q", e.Session)
	}
	path := filepath.Join(dir, e.Session+".jsonl")
	if _, err := os.Stat(path); err != nil {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		clean(dir, now)
	}
	key, err := secret(filepath.Join(dir, "key"))
	if err != nil {
		return err
	}
	out := []byte{}
	for _, o := range append([]operation{e.operation(key, now.UnixMilli())}, e.points(key, now.UnixMilli())...) {
		line, err := json.Marshal(o)
		if err != nil {
			return err
		}
		out = append(append(out, line...), '\n')
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(out)
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func clean(dir string, now time.Time) {
	old, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	for _, f := range old {
		if s, err := os.Stat(f); err == nil && now.Sub(s.ModTime()) > kept {
			_ = os.Remove(f)
		}
	}
}

// secret is made once on each PC, so that nobody can try out which name a mark
// stands for. Operations at the same time agree on the one that came first.
func secret(path string) ([]byte, error) {
	if key, err := os.ReadFile(path); err == nil && len(key) == 32 {
		return key, nil
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	own := path + "." + strconv.Itoa(os.Getpid())
	if err := os.WriteFile(own, key, 0o600); err != nil {
		return nil, err
	}
	defer os.Remove(own)
	if err := os.Link(own, path); err != nil && !os.IsExist(err) {
		return nil, err
	}
	return os.ReadFile(path)
}

// mark tells one thing from another without saying what it is.
func mark(key []byte, parts ...string) string {
	h := hmac.New(sha256.New, key)
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s", len(p), p)
	}
	return hex.EncodeToString(h.Sum(nil)[:6])
}

func (e event) operation(key []byte, now int64) operation {
	o := operation{Start: now - max(0, e.Took), End: now, Kind: act}
	if e.Agent != "" {
		o.Agent = mark(key, "agent", e.Agent)
	}
	if e.Name == "PreCompact" {
		o.Kind = forget
		return o
	}
	o.Turn = mark(key, "turn", e.Prompt)
	o.Failed = e.Name == "PostToolUseFailure" && !e.Stopped
	text := func(k string) string { s, _ := e.Input[k].(string); return s }
	if o.Failed || e.Name == "PostToolUseFailure" {
		o.Tokens = tokens(e.Error)
	} else {
		o.Tokens = min(size(e.Response), most)
	}
	// The input as JSON has its names in order.
	all, _ := json.Marshal(e.Input)
	o.Target = mark(key, e.Tool, string(all))
	switch e.Tool {
	case "Read":
		o.Kind = read
		if text("pages") != "" {
			o.Kind = look
			break
		}
		o.file(key, text("file_path"))
		if f := object(object(e.Response)["file"]); f != nil {
			from, _ := f["startLine"].(float64)
			if lines, is := f["numLines"].(float64); is {
				o.From, o.To = int64(from), int64(from+lines)
			} else if f["base64"] != nil {
				o.To = whole
			}
		}
	case "Edit", "MultiEdit", "Write", "NotebookEdit":
		o.Kind = edit
		o.Target = mark(key, "file", text("file_path")+text("notebook_path"))
		o.Try = mark(key, "try", e.Tool, o.Target)
		if !o.Failed {
			o.Tokens = confirmed
		}
	case "Bash", "PowerShell":
		o.Target = mark(key, "command", e.Dir, text("command"))
		if m := onlyCat.FindStringSubmatch(strings.TrimSpace(text("command"))); m != nil && !o.Failed {
			name := strings.Trim(m[2], `"'`)
			if dir := strings.Trim(m[1], `"'`); dir != "" && !filepath.IsAbs(name) {
				name = filepath.Join(dir, name)
			}
			if !filepath.IsAbs(name) {
				name = filepath.Join(e.Dir, name)
			}
			o.Kind = read
			o.file(key, name)
			out := shown(object(e.Response))
			o.From, o.To = 1, int64(2+strings.Count(strings.TrimSuffix(out, "\n"), "\n"))
			break
		}
		if looks(text("command")) {
			o.Kind = look
		}
		o.Ran = o.Kind == act && !waits.MatchString(text("command"))
	default:
		if strings.HasPrefix(e.Tool, "mcp__") {
			// A corrected call has another input. The tool is what both have in common.
			o.Try = mark(key, "tool", e.Tool)
		}
		if quiet.MatchString(e.Tool) {
			o.Kind = look
		}
	}
	if o.Kind != read && o.Kind != edit {
		// The same tests take another time at every run.
		said, _ := json.Marshal(e.Response)
		o.State = mark(key, "answer", numbers.ReplaceAllString(string(said)+e.Error, "0"))
	}
	return o
}

// file marks which file was read, and what it was like then.
func (o *operation) file(key []byte, path string) {
	path = filepath.Clean(path)
	o.Target = mark(key, "file", path)
	o.Try = mark(key, "try", o.Kind, o.Target)
	if s, err := os.Stat(path); err == nil {
		o.State = mark(key, "state", strconv.FormatInt(s.Size(), 10), strconv.FormatInt(s.ModTime().UnixNano(), 10))
	}
}

var (
	numbers = regexp.MustCompile(`[0-9]+`)
	// waits are the commands that let time pass: how long they take is no work.
	waits = regexp.MustCompile(`(^|[\s;&|(])(sleep|(--)?wait|(--)?watch|Start-Sleep)(\s|$)`)
	// onlyCat is a command that only writes out one file.
	onlyCat = regexp.MustCompile(`^(?:cd\s+("[^"$]+"|'[^']+'|[^\s;|&<>$*?"']+)\s*&&\s*)?cat\s+("[^"$]+"|'[^']+'|[^\s;|&<>$*?"'-][^\s;|&<>$*?"']*)$`)
	// quiet are the tools that change no files.
	quiet = regexp.MustCompile(`^(Grep|Glob|LS|WebFetch|WebSearch|ToolSearch|Skill|TodoWrite|Task(Create|Get|List|Update))$|^mcp__.*__(get|list|read|search|find|query|db_(get|list|query)|memory_(list|read|search)|update_progress)[a-z_]*$`)
	parts = regexp.MustCompile(`&&|\|\||[;|\n]`)
	// lookers are the commands that change nothing.
	lookers = regexp.MustCompile(`^(cd|cat|head|tail|less|grep|rg|ls|wc|jq|echo|pwd|stat|du|which|sort|uniq|cut|git (status|diff|log|show|blame|rev-parse|ls-files))(\s|$)|^sed -n\s`)
)

// looks tells whether a command changes nothing. In doubt it may.
func looks(command string) bool {
	if strings.Contains(strings.NewReplacer("2>&1", "", "2>/dev/null", "").Replace(command), ">") || strings.Contains(command, "$(") || strings.Contains(command, "`") {
		return false
	}
	for _, p := range parts.Split(command, -1) {
		if p = strings.TrimSpace(p); p != "" && !lookers.MatchString(p) {
			return false
		}
	}
	return true
}

func object(v any) map[string]any { m, _ := v.(map[string]any); return m }

const (
	// whole stands for the last line of a file without lines, such as a picture.
	whole = 1 << 40
	// most is where Claude Code cuts what comes back.
	most = 25000
	// confirmed is about what Claude reads after a change of a file.
	confirmed = 50
	// picture is about what a picture takes.
	picture = 1500
	// preview is how many characters Claude reads of an output that was put into a file.
	preview = 2000
)

// tokens estimates what a text takes: Claude Code doesn't tell it for one operation.
func tokens(s string) int64 {
	short, long := int64(0), int64(0)
	for _, r := range s {
		if r < 128 {
			short++
		} else {
			long++
		}
	}
	return (short*2+6)/7 + long
}

// shown is what Claude reads of the output of a command.
func shown(response map[string]any) string {
	out, _ := response["stdout"].(string)
	if response["persistedOutputPath"] != nil && len(out) > preview {
		return out[:preview]
	}
	return out
}

// size is what Claude reads of the response of a tool. It holds more than that:
// a change of a file, for one, comes with the file as it was before.
func size(v any) (n int64) {
	switch v := v.(type) {
	case string:
		return tokens(v)
	case []any:
		for _, x := range v {
			n += size(x)
		}
	case map[string]any:
		if v["type"] == "image" || v["isImage"] == true {
			return picture
		}
		if _, is := v["stdout"].(string); is {
			return tokens(shown(v)) + size(v["stderr"])
		}
		if f := object(v["file"]); f != nil {
			return size(f["content"])
		}
		if c := size(v["content"]); c > 0 {
			return c
		}
		for k, x := range v {
			if k != "type" {
				n += size(x)
			}
		}
	}
	return n
}

// lines reads the notes of one conversation. A line that was cut off is left out.
func lines(session string) (l []operation) {
	dir, err := folder()
	if err != nil || !plain.MatchString(session) {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(dir, session+".jsonl"))
	if err != nil {
		return nil
	}
	for line := range bytes.Lines(raw) {
		var o operation
		if json.Unmarshal(line, &o) == nil && o.Kind != "" {
			l = append(l, o)
		}
	}
	return l
}
