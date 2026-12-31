package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/page"
	"github.com/daidaiiro-519/jamlow/internal/sqlite"
)

// Once `jamlow connect` was run in a project, its backlog is the one on the
// page: every product has a page of its own. The app never reaches the network:
// Claude reads and writes the page's database, and this app decides with the
// page's rules.

type connection struct {
	Page string `json:"page"`
	// Among is set instead of Page in a folder that holds several repositories.
	Among []page.Repository `json:"-"`
}

var pageLink = regexp.MustCompile(`^https://claude\.ai/[A-Za-z0-9_/?=&.-]+$`)

// project is the folder whose backlog is meant: the top of the repository this
// was started in, else the folder itself.
func project() (string, error) { return folder("") }

// folder is the top of the repository a path belongs to, else the project.
func folder(named string) (string, error) {
	start := named
	if start == "" {
		start = os.Getenv("CLAUDE_PROJECT_DIR")
	} else if at, err := os.Stat(start); err != nil || !at.IsDir() || !filepath.IsAbs(start) {
		return "", fmt.Errorf("project に、プロダクトのフォルダの絶対パスを指定してください: %s", start)
	}
	if start == "" {
		var err error
		if start, err = os.Getwd(); err != nil {
			return "", err
		}
		// Run from the skill's own folder, nothing tells which project is meant.
		if app, err := os.Executable(); err == nil && isSkill(start, app) {
			return "", fmt.Errorf("プロジェクトが分かりません。プロジェクトのフォルダに移動し、絶対パスで実行してください：%s", app)
		}
	}
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			return start, nil
		}
	}
}

// isSkill tells whether a folder is that of the skill the app belongs to, or below it.
func isSkill(dir, app string) bool {
	top := filepath.Dir(filepath.Dir(app))
	if _, err := os.Stat(filepath.Join(top, "SKILL.md")); err != nil {
		return false
	}
	in, err := filepath.Rel(top, dir)
	return err == nil && in != ".." && !strings.HasPrefix(in, ".."+string(filepath.Separator))
}

// readConnection finds the page of the project. It is empty where the project has
// none yet: the backlog of another project is never shown instead.
func readConnection() (*connection, error) {
	top, err := project()
	if err != nil {
		return nil, err
	}
	h, err := home()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(top, ".jamlow", "page.json")
	if filepath.Dir(path) != h {
		if link, err := readPage(path); err != nil {
			return nil, err
		} else if link != "" {
			return &connection{Page: link}, nil
		}
	}
	repos, err := among(top)
	if err != nil {
		return nil, err
	}
	return &connection{Among: repos}, nil
}

// readPage returns the page a project is connected to, empty where it is not.
func readPage(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var c connection
	if json.Unmarshal(raw, &c) != nil || !pageLink.MatchString(c.Page) {
		return "", fmt.Errorf("画面との接続の設定を読み取れません: %s", path)
	}
	return c.Page, nil
}

// among finds the repositories with a page right below a folder that is not a
// repository itself. A cloud session that works on several starts in such one.
func among(top string) ([]page.Repository, error) {
	if _, err := os.Stat(filepath.Join(top, ".git")); err == nil {
		return nil, nil
	}
	below, err := os.ReadDir(top)
	if err != nil {
		return nil, err
	}
	var repos []page.Repository
	for _, d := range below {
		dir := filepath.Join(top, d.Name())
		if _, err := os.Stat(filepath.Join(dir, ".git")); !d.IsDir() || err != nil {
			continue
		}
		link, err := readPage(filepath.Join(dir, ".jamlow", "page.json"))
		if err != nil {
			return nil, err
		}
		if away := page.Away(dir); link != "" || away != "" {
			repos = append(repos, page.Repository{Name: d.Name(), Dir: dir, Page: link, Backup: away})
		}
	}
	return repos, nil
}

// findPage is what the MCP server asks at every call.
func findPage() (string, []page.Repository, error) {
	c, err := readConnection()
	if err != nil {
		return "", nil, err
	}
	return c.Page, c.Among, nil
}

func linkOf(top string) (string, error) { return readPage(filepath.Join(top, ".jamlow", "page.json")) }

func connect(named, link string) (string, error) {
	if !pageLink.MatchString(link) {
		return "", errors.New("Jamlowの画面のリンクを指定してください。例: jamlow connect --page https://claude.ai/artifact/…")
	}
	top, err := folder(named)
	if err != nil {
		return "", err
	}
	if repos, err := among(top); err != nil {
		return "", err
	} else if named == "" && len(repos) > 0 {
		return "", errors.New("このフォルダには複数のリポジトリがあります。project に、対象のリポジトリの絶対パスを指定してください")
	}
	h, err := home()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(top, ".jamlow")
	if dir == h {
		return "", errors.New("ホームのフォルダには接続できません。プロジェクトのフォルダで実行してください")
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	raw, err := json.Marshal(connection{Page: link})
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "page.json")
	if err = os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func home() (string, error) {
	h, err := os.UserHomeDir()
	return filepath.Join(h, ".jamlow"), err
}

// kept is everything that older versions stored on this PC, row by row. The
// files are only read.
func kept(ctx context.Context) ([]page.Kept, error) {
	h, err := home()
	if err != nil {
		return nil, err
	}
	// With this file, an older version on Windows kept its data in WSL.
	if _, err := os.Stat(filepath.Join(h, "wsl.json")); err == nil {
		return nil, errors.New("データはWSLに保存されています。importは、WSLで実行してください")
	}
	rows, product := []page.Kept{}, filepath.Join(h, "continuity.sqlite3")
	for _, f := range []struct{ in, path string }{
		{"product", product},
		{"harness", product + ".harness.sqlite3"},
		{"relay", filepath.Join(filepath.Dir(h), ".relay", "backlog.db")},
	} {
		if _, err := os.Stat(f.path); errors.Is(err, os.ErrNotExist) {
			continue
		}
		l, err := sqlite.Read(ctx, f.path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.path, err)
		}
		for _, r := range l {
			rows = append(rows, page.Kept{In: f.in, Table: r.Table, Key: r.Key, Version: r.Version, Kind: r.Kind, Payload: r.Payload, At: r.At})
		}
	}
	return rows, nil
}
