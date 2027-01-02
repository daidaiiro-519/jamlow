package format

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
)

//go:embed words.json
var spoken []byte

// term is a word the page uses for one meaning, and those it does not use for it.
type term struct {
	Word string   `json:"word"`
	Not  []string `json:"not"`
}

var agreed = func() (a struct {
	Terms []term `json:"terms"`
	// Words that many products need for something of their own.
	Common []string `json:"common"`
	// Words that only look like the ones in Not.
	Fine []string `json:"fine"`
	// Words that leave open whether an acceptance condition is met.
	Vague []string `json:"vague"`
}) {
	if err := json.Unmarshal(spoken, &a); err != nil {
		panic(err)
	}
	return
}()

var (
	hidden = regexp.MustCompile(`(?is)<!--.*?-->|<style\b.*?</style\s*>`)
	script = regexp.MustCompile(`(?is)<script\b.*?</script\s*>`)
	// A string or a comment, whichever starts first: a "//" or "/*" inside a string starts none.
	remark = regexp.MustCompile(`'(?:\\.|[^'\\\n])*'|"(?:\\.|[^"\\\n])*"|` + "`(?:\\\\.|[^`\\\\])*`" + `|/\*(?s:.*?)\*/|(?m:^|[\s;{}>])//.*`)
)

// A 一覧 that says of what (延滞の一覧) is one of the product, and no other word
// for the バックログ, unless it holds what the バックログ holds.
var owned = regexp.MustCompile(`((?:^|[^ムク望])の)一覧`)

// shown leaves out what a picture never shows: comments and styles. The rest
// stays as it is, scripts and attributes too: most pictures write their text
// from a script, and the words to find are Japanese, which the code around
// them is not.
func shown(picture string) string {
	s := script.ReplaceAllStringFunc(hidden.ReplaceAllString(picture, "\n"), func(code string) string {
		return remark.ReplaceAllStringFunc(code, func(m string) string {
			if strings.ContainsAny(m[:1], "'\"`") {
				return m
			}
			return "\n"
		})
	})
	return html.UnescapeString(s)
}

// Words names the places where a document Claude wrote uses a word the page
// has another one for. The common ones come apart, one line for each word: a
// product may well have a 一覧 of its own, so the reader judges the meaning.
// In a picture every word is that of a product's screen, so all of them do.
func Words(collection string, doc any) (wrong, common []string) {
	c, l, places := root.Properties[collection], []string{}, map[string][]string{}
	b, err := json.Marshal(map[string]any{"it": doc})
	var one map[string]any
	if c == nil || err != nil || json.Unmarshal(b, &one) != nil {
		return l, nil
	}
	c.words(one["it"], nil, func(at []string, key, s string) {
		if key == "was" {
			return
		}
		picture := key == "picture" || key == "now"
		if picture {
			s = shown(s)
		}
		for _, f := range agreed.Fine {
			s = strings.ReplaceAll(s, f, "")
		}
		s = owned.ReplaceAllString(s, "$1")
		for _, t := range agreed.Terms {
			for _, w := range t.Not {
				if !strings.Contains(s, w) {
					continue
				}
				if picture || slices.Contains(agreed.Common, w) {
					places[w] = append(places[w], strings.Join(at, " の "))
				} else {
					l = append(l, fmt.Sprintf("%s：「%s」は、「%s」に変更", strings.Join(at, " の "), w, t.Word))
				}
			}
		}
		if at[0] != "受け入れ条件" && !strings.HasPrefix(at[0], "受け入れ条件の") || key != "name" && key != "see" {
			return
		}
		for _, w := range agreed.Vague {
			if strings.Contains(s, w) {
				l = append(l, fmt.Sprintf("%s：「%s」では、満たしたかどうかを判断できない。見える結果に変更", strings.Join(at, " の "), w))
			}
		}
	})
	for _, t := range agreed.Terms {
		for _, w := range t.Not {
			if at := places[w]; at != nil {
				slices.Sort(at)
				common = append(common, fmt.Sprintf("「%s」は、「%s」の意味なら「%s」に変更：%s", w, t.Word, t.Word, strings.Join(at, "、")))
			}
		}
	}
	return l, common
}

// words hands over every text Claude writes itself (the fields with
// bad examples) and the picture of what a change leads to. The picture of what
// was there before keeps the words of the screen as it is.
func (n *node) words(v any, at []string, tell func(at []string, key, s string)) {
	n = n.real()
	if n.rest != nil && len(n.Properties) == 0 {
		n.rest.words(v, at, tell)
		return
	}
	for _, o := range n.AnyOf {
		if len(o.real().Properties) > 0 {
			o.words(v, at, tell)
		}
	}
	switch v := v.(type) {
	case []any:
		for i, x := range v {
			if n.Items != nil {
				n.Items.words(x, last(at, i), tell)
			}
		}
	case map[string]any:
		for k, p := range n.Properties {
			x, there := v[k]
			if !there {
				continue
			}
			here := append(slices.Clone(at), n.label(k))
			if s, is := x.(string); is {
				if len(p.Not) > 0 && len(p.Enum) == 0 || n == root.Defs["change"] && k == "now" {
					tell(here, k, s)
				}
				continue
			}
			p.words(x, here, tell)
		}
	}
}
