package rules

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Goal is kept as it is stored: a press changes a few fields and leaves the
// rest, such as a survey of each condition, exactly as it was.
type Goal map[string]any

func str(d map[string]any, k string) string { v, _ := d[k].(string); return v }

func conds(d map[string]any) []any { v, _ := d["conds"].([]any); return v }

func name(c any) string { d, _ := c.(map[string]any); return str(d, "name") }

func (g Goal) next() map[string]any { v, _ := g["next"].(map[string]any); return v }

// set tells whether a field holds something that counts as true.
func isSet(d map[string]any, k string) bool {
	switch v := d[k].(type) {
	case nil:
		return false
	case bool:
		return v
	case float64:
		return v != 0
	case string:
		return v != ""
	}
	return true
}

func whole(d map[string]any) bool {
	if str(d, "text") == "" || len(conds(d)) == 0 {
		return false
	}
	for _, c := range conds(d) {
		o, _ := c.(map[string]any)
		if _, list := o["items"].([]any); name(c) == "" || !list {
			return false
		}
	}
	return true
}

// Usable tells whether there is a goal, or at least a whole draft of the first.
func (g Goal) Usable() bool {
	return whole(g) || str(g, "text") == "" && isSet(g.next(), "fresh") && whole(g.next())
}

func less(a, b []any) []any {
	left := []any{}
	for _, c := range a {
		found := false
		for _, o := range b {
			found = found || name(o) == name(c)
		}
		if !found {
			left = append(left, c)
		}
	}
	return left
}

// Added are the conditions a draft would add.
func (g Goal) Added() []any { return less(conds(g.next()), conds(g)) }

// Removed are the conditions a draft would take away.
func (g Goal) Removed() []any {
	if g.next()["conds"] == nil {
		return []any{}
	}
	return less(conds(g), conds(g.next()))
}

func names(cs []any) []string {
	l := []string{}
	for _, c := range cs {
		l = append(l, name(c))
	}
	return l
}

// Sort is what the draft is: the goal after this one ("fresh"), only more
// conditions ("add"), or a change of the goal itself ("change").
func (g Goal) Sort() string {
	n := g.next()
	switch {
	case n == nil:
		return ""
	case isSet(n, "fresh"):
		return "fresh"
	case str(n, "text") == str(g, "text") && len(g.Added()) > 0 && len(g.Removed()) == 0:
		return "add"
	}
	return "change"
}

func list(d map[string]any, k string) []any {
	v, _ := d[k].([]any)
	return append([]any{}, v...)
}

// adopted is the goal once its draft is adopted. More conditions leave the goal
// itself, and the day it was adopted, as they were.
func (g Goal) adopted(t int64) Goal {
	n := g.next()
	to := Goal{"text": n["text"], "why": g["why"], "at": t, "conds": g["conds"], "next": nil, "log": []any{}}
	if n["background"] != nil {
		to["why"] = n["background"]
	}
	if n["conds"] != nil {
		to["conds"] = n["conds"]
	}
	if str(n, "text") == str(g, "text") {
		to["at"] = g["at"]
	}
	if str(g, "text") != "" {
		old := Doc{"text": g["text"], "conds": g["conds"], "at": g["at"], "until": t}
		if isSet(g, "done") {
			old["done"] = g["done"]
		}
		to["log"] = append(list(g, "log"), old)
	}
	if isSet(g, "passed") {
		to["passed"] = g["passed"]
	}
	return to
}

func (g Goal) with(d Goal) Goal {
	n := maps.Clone(g)
	maps.Copy(n, d)
	return n
}

// declined keeps the goal, and what was proposed in the history.
func (g Goal) declined(t int64) Goal {
	n, was := g.next(), Doc{"at": t}
	if str(n, "text") != str(g, "text") {
		was["text"] = n["text"]
	}
	if more := g.Added(); len(more) > 0 {
		was["conds"] = names(more)
	}
	return g.with(Goal{"next": nil, "lack": nil, "passed": append(list(g, "passed"), was)})
}

// progress tells which conditions are met. An item that was withdrawn or
// replaced no longer counts. A condition without items is met only when a
// survey found it good with nothing left.
func (s *State) progress(g Goal) Progress {
	p := Progress{Met: []bool{}, Ripe: len(conds(g)) > 0 && g.next() == nil && !isSet(g, "done") && !isSet(g, "lack")}
	for _, c := range conds(g) {
		o, _ := c.(map[string]any)
		met, some := true, false
		for _, i := range list(o, "items") {
			id, _ := i.(string)
			e, st := s.find(id), s.Sent[id]
			if e == nil && s.Words[id] == nil || e != nil && e.Merged != nil || st != nil && st.State == "void" {
				continue
			}
			some = true
			met = met && st != nil && st.State == "done" && s.plan(id, st.Answer) != nil
		}
		if !some {
			now, _ := o["now"].(map[string]any)
			met = str(now, "level") == "good" && len(list(now, "left")) == 0
		}
		p.Met = append(p.Met, met)
		p.Ripe = p.Ripe && met
	}
	return p
}

// Aim is the aggregate of a goal: the goal as it is stored, its draft, and which
// of its conditions are met. Whatever has to agree among these is decided here
// and nowhere else. What always holds: a goal becomes achieved only when every
// one of its conditions is met, and only by the person.
type Aim struct {
	of   string
	goal Goal
	met  []bool
}

func (s *State) aim(of string) *Aim {
	g := s.Goals[of]
	if g == nil {
		return nil
	}
	return &Aim{of, g, s.progress(g).Met}
}

func (a *Aim) title() string {
	if a.of == "product" {
		return "プロダクトゴール"
	}
	return "作り方のゴール"
}

// left are the names of the conditions that are not met yet.
func (a *Aim) left() (l []string) {
	for n, c := range conds(a.goal) {
		if n >= len(a.met) || !a.met[n] {
			l = append(l, name(c))
		}
	}
	return l
}

// unreached tells why the goal cannot be achieved yet.
func (a *Aim) unreached() string {
	if !whole(a.goal) {
		return "達成を判断するゴールがありません。"
	}
	if l := a.left(); len(l) > 0 {
		return fmt.Sprintf("達成条件が%d件、残っています：%s。", len(l), strings.Join(l, "、"))
	}
	return ""
}

// judge is what a person can decide about it: adopt or decline its draft, judge
// it done or lacking, and undo that.
func (a *Aim) judge(what, words string, t int64) Command {
	g := a.goal
	kind, title, more, text := g.Sort(), a.title(), "", str(g.next(), "text")
	for _, c := range g.Added() {
		more += "「" + name(c) + "」"
	}
	say := func(text string, next Goal) Command {
		return Command{Text: text, Writes: []Write{set("goals/"+a.of, next)}}
	}
	if (what == "adopt" || what == "decline") && g.next() == nil {
		return no("ゴールの提案は、すでに処理されています。")
	}
	if (what == "done" || what == "lack") && isSet(g, "done") {
		return no("ゴールは、すでに達成と判断されています。")
	}
	switch what {
	case "adopt":
		switch {
		case kind == "add":
			return say("達成条件"+more+"を追加します。", g.adopted(t))
		case kind == "fresh" && str(g, "text") != "":
			return say("次の"+title+"を採用します。\n"+text, g.adopted(t))
		case kind == "fresh":
			return say(title+"を採用します。\n"+text, g.adopted(t))
		}
		return say(title+"の変更案を採用します。\n"+text, g.adopted(t))
	case "decline":
		if kind == "add" {
			return say("達成条件"+more+"は追加しません。", g.declined(t))
		}
		return say(title+"は変更しません。変更案を取り下げます。", g.declined(t))
	case "done":
		if why := a.unreached(); why != "" {
			return Command{Refused: why + "ゴールは変更していません。"}
		}
		return say(title+"を達成しました。次のゴール案を作成してください。", g.with(Goal{"done": t}))
	case "lack":
		if words = trim(words); words == "" {
			return Command{Refused: "内容を入力してください。"}
		}
		return say(title+"は、まだ達成していません。達成条件の追加案を作成してください。\n足りない点："+words, g.with(Goal{"lack": Doc{"at": t, "said": words}}))
	case "undo":
		text := "足りない点の送信を取り消します。"
		if isSet(g, "done") {
			text = title + "の達成の判断を取り消します。"
		}
		return say(text, g.with(Goal{"done": nil, "lack": nil}))
	}
	return no("この操作はありません。")
}

// Judge is a person's decision about a goal.
func (s *State) Judge(of, what, words string, t int64) Command {
	a := s.aim(of)
	if a == nil || !a.goal.Usable() {
		return no("ゴールが見つかりません。")
	}
	return a.judge(what, words, t)
}

// tampered tells what a write of Claude's own would break: the goal the person
// adopted, its conditions, its history and whether it is achieved change only by
// a press. What Claude writes is the draft, and of each condition the items and
// what a survey found.
func (a *Aim) tampered(was Goal) string {
	switch {
	case !isSet(a.goal, "done") && !isSet(was, "done"), reflect.DeepEqual(a.goal["done"], was["done"]):
	case !isSet(a.goal, "done") || isSet(was, "done"):
		return only("達成の判断", "goal")
	default:
		return a.unreached() + "ゴールの達成は、人の操作（press の goal）だけで保存できます。"
	}
	same := func(k string) bool {
		return !isSet(a.goal, k) && !isSet(was, k) || reflect.DeepEqual(a.goal[k], was[k])
	}
	if str(was, "text") == "" {
		if str(a.goal, "text") != "" {
			return only("ゴールの採用", "goal") + "案は、next に保存してください。"
		}
		return ""
	}
	if !same("text") || !same("at") || !slices.Equal(names(conds(a.goal)), names(conds(was))) {
		return only("採用したゴールの文と達成条件", "goal") + "変更は、next に案として保存してください。"
	}
	// A list the person never filled may be left out or empty.
	for _, k := range []string{"log", "passed"} {
		if len(list(a.goal, k))+len(list(was, k)) > 0 && !reflect.DeepEqual(list(a.goal, k), list(was, k)) {
			return only("ゴールの履歴（log、passed）", "goal")
		}
	}
	return ""
}
