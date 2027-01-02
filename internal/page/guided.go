package page

import (
	"fmt"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/guide"
)

// Common is a kind of the principles that every product has in common.
type Common struct {
	Kind string `json:"kind"`
	File string `json:"file"`
	Text string `json:"text,omitempty" jsonschema:"left out where a step before this one returned it already"`
}

// worded tells whether nothing but words or looks changes: then only what always
// holds is given, and nothing has to be told about it.
func worded(plan backup.Doc, answers []backup.Doc) bool {
	return field(object(plan, "aim"), "none") != "" && !slices.ContainsFunc(answers, func(a backup.Doc) bool { return len(array(object(a, "design"), "patterns")) > 0 })
}

// adopted is the plan that is built, and every plan before one is adopted.
func (p *Page) adopted(id string) []backup.Doc {
	name := field(p.data["answers"][id], "answer")
	if name == "" {
		return array(p.data["plans"][id], "answers")
	}
	return slices.DeleteFunc(array(p.data["plans"][id], "answers"), func(a backup.Doc) bool { return field(a, "name") != name })
}

// followed are the common principles that a plan says it was made by.
func followed(plan backup.Doc) (l []string) {
	for _, k := range array(object(plan, "checked"), "principles") {
		if n := field(k, "name"); guide.Is(n) {
			l = append(l, n)
		}
	}
	return l
}

// guided tells the kinds of principles for a step of this item. Whoever makes a
// plan gets all of theirs: the plan that is stored may be the one to be replaced.
func (p *Page) guided(id string) func([]string) []string {
	return func(members []string) []string {
		planning := slices.ContainsFunc(members, func(m string) bool { return m == "dig" || m == "jam" || m == "mix" })
		return guide.For(members, !planning && worded(p.data["plans"][id], p.adopted(id)))
	}
}

// commons are the kinds the step that begins rests on. Those that were
// returned with an earlier step of the same work come without their text.
func commons(now, before []string) (l []Common) {
	for _, id := range now {
		name, text := guide.Text(id)
		if slices.Contains(before, id) {
			text = ""
		}
		l = append(l, Common{name, guide.File(id), text})
	}
	return l
}

// older tells whether the plan of this item was made, or begun, before the
// principles were given with each step: nothing is asked of it then. The work
// that is open tells it. Without one, a plan that was compared is older.
func (p *Page) older(id string) bool {
	of, open := []string{id}, false
	for _, f := range array(p.data["items"][id], "from") {
		of = append(of, field(f, "wish"))
	}
	for _, o := range of {
		if d := p.data["doing"][o]; d != nil && len(values(d, "roles")) > 0 {
			if open = true; len(values(d, "kinds")) == 0 {
				return true
			}
		}
	}
	return !open && object(p.data["items"][id], "compared") != nil
}

// unprincipled tells that a plan does not say which of the common principles it
// was made by. was is the page before, where the work on the plan is still open.
func (p *Page) unprincipled(id string, was *Page) string {
	plan := p.data["plans"][id]
	if worded(plan, array(plan, "answers")) || was.older(id) || len(followed(plan)) > 0 {
		return ""
	}
	return "使った原則：checked の principles に、案を決めるときに使った共通の原則の名前（name、文のまま）と、その原則から決めたこと（how）を書く。原則は work の principles で届く。一覧は common.md"
}

// unapplied tells which of the principles that the plan names a result says nothing about.
func (p *Page) unapplied(id string, then backup.Data) (bad []string) {
	if len(values(p.data["doing"][id], "kinds")) == 0 || worded(then["plans"][id], p.adopted(id)) {
		return nil
	}
	said := []string{}
	for _, k := range array(object(then["runs"][id], "inside"), "principles") {
		said = append(said, field(k, "name"))
	}
	use := followed(then["plans"][id])
	for _, n := range use {
		if !slices.Contains(said, n) {
			bad = append(bad, fmt.Sprintf("runs/%s：inside.principles に、案で使った原則「%s」への対応（name と how）を書いてから、受け入れを依頼する", id, n))
		}
	}
	if len(use) == 0 && !slices.ContainsFunc(said, guide.Is) {
		bad = append(bad, fmt.Sprintf("runs/%s：inside.principles に、使った共通の原則の名前（name）と対応（how）を書いてから、受け入れを依頼する。原則は work の principles で届く", id))
	}
	return bad
}

// recall names the principles of the plan that is built.
func recall(l []string) string {
	if len(l) == 0 {
		return ""
	}
	return "（採用した案で使った原則：" + strings.Join(l, "、") + "。この原則で決めたことを、実装と検証でも守る）"
}
