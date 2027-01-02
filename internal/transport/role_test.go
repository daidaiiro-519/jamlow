package transport

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Each of the six has a document that says what it does, when it is done and
// what it hands on, and every link in it leads to a file.
func TestTheDocumentsOfTheSix(t *testing.T) {
	dir := "../../plugins/jamlow/skills/jamlow/details/members"
	link := regexp.MustCompile(`\]\(([^)#]+)\)`)
	for _, m := range []string{"dig", "jam", "mix", "flow", "live", "tune"} {
		if filepath.Base(Role(m)) != m+".md" {
			t.Error(Role(m))
		}
		b, err := os.ReadFile(filepath.Join(dir, m+".md"))
		if err != nil {
			t.Error(err)
			continue
		}
		for _, part := range []string{"## 進め方\n", "## 完了条件\n", "渡す物\n"} {
			if !strings.Contains(strings.ReplaceAll(string(b), "\r\n", "\n"), part) {
				t.Errorf("%s: no %s", m, part)
			}
		}
		for _, l := range link.FindAllStringSubmatch(string(b), -1) {
			if _, err := os.Stat(filepath.Join(dir, l[1])); err != nil {
				t.Errorf("%s: %v", m, err)
			}
		}
	}
}
