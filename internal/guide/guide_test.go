package guide

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// Every stage is given the common principles, and those of its members.
func TestFor(t *testing.T) {
	for who, want := range map[string]string{"dig": "common thinking", "jam": "common thinking design security look", "mix": "common thinking checking", "flow": "common design security look", "live": "common security checking look", "tune": "common"} {
		if got := strings.Join(For([]string{who}, false), " "); got != want {
			t.Errorf("%s: %s", who, got)
		}
		if got := For([]string{who}, true); len(got) != 1 || got[0] != Common {
			t.Errorf("%s, plain: %v", who, got)
		}
	}
}

// What is given stays short, names documents that are there, and names no source.
func TestText(t *testing.T) {
	size, skill := 0, "../../plugins/jamlow/skills/jamlow/details"
	for _, id := range For([]string{"jam", "mix"}, false) {
		name, text := Text(id)
		size += utf8.RuneCountInString(text)
		if _, err := os.Stat(filepath.Join(skill, File(id))); name == "" || err != nil {
			t.Error(id, err)
		}
		for _, s := range strings.Split(text, "場面の例（")[1:] {
			if _, err := os.Stat(filepath.Join(skill, "../references/principles", s[:strings.Index(s, "）")])); err != nil {
				t.Error(err)
			}
		}
	}
	if size > 4200 {
		t.Errorf("all stages together get %d letters", size)
	}
	t.Log(size)
	for _, name := range []string{"人が決め、結果に責任を持つ", "守る条件は、データを変える所で守る"} {
		if !Is(name) {
			t.Error(name)
		}
	}
	if Is("原則") {
		t.Error("原則")
	}
	if strings.Contains(string(written), "ナレッジ") {
		t.Error("a source")
	}
}
