package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A command and the tool of the same name give the same result for the same
// data, and the help of a command names every argument of the tool.
func TestSameAsTool(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	t.Setenv("HOME", filepath.Join(dir, "home"))
	t.Setenv("USERPROFILE", filepath.Join(dir, "home"))
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, all, err := tools(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	files, list := []any{}, []string{"--files"}
	for _, name := range []string{"items", "plans", "answers", "runs", "mixes", "order", "goals", "wishes", "events", "product", "remarks", "doing", "imports", "shots", "screens", "talk"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, map[string]any{"collection": name, "path": path})
		list = append(list, name+"="+path)
	}
	item := `{"title":"本の検索","kind":"product","trouble":"本を探すのに時間がかかる。","rank":"毎日使う機能のため"}`
	cases := []struct {
		command, name, value string // the argument besides files
		text                 bool   // the value is a text, not JSON
		refused              bool   // nothing is decided: the answer tells why, and the command fails
	}{
		{command: "connect", name: "page", value: mine, text: true},
		{command: "list"},
		{command: "list", name: "ids", value: `["P-01"]`},
		{command: "import"},
		{command: "propose", name: "item", value: item},
		{command: "press", name: "press", value: `{"do":"adopt","id":"P-99","name":"一覧"}`, refused: true},
		{command: "work", name: "work", value: `{"do":"begin","id":"product"}`},
		{command: "store", name: "docs", value: `[{"op":"delete","path":"wishes/W-01"}]`},
		{command: "save", name: "visibility", value: "private", text: true},
		{command: "restore"},
		{command: "widget", name: "file", value: "/none/part.json", text: true},
		{command: "compare", name: "id", value: "P-99", text: true},
	}
	tried, now := map[string]bool{}, regexp.MustCompile(`\d{13}|"(mark|from|to)":"[0-9a-z]{8,}"|set-\d+`)
	for _, x := range cases {
		tried[x.command] = true
		in, args := map[string]any{}, []string{}
		if x.command != "connect" && x.command != "widget" {
			in["files"], args = files, slices.Clone(list)
		}
		if x.name != "" {
			var v any = x.value
			given := x.value
			if !x.text {
				if err := json.Unmarshal([]byte(x.value), &v); err != nil {
					t.Fatal(err)
				}
			}
			if x.name == "ids" {
				given = "P-01"
			}
			in[x.name], args = v, append(args, "--"+x.name, given)
		}
		if x.command == "widget" {
			in["live"], args = "/none/data.json", append(args, "--live", "/none/data.json")
		}
		if x.command == "compare" {
			in["with"], args = []string{"P-98"}, append(args, "--with", "P-98")
		}
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: x.command, Arguments: in})
		if err != nil {
			t.Fatal(x.command, err)
		}
		tool := ""
		if r.IsError {
			tool = r.Content[0].(*mcp.TextContent).Text
		} else {
			b, err := json.Marshal(r.StructuredContent)
			if err != nil {
				t.Fatal(err)
			}
			tool = string(b)
		}
		var out bytes.Buffer
		cli := ""
		if err := call(ctx, x.command, args, nil, &out); errors.Is(err, errRefused) != x.refused || r.IsError != (err != nil) {
			t.Errorf("%s: %v, %v", x.command, err, r.Content)
		} else if err != nil && !x.refused {
			cli = err.Error()
		} else {
			cli = strings.TrimSpace(out.String())
		}
		var a, b any
		if json.Unmarshal([]byte(tool), &a) == nil && json.Unmarshal([]byte(cli), &b) == nil {
			x, _ := json.Marshal(a)
			y, _ := json.Marshal(b)
			tool, cli = string(x), string(y)
		}
		if tool == "" || now.ReplaceAllString(tool, "T") != now.ReplaceAllString(cli, "T") {
			t.Errorf("%s\ntool: %s\ncommand: %s", x.command, tool, cli)
		}
	}
	var top bytes.Buffer
	if err := help(ctx, &top, ""); err != nil {
		t.Fatal(err)
	}
	for _, tool := range all {
		if !tried[tool.Name] || !strings.Contains(top.String(), "\n  "+tool.Name+"\n") {
			t.Errorf("%s is not tried or not in the help", tool.Name)
		}
		s, err := schemaOf(tool)
		if err != nil {
			t.Fatal(err)
		}
		var one bytes.Buffer
		if err := help(ctx, &one, tool.Name); err != nil {
			t.Fatal(err)
		}
		for name := range s.Properties {
			if !strings.Contains(one.String(), "\n  --"+name+" ") {
				t.Errorf("%s --%s is not in the help", tool.Name, name)
			}
		}
	}
}

// Where nothing is done, the tool and the command both fail, and tell what is
// missing and what to do next.
func TestWhatIsRefusedTellsWhatToDoNext(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, filepath.Join(dir, "home"))
	}
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, all, err := tools(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := call(ctx, "connect", []string{"--page", mine}, nil, new(bytes.Buffer)); err != nil {
		t.Fatal(err)
	}
	rows := map[string]string{
		"items":  `{"id":"P-01","version":1,"data":{"title":"本の検索","kind":"product","trouble":"t","rank":"r","at":1811811600000}}` + "\n" + `{"id":"P-02","version":1,"data":{"title":"予約","kind":"product","trouble":"t","rank":"r","at":1811811600001}}`,
		"plans":  `{"id":"P-01","version":1,"data":{"ask":"本の検索","trouble":"t","accept":[{"name":"n","given":"g","do":"d","see":"s"}],"answers":[{"name":"一覧","out":"o","said":"s","picture":"<p>"}]}}` + "\n" + `{"id":"P-02","version":1,"data":{"ask":"予約","trouble":"t","accept":[{"name":"n","given":"g","do":"d","see":"s"}],"answers":[{"name":"一覧","out":"o","said":"s","picture":"<p>"}]}}`,
		"events": "", "answers": "", "runs": "", "mixes": "", "order": "", "goals": "", "wishes": "", "doing": "", "product": "", "remarks": "", "imports": "",
	}
	given, list := []any{}, []string{"--files"}
	for name, text := range rows {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		given, list = append(given, map[string]any{"collection": name, "path": path}), append(list, name+"="+path)
	}
	tried := map[string]bool{}
	for _, x := range []struct {
		command, args string
		want          []string
	}{
		{"press", `{"press":{"do":"adopt","id":"P-01"}}`, []string{`"missing":["name"]`, "案の名前", "「一覧」", `\"do\":\"adopt\"`}},
		{"press", `{"press":{"do":"step","id":"P-01","what":"later"}}`, []string{`"missing":["what"]`, "受け入れる", "差し戻す"}},
		{"press", `{"press":{"do":"keep","id":"P-01"}}`, []string{`"missing":["text"]`, "人の言葉"}},
		{"press", `{"press":{"do":"buy"}}`, []string{`"missing":["do"]`, "案を採用する"}},
		{"press", `{"press":{"do":"step","id":"P-01","what":"accept"}}`, []string{"refused", "「採用」の段階", "/jam"}},
		{"work", `{"work":{"do":"finish","id":"P-01"}}`, []string{"refused", "「採用」の段階", "press の adopt", "もう一度 work"}},
		{"work", `{"work":{"do":"begin"}}`, []string{"必要な値がありません", "次の操作："}},
		{"compare", `{"id":"P-02"}`, []string{`"missing":["with"]`, "P-01", "もう一度 compare"}},
		{"propose", `{"item":{"title":"a","kind":"product","trouble":"t"}}`, []string{"rank", "次の操作："}},
		{"store", `{"docs":[{"op":"set","path":"wishes/W-01","data":{"text":"x"}}]}`, []string{"refused", "next", "format.md"}},
		{"store", `{"docs":[{"path":"wishes/W-01"}]}`, []string{"op", "次の操作：", "docs.json"}},
		{"press", `{"press":{"do":{"a":1}}}`, []string{"値の形式が違います：press.do は、object ではなく string です。", "次の操作：値を直して"}},
		{"list", `{"command":"sing"}`, []string{"/dig", "次の操作："}},
		{"import", `{"files":[]}`, []string{"events", "次の操作："}},
		{"save", `{"files":[]}`, []string{"events", "次の操作："}},
		{"restore", `{}`, []string{"refused", "next", "backup.md"}},
		{"connect", `{"page":"x"}`, []string{"次の操作：", "https://claude.ai/artifact/"}},
		{"widget", `{"file":"/none/a","live":"/none/b"}`, []string{"次の操作：", "widget.md"}},
	} {
		tried[x.command] = true
		in := map[string]any{}
		if err := json.Unmarshal([]byte(x.args), &in); err != nil {
			t.Fatal(err)
		}
		args := []string{}
		for k, v := range in {
			if s, is := v.(string); is {
				args = append(args, "--"+k, s)
			} else if k != "files" {
				b, _ := json.Marshal(v)
				args = append(args, "--"+k, string(b))
			}
		}
		if _, is := in["files"]; !is && !slices.Contains([]string{"restore", "connect", "widget"}, x.command) {
			in["files"], args = given, append(args, list...)
		}
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: x.command, Arguments: in})
		if err != nil || !r.IsError {
			t.Errorf("%s %s: the tool did not fail: %v", x.command, x.args, err)
			continue
		}
		var out bytes.Buffer
		err = call(ctx, x.command, args, nil, &out)
		if err == nil {
			t.Errorf("%s %s: the command did not fail", x.command, x.args)
			continue
		}
		for who, said := range map[string]string{"tool": r.Content[0].(*mcp.TextContent).Text, "command": out.String() + err.Error()} {
			for _, w := range x.want {
				if !strings.Contains(said, w) {
					t.Errorf("%s %s, %s: no %q in %s", x.command, x.args, who, w, said)
				}
			}
		}
	}
	for _, x := range all {
		if !tried[x.Name] {
			t.Error("no refusal of", x.Name)
		}
	}
}

// What is given wrongly is named, and nothing is guessed.
func TestArguments(t *testing.T) {
	t.Setenv("CLAUDE_PROJECT_DIR", t.TempDir())
	for _, x := range []struct {
		args []string
		want string
	}{
		{[]string{"list", "--file", "items=a"}, "--file はありません"},
		{[]string{"list", "items=a"}, "引数の名前"},
		{[]string{"list", "--files", "items"}, "<種類>="},
		{[]string{"propose", "--item", "{"}, "JSONとして読み取れません"},
		{[]string{"propose", "--item", "{}", "{}"}, "値を1つ"},
		{[]string{"save", "--moved", "true"}, "値を付けない"},
		{[]string{"history"}, "コマンドはありません"},
	} {
		err := call(context.Background(), x.args[0], x.args[1:], nil, new(bytes.Buffer))
		if err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%v: %v", x.args, err)
		}
	}
}

// A damaged link stops the tools that need it, but connect writes it again.
func TestDamagedLink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", filepath.Join(dir, "home"))
	t.Setenv("USERPROFILE", filepath.Join(dir, "home"))
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	for _, d := range []string{".git", ".jamlow"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".jamlow", "page.json"), []byte("<<<<<<<"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := call(ctx, "list", nil, nil, new(bytes.Buffer)); err == nil || !strings.Contains(err.Error(), "読み取れません") {
		t.Error(err)
	}
	if err := call(ctx, "connect", []string{"--page", mine}, nil, new(bytes.Buffer)); err != nil {
		t.Error(err)
	}
	if link, _, err := findPage(); err != nil || link != mine {
		t.Error(link, err)
	}
}

// The skill's own folder is never taken for the project.
func TestSkillFolder(t *testing.T) {
	skill := t.TempDir()
	app := filepath.Join(skill, "scripts", "jamlow")
	if isSkill(skill, app) {
		t.Error("no SKILL.md: not a skill")
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]bool{skill: true, filepath.Join(skill, "scripts"): true, filepath.Dir(skill): false, skill + "-other": false} {
		if isSkill(dir, app) != want {
			t.Error(dir)
		}
	}
}
