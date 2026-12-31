package backup

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Place says where the backup of a product stands. It is written to
// .jamlow/backup.json in the repository of the product, so that whoever has the
// repository finds the data without being told.
type Place struct {
	// Repository is owner/name of another repository, empty for the product's own.
	Repository string `json:"repository,omitempty"`
	// Folder is where the data stands in that repository, with slashes.
	Folder string `json:"folder"`
	// Public says that everybody can read the repository of the product.
	Public bool `json:"public,omitempty"`
	// None says that the person wants no backup, so that nobody asks again.
	None bool `json:"none,omitempty"`
}

// Own is the folder of the data in the repository of the product itself.
const Own = ".jamlow/data"

// marks holds one empty file, named by the time of the save. Each save takes
// the last one away, so that the newest of all branches can be told without
// their dates.
const marks = "saved"

func placeFile(top string) string { return filepath.Join(top, ".jamlow", "backup.json") }

// ReadPlace is nil where the product has no place yet. The first save may stand
// on a branch that is not merged yet, so all branches that were fetched count.
func ReadPlace(top string) (*Place, error) {
	b, err := os.ReadFile(placeFile(top))
	if errors.Is(err, fs.ErrNotExist) {
		if b = placeElsewhere(top); b == nil {
			return nil, nil
		}
		err = nil
	}
	if err != nil {
		return nil, err
	}
	p := &Place{}
	err = decode(b, p)
	if err == nil && p.None {
		return p, nil
	}
	if err != nil || !filepath.IsLocal(filepath.FromSlash(p.Folder)) || p.Folder == "." || p.Repository == "" && p.Public {
		return nil, fmt.Errorf("バックアップの保存先の設定を読み取れません: %s", placeFile(top))
	}
	return p, nil
}

// placeElsewhere is the place on the branch that was changed last among those that have one.
func placeElsewhere(top string) []byte {
	refs, err := git(top, "for-each-ref", "--sort=-committerdate", "--format=%(refname):./.jamlow/backup.json", "refs/heads", "refs/remotes")
	if err != nil || refs == "" {
		return nil
	}
	c := exec.Command("git", "-C", top, "cat-file", "--batch-check=%(objectname)")
	c.Stdin = strings.NewReader(refs + "\n")
	b, err := c.Output()
	if err != nil {
		return nil
	}
	for id := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		if strings.HasSuffix(id, " missing") {
			continue
		}
		if b, err := exec.Command("git", "-C", top, "cat-file", "blob", id).Output(); err == nil {
			return b
		}
	}
	return nil
}

// Here tells whether this branch already names the place.
func Here(top string) bool {
	_, err := os.Stat(placeFile(top))
	return err == nil
}

// Keep writes the place, and keeps out of git what must not be in a public repository.
func (p *Place) Keep(top string) error {
	b, err := Encode(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(placeFile(top)), 0o755); err != nil {
		return err
	}
	if p.Public {
		if err := leaveOut(top, "page.json", "local.json", "restore/"); err != nil {
			return err
		}
	}
	return os.WriteFile(placeFile(top), b, 0o644)
}

// leaveOut adds the rules that .jamlow/.gitignore does not have yet, and keeps
// those that somebody else wrote.
func leaveOut(top string, rules ...string) error {
	file := filepath.Join(top, ".jamlow", ".gitignore")
	b, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	s, has := string(b), strings.Fields(string(b))
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	for _, r := range rules {
		if !slices.Contains(has, r) {
			s += r + "\n"
		}
	}
	if s == string(b) {
		return nil
	}
	return os.WriteFile(file, []byte(s), 0o644)
}

// local holds where the other repository stands on this computer. It is never
// committed.
type local struct {
	Repository string `json:"repository"`
}

func localFile(top string) string { return filepath.Join(top, ".jamlow", "local.json") }

// Remember keeps a repository that does not stand beside the product's, so that
// it has to be told only once.
func (p *Place) Remember(top, repository string) error {
	if repository == "" || p.Repository == "" || filepath.Dir(Root(repository)) == filepath.Dir(top) {
		return nil
	}
	b, err := Encode(local{Root(repository)})
	if err != nil {
		return err
	}
	// The path of somebody's computer never goes to the repository, whoever
	// wrote its rules.
	if err := leaveOut(top, "local.json"); err != nil {
		return err
	}
	return os.WriteFile(localFile(top), b, 0o644)
}

// Ignored tells which of these files git would not take.
func Ignored(top string, files ...string) []string {
	l := []string{}
	for _, f := range files {
		if _, err := git(top, "check-ignore", "-q", f); err == nil {
			l = append(l, f)
		}
	}
	return l
}

func git(dir string, args ...string) (string, error) {
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

// Origin is owner/name of the repository a folder belongs to, empty without one.
func Origin(dir string) string {
	link, err := git(dir, "remote", "get-url", "origin")
	if err != nil || link == "" {
		return ""
	}
	l := strings.FieldsFunc(strings.TrimSuffix(strings.TrimSuffix(link, "/"), ".git"), func(r rune) bool { return r == '/' || r == ':' || r == '\\' })
	if len(l) < 2 {
		return ""
	}
	return strings.Join(l[len(l)-2:], "/")
}

// Dir finds the folder of the data on this computer: in the product's own
// repository, in the one that was named, or in one that stands beside it.
func (p *Place) Dir(top, repository string) (string, error) {
	in := filepath.FromSlash(p.Folder)
	if p.Repository == "" {
		return filepath.Join(top, in), nil
	}
	near := []string{repository}
	if repository == "" {
		b, err := os.ReadFile(localFile(top))
		if k := (local{}); err == nil && decode(b, &k) == nil && strings.EqualFold(Origin(k.Repository), p.Repository) {
			near = []string{k.Repository}
		} else {
			repository = "beside"
		}
	}
	if repository == "beside" {
		all, _ := os.ReadDir(filepath.Dir(top))
		near = nil
		for _, d := range all {
			if at := filepath.Join(filepath.Dir(top), d.Name()); at != top {
				if _, err := os.Stat(filepath.Join(at, ".git")); err == nil {
					near = append(near, at)
				}
			}
		}
	}
	for _, at := range near {
		if strings.EqualFold(Origin(at), p.Repository) {
			root, err := git(at, "rev-parse", "--show-toplevel")
			return filepath.Join(filepath.FromSlash(root), in), err
		}
	}
	return "", fmt.Errorf("バックアップは、リポジトリ %s の %s にあります。このリポジトリを取得し、そのフォルダを repository に指定してください", p.Repository, p.Folder)
}

// Mark puts the time of this save in the place of the last one.
func Mark(dir string, at time.Time) error {
	if err := os.RemoveAll(filepath.Join(dir, marks)); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, marks), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, marks, strconv.FormatInt(at.UnixMilli(), 10)), nil, 0o644)
}

func newest(names []string) (t int64) {
	for _, n := range names {
		if i, err := strconv.ParseInt(path.Base(n), 10, 64); err == nil {
			t = max(t, i)
		}
	}
	return t
}

// Newest finds the last save among this folder and all branches that were
// fetched, since a save may stand on a branch that is not merged yet. The
// answer is a folder that holds it, to be removed with done.
func Newest(dir string) (from string, saved int64, branch string, done func(), err error) {
	done = func() {}
	names := []string{}
	here, _ := os.ReadDir(filepath.Join(dir, marks))
	for _, f := range here {
		names = append(names, f.Name())
	}
	saved = newest(names)
	// The folder may stand on another branch only.
	repo := dir
	for {
		if _, err := os.Stat(repo); err == nil || repo == filepath.Dir(repo) {
			break
		}
		repo = filepath.Dir(repo)
	}
	root, err := git(repo, "rev-parse", "--show-toplevel")
	if err != nil {
		return dir, saved, "", done, nil
	}
	if real, err := filepath.EvalSymlinks(repo); err == nil {
		dir = filepath.Join(real, strings.TrimPrefix(dir, repo))
	}
	in, err := filepath.Rel(filepath.FromSlash(root), dir)
	if err != nil {
		return "", 0, "", done, err
	}
	in = filepath.ToSlash(in)
	refs, err := git(root, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return "", 0, "", done, err
	}
	// One process asks for the marks of all branches, most of which are the same.
	names, ask := strings.Fields(refs), strings.Builder{}
	for _, r := range names {
		ask.WriteString(r + ":" + in + "/" + marks + "\n")
	}
	c := exec.Command("git", "-C", root, "cat-file", "--batch-check=%(objectname)")
	c.Stdin = strings.NewReader(ask.String())
	b, err := c.Output()
	if err != nil {
		return "", 0, "", done, err
	}
	seen := map[string]bool{}
	for i, id := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if strings.HasSuffix(id, " missing") || seen[id] || i >= len(names) {
			continue
		}
		seen[id] = true
		l, err := git(root, "ls-tree", "--name-only", "-z", id)
		if err != nil {
			continue
		}
		if t := newest(strings.Split(l, "\x00")); t > saved {
			saved, branch = t, names[i]
		}
	}
	if branch == "" {
		return dir, saved, "", done, nil
	}
	b, err = exec.Command("git", "-C", root, "archive", "--format=tar", branch, in).Output()
	if err != nil {
		return "", 0, "", done, err
	}
	to, err := os.MkdirTemp("", "jamlow-")
	if err != nil {
		return "", 0, "", done, err
	}
	done = func() { os.RemoveAll(to) }
	if err := unpack(b, to); err != nil {
		done()
		return "", 0, "", func() {}, err
	}
	return filepath.Join(to, filepath.FromSlash(in)), saved, strings.TrimPrefix(strings.TrimPrefix(branch, "refs/heads/"), "refs/remotes/"), done, nil
}

func unpack(b []byte, to string) error {
	r := tar.NewReader(bytes.NewReader(b))
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(h.Name)
		if h.Typeflag != tar.TypeReg || !filepath.IsLocal(name) {
			continue
		}
		if err := os.MkdirAll(filepath.Join(to, filepath.Dir(name)), 0o755); err != nil {
			return err
		}
		f, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(to, name), f, 0o644); err != nil {
			return err
		}
	}
}

// Lost are the items, plans, wishes and results of the backup that the data does
// not hold. None of them is ever deleted while its item is adopted or done: the
// list was cut off, or belongs to another page.
func Lost(dir string, d Data) ([]string, error) {
	l := []string{}
	for _, c := range []string{"items", "plans", "wishes", "runs"} {
		kept, err := collection(filepath.Join(dir, c))
		if err != nil {
			return nil, err
		}
		for id := range kept {
			// A wish has the id the page gave it until Claude has sorted it.
			if d[c][id] != nil || c == "wishes" && !strings.HasPrefix(id, "W-") {
				continue
			}
			// A result goes away when its item goes back to its plans.
			if state, _ := d["answers"][id]["state"].(string); c == "runs" && state != "check" && state != "done" {
				continue
			}
			l = append(l, c+"/"+id)
		}
	}
	slices.Sort(l)
	return l, nil
}

// Root is the top of the repository a folder belongs to, empty without one.
func Root(dir string) string {
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return ""
	}
	return filepath.FromSlash(root)
}
