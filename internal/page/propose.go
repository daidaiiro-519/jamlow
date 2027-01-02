package page

import (
	"errors"
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Proposal is a new item. Without a plan it waits for one.
type Proposal struct {
	Title   string     `json:"title"`
	Kind    string     `json:"kind" jsonschema:"product for a change that reaches the people who use the product; harness for 作り方, a change that improves how it is developed: settings of the AI, tests, order in the design, ways of working"`
	Trouble string     `json:"trouble" jsonschema:"what the person is troubled by"`
	Rank    string     `json:"rank" jsonschema:"why it stands where it does in the order"`
	Scope   backup.Doc `json:"scope,omitempty" jsonschema:"with a plan: change (what it changes) and keep (what is close to it and stays as it is), each 1 to 5 short names of up to 24 characters"`
	Like    []string   `json:"like,omitempty" jsonschema:"ids of finished items of similar content and size that list shows with usage.used: the page estimates the tokens from them. Leave it out where there is none"`
	After   []string   `json:"after,omitempty" jsonschema:"ids of unfinished items whose result this one uses. Its work begins without waiting, what was decided there arrives in passed, and it is accepted after them. Leave it out where both only change the same place"`
	Until   string     `json:"until,omitempty" jsonschema:"only where something no item completes has to happen before the work begins: what the person has to do, in one sentence"`
	Improve backup.Doc `json:"improve,omitempty" jsonschema:"only for what the review of the work found, as usage.md describes: data (which data), proof (unit, rows and rest, the figures it rests on), and of (the work of review.heavy it comes from). It needs a scope and a plan"`
	Plan    backup.Doc `json:"plan,omitempty" jsonschema:"accept (name, given, do, see), answers (name, out, said, picture as HTML, and where the product keeps design patterns design (patterns, data; or none)), for several answers pick (name, why), with a scope change (was and now: HTML of the same place before and after, where data-scope names each part of scope.change), aim (say, from, scenes, not; or none), and checked (looked or none, and uses), which have to be there before the person sees the plan"`
}

// Propose adds an item under the next free number.
func (p *Page) Propose(in Proposal, t int64) (Result, error) {
	for _, v := range []string{in.Title, in.Trouble, in.Rank} {
		if strings.TrimSpace(v) == "" {
			return Result{}, errors.New("title、trouble、rank を入力してください")
		}
	}
	if in.Kind != "product" && in.Kind != "harness" {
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
			return Result{}, fmt.Errorf("plan の change に、変更前（was）と変更後（now）の絵を指定し、now の中の変更する部分に data-scope を付けてください。画面のない変更なら、代わりに scenes を書いてください。付いていない範囲：%s", strings.Join(missing, "、"))
		}
	}
	if why := unclear(object(in.Plan, "change")); len(why) > 0 {
		return Result{}, fmt.Errorf("plan の change：%s", strings.Join(why, "。"))
	}
	if in.Improve != nil {
		if in.Scope == nil || in.Plan == nil {
			return Result{}, errors.New("改善案には、scope と plan も指定してください")
		}
		if why := p.improves(in.Title); why != "" {
			return Result{Refused: why, Writes: []Write{}}, nil
		}
	}
	id := p.rules.NextID(in.Kind)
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
		for _, k := range []string{"accept", "answers", "pick", "change", "aim", "checked"} {
			if in.Plan[k] != nil {
				plan[k] = in.Plan[k]
			}
		}
		writes = append(writes, Write{Op: "set", Path: "plans/" + id, Data: p.numbered(id, plan)})
	}
	if bad, err := wrong(writes); err != nil || bad != "" {
		return Result{Refused: bad, Writes: []Write{}}, err
	}
	if in.Plan != nil {
		if err := p.undone(); err != nil {
			return Result{}, err
		}
		then := maps.Clone(p.data)
		then["items"], then["plans"] = map[string]backup.Doc{id: item}, map[string]backup.Doc{id: writes[1].Data.(backup.Doc)}
		if bad := p.aimed("plans", id, then); len(bad) > 0 {
			return Result{Refused: id + " の案：" + strings.Join(bad, "\n"), Writes: []Write{}}, nil
		}
	}
	text := "「" + in.Title + "」を " + id + " として追加します。"
	if len(p.data["items"]) > 0 {
		text += "採用の前に、ほかのアイテムとの重複の照合が必要です。"
	}
	kept, err := p.evented(rules.Event{At: t, Kind: "propose", By: rules.Claude, Of: id, Said: in.Title}, writes...)
	if err != nil {
		return Result{}, err
	}
	return p.settled(Result{Text: text, Writes: kept}.spoken(writes))
}

// unpictured are the parts that change and that the picture after the change does
// not show.
func unpictured(scope, plan backup.Doc) (l []string) {
	// Scenes are pictures of what the person meets, not of a place on a screen.
	if len(array(object(plan, "change"), "scenes")) > 0 {
		return nil
	}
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
