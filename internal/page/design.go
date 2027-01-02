package page

import (
	"maps"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Pattern is a design pattern that the product keeps to, and where it does.
type Pattern struct {
	Name string   `json:"name"`
	Note string   `json:"note,omitempty"`
	In   []string `json:"in,omitempty" jsonschema:"where it is used"`
}

// Design is how an item that is not finished is made. Before its design was
// stored with the plan, only what was adopted tells it.
type Design struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Plan   string     `json:"plan,omitempty" jsonschema:"the name of the plan, where it is not adopted yet"`
	Design backup.Doc `json:"design,omitempty"`
	Said   string     `json:"said,omitempty" jsonschema:"what was adopted, where no design is stored: see in it which data it adds"`
}

func (p *Page) patterns() (l []Pattern) {
	for _, d := range array(p.data["product"]["structure"], "patterns") {
		in := []string{}
		for _, r := range array(d, "rows") {
			in = append(in, strings.TrimSuffix(field(r, "name")+"："+field(r, "note"), "："))
		}
		l = append(l, Pattern{field(d, "name"), field(d, "note"), in})
	}
	return l
}

// designs are those of the items that somebody works on or may adopt: the
// patterns of the product do not show them yet.
func (p *Page) designs() (l []Design) {
	facts := p.rules.Facts(0).Items
	for _, id := range slices.Sorted(maps.Keys(p.data["items"])) {
		if s := facts[id].Status; p.data["items"][id]["merged"] != nil || s == "完了" || s == "無効" || s == "" {
			continue
		}
		adopted, title := field(p.data["answers"][id], "answer"), field(p.data["items"][id], "title")
		if st := field(p.data["answers"][id], "state"); st == "open" || st == "redo" || st == "void" {
			adopted = ""
		}
		for _, a := range array(p.data["plans"][id], "answers") {
			d := Design{ID: id, Title: title, Design: object(a, "design")}
			switch {
			case adopted != "" && field(a, "name") != adopted:
				continue
			case adopted == "":
				d.Plan = field(a, "name")
			case d.Design == nil:
				d.Said = field(a, "said")
			}
			if field(d.Design, "none") == "" && (d.Design != nil || d.Said != "") {
				l = append(l, d)
			}
		}
	}
	return l
}

// undesigned tells which plans do not say how they are made. Where the product
// keeps no design patterns, and where only words or looks change, none has to.
func (p *Page) undesigned(plan backup.Doc) string {
	if len(p.patterns()) == 0 || field(object(plan, "aim"), "none") != "" {
		return ""
	}
	l := []string{}
	for _, a := range array(plan, "answers") {
		if d := object(a, "design"); field(d, "none") == "" && len(array(d, "patterns")) == 0 {
			l = append(l, "「"+field(a, "name")+"」")
		}
	}
	if len(l) == 0 {
		return ""
	}
	return "設計：案の design に、使うデザインパターン（patterns）と、読み書きするデータ（data）を書く。デザインパターンは work の patterns、作業中の設計は designs で届く。データも処理も変えない案は、none に理由を書く：" + strings.Join(l, "、")
}

// toBuild tells, when an item is about to be built, that its plan says nothing of its design.
func (p *Page) toBuild(id string) string {
	plan, adopted := p.data["plans"][id], field(p.data["answers"][id], "answer")
	for _, a := range array(plan, "answers") {
		if field(a, "name") == adopted && p.undesigned(backup.Doc{"aim": plan["aim"], "answers": []any{map[string]any(a)}}) != "" {
			return "（採用した案に、設計がありません。patterns と designs を読み、実装の前に、案の design を保存してください。採用した内容が変わらなければ、人には確認しません）"
		}
	}
	return ""
}

// making tells whether the stage that begins makes a plan or what was adopted.
func making(c rules.Command) bool {
	return slices.Contains(c.Roles, "jam") || slices.Contains(c.Roles, "flow")
}
