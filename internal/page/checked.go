package page

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Known is one thing that was learned before: the change that the last look back
// hands on, or a remark that the person made again and again.
type Known struct {
	ID    string `json:"id"`
	Say   string `json:"say"`
	Count int    `json:"count,omitempty" jsonschema:"how often the person remarked it"`
}

// heed is how many remarks a plan has to answer, those made most often first.
const heed = 8

// choosing is the name of the stage in which the person is asked to adopt a plan.
const choosing = "採用"

func (p *Page) known() []Known {
	l, all := []Known{}, []Known{}
	if pb := p.rules.Playback; pb != nil && pb.Next != nil && pb.Next.Off == 0 {
		l = append(l, Known{ID: pb.Next.ID, Say: pb.Next.Say})
	}
	for _, id := range slices.Sorted(maps.Keys(p.data["remarks"])) {
		if r := p.data["remarks"][id]; p.since(r, 0) >= enough {
			all = append(all, Known{id, field(r, "name"), p.since(r, 0)})
		}
	}
	slices.SortStableFunc(all, func(a, b Known) int { return cmp.Compare(b.Count, a.Count) })
	return append(l, all[:min(heed, len(all))]...)
}

// Asked is one wish from before, in the words of the person.
type Asked struct {
	ID   string `json:"id"`
	Item string `json:"item" jsonschema:"the item it was about"`
	At   string `json:"at"`
	Said string `json:"said"`
}

// earlier is how many wishes from before a plan starts from.
const earlier = 10

// asked is what the person wrote about these items, and about the one that the
// work is for: the first and the last wish of each. The first tells what it was
// wanted for, and the last what was still missing. What others wrote on GitHub
// is not among them. lost are no items.
func (p *Page) asked(id string, past []string) (l []Asked, lost []string) {
	about, wishes := id, map[string]*rules.Wish{}
	for _, w := range p.rules.Wishes {
		if w.ID == id && w.Of != "" {
			about = w.Of
		}
		if w.ID != id && w.Off == 0 && w.Issue == nil && strings.TrimSpace(w.Said) != "" {
			wishes[w.ID] = w
		}
	}
	taken := map[string]string{}
	for _, i := range append([]string{about}, past...) {
		e := p.data["items"][i]
		if e == nil {
			if i != about {
				lost = append(lost, i)
			}
			continue
		}
		of := []*rules.Wish{}
		for _, w := range wishes {
			if w.Of == i || slices.ContainsFunc(array(e, "from"), func(f backup.Doc) bool { return field(f, "wish") == w.ID }) {
				of = append(of, w)
			}
		}
		if len(of) == 0 {
			continue
		}
		slices.SortFunc(of, sooner)
		for _, w := range []*rules.Wish{of[0], of[len(of)-1]} {
			if taken[w.ID] == "" {
				taken[w.ID] = i
			}
		}
	}
	found := []*rules.Wish{}
	for k := range taken {
		found = append(found, wishes[k])
	}
	slices.SortFunc(found, func(a, b *rules.Wish) int { return sooner(b, a) })
	for _, w := range found[:min(earlier, len(found))] {
		l = append(l, Asked{w.ID, taken[w.ID], time.UnixMilli(w.At).Format("2006-01-02 15:04"), w.Said})
	}
	return l, lost
}

func sooner(a, b *rules.Wish) int { return cmp.Or(cmp.Compare(a.At, b.At), cmp.Compare(a.ID, b.ID)) }

// aimless tells what is missing of what the plan is for.
func (p *Page) aimless(plan backup.Doc) string {
	a := object(plan, "aim")
	if field(a, "none") != "" {
		return ""
	}
	if field(a, "say") == "" || len(array(a, "scenes")) == 0 {
		return "目的と使う場面：aim に、目的（say）、根拠の要望（from）、使う場面（scenes）を書く。過去の要望は、work の past で届く。文言や見た目だけの変更と、原因が分かっている不具合の修正は、none に理由を書く"
	}
	l := []string{}
	for _, s := range array(a, "scenes") {
		if field(s, "tried") == "" {
			l = append(l, "「"+field(s, "name")+"」")
		}
	}
	if len(l) > 0 {
		return "使う場面の確認：完成イメージをその場面で操作し、aim の scenes の tried に、操作と結果を書く：" + strings.Join(l, "、") + "。操作できない環境では止まらずに、HTMLで結果をたどり、先頭に「表示は未検証：」と付ける"
	}
	for _, w := range values(a, "from") {
		if s, _ := w.(string); p.data["wishes"][s] == nil {
			return "根拠の要望：aim の from にある " + s + " は、要望ではない"
		}
	}
	return ""
}

// drawn tells whether the product has screens: a result of it was checked on one.
func (p *Page) drawn() bool {
	for _, r := range p.data["runs"] {
		in := object(r, "inside")
		if len(array(in, "screens")) > 0 || object(in, "beside") != nil {
			return true
		}
	}
	return false
}

// unchecked tells what has not been checked of a plan that the person is to see.
func (p *Page) unchecked(plan backup.Doc) (l []string) {
	c := object(plan, "checked")
	if p.drawn() && object(c, "looked") == nil && field(c, "none") == "" {
		l = append(l, "今の画面との比較：screen.md に従って比べ、表示された値を checked の looked に書く。画面が変わらない案は、none に理由を書く")
	}
	if s := p.aimless(plan); s != "" {
		l = append(l, s)
	}
	if s := p.undesigned(plan); s != "" {
		l = append(l, s)
	}
	if s := unglanced(plan); s != "" {
		l = append(l, s)
	}
	rest := []string{}
	for _, k := range p.known() {
		if !slices.ContainsFunc(array(c, "uses"), func(u backup.Doc) bool { return field(u, "id") == k.ID }) {
			rest = append(rest, k.ID+"「"+k.Say+"」")
		}
	}
	if len(rest) > 0 {
		l = append(l, "学びと指摘の使い方：checked の uses に、次の1件ずつの使い方（how）を書く："+strings.Join(rest, "、"))
	}
	return l
}

// settled refuses what would show the person a plan before it was checked.
func (p *Page) settled(r Result) (Result, error) {
	// Where not everything could be read, this only corrects what was wrong.
	if r.Refused != "" || p.partly {
		return r, nil
	}
	next, err := p.with(r.Writes)
	if err != nil {
		return Result{}, err
	}
	if next.partly {
		return r, nil
	}
	was, then, bad := p.rules.Facts(0).Items, next.rules.Facts(0).Items, []string{}
	for id, i := range then {
		if i.Status != choosing || was[id].Status == choosing {
			continue
		}
		if p.data["product"] == nil || p.data["remarks"] == nil {
			return Result{}, fmt.Errorf("product と remarks の一覧も files に指定してください。%s を「%s」に進める前に、案の確認が終わったかを調べるためです", id, choosing)
		}
		l := next.unchecked(next.data["plans"][id])
		if s := next.unprincipled(id, p); s != "" {
			l = append(l, s)
		}
		if s := p.unlooked(id, next.data); s != "" {
			l = append(l, s)
		}
		if len(l) > 0 {
			bad = append(bad, id+" は、確認が終わっていないため「"+choosing+"」に進めません。足りない確認：\n・"+strings.Join(l, "\n・"))
		}
	}
	if len(bad) > 0 {
		slices.Sort(bad)
		return Result{Refused: strings.Join(bad, "\n"), Writes: []Write{}}, nil
	}
	// Whoever changes a plan compares the ones again that were compared with it: nobody else knows of it.
	again := []string{}
	for _, id := range slices.Sorted(maps.Keys(then)) {
		if i := then[id]; i.Stage == rules.Planning && was[id].Stage == rules.Choosing && i.Task == "案の比較" && !replans(r.Writes, id) {
			again = append(again, id+"（"+i.For+"）")
		}
	}
	if len(again) > 0 {
		r.Text += "この変更で、ほかの案の比べ直しが必要になりました。続けて、compare で比べ直し、結果を保存してください：" + strings.Join(again, "、") + "。"
	}
	return r, nil
}

// replans tells whether the writes are about the plans of this item itself.
func replans(all []Write, id string) bool {
	return slices.ContainsFunc(all, func(w Write) bool {
		c, of := w.at()
		return of == id && (c == "plans" || c == "wishes")
	})
}

// stale tells what was checked on the pictures before they were changed.
func stale(before, now backup.Doc) (l []string) {
	if looked := object(object(now, "checked"), "looked"); looked != nil && reflect.DeepEqual(looked, object(object(before, "checked"), "looked")) {
		l = append(l, "今の画面と比べていない。もう一度比べて、checked の looked を書き直す")
	}
	tried := func(s backup.Doc) bool { return field(s, "tried") != "" }
	if s := array(object(now, "aim"), "scenes"); slices.ContainsFunc(s, tried) && reflect.DeepEqual(s, array(object(before, "aim"), "scenes")) {
		l = append(l, "使う場面で操作していない。もう一度操作して、aim の scenes の tried を書き直す")
	}
	pictures := func(d backup.Doc) (l []string) {
		for _, a := range array(d, "answers") {
			l = append(l, field(a, "picture"))
		}
		c := object(d, "change")
		return append(l, field(c, "was"), field(c, "now"), fmt.Sprint(c["scenes"], c["build"]))
	}
	if slices.Equal(pictures(before), pictures(now)) {
		return nil
	}
	return append(l, outdated(before, now)...)
}
