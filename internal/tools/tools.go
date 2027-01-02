// Package tools holds what the tools, the command line and the commands of the
// six say about themselves. tools.json is the one place for it: the MCP server
// and the help read it here, and web/page/format.mjs makes the documents of the
// skill, the files of the commands and the picture in the README from it.
package tools

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

//go:embed tools.json
var written []byte

// When are collections that a tool needs only for some of what it does.
type When struct {
	Kinds []string `json:"kinds"`
	On    string   `json:"on"`
}

// Tool is a tool of the server, which is a command of the app too.
type Tool struct {
	Name  string `json:"name"`
	About string `json:"about"`
	// Reads is data (what has changed is enough), all (every collection) or none.
	Reads   string   `json:"reads"`
	Also    []string `json:"also"`
	When    []When   `json:"when"`
	Example string   `json:"example"`
	// Next is what to do after it was refused.
	Next string `json:"next"`
}

// Press is one operation of the person.
type Press struct {
	Do   string   `json:"do"`
	Does string   `json:"does"`
	Need []string `json:"need"`
	// Any are values of which one is enough, May those that can be left out.
	Any  []string          `json:"any"`
	May  []string          `json:"may"`
	What map[string]string `json:"what"`
	// Words are the kinds of what that need the words of the person.
	Words []string `json:"words"`
	// Whole are the kinds of what that are about everything, without an id.
	Whole   []string       `json:"whole"`
	Example map[string]any `json:"example"`
}

// Plain is what a command is for, as an answer tells it.
type Plain struct {
	Name  string `json:"name"`
	Does  string `json:"does"`
	First string `json:"first" jsonschema:"what is done first"`
	Gives string `json:"gives" jsonschema:"what the person gets"`
	Until string `json:"until" jsonschema:"where it ends: go no further"`
}

// Command is how the person begins with one of the six.
type Command struct {
	Plain
	Who string `json:"who"`
}

var all = func() (a struct {
	Always   []string          `json:"always"`
	Proven   []string          `json:"proven"`
	Tools    []Tool            `json:"tools"`
	Values   map[string]string `json:"values"`
	Presses  []Press           `json:"presses"`
	Commands []Command         `json:"commands"`
}) {
	if err := json.Unmarshal(written, &a); err != nil {
		panic(err)
	}
	return
}()

// Always are read before every operation, and Proven are those of which the
// events tell whether they have changed since they were read.
func Always() []string { return all.Always }
func Proven() []string { return all.Proven }

// Names are those of the six commands.
func Names() (l []string) {
	for _, c := range all.Commands {
		l = append(l, c.Name)
	}
	return l
}

// Commanded is the command of this name.
func Commanded(name string) (Command, bool) {
	name = strings.TrimPrefix(strings.TrimPrefix(name, "/"), "jamlow:")
	i := slices.IndexFunc(all.Commands, func(c Command) bool { return c.Name == name || c.Who == name })
	if i < 0 {
		return Command{}, false
	}
	return all.Commands[i], true
}

// Of is the tool of this name.
func Of(name string) Tool {
	i := slices.IndexFunc(all.Tools, func(t Tool) bool { return t.Name == name })
	if i < 0 {
		panic("tools.json has no " + name)
	}
	return all.Tools[i]
}

// Description is what the server and the help say about a tool.
func (t Tool) Description() string {
	s := t.About
	if t.Name == "press" {
		s += " do is one of: " + presses()
	}
	return s
}

// Kinds tells which collections the tool needs.
func (t Tool) Kinds() string {
	l := []string{}
	switch t.Reads {
	case "data":
		l = append(l, "always "+strings.Join(append(slices.Clone(all.Always), t.Also...), ", "), "of "+strings.Join(all.Proven, ", ")+" those not read before or named by read in the last answer")
	case "all":
		l = append(l, "always "+strings.Join(append(slices.Clone(all.Proven), all.Always...), ", "))
	}
	for _, w := range t.When {
		l = append(l, w.On+" also "+strings.Join(w.Kinds, ", "))
	}
	return strings.Join(l, "; ")
}

func presses() string {
	l := []string{}
	for _, p := range all.Presses {
		in := []string{}
		for _, v := range p.Need {
			if v == "what" {
				what := []string{}
				for _, k := range slices.Sorted(maps.Keys(p.What)) {
					what = append(what, k+" "+p.What[k])
				}
				v = "what = " + strings.Join(what, " / ")
			}
			in = append(in, v)
		}
		if len(p.Any) > 0 {
			in = append(in, strings.Join(p.Any, "か"))
		}
		for _, w := range p.Words {
			in = append(in, w+" は text も")
		}
		for _, v := range p.May {
			if len(p.Words) == 0 || v != "text" {
				in = append(in, v+"（省略可）")
			}
		}
		s := p.Do + "：" + p.Does
		if len(in) > 0 {
			s += "（" + strings.Join(in, "、") + "）"
		}
		l = append(l, s)
	}
	for _, v := range []string{"id", "name", "text", "old", "olds", "folds"} {
		l = append(l, v+" = "+all.Values[v])
	}
	return strings.Join(l, "; ")
}

// given tells whether a press has this value.
func given(p rules.Press, name string) bool {
	text := map[string]string{"id": p.ID, "name": p.Name, "text": p.Text, "old": p.Old, "what": p.What}
	switch name {
	case "ids":
		// An empty order is an order too, as it has always been.
		return p.IDs != nil
	case "picks":
		return len(p.Picks) > 0
	}
	return strings.TrimSpace(text[name]) != ""
}

// Missing tells what an operation lacks: the values, and how it is written. The
// rules refuse it too, but do not know what the values are called here.
func Missing(p rules.Press) (why string, values []string, next string) {
	i := slices.IndexFunc(all.Presses, func(x Press) bool { return x.Do == p.Do })
	if i < 0 {
		names := []string{}
		for _, x := range all.Presses {
			names = append(names, x.Do+"（"+x.Does+"）")
		}
		return "press の do に「" + p.Do + "」はありません。", []string{"do"}, "次のどれかを do に指定してください：" + strings.Join(names, "、")
	}
	is := all.Presses[i]
	for _, v := range is.Need {
		if !given(p, v) && !(v == "id" && slices.Contains(is.Whole, p.What)) {
			values = append(values, v)
		}
	}
	if len(is.Any) > 0 && !slices.ContainsFunc(is.Any, func(v string) bool { return given(p, v) }) {
		values = append(values, is.Any[0])
	}
	if slices.Contains(is.Words, p.What) && !given(p, "text") {
		values = append(values, "text")
	}
	what := ""
	if len(is.What) > 0 {
		l := []string{}
		for _, k := range slices.Sorted(maps.Keys(is.What)) {
			l = append(l, k+"（"+is.What[k]+"）")
		}
		what = "what は、" + strings.Join(l, "、") + " のどれか。"
	}
	if p.What != "" && len(is.What) > 0 && is.What[p.What] == "" {
		return "「" + is.Does + "」の what に「" + p.What + "」はありません。", []string{"what"}, what + "例：" + example(is.Example)
	}
	if len(values) == 0 {
		return "", nil, ""
	}
	named := []string{}
	for _, v := range values {
		named = append(named, v+"（"+all.Values[v]+"）")
	}
	return "「" + is.Does + "」に必要な値がありません：" + strings.Join(named, "、"), values, what + "例：" + example(is.Example)
}

func example(v map[string]any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
