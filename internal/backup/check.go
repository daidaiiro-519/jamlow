package backup

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/format"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// vague are the words that leave a condition to a judgement.
var vague = regexp.MustCompile("分かる|確認できる|比較できる|適切|正しく")

func str(d Doc, k string) string { s, _ := d[k].(string); return s }
func sub(d Doc, k string) Doc    { m, _ := d[k].(map[string]any); return m }

func list(d Doc, k string) []any { l, _ := d[k].([]any); return l }

func docs(d Doc, k string) []Doc {
	l := []Doc{}
	for _, v := range list(d, k) {
		if m, is := v.(map[string]any); is {
			l = append(l, m)
		}
	}
	return l
}

func texts(d Doc, k string) []string {
	l := []string{}
	for _, v := range list(d, k) {
		if s, is := v.(string); is {
			l = append(l, s)
		}
	}
	return l
}

func sorted(m map[string]Doc) []string { return slices.Sorted(maps.Keys(m)) }

// State is the data as the rules read it.
func (d Data) State() (*rules.State, error) {
	entries, mixes, wishes := []Doc{}, []Doc{}, []Doc{}
	for _, k := range []struct {
		name string
		to   *[]Doc
	}{{"items", &entries}, {"mixes", &mixes}, {"wishes", &wishes}} {
		for _, id := range sorted(d[k.name]) {
			e := maps.Clone(d[k.name][id])
			e["id"] = id
			*k.to = append(*k.to, e)
		}
	}
	b, err := json.Marshal(Doc{"review": d["product"]["review"], "playback": d["product"]["playback"], "security": d["product"]["security"], "words": d["plans"], "sent": d["answers"], "runs": d["runs"], "order": d["order"]["now"], "goals": d["goals"], "entries": entries, "mixes": mixes, "wishes": wishes, "doing": d["doing"], "events": d["events"], "principles": d["product"]["principles"]})
	if err != nil {
		return nil, err
	}
	s := &rules.State{}
	return s, json.Unmarshal(b, s)
}

// Form tells what is wrong with the form of each document.
func (d Data) Form() ([]string, error) {
	bad := []string{}
	for _, c := range slices.Sorted(maps.Keys(d)) {
		for _, id := range sorted(d[c]) {
			l, err := format.Faults(c, id, d[c][id])
			if err != nil {
				return nil, err
			}
			bad = append(bad, l...)
		}
	}
	return bad, nil
}

// Unread ends the line about two items that nobody has compared as they are now.
const Unread = "との重複を照合していない"

// Faults checks what a schema can't tell: that what a document points to is
// there, and that no status is further than the work.
func (d Data) Faults() ([]string, error) {
	s, err := d.State()
	if err != nil {
		return nil, err
	}
	bad := []string{}
	say := func(where, what string) { bad = append(bad, where+" "+what) }
	items, plans, answers := d["items"], d["plans"], d["answers"]
	known := func(id string) bool { return items[id] != nil }

	for _, id := range sorted(plans) {
		p, at, names := plans[id], "plans/"+id, []string{}
		for _, a := range docs(p, "answers") {
			names = append(names, str(a, "name"))
		}
		if len(names) > 1 && !slices.Contains(names, str(sub(p, "pick"), "name")) {
			say(at, "推奨が案にない")
		}
		if once := slices.Compact(slices.Sorted(slices.Values(names))); len(once) < len(names) {
			say(at, "案の名前が重複")
		}
		if !known(id) {
			say(at, "アイテムがない")
		}
		for _, c := range docs(p, "accept") {
			if vague.MatchString(str(c, "name") + str(c, "see")) {
				say(at, "判定できない条件："+str(c, "name"))
			}
		}
	}
	for _, id := range sorted(answers) {
		a, at := answers[id], "answers/"+id
		if p := plans[id]; p != nil && str(a, "state") != "open" && !slices.ContainsFunc(docs(p, "answers"), func(x Doc) bool { return str(x, "name") == str(a, "answer") }) {
			say(at, "採用した案が、案の一覧にない")
		}
		if str(a, "state") == "void" && str(a, "by") == "" {
			say(at, "無効だが、置き換えた採用がない")
		}
		if n := s.Unverified(id); str(a, "state") == "check" && n > 0 {
			say(at, fmt.Sprintf("未検証が残っているのに、受け入れを依頼済み：%d件", n))
		}
	}
	for _, id := range sorted(items) {
		e, at := items[id], "items/"+id
		for _, x := range texts(e, "after") {
			if !known(x) {
				say(at, "結果を使うアイテムがない："+x)
			}
		}
		if l := s.Circle(id); l != nil {
			say(at, "互いに結果を使うため、どれも先に受け入れられない："+strings.Join(l, "、"))
		}
		if m := sub(e, "merged"); m != nil {
			into := str(m, "into")
			if !known(into) {
				say(at, "統合先がない")
			}
			if str(m, "kind") == "in" && !slices.ContainsFunc(docs(items[into], "took"), func(t Doc) bool { return str(t, "id") == id }) {
				say(at, "統合先に、取り込みの内容がない")
			}
		}
		for _, w := range docs(e, "from") {
			if d["wishes"] != nil && d["wishes"][str(w, "wish")] == nil {
				say(at, "元の要望がない："+str(w, "wish"))
			}
		}
	}
	for _, id := range sorted(d["mixes"]) {
		m, at := d["mixes"][id], "mixes/"+id
		ids, kinds, open, stale := texts(m, "ids"), map[string]bool{}, true, false
		for _, i := range ids {
			e := items[i]
			if e == nil {
				say(at, "アイテムがない："+i)
				continue
			}
			kinds[str(e, "kind")] = true
			open = open && sub(e, "merged") == nil && (answers[i] == nil || str(answers[i], "state") == "open")
			stale = stale || str(sub(m, "marks"), i) != s.Mark(i)
		}
		if len(kinds) > 1 {
			say(at, "プロダクトと作り方のアイテムが混ざっている")
		}
		if str(m, "kind") == "same" && !slices.Contains(ids, str(m, "into")) {
			say(at, "統合先が、組み合わせにない")
		}
		if open && stale && str(m, "state") != "apart" {
			say(at, "アイテムの内容が変わったため、組み合わせの見直しが必要")
		}
	}
	for _, id := range sorted(d["remarks"]) {
		if d["wishes"] == nil {
			break
		}
		at, once := "remarks/"+id, map[string]bool{}
		for _, l := range docs(d["remarks"][id], "list") {
			w := str(l, "wish")
			if d["wishes"][w] == nil {
				say(at, "要望がない："+w)
			} else if !strings.Contains(str(d["wishes"][w], "said"), str(l, "said")) {
				say(at, "要望の原文と異なる："+w)
			}
			if once[w] {
				say(at, "同じ要望が重複："+w)
			}
			once[w] = true
		}
	}
	if s.Principles != nil {
		at, once, active, open, taken := "product/principles", map[string]rules.Principle{}, len(s.Principles.Active()), 0, map[string]bool{}
		groups := map[string]bool{}
		for _, g := range s.Principles.Groups {
			groups[g.Name] = true
		}
		for _, p := range s.Principles.List {
			if once[p.ID].ID != "" {
				say(at, "番号が重複："+p.ID)
			}
			once[p.ID] = p
		}
		for _, p := range s.Principles.List {
			for _, id := range p.Remarks() {
				if d["remarks"] != nil && d["remarks"][id] == nil {
					say(at, "元の指摘がない："+id)
				}
			}
			if p.Text == "" && p.Aim == "" {
				say(at, "説明がない："+p.ID)
			}
			if p.Group != "" && !groups[p.Group] {
				say(at, "分類がない："+p.Group)
			}
			for _, id := range []string{p.With, p.Into} {
				if id != "" && (id == p.ID || once[id].ID == "") {
					say(at, "統合する原則がない："+id)
				}
			}
			if !p.Open() {
				continue
			}
			if p.With != "" && taken[p.With] {
				say(at, "同じ原則の変更案が、2件ある："+p.With)
			}
			if open++; p.With != "" && !once[p.With].Active() {
				say(at, "統合する原則が、使用中ではない："+p.With)
			}
			if p.With != "" {
				taken[p.With] = true
			}
			for _, x := range s.Principles.Active() {
				if p.Shares(x) && p.With != x.ID {
					say(at, fmt.Sprintf("同じ指摘から作成した原則がある。変更案（with）にする：%s、%s", p.ID, x.ID))
				}
			}
			if p.With == "" && active >= rules.Limit {
				say(at, fmt.Sprintf("原則は%d件までのため、今ある原則との統合案（with）にする：%s", rules.Limit, p.ID))
			}
		}
		if active > rules.Limit {
			say(at, fmt.Sprintf("原則が%d件を超えている：%d件", rules.Limit, active))
		}
		if all := active + open - len(taken); open > 1 && all > rules.Limit {
			say(at, fmt.Sprintf("追加案を含めて、原則は%d件までにする：%d件", rules.Limit, all))
		}
	}
	unread := s.Unread()
	for _, b := range slices.Sorted(maps.Keys(unread)) {
		for _, a := range unread[b] {
			say("items/"+b, "「"+str(items[a], "title")+"」（"+a+"）"+Unread)
		}
	}
	for _, i := range texts(d["order"]["now"], "ids") {
		if !known(i) {
			say("order/now", "アイテムがない："+i)
		}
	}
	for _, k := range sorted(d["goals"]) {
		g := d["goals"][k]
		for _, c := range append(docs(g, "conds"), docs(sub(g, "next"), "conds")...) {
			for _, i := range texts(c, "items") {
				if !known(i) {
					say("goals/"+k, "アイテムがない："+i)
				}
			}
		}
	}
	return bad, nil
}
