package page

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// Every wish goes back to an aim: one that came after a delivery to the aim of
// what was delivered, one that came after the plan to the aim of the plan. What
// it means is judged by whoever makes the plan. Here it is only looked whether
// that was written down, where the plan or the wish is stored and before the
// plan is shown.

// Delivered is an item the plan starts from that the person accepted before.
type Delivered struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Aim   string `json:"aim,omitempty" jsonschema:"what it was made for. Without it, take that from its trouble and its conditions"`
	At    string `json:"at" jsonschema:"when it was accepted"`
}

// delivered are those of past that the person accepted, no matter how long ago.
func (p *Page) delivered(past []string) (l []Delivered) {
	for _, id := range past {
		if at := p.rules.Delivered(id); at > 0 {
			l = append(l, Delivered{id, p.rules.Title(id), field(object(p.data["plans"][id], "aim"), "say"), time.UnixMilli(at).Format("2006-01-02")})
		}
	}
	return l
}

// unlooked tells which of the delivered items that the plan starts from its aim
// says nothing about. The work names them, on the item or on a wish it is made
// from: a new item is tied to that one only by the aim of its plan.
func (p *Page) unlooked(id string, then backup.Data) string {
	of, l := []string{id}, []string{}
	for _, f := range array(then["items"][id], "from") {
		of = append(of, field(f, "wish"))
	}
	for _, w := range values(object(then["plans"][id], "aim"), "from") {
		of = append(of, fmt.Sprint(w))
	}
	told := array(object(then["plans"][id], "aim"), "before")
	for _, o := range of {
		for _, v := range values(p.data["doing"][o], "past") {
			x, _ := v.(string)
			if s := x + "「" + p.rules.Title(x) + "」"; x != id && p.rules.Delivered(x) > 0 && !slices.Contains(l, s) && !slices.ContainsFunc(told, func(b backup.Doc) bool { return field(b, "item") == x }) {
				l = append(l, s)
			}
		}
	}
	if len(l) == 0 {
		return ""
	}
	return "前に届けた物の見直し：aim の before に、次の1件ずつについて、その目的に足りなかったこと（lacks）を1文と、それが分かった要望のID（from）で書く。なければ item だけを書く（画面に「足りない所はない」と表示される）：" + strings.Join(l, "、")
}

// undone asks for what the works name, without which nothing could be looked at.
func (p *Page) undone() error {
	if p.data["doing"] == nil {
		return errors.New("doing の一覧も files に指定してください。案の元になる、前に届けた物を調べるためです")
	}
	return nil
}

// misnamed tells what the aim says about items that were never delivered, or
// without the wishes that showed it.
func (p *Page) misnamed(id string, aim backup.Doc, then backup.Data) (bad []string) {
	for _, b := range array(aim, "before") {
		if x := field(b, "item"); x == id || p.rules.Delivered(x) == 0 {
			bad = append(bad, "前に届けた物：aim の before にある "+x+" は、受け入れ済みのほかのアイテムではない")
		}
		if field(b, "lacks") != "" && len(values(b, "from")) == 0 {
			bad = append(bad, "前に届けた物：aim の before にある "+field(b, "item")+" に、足りないと分かった要望のID（from）を書く")
		}
		for _, v := range values(b, "from") {
			if w, _ := v.(string); then["wishes"][w] == nil {
				bad = append(bad, "前に届けた物：aim の before の from にある "+w+" は、要望ではない")
			}
		}
	}
	return bad
}

// aimed tells what is missing of going back to the aim with what is stored now.
// What was stored by an older version is asked for nothing.
func (p *Page) aimed(c, id string, then backup.Data) (bad []string) {
	switch c {
	case "plans":
		was, now := object(p.data[c][id], "aim"), object(then[c][id], "aim")
		if !reflect.DeepEqual(now["before"], was["before"]) {
			bad = p.misnamed(id, now, then)
		}
		if s := p.unlooked(id, then); s != "" {
			bad = append(bad, s)
		}
		if p.data[c][id] == nil {
			break
		}
		same := field(was, "say") == field(now, "say")
		if st := field(p.data["answers"][id], "state"); !same && field(was, "say") != "" && (st == "working" || st == "check" || st == "stopped") {
			bad = append(bad, "採用した案の目的（aim の say）は変更できない。目的が変わるときは、人に確認し、press の redo で新しい案の作成に戻す")
		}
		for _, v := range values(now, "from") {
			w, _ := v.(string)
			if same && !slices.Contains(values(was, "from"), v) && p.late(w, id, then) {
				bad = append(bad, "目的の文（aim の say）が前と同じなので、"+quote(then, w)+"は from ではなく same に書く。目的が変わったときは、say も書き直す")
			}
		}
	case "wishes":
		of, was := field(then[c][id], "of"), p.data[c][id]
		if !seenTo(then[c][id]) || was != nil && seenTo(was) && field(was, "of") == of || p.data["plans"][of] == nil || !p.late(id, of, then) {
			break
		}
		aim := object(then["plans"][of], "aim")
		if !slices.Contains(values(aim, "same"), any(id)) && !slices.Contains(values(aim, "from"), any(id)) {
			bad = append(bad, fmt.Sprintf("目的の見直しが、まだ。「%s」の目的（plans/%s の aim の say）に戻り、変わらなければ same に %s を加える。変わるときは、say を書き直して from に加え、案と受け入れ条件も合わせる：%s", p.rules.Title(of), of, id, quote(then, id)))
		}
	}
	return bad
}

// late tells whether a wish about an item that is not finished came after the
// item was made: then the plan was there before it.
func (p *Page) late(wish, id string, then backup.Data) bool {
	w, item := then["wishes"][wish], then["items"][id]
	if w == nil || field(w, "of") != id || item == nil || object(item, "merged") != nil || field(p.data["answers"][id], "state") == "done" {
		return false
	}
	made, is := number(item, "madeAt")
	if !is {
		made, _ = number(item, "at")
	}
	at, _ := number(w, "at")
	return at > made
}

// seenTo tells whether a wish no longer holds up its item, because it was seen to.
func seenTo(w backup.Doc) bool {
	at, _ := number(w, "answered")
	off, _ := number(w, "off")
	done, _ := w["done"].(bool)
	return off == 0 && (at > 0 || done)
}

func quote(then backup.Data, id string) string {
	return "要望「" + brief(field(then["wishes"][id], "said")) + "」（" + id + "）"
}
