package page

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What the person asked for on the page is told until it is fetched, or until
// the reason why it could not be had is on the page.
func TestThePictureAPersonAskedForIsTold(t *testing.T) {
	for name, c := range map[string]struct {
		product string
		want    int64
	}{
		"not asked for":    {"", 0},
		"asked for":        {`{"id":"icon","version":1,"data":{"asked":7}}`, 7},
		"could not be had": {`{"id":"icon","version":1,"data":{"asked":7,"why":"GitHubに接続していません。"}}`, 0},
	} {
		got := read(t, map[string]string{"items": item, "plans": plan, "product": c.product}).Listed().Icon
		if c.want == 0 && got != nil || c.want != 0 && (got == nil || got.Asked != c.want) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// The name and the picture of a person are in no repository, even where their
// data was read with the rest.
func TestAPersonIsNotSaved(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	file := filepath.Join(t.TempDir(), "person")
	if err := os.WriteFile(file, []byte(`{"id":"me","version":1,"data":{"name":"としょかんの人","use":"photo","photo":"data:image/png;base64,QUJD","at":1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	with, l := library(), []File{{"person", file}}
	for _, c := range Whole {
		path := ""
		if with[c] != "" {
			path = filepath.Join(t.TempDir(), c)
			if err := os.WriteFile(path, []byte(with[c]), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		l = append(l, File{c, path})
	}
	p, err := Read(l, Whole...)
	if err != nil {
		t.Fatal(err)
	}
	save(t, p, top, Saving{Visibility: "private"}, 5)
	files := 0
	if err := filepath.WalkDir(filepath.Dir(top), func(at string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(at)
		if strings.Contains(string(b), "読みたい本が見つかる") {
			files++
		}
		if s := string(b); strings.Contains(s, "としょかんの人") || strings.Contains(s, "QUJD") {
			t.Error("the person is in", at)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Error("nothing was saved")
	}
}
