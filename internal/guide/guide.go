// Package guide holds the principles that every product has in common, in kinds,
// with the situations that show how each is used. They are defined once, in
// guide.json: the documents of the skill are made from it (web/page/format.mjs),
// and the stages get what belongs to them from here.
package guide

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

//go:embed guide.json
var written []byte

// Common is the kind that every stage gets, the 15 principles.
const Common = "common"

type situation struct {
	Name string `json:"name"`
}

type principle struct {
	Name  string      `json:"name"`
	First string      `json:"first"`
	Never string      `json:"never"`
	Cases []situation `json:"cases"`
}

type kind struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	By         []string    `json:"by"`
	Principles []principle `json:"principles"`
	Choose     *struct {
		Rows []struct {
			Ask    string `json:"ask"`
			Design string `json:"design"`
		} `json:"rows"`
	} `json:"choose"`
}

type shared struct {
	No    int         `json:"no"`
	Title string      `json:"title"`
	Cases []situation `json:"cases"`
}

var all = func() (g struct {
	Kinds  []kind   `json:"kinds"`
	Common []shared `json:"common"`
}) {
	if err := json.Unmarshal(written, &g); err != nil {
		panic(err)
	}
	return
}()

// For names the kinds of those who take a stage. Where neither data nor what
// happens changes, only the common ones are left.
func For(members []string, plain bool) []string {
	l := []string{Common}
	for _, k := range all.Kinds {
		if !plain && slices.ContainsFunc(members, func(m string) bool { return slices.Contains(k.By, m) }) {
			l = append(l, k.ID)
		}
	}
	return l
}

// Is tells whether there is a common principle of this name.
func Is(name string) bool {
	return slices.ContainsFunc(all.Kinds, func(k kind) bool {
		return slices.ContainsFunc(k.Principles, func(p principle) bool { return p.Name == name })
	}) || slices.ContainsFunc(all.Common, func(c shared) bool { return c.Title == name })
}

// File is the document of a kind, from the folder details of the skill, and empty for an unknown one.
func File(id string) string {
	if id == Common {
		return "principles/common.md"
	}
	if !slices.ContainsFunc(all.Kinds, func(k kind) bool { return k.ID == id }) {
		return ""
	}
	return "../references/principles/" + id + ".md"
}

// Text is what a stage gets of a kind: short, since the document holds the rest.
func Text(id string) (name, text string) {
	b := strings.Builder{}
	at := func(file string, l []situation) string {
		names := []string{}
		for _, c := range l {
			names = append(names, c.Name)
		}
		return fmt.Sprintf("場面の例（%s.md）：%s", file, strings.Join(names, "／"))
	}
	if id == Common {
		for _, c := range all.Common {
			fmt.Fprintf(&b, "%d. %s\n", c.No, c.Title)
			if len(c.Cases) > 0 {
				fmt.Fprintf(&b, "   %s\n", at(fmt.Sprintf("common-%d", c.No), c.Cases))
			}
		}
		b.WriteString("場面の例は、Skillのフォルダの references/principles/ にある。\n")
		b.WriteString("プロダクトの原則と食い違えば、プロダクトの原則を優先し、返信で伝える。個人の情報、鍵、権限の守りを弱めるときは、人に確認する。単純に作ることと、守りや検証が食い違うときは、失敗の損が大きい所だけ、省かない。\n")
		return "AIとの共創", b.String()
	}
	n := slices.IndexFunc(all.Kinds, func(k kind) bool { return k.ID == id })
	if n < 0 {
		// A newer version wrote it: this one has no text for it.
		return "", ""
	}
	k := all.Kinds[n]
	for n, p := range k.Principles {
		fmt.Fprintf(&b, "- %s：%s。してはいけないこと：%s。%s\n", p.Name, p.First, p.Never, at(fmt.Sprintf("%s-%d", id, n+1), p.Cases))
	}
	if k.Choose != nil {
		b.WriteString("設計の選び方（上から確かめ、当てはまる物だけを使う。迷ったら単純な方）：\n")
		for _, r := range k.Choose.Rows {
			fmt.Fprintf(&b, "- %s → %s\n", r.Ask, r.Design)
		}
	}
	return k.Name, b.String()
}
