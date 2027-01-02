package page

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// The change of a plan, among the pictures that are looked at.
const changed = "変更点"

const howBlind = "。進め方は blind.md"

// seen tells what is missing until a conversation that saw nothing but this picture has said the same as what is written about it.
func seen(b backup.Doc) string {
	switch {
	case field(b, "undone") != "" || field(b, "none") != "":
		return ""
	case b == nil || field(b, "got") == "" || b["at"] == nil:
		return "絵だけを見た別の会話の答えがない。照合して blind に書く"
	case b["edge"] == nil:
		return "部品と背景の境界、二重の枠を検査していない。scripts/pictures.mjs で直す所を0件にし、表示された edge を blind に書く"
	case field(b, "bad") != "" && b["again"] != true:
		return "絵だけを見た答えが、書いてある内容と違う：" + field(b, "bad") + "。絵を描き直し、もう一度照合する"
	}
	return ""
}

// views are the pictures of a plan by name: what changes, and the finished image of each answer.
func views(plan backup.Doc) (names []string, of map[string]string) {
	of = map[string]string{}
	if c := object(plan, "change"); c != nil {
		names, of[changed] = append(names, changed), fmt.Sprint(c["was"], c["now"], c["scenes"], c["build"])
	}
	for _, a := range array(plan, "answers") {
		names, of[field(a, "name")] = append(names, field(a, "name")), field(a, "picture")
	}
	return names, of
}

// spared tells whether an entry names no picture and so speaks for all of them: nobody can look here, or only words change.
func spared(b backup.Doc) bool {
	return field(b, "of") == "" && (field(b, "undone") != "" || field(b, "none") != "")
}

// unglanced tells which pictures of a plan nobody has looked at without knowing what they are for.
func unglanced(plan backup.Doc) string {
	all := array(object(plan, "checked"), "blind")
	if slices.ContainsFunc(all, spared) {
		return ""
	}
	l, none := []string{}, []string{}
	names, _ := views(plan)
	if slices.ContainsFunc(array(plan, "answers"), func(a backup.Doc) bool { return field(a, "name") == changed }) {
		return "絵と内容の照合：案の名前に「" + changed + "」は使えない。できるようになることが分かる名前にする"
	}
	for _, n := range names {
		var b backup.Doc
		if i := slices.IndexFunc(all, func(b backup.Doc) bool { return field(b, "of") == n }); i >= 0 {
			b = all[i]
		}
		if why := seen(b); b == nil {
			none = append(none, "「"+n+"」")
		} else if why != "" {
			l = append(l, "「"+n+"」"+why)
		}
	}
	if len(none) > 0 {
		l = append(l, strings.Join(none, "")+seen(nil))
	}
	if len(l) == 0 {
		return ""
	}
	return "絵と内容の照合：checked の blind に書く" + howBlind + "：" + strings.Join(l, "、")
}

// undrawnRuns tells which results the person could not read from a picture, or whose picture says something else.
func (p *Page) undrawnRuns(id string, then backup.Data) (bad []string) {
	s, err := then.State()
	if err != nil {
		return nil // The faults of the form are told elsewhere.
	}
	runs := array(then["runs"][id], "list")
	for n, at := range s.Facts(0).Proof[id] {
		if at < 0 || at >= len(runs) {
			continue
		}
		b, v := object(runs[at], "blind"), object(runs[at], "view")
		say := func(why string) {
			bad = append(bad, fmt.Sprintf("runs/%s：条件%d「%s」：%s%s", id, n+1, field(runs[at], "want"), why, howBlind))
		}
		if field(b, "none") == "" && field(v, "shot") == "" && object(v, "draw") == nil {
			say("文字だけで、絵がない。実際の画面の画像（shot）か、値から描く絵（draw）を view に書く")
		} else if why := seen(b); why != "" {
			say(why)
		}
	}
	return bad
}

// outdated tells which pictures were changed after somebody had looked at them.
func outdated(before, now backup.Doc) (l []string) {
	names, is := views(now)
	_, was := views(before)
	old, blind := array(object(before, "checked"), "blind"), array(object(now, "checked"), "blind")
	for _, n := range names {
		i := slices.IndexFunc(blind, func(b backup.Doc) bool { return field(b, "of") == n })
		if i >= 0 && was[n] != "" && was[n] != is[n] && slices.ContainsFunc(old, func(b backup.Doc) bool { return reflect.DeepEqual(b, blind[i]) }) {
			l = append(l, "「"+n+"」を絵だけで照合していない。もう一度照合して、checked の blind を書き直す")
		}
	}
	return l
}

// outdatedRuns tells the same of results.
func outdatedRuns(before, now backup.Doc) (l []string) {
	old := array(before, "list")
	for i, r := range array(now, "list") {
		if b := object(r, "blind"); field(b, "got") != "" && slices.ContainsFunc(old, func(o backup.Doc) bool {
			return reflect.DeepEqual(object(o, "blind"), b) && !reflect.DeepEqual(object(o, "view"), object(r, "view"))
		}) {
			l = append(l, fmt.Sprintf("検証結果の%d件目：絵を変えた後に、絵だけで照合していない。もう一度照合して、blind を書き直す", i+1))
		}
	}
	return l
}

// untold are the pictures that the person has to look at with more care, in the words of the screen.
func untold(id string, then backup.Data) string {
	l := []string{}
	all := append(array(object(then["plans"][id], "checked"), "blind"), blinds(then["runs"][id])...)
	for _, b := range all {
		switch {
		case field(b, "undone") != "" && !slices.Contains(l, "絵の照合は未実施"):
			l = append(l, "絵の照合は未実施")
		case field(b, "bad") != "" && b["again"] == true && !slices.Contains(l, "絵は未確認"):
			l = append(l, "絵は未確認")
		}
	}
	if len(l) == 0 {
		return ""
	}
	return "\n" + id + "：画面に「" + strings.Join(l, "」「") + "」と表示されます。最後の返信にも、理由と一緒に書いてください。"
}

func blinds(runs backup.Doc) (l []backup.Doc) {
	for _, r := range array(runs, "list") {
		if b := object(r, "blind"); b != nil {
			l = append(l, b)
		}
	}
	return l
}
