package page

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Harness is what the picture of the harness no longer says rightly.
type Harness struct {
	Gaps []string `json:"gaps,omitempty" jsonschema:"where the plugins in use differ from product/harness: correct it at a break of the work, as structure.md describes"`
	// Writes tell the page the versions in use and what differs.
	Writes []Write `json:"writes,omitempty" jsonschema:"send these in one call, so that the page shows the versions in use and what differs"`
}

// Plugin is one in use here, with the names of its skills, agents and hooks.
type Plugin struct {
	Version string
	Has     []string
}

var script = regexp.MustCompile(`([\w-]+)\.(?:py|sh|js|mjs|ts)\b`)

// Installed finds the plugins next to the one this app came with. Each stands in
// a folder of its own, on a PC with one more folder for the version.
func Installed(app string) map[string]Plugin {
	root := app
	for !exists(filepath.Join(root, ".claude-plugin/plugin.json")) {
		up := filepath.Dir(root)
		if up == root || app == "" {
			return nil
		}
		root = up
	}
	found := map[string]Plugin{}
	for _, near := range []string{"../*", "../../../*/*/*"} {
		dirs, _ := filepath.Glob(filepath.Join(root, near))
		for _, dir := range dirs {
			var said struct{ Name, Version string }
			b, err := os.ReadFile(filepath.Join(dir, ".claude-plugin/plugin.json"))
			if err != nil || json.Unmarshal(b, &said) != nil || said.Name == "" {
				continue
			}
			if old, is := found[said.Name]; !is || older(old.Version, said.Version) {
				found[said.Name] = Plugin{said.Version, holds(dir)}
			}
		}
	}
	return found
}

func exists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

func holds(dir string) []string {
	names := map[string]bool{}
	skills, _ := filepath.Glob(filepath.Join(dir, "skills/*/SKILL.md"))
	for _, f := range skills {
		names[filepath.Base(filepath.Dir(f))] = true
	}
	agents, _ := filepath.Glob(filepath.Join(dir, "agents/*.md"))
	for _, f := range agents {
		names[strings.TrimSuffix(filepath.Base(f), ".md")] = true
	}
	hooks, _ := os.ReadFile(filepath.Join(dir, "hooks/hooks.json"))
	for _, m := range script.FindAllSubmatch(hooks, -1) {
		names[string(m[1])] = true
	}
	return slices.Sorted(maps.Keys(names))
}

// Drawn compares the picture of the harness with the plugins in use. A plugin
// that is not here, or is older here than in the picture, tells nothing.
func (p *Page) Drawn(in map[string]Plugin) *Harness {
	h, changed, areas := &Harness{}, false, []any{}
	for _, was := range array(p.data["product"]["harness"], "areas") {
		a, name := backup.Doc(maps.Clone(was)), field(was, "plugin")
		areas = append(areas, a)
		now, here := in[name]
		if name == "" || !here || older(now.Version, field(was, "version")) {
			continue
		}
		var drawn, said, gaps []string
		for _, l := range []struct {
			key string
			to  *[]string
		}{{"has", &drawn}, {"gaps", &said}} {
			list, _ := was[l.key].([]any)
			for _, x := range list {
				*l.to = append(*l.to, fmt.Sprint(x))
			}
		}
		for _, x := range now.Has {
			if !slices.Contains(drawn, x) {
				gaps = append(gaps, x+"：構成図にない")
			}
		}
		for _, x := range drawn {
			if !slices.Contains(now.Has, x) {
				gaps = append(gaps, x+"：プラグインにない")
			}
		}
		h.Gaps = append(h.Gaps, gaps...)
		if !slices.Equal(gaps, said) {
			changed = true
			if a["gaps"] = gaps; gaps == nil {
				delete(a, "gaps")
			}
		}
		if gaps == nil && field(was, "version") != now.Version {
			changed, a["version"] = true, now.Version
		}
	}
	if changed {
		h.Writes, _ = p.evented(rules.Event{At: time.Now().UnixMilli(), Kind: "store", By: rules.Claude}, Write{Op: "merge", Path: "product/harness", Data: backup.Doc{"areas": areas}})
	}
	if h.Gaps == nil && h.Writes == nil {
		return nil
	}
	return h
}

// undrawn are the names a picture claims to compare but shows nowhere.
func undrawn(d backup.Doc) (missing []string) {
	shown := map[string]bool{}
	for _, part := range array(d, "parts") {
		for _, m := range array(part, "made") {
			shown[field(m, "name")] = true
			for _, r := range array(m, "rows") {
				shown[field(r, "name")] = true
			}
		}
	}
	for _, a := range array(d, "areas") {
		list, _ := a["has"].([]any)
		for _, x := range list {
			if n := fmt.Sprint(x); !shown[n] {
				missing = append(missing, n)
			}
		}
	}
	return missing
}
