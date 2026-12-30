package format

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAColourOutsideTheTokensIsNamedWithTheNearest(t *testing.T) {
	for _, c := range [][]string{
		{`<style>p{color:#28569a}</style>`, "色 #28569a：", "var(--focus)"},
		{`<p style="color:#07594f">`, "色 #07594f：", "「主な操作」var(--main)"},
		{`<i style="background:rgb(7,89,79)">`, "色 rgb(7,89,79)：", "var(--main)"},
		{`<i style="background:hsl(173 85% 19%)">`, "色 hsl(173 85% 19%)：", "var(--main)"},
		{`<i style="box-shadow:0 1px #0003">`, "色 #0003：", "var(--shade-soft)"},
		{`<path fill="white"/>`, "色 white：", "var(--white)"},
		{`p{font-size:13.6px}`, "文字の大きさ 13.6px：", "var(--size-text)"},
		{`p{font:700 21px/1.4 serif}`, "文字の大きさ 21px：", "var(--size-top)"},
		{`<p style="color:var(--main);font-size:var(--size-text)">`},
		{`<style>:root{--own-sale:#8a3aa0}p{color:var(--own-sale)}</style>`},
		{`<img src="data:image/svg+xml,#07594f"><use href="#add"/><i style='background:url("data:image/svg+xml,<path fill=\'white\'/>")'/><p fill="url(#fff)">&#123;</p>`},
	} {
		l := Look(c[0])
		if len(l) != min(1, len(c)-1) || len(l) == 1 && !(strings.HasPrefix(l[0], c[1]) && strings.HasSuffix(l[0], c[2])) {
			t.Errorf("%s: %q", c[0], l)
		}
	}
}

func TestAPictureOfAPrincipleUsesOnlyNamesThatExist(t *testing.T) {
	doc := map[string]any{"list": []any{map[string]any{"id": "PR-01", "pic": `<svg viewBox="0 0 160 100"><path fill="var(--hill)"/><path fill="var(--hill9)"/><path fill="var(--hill9)"/></svg>`}}}
	if l := Looks("product", doc); len(l) != 1 || !strings.Contains(l[0], "var(--hill9)") {
		t.Errorf("%q", l)
	}
}

func TestThePageUsesOnlyTheTokens(t *testing.T) {
	const web = "../../web/page"
	err := filepath.WalkDir(web+"/src", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), "format") || !strings.Contains(" .svelte .css .ts .html .json ", " "+filepath.Ext(path)+" ") {
			return err
		}
		b, err := os.ReadFile(path)
		for _, s := range Look(string(b)) {
			t.Errorf("%s: %s", path, s)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(web + "/vite.config.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range Look(string(b)) {
		t.Errorf("vite.config.mjs: %s", s)
	}
}
