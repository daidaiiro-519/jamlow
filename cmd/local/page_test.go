package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/page"
)

const mine, other = "https://claude.ai/artifact/mine", "https://claude.ai/artifact/other"

// Every project has a page of its own. One that has none is told so, and never
// gets the backlog of another project. Older versions noted a page in the home folder.
func TestConnectionPerProject(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	folder := func(name string) string {
		dir := filepath.Join(h, name)
		if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	page := func(dir string) string {
		t.Helper()
		t.Setenv("CLAUDE_PROJECT_DIR", dir)
		c, err := readConnection()
		if err != nil {
			t.Fatal(err)
		}
		return c.Page
	}
	a, b := folder("a"), folder("b")
	t.Setenv("CLAUDE_PROJECT_DIR", a)
	if _, err := connect(mine); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(a, "deep", "er"), 0o755); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{a: mine, filepath.Join(a, "deep", "er"): mine, b: ""} {
		if got := page(dir); got != want {
			t.Errorf("%s: %q, want %q", dir, got, want)
		}
	}
	// The folder above holds several repositories: the pages of those that have
	// one are named, and none of them is taken for the folder's own.
	t.Setenv("CLAUDE_PROJECT_DIR", h)
	c, err := readConnection()
	if err != nil || c == nil || c.Page != "" || len(c.Among) != 1 || c.Among[0].Name != "a" || c.Among[0].Page != mine {
		t.Errorf("%+v %v", c, err)
	}
	if err := os.MkdirAll(filepath.Join(h, ".jamlow"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h, ".jamlow", "page.json"), []byte(`{"page":"`+other+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{a: mine, b: "", h: ""} {
		if got := page(dir); got != want {
			t.Errorf("with a page noted in the home folder, %s: %q, want %q", dir, got, want)
		}
	}
}

func TestOperationsAreNotedOnlyWhereThereIsAPage(t *testing.T) {
	cache := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, cache)
	}
	dir := t.TempDir()
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	notes := func() int {
		l, _ := filepath.Glob(filepath.Join(cache, "jamlow", "operations", "*.jsonl"))
		return len(l)
	}
	one := `{"hook_event_name":"PostToolUse","session_id":"s","tool_name":"Bash"}`
	hook(strings.NewReader(one))
	if notes() != 0 {
		t.Error("noted without a page")
	}
	if _, err := connect("https://claude.ai/artifact/abc"); err != nil {
		t.Fatal(err)
	}
	hook(strings.NewReader("broken"))
	hook(strings.NewReader(one))
	if notes() != 1 {
		t.Error("not noted")
	}
}

// What older versions kept on this PC is read from its usual places. Where the
// data is in WSL, the files left on Windows are not taken for the newest.
func TestKept(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	for path, in := range map[string]string{".jamlow/continuity.sqlite3": "product", ".jamlow/continuity.sqlite3.harness.sqlite3": "harness", ".relay/backlog.db": "relay"} {
		path = filepath.Join(h, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", path)
		if err == nil {
			_, err = db.Exec("CREATE TABLE jamlow_selection (slot INTEGER PRIMARY KEY, item TEXT); INSERT INTO jamlow_selection VALUES(1,'" + in + "')")
		}
		if err == nil {
			err = db.Close()
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	want := []page.Kept{}
	for _, in := range []string{"product", "harness", "relay"} {
		want = append(want, page.Kept{In: in, Table: "selection", Key: "item", Payload: in})
	}
	if rows, err := kept(context.Background()); err != nil || !slices.Equal(rows, want) {
		t.Errorf("%+v %v", rows, err)
	}
	if err := os.WriteFile(filepath.Join(h, ".jamlow", "wsl.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if rows, err := kept(context.Background()); err == nil {
		t.Errorf("read on Windows: %+v", rows)
	}
}
