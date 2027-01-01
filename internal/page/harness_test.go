package page

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// plugin makes one with a skill, an agent and a hook.
func plugin(t *testing.T, dir, version string) {
	put(t, dir+"/.claude-plugin/plugin.json", `{"name":"library","version":"`+version+`"}`)
	put(t, dir+"/skills/lend/SKILL.md", "")
	put(t, dir+"/agents/clerk.md", "")
	put(t, dir+"/hooks/hooks.json", `{"hooks":{"Stop":[{"hooks":[{"command":"python3 ${X}/hooks/check_due.py"}]}]}}`)
}

func TestPluginsInUseAreFound(t *testing.T) {
	for _, l := range []struct{ own, other string }{{"jamlow", "library"}, {"a/jamlow/0.1.0", "b/library/1.10.0"}} {
		dir := t.TempDir()
		put(t, filepath.Join(dir, l.own, ".claude-plugin/plugin.json"), `{"name":"jamlow","version":"0.1.0"}`)
		plugin(t, filepath.Join(dir, l.other), "1.10.0")
		if strings.Contains(l.other, "1.10.0") {
			plugin(t, filepath.Join(dir, "b/library/1.9.0"), "1.9.0")
		}
		got := Installed(filepath.Join(dir, l.own, "app"))["library"]
		if got.Version != "1.10.0" || fmt.Sprint(got.Has) != "[check_due clerk lend]" {
			t.Fatalf("%s: %+v", l.own, got)
		}
	}
	if got := Installed(t.TempDir()); got != nil {
		t.Fatal(got)
	}
}

func TestThePictureIsComparedWithThePlugins(t *testing.T) {
	at := func(area string) *Harness {
		return read(t, map[string]string{"items": item, "plans": plan, "product": `{"id":"harness","version":4,"data":{"at":1,"parts":[],"links":[],"areas":[` + area + `]}}`}).Drawn(map[string]Plugin{"library": {"1.10.0", []string{"clerk", "lend"}}})
	}
	area := func(version, has, more string) string {
		return `{"name":"図書館","box":[0,0,1,1],"plugin":"library","version":"` + version + `","has":[` + has + `]` + more + `}`
	}
	if h := at(area("1.10.0", `"clerk","lend"`, "")); h != nil {
		t.Fatalf("nothing differs: %+v", h)
	}
	if h := at(area("1.9.0", `"clerk","lend"`, "")); h == nil || len(h.Gaps) != 0 || len(stateOf(h.Writes)) != 1 || !strings.Contains(fmt.Sprint(h.Writes[0].Data), "version:1.10.0") || fmt.Sprint(h.Writes[0].Version) != "4" {
		t.Fatalf("only the version: %+v", h)
	}
	h := at(area("1.9.0", `"clerk","old"`, ""))
	if h == nil || fmt.Sprint(h.Gaps) != "[lend：構成図にない old：プラグインにない]" || len(stateOf(h.Writes)) != 1 || !strings.Contains(fmt.Sprint(h.Writes[0].Data), "version:1.9.0") {
		t.Fatalf("both ways: %+v", h)
	}
	if h = at(area("1.9.0", `"clerk","old"`, `,"gaps":["lend：構成図にない","old：プラグインにない"]`)); h == nil || len(h.Gaps) != 2 || h.Writes != nil {
		t.Fatalf("told already: %+v", h)
	}
	if h = at(area("1.10.0", `"clerk","lend"`, `,"gaps":["old：プラグインにない"]`)); h == nil || h.Gaps != nil || strings.Contains(fmt.Sprint(h.Writes[0].Data), "gaps") {
		t.Fatalf("corrected: %+v", h)
	}
	for _, a := range []string{area("2.0.0", `"old"`, ""), `{"name":"図書館","box":[0,0,1,1]}`, `{"name":"駅","box":[0,0,1,1],"plugin":"station","has":["x"]}`} {
		if h = at(a); h != nil {
			t.Fatalf("%s: %+v", a, h)
		}
	}
}

func TestWhatIsComparedIsDrawn(t *testing.T) {
	doc := func(made string) map[string]any {
		return map[string]any{"at": 1798000000000.0, "links": []any{}, "parts": []any{map[string]any{"id": "a", "name": "Skill", "box": []any{0.0, 0.0, 1.0, 1.0}, "made": []any{map[string]any{"name": "手順", "rows": []any{map[string]any{"name": made}}}}}}, "areas": []any{map[string]any{"name": "図書館", "box": []any{0.0, 0.0, 1.0, 1.0}, "plugin": "library", "has": []any{"lend"}}}}
	}
	p := read(t, map[string]string{"items": item, "plans": plan, "product": `{"id":"page","version":1,"data":{"version":"0.1.0","at":1}}`})
	if r, err := p.Store([]Change{{"set", "product/harness", doc("lend")}}, now0); err != nil || r.Refused != "" {
		t.Fatal(r, err)
	}
	if r, err := p.Store([]Change{{"set", "product/harness", doc("other")}}, now0); err != nil || !strings.Contains(r.Refused, "「lend」が、部分の made にない") {
		t.Fatal(r, err)
	}
}
