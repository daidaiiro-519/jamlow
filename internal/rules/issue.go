package rules

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

// The prefixes a new product starts with.
var prefixes = map[string]string{"product": "P", "harness": "HR"}
var numbered = regexp.MustCompile(`^([A-Z]+)-([0-9]+)$`)

// NextID is the next free number of a kind. It takes the prefix most items of
// the kind already have, so that a product keeps one series, and never a number
// that a plan or a former item has.
func (s *State) NextID(kind string) string {
	ids, seen := []string{}, map[string]int{}
	for _, e := range s.Entries {
		ids = append(ids, e.ID)
		if m := numbered.FindStringSubmatch(e.ID); m != nil && e.Kind == kind {
			seen[m[1]]++
		}
	}
	for id := range s.Words {
		ids = append(ids, id)
	}
	best := prefixes[kind]
	for pre, n := range seen {
		if n > seen[best] || n == seen[best] && pre < best {
			best = pre
		}
	}
	last := 0
	for _, id := range ids {
		if m := numbered.FindStringSubmatch(id); m != nil && m[1] == best {
			n, _ := strconv.Atoi(m[2])
			last = max(last, n)
		}
	}
	return fmt.Sprintf("%s-%02d", best, last+1)
}

// Triage is the person's decision about a wish that somebody else sent: add
// puts it into the backlog as an item that waits for its plan, decline leaves
// it out. Either way Claude replies on GitHub.
func (s *State) Triage(id, what string, t int64) Command {
	n := slices.IndexFunc(s.Wishes, func(w *Wish) bool { return w.ID == id })
	if n < 0 || s.Wishes[n].Issue == nil {
		return no("GitHubから届いた要望が見つかりません。")
	}
	w := s.Wishes[n]
	if w.Issue.What != "" || w.Done || w.Off > 0 {
		return no("この要望は判断済みです。")
	}
	if w.Name == "" {
		return no("要望の名前がありません。")
	}
	is := *w.Issue
	is.What, is.At = what, t
	kept := update("wishes/"+id, Doc{"issue": is})
	switch what {
	case "decline":
		return Command{Text: "「" + w.Name + "」には対応しません。\n結果の返信先：" + is.URL, Writes: []Write{kept}}
	case "add":
		said := is.Ja
		if said == "" {
			said = w.Said
		}
		item := Doc{"title": w.Name, "kind": "product", "trouble": short(said, 60), "rank": "GitHubで届いた要望のため", "at": t, "from": []Origin{{Wish: id}}}
		if w.Art > 0 {
			item["art"] = w.Art
		}
		return Command{Text: "「" + w.Name + "」をバックログに追加します。\n結果の返信先：" + is.URL, Writes: []Write{kept, set("items/"+s.NextID("product"), item)}}
	}
	return no("この操作はありません。")
}

func short(t string, n int) string {
	if r := []rune(t); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return t
}

// misjudged tells what a write of Claude's own would decide for the person, or
// take in twice.
func (s *State) misjudged(next *State, id string) string {
	find := func(s *State) *Issue {
		for _, w := range s.Wishes {
			if w.ID == id && w.Issue != nil {
				return w.Issue
			}
		}
		return &Issue{}
	}
	was, now := find(s), find(next)
	if was.What != now.What || was.At != now.At {
		return "GitHubの要望に対応するかの判断は、人の操作（press の triage）だけで保存できます。"
	}
	if now.Told > 0 && now.What == "" {
		return "判断の前に、返信した日時（told）は保存できません。"
	}
	for _, w := range next.Wishes {
		if now.URL != "" && w.ID != id && w.Issue != nil && w.Issue.URL == now.URL {
			return "同じIssueの要望があります：" + w.ID
		}
	}
	return ""
}
