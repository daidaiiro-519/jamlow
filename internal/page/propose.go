package page

import (
	"errors"
	"fmt"
	"html"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// Proposal is a new item. Without a plan it waits for one.
type Proposal struct {
	Title   string     `json:"title"`
	Kind    string     `json:"kind" jsonschema:"product for a change that reaches the people who use the product; harness for 作り方, a change that improves how it is developed: settings of the AI, tests, order in the design, ways of working"`
	Trouble string     `json:"trouble" jsonschema:"what the person is troubled by"`
	Rank    string     `json:"rank" jsonschema:"why it stands where it does in the order"`
	Scope   backup.Doc `json:"scope,omitempty" jsonschema:"with a plan: change (what it changes) and keep (what is close to it and stays as it is), each 1 to 5 short names of up to 24 characters"`
	Like    []string   `json:"like,omitempty" jsonschema:"ids of finished items of similar content and size that list shows with usage.used: the page estimates the tokens from them. Leave it out where there is none"`
	After   []string   `json:"after,omitempty" jsonschema:"ids of unfinished items whose result this one needs before its work can begin; leave it out where both only change the same place, since they go on side by side"`
	Until   string     `json:"until,omitempty" jsonschema:"only where something no item completes has to happen before the work begins: what the person has to do, in one sentence"`
	Improve backup.Doc `json:"improve,omitempty" jsonschema:"only for what the review of the work found, as usage.md describes: data (which data), proof (unit, rows and rest, the figures it rests on), and of (the work of review.heavy it comes from). It needs a scope and a plan"`
	Plan    backup.Doc `json:"plan,omitempty" jsonschema:"accept (name, given, do, see), answers (name, out, said, and picture as HTML), for several answers pick (name, why), and with a scope change (was and now: HTML of the same place before and after, where data-scope names each part of scope.change)"`
}

// The prefixes a new product starts with.
var prefix = map[string]string{"product": "P", "harness": "HR"}
var numbered = regexp.MustCompile(`^([A-Z]+)-([0-9]+)$`)

// prefixOf is the prefix most items of this kind already have, so that a product keeps one series of numbers.
func (p *Page) prefixOf(kind, first string) string {
	seen := map[string]int{}
	for id, e := range p.data["items"] {
		if m := numbered.FindStringSubmatch(id); m != nil && field(e, "kind") == kind {
			seen[m[1]]++
		}
	}
	best := first
	for _, pre := range slices.Sorted(maps.Keys(seen)) {
		if seen[pre] > seen[best] {
			best = pre
		}
	}
	return best
}

// Propose adds an item under the next free number.
func (p *Page) Propose(in Proposal, t int64) (Result, error) {
	for _, v := range []string{in.Title, in.Trouble, in.Rank} {
		if strings.TrimSpace(v) == "" {
			return Result{}, errors.New("title、trouble、rank を入力してください")
		}
	}
	pre := prefix[in.Kind]
	if pre == "" {
		return Result{}, errors.New("kind は product か harness を指定してください")
	}
	for id, e := range p.data["items"] {
		if field(e, "title") == in.Title && e["merged"] == nil {
			return Result{Refused: "同じタイトルのアイテムがあります: " + id, Writes: []Write{}}, nil
		}
	}
	if err := whole(in.Plan); err != nil {
		return Result{}, err
	}
	if in.Scope != nil && in.Plan != nil {
		if missing := unpictured(in.Scope, in.Plan); len(missing) > 0 {
			return Result{}, fmt.Errorf("plan の change に、変更前（was）と変更後（now）の絵を指定し、now の中の変更する部分に data-scope を付けてください。付いていない範囲：%s", strings.Join(missing, "、"))
		}
	}
	if in.Improve != nil {
		if in.Scope == nil || in.Plan == nil {
			return Result{}, errors.New("改善案には、scope と plan も指定してください")
		}
		if why := p.improves(in.Title); why != "" {
			return Result{Refused: why, Writes: []Write{}}, nil
		}
	}
	pre = p.prefixOf(in.Kind, pre)
	last := 0
	// A number that a plan or a former item has is not given again.
	for _, id := range slices.AppendSeq(slices.Collect(maps.Keys(p.data["items"])), maps.Keys(p.rules.Words)) {
		if m := numbered.FindStringSubmatch(id); m != nil && m[1] == pre {
			n, _ := strconv.Atoi(m[2])
			last = max(last, n)
		}
	}
	id := fmt.Sprintf("%s-%02d", pre, last+1)
	item := backup.Doc{"title": in.Title, "kind": in.Kind, "trouble": in.Trouble, "rank": in.Rank, "at": t}
	if in.Scope != nil {
		item["scope"] = map[string]any(in.Scope)
	}
	if len(in.After) > 0 {
		for _, x := range in.After {
			if p.data["items"][x] == nil {
				return Result{}, fmt.Errorf("after の %s は、バックログにありません", x)
			}
		}
		item["after"] = in.After
	}
	if in.Until != "" {
		item["until"] = in.Until
	}
	if in.Improve != nil {
		item["improve"] = map[string]any(in.Improve)
	}
	if len(in.Like) > 0 {
		for _, l := range in.Like {
			if n, _ := number(object(p.data["items"][l], "usage"), "used"); n == 0 || field(p.data["answers"][l], "state") != "done" {
				return Result{}, fmt.Errorf("like の %s は、使用量のある完了したアイテムではありません", l)
			}
		}
		item["usage"] = map[string]any{"from": in.Like}
	}
	writes := []Write{{Op: "set", Path: "items/" + id, Data: item}}
	if in.Plan != nil {
		item["madeAt"] = t
		plan := backup.Doc{"ask": in.Title, "trouble": in.Trouble}
		for _, k := range []string{"accept", "answers", "pick", "change"} {
			if in.Plan[k] != nil {
				plan[k] = in.Plan[k]
			}
		}
		writes = append(writes, Write{Op: "set", Path: "plans/" + id, Data: plan})
	}
	if bad, err := wrong(writes); err != nil || bad != "" {
		return Result{Refused: bad, Writes: []Write{}}, err
	}
	text := "「" + in.Title + "」を " + id + " として追加します。"
	if len(p.data["items"]) > 0 {
		text += "採用の前に、ほかのアイテムとの重複の照合が必要です。"
	}
	return Result{Text: text, Writes: p.writes(writes...)}.spoken(writes), nil
}

// unpictured are the parts that change and that the picture after the change does
// not show.
func unpictured(scope, plan backup.Doc) (l []string) {
	now := field(object(plan, "change"), "now")
	for _, c := range values(scope, "change") {
		if name, _ := c.(string); !strings.Contains(now, `data-scope="`+html.EscapeString(name)+`"`) && !strings.Contains(now, `data-scope="`+name+`"`) {
			l = append(l, name)
		}
	}
	return l
}

// whole tells what a plan lacks to be shown.
func whole(plan backup.Doc) error {
	if plan == nil {
		return nil
	}
	every := func(name string, fields ...string) ([]backup.Doc, error) {
		all := array(plan, name)
		if len(all) == 0 {
			return nil, errors.New("plan の " + name + " がありません")
		}
		for i, d := range all {
			for _, f := range fields {
				if strings.TrimSpace(field(d, f)) == "" {
					return nil, fmt.Errorf("plan の %s の%d件目に %s がありません", name, i+1, f)
				}
			}
		}
		return all, nil
	}
	if _, err := every("accept", "name", "given", "do", "see"); err != nil {
		return err
	}
	answers, err := every("answers", "name", "out", "said")
	if err != nil {
		return err
	}
	for i, a := range answers {
		if strings.TrimSpace(field(a, "picture")) == "" {
			return fmt.Errorf("plan の answers の%d件目に、完成イメージ（picture）がありません", i+1)
		}
	}
	if why := alone(plan); why != "" {
		return errors.New("plan：" + why)
	}
	pick := object(plan, "pick")
	if len(answers) > 1 && (field(pick, "why") == "" || !slices.ContainsFunc(answers, func(a backup.Doc) bool { return field(a, "name") == field(pick, "name") })) {
		return errors.New("plan の pick に、推奨する案の name と why を指定してください")
	}
	return nil
}

// alone tells what a plan says of a choice where there is only one answer.
func alone(plan backup.Doc) string {
	if len(array(plan, "answers")) == 1 && (plan["pick"] != nil || plan["table"] != nil) {
		return "案が1つのときは、推奨（pick）と案の比較表（table）を書かない。比べる案がないため"
	}
	return ""
}
