package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/daidaiiro-519/jamlow/internal/page"
	toolsOf "github.com/daidaiiro-519/jamlow/internal/tools"
	"github.com/daidaiiro-519/jamlow/internal/transport"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// On a page, a command is a call of the MCP tool of the same name: both have the
// same arguments, the same descriptions and the same results.

const callUsage = `jamlow <コマンド> --<引数> <値>
引数は <コマンド> --help で確認する。結果は1つのJSONで返る。`

// tools connects to the MCP server inside this process.
func tools(ctx context.Context) (*mcp.ClientSession, []*mcp.Tool, error) {
	// A link that cannot be read stops the tools that need it, but not the help
	// and connect, which writes it again.
	built := false
	find := func() (string, []page.Repository, error) {
		link, repos, err := findPage()
		if !built {
			err = nil
		}
		return link, repos, err
	}
	s, err := transport.Page(transport.Project{Find: find, Connect: connect, Top: folder, Link: linkOf, Kept: kept, Memory: memory()})
	if err != nil {
		return nil, nil, err
	}
	built = true
	here, there := mcp.NewInMemoryTransports()
	if _, err = s.Connect(ctx, here, nil); err != nil {
		return nil, nil, err
	}
	c, err := mcp.NewClient(&mcp.Implementation{Name: "cli", Version: transport.Version}, nil).Connect(ctx, there, nil)
	if err != nil {
		return nil, nil, err
	}
	l, err := c.ListTools(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	return c, l.Tools, nil
}

// schemaOf is the form of the arguments of a tool.
func schemaOf(t *mcp.Tool) (*jsonschema.Schema, error) {
	raw, err := json.Marshal(t.InputSchema)
	if err != nil {
		return nil, err
	}
	s := &jsonschema.Schema{}
	return s, json.Unmarshal(raw, s)
}

func isList(s *jsonschema.Schema) bool { return s.Type == "array" || slices.Contains(s.Types, "array") }

// holds names the kind of value an argument takes.
func holds(name string, s *jsonschema.Schema) string {
	switch {
	case name == "files":
		return "<パス> …（データがない種類は <種類>=）"
	case s.Type == "object" || isList(s) && s.Items != nil && s.Items.Type == "object":
		return "<JSONか、JSONのファイルのパス。- なら標準入力>"
	case isList(s):
		return "<値> …"
	case s.Type == "boolean":
		return ""
	}
	return "<値>"
}

// help writes the commands, or the arguments of one command.
func help(ctx context.Context, w io.Writer, command string) error {
	_, all, err := tools(ctx)
	if err != nil {
		return err
	}
	if command == "" {
		fmt.Fprintf(w, "%s\n\n", callUsage)
		for _, t := range all {
			fmt.Fprintf(w, "  %s\n      %s\n", t.Name, t.Description)
		}
		fmt.Fprintf(w, "  mcp\n      Start the MCP server, which has the same tools.\n")
		return nil
	}
	i := slices.IndexFunc(all, func(t *mcp.Tool) bool { return t.Name == command })
	if i < 0 {
		return fmt.Errorf("%s の引数の一覧はありません。jamlow --help でコマンドを確認してください", command)
	}
	s, err := schemaOf(all[i])
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "jamlow %s\n%s\n\n", command, all[i].Description)
	for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
		p, must := s.Properties[name], ""
		if slices.Contains(s.Required, name) {
			must = "（必須）"
		}
		fmt.Fprintf(w, "  --%s %s%s\n", name, holds(name, p), must)
		about := p.Description
		if name == "files" && p.Items != nil {
			about = "collection: " + p.Items.Properties["collection"].Description + "\n      path: " + p.Items.Properties["path"].Description
		} else if l := p.Properties; len(l) > 0 || p.Items != nil && len(p.Items.Properties) > 0 {
			of := p
			if len(l) == 0 {
				of, about = p.Items, "次の値を持つJSONの配列"
			}
			for _, k := range slices.Sorted(maps.Keys(of.Properties)) {
				must := ""
				if slices.Contains(of.Required, k) {
					must = "（必須）"
				}
				about += "\n      " + strings.TrimSuffix(k+must+": "+of.Properties[k].Description, ": ")
			}
			about = strings.TrimPrefix(about, "\n      ")
		}
		if about != "" {
			fmt.Fprintf(w, "      %s\n", about)
		}
	}
	fmt.Fprintf(w, "\n例：%s\n", toolsOf.Of(command).Example)
	return nil
}

// arguments reads --name value … by the form of the tool.
func arguments(s *jsonschema.Schema, args []string, stdin io.Reader) (map[string]any, error) {
	given, name := map[string][]string{}, ""
	for _, a := range args {
		if strings.HasPrefix(a, "--") {
			name = strings.TrimPrefix(a, "--")
			if s.Properties[name] == nil {
				return nil, fmt.Errorf("引数 --%s はありません。使用できる引数：--%s", name, strings.Join(slices.Sorted(maps.Keys(s.Properties)), "、--"))
			}
			if given[name] == nil {
				given[name] = []string{}
			}
			continue
		}
		if name == "" {
			return nil, fmt.Errorf("「%s」の前に、引数の名前（--%s）を付けてください", a, strings.Join(slices.Sorted(maps.Keys(s.Properties)), "、--"))
		}
		given[name] = append(given[name], a)
	}
	out := map[string]any{}
	for name, values := range given {
		p := s.Properties[name]
		if name == "files" {
			files := []any{}
			for _, v := range values {
				// A path alone is a file whose kind the tool finds out.
				collection, path, is := strings.Cut(v, "=")
				if !is || strings.ContainsAny(collection, `/\`) {
					collection, path = "", v
					if _, err := os.Stat(v); err != nil {
						return nil, fmt.Errorf("--files の場所がありません：%s。保存したファイルのパスか、データがない種類なら <種類>= を指定してください", v)
					}
				}
				files = append(files, map[string]any{"collection": collection, "path": path})
			}
			out[name] = files
			continue
		}
		object := p.Type == "object" || isList(p) && p.Items != nil && p.Items.Type == "object"
		if isList(p) && !object {
			out[name] = values
			continue
		}
		if p.Type == "boolean" {
			if len(values) > 0 {
				return nil, fmt.Errorf("--%s には、値を付けないでください", name)
			}
			out[name] = true
			continue
		}
		if len(values) != 1 {
			return nil, fmt.Errorf("--%s には、値を1つ指定してください", name)
		}
		if !object {
			out[name] = values[0]
			continue
		}
		v, err := readJSON(values[0], stdin)
		if err != nil {
			return nil, fmt.Errorf("--%s：%w", name, err)
		}
		out[name] = v
	}
	// The tool takes no files as an empty list, so that it can say what is missing.
	if s.Properties["files"] != nil && out["files"] == nil {
		out["files"] = []any{}
	}
	return out, nil
}

// readJSON takes one JSON value: written out, in a file, or from standard input.
func readJSON(value string, stdin io.Reader) (any, error) {
	var raw []byte
	var err error
	switch {
	case strings.HasPrefix(value, "{") || strings.HasPrefix(value, "["):
		raw, err = toUTF8([]byte(value))
	case value == "-":
		raw, err = readInput("", stdin)
	default:
		raw, err = readInput(value, nil)
	}
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err = d.Decode(&v); err != nil {
		return nil, fmt.Errorf("JSONとして読み取れません: %w", err)
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, errors.New("JSONは1件だけ指定してください")
	}
	// An escape can still name a character that does not exist.
	again, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	if strings.ContainsRune(string(again), utf8.RuneError) || strings.Contains(string(again), `\ufffd`) {
		return nil, errUnreadable
	}
	return v, nil
}

// call runs one tool and writes its result.
func call(ctx context.Context, command string, args []string, stdin io.Reader, w io.Writer) error {
	c, all, err := tools(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	i := slices.IndexFunc(all, func(t *mcp.Tool) bool { return t.Name == command })
	if i < 0 {
		return fmt.Errorf("%s というコマンドはありません。jamlow --help でコマンドを確認してください", command)
	}
	s, err := schemaOf(all[i])
	if err != nil {
		return err
	}
	in, err := arguments(s, args, stdin)
	if err != nil {
		return err
	}
	r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: command, Arguments: in})
	if err != nil {
		return err
	}
	if r.IsError && r.StructuredContent != nil {
		// The whole answer goes out as always, and the command fails.
		if err := json.NewEncoder(w).Encode(r.StructuredContent); err != nil {
			return err
		}
		return errRefused
	}
	if r.IsError {
		said := []string{}
		for _, x := range r.Content {
			if t, is := x.(*mcp.TextContent); is {
				said = append(said, t.Text)
			}
		}
		return errors.New(strings.Join(said, "\n"))
	}
	return json.NewEncoder(w).Encode(r.StructuredContent)
}

// errRefused ends a command whose answer tells why nothing was decided.
var errRefused = errors.New("操作を実行していません。理由は refused、次の操作は next にあります。")

// memory is where this machine remembers what was read of a page.
func memory() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "jamlow", "read")
}

// serve starts the MCP server of the page.
func serve(ctx context.Context) error {
	s, err := transport.Page(transport.Project{Find: findPage, Connect: connect, Top: folder, Link: linkOf, Kept: kept, Memory: memory()})
	if err != nil {
		return err
	}
	return s.Run(ctx, &mcp.StdioTransport{})
}
