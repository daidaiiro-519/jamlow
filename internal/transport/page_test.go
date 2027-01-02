package transport

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/page"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A backlog on a page is served without any store: the same name as on the
// command line does the same, and nothing of the old backlog is offered.
func TestABacklogOnAPage(t *testing.T) {
	ctx := context.Background()
	here, there := mcp.NewInMemoryTransports()
	s, err := Page(Project{
		Find: func() (string, []page.Repository, error) { return "https://claude.ai/artifact/x", nil, nil },
		Kept: func(context.Context) ([]page.Kept, error) { return []page.Kept{{In: "product", Key: "a"}}, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Connect(ctx, here, nil); err != nil {
		t.Fatal(err)
	}
	c, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, there, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if got := c.InitializeResult().Instructions; !strings.Contains(got, "artifact/x") || !strings.Contains(got, "実装") {
		t.Error(got)
	}
	all, err := c.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := ""
	for _, tool := range all.Tools {
		names += tool.Name + " "
	}
	if names != "compare connect import list press propose restore save store widget work " {
		t.Error(names)
	}
	files := []page.File{}
	for _, n := range append([]string{"imports", "doing", "product"}, page.Needs...) {
		path := filepath.Join(t.TempDir(), n)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		files = append(files, page.File{Collection: n, Path: path})
	}
	for name, args := range map[string]map[string]any{
		"list":    {},
		"import":  {},
		"propose": {"item": map[string]any{"title": "a", "kind": "harness", "trouble": "b", "rank": "c"}},
		"store":   {"docs": []any{map[string]any{"op": "delete", "path": "wishes/W-01"}}},
		"work":    {"work": map[string]any{"do": "begin", "id": "product"}},
		"press":   {"press": map[string]any{"do": "adopt", "id": "P-99"}},
	} {
		args["files"] = files
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		// The item is not there: nothing is decided, and the answer says so.
		if err != nil || r.IsError != (name == "press") {
			t.Errorf("%s: %v %+v", name, err, r)
		}
	}
}

// In a folder of several repositories the pages are named, and the tools work
// on the files of the one Claude read.
func TestSeveralRepositories(t *testing.T) {
	ctx := context.Background()
	here, there := mcp.NewInMemoryTransports()
	s, err := Page(Project{Find: func() (string, []page.Repository, error) {
		return "", []page.Repository{{Name: "a", Page: "https://claude.ai/artifact/x"}}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Connect(ctx, here, nil); err != nil {
		t.Fatal(err)
	}
	c, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, there, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if got := c.InitializeResult().Instructions; !strings.Contains(got, "a https://claude.ai/artifact/x") {
		t.Error(got)
	}
	files := []page.File{}
	for _, n := range page.Needs {
		path := filepath.Join(t.TempDir(), n)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		files = append(files, page.File{Collection: n, Path: path})
	}
	for _, given := range [][]page.File{{}, files} {
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: "list", Arguments: map[string]any{"files": given}})
		if err != nil || r.IsError {
			t.Fatal(err, r)
		}
		text := r.Content[0].(*mcp.TextContent).Text
		if strings.Contains(text, "artifact/x") != (len(given) == 0) {
			t.Error(text)
		}
	}
}

// A page made in this conversation is used from the next call on.
func TestAPageMadeInThisConversation(t *testing.T) {
	ctx := context.Background()
	here, there := mcp.NewInMemoryTransports()
	link := ""
	s, err := Page(Project{
		Find:    func() (string, []page.Repository, error) { return link, nil, nil },
		Connect: func(_, to string) (string, error) { link = to; return "page.json", nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Connect(ctx, here, nil); err != nil {
		t.Fatal(err)
	}
	c, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, there, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	files := []page.File{}
	for _, n := range page.Needs {
		files = append(files, page.File{Collection: n})
	}
	store := func() bool {
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: "store", Arguments: map[string]any{"files": files, "docs": []any{map[string]any{"op": "delete", "path": "wishes/W-01"}}}})
		if err != nil {
			t.Fatal(err)
		}
		return !r.IsError
	}
	if store() {
		t.Error("stored without a page")
	}
	if r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: "connect", Arguments: map[string]any{"page": "https://claude.ai/artifact/x"}}); err != nil || r.IsError {
		t.Fatal(err, r)
	}
	if !store() {
		t.Error("the new page is not used")
	}
}

// The widget of a product gets a new file with the operation that changes what
// it shows, in the folder of that product.
func TestTheWidgetOfAProduct(t *testing.T) {
	ctx := context.Background()
	for _, several := range []bool{false, true} {
		top, link := t.TempDir(), "https://claude.ai/artifact/x"
		here, there := mcp.NewInMemoryTransports()
		s, err := Page(Project{Find: func() (string, []page.Repository, error) {
			if several {
				return "", []page.Repository{{Name: "a", Page: link, Dir: top}}, nil
			}
			return link, nil, nil
		}, Top: func(string) (string, error) { return top, nil }})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Connect(ctx, here, nil); err != nil {
			t.Fatal(err)
		}
		c, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, there, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		files := []page.File{}
		for _, n := range append([]string{"product", "doing"}, page.Needs...) {
			text := ""
			if n == "product" {
				text = `{"id":"widget","version":3,"data":{"link":"https://claude.ai/artifact/w","page":"` + link + `"}}` + "\n"
			}
			if n == "wishes" {
				text = `{"id":"W-01","version":1,"data":{"said":"棚の地図を見たい","at":1}}` + "\n"
			}
			path := filepath.Join(t.TempDir(), n)
			if err := os.WriteFile(path, []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
			files = append(files, page.File{Collection: n, Path: path})
		}
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: "work", Arguments: map[string]any{"files": files, "work": map[string]any{"do": "begin", "id": "W-01"}}})
		if err != nil || r.IsError {
			t.Fatalf("%v %+v", err, r)
		}
		made, _ := filepath.Glob(filepath.Join(top, ".jamlow", "widget", "data-*.json"))
		if len(made) != 1 {
			t.Fatal(several, made)
		}
		file := made[0]
		if got := r.Content[0].(*mcp.TextContent).Text; !strings.Contains(got, `"file":"`+file) || !strings.Contains(got, `"path":"product/widget"`) {
			t.Errorf("several %v: %s", several, got)
		}
		if b, err := os.ReadFile(file); err != nil || !strings.Contains(string(b), `棚の地図を見たい`) {
			t.Errorf("several %v: %v %s", several, err, b)
		}
		// A folder that can't be written is no reason to refuse the work.
		if err := os.RemoveAll(filepath.Join(top, ".jamlow")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(top, ".jamlow"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		r, err = c.CallTool(ctx, &mcp.CallToolParams{Name: "list", Arguments: map[string]any{"files": files}})
		if err != nil || r.IsError || !strings.Contains(r.Content[0].(*mcp.TextContent).Text, "jamlow-widget-") {
			t.Errorf("several %v: %v %+v", several, err, r)
		}
	}
}
