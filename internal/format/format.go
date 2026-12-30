// Package format holds the form of every document of a Jamlow page: the one
// definition the page's types, the skill's description and the checks are made
// from (web/page/format.mjs). It tells what is wrong with a document in the
// words a person reads on the page.
package format

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"
)

//go:embed format.schema.json
var raw []byte

// node is the part of the schema the words are taken from. Whether a document
// is right is decided by the library alone.
type node struct {
	Ref        string           `json:"$ref"`
	Name       string           `json:"x-name"`
	Type       any              `json:"type"`
	Properties map[string]*node `json:"properties"`
	Required   []string         `json:"required"`
	Additional json.RawMessage  `json:"additionalProperties"`
	Names      *node            `json:"propertyNames"`
	Items      *node            `json:"items"`
	Prefix     []*node          `json:"prefixItems"`
	AnyOf      []*node          `json:"anyOf"`
	Enum       []any            `json:"enum"`
	Pattern    string           `json:"pattern"`
	MinLength  *int             `json:"minLength"`
	MaxLength  *int             `json:"maxLength"`
	MinItems   *int             `json:"minItems"`
	MaxItems   *int             `json:"maxItems"`
	Minimum    *float64         `json:"minimum"`
	Maximum    *float64         `json:"maximum"`
	Defs       map[string]*node `json:"$defs"`
	// Not holds the bad examples Claude reads. They mark the fields it writes itself and refuse nothing.
	Not    json.RawMessage `json:"not"`
	rest   *node
	closed bool
}

var root, whole = load()

func load() (*node, *jsonschema.Resolved) {
	n, s := &node{}, &jsonschema.Schema{}
	for _, v := range []any{n, s} {
		if err := json.Unmarshal(raw, v); err != nil {
			panic(err)
		}
	}
	r, err := s.Resolve(nil)
	if err != nil {
		panic(err)
	}
	return n, r
}

// Collections are the kinds of documents there are.
func Collections() []string { return slices.Sorted(maps.Keys(root.Properties)) }

// fault is one thing that is wrong. A text that is only too long is still read
// and shown as it is.
type fault struct {
	text string
	long bool
}

// Faults tells what is wrong with one document, nothing where it is right.
func Faults(collection, id string, doc any) ([]string, error) {
	bad, err := faults(collection, id, doc)
	return texts(bad), err
}

// Unreadable tells what is wrong with a document that is stored already. A text
// that is too long is left out: the limits are for what is written now, and an
// older text that a person has accepted stays. A wish that a person sent from
// the page has the id the page gave it until Claude has sorted it.
func Unreadable(collection, id string, doc any) ([]string, error) {
	as := id
	if collection == "wishes" && sent.MatchString(id) {
		as = "W-00"
	}
	bad, err := faults(collection, as, doc)
	l := texts(slices.DeleteFunc(bad, func(f fault) bool { return f.long }))
	for i := range l {
		l[i] = strings.Replace(l[i], as, id, 1)
	}
	return l, err
}

var sent = regexp.MustCompile(`^m[0-9]+$`)

func texts(all []fault) []string {
	l := []string{}
	for _, f := range all {
		l = append(l, f.text)
	}
	return l
}

func faults(collection, id string, doc any) ([]fault, error) {
	c := root.Properties[collection]
	if c == nil {
		return []fault{{text: fmt.Sprintf("「%s」というデータの種類はありません。使用できる種類：%s", collection, strings.Join(Collections(), "、"))}}, nil
	}
	b, err := json.Marshal(map[string]any{collection: map[string]any{id: doc}})
	if err != nil {
		return nil, err
	}
	var one map[string]map[string]any
	if err := json.Unmarshal(b, &one); err != nil {
		return nil, err
	}
	wrong := whole.Validate(any(map[string]any{collection: map[string]any{id: one[collection][id]}}))
	if wrong == nil {
		return nil, nil
	}
	bad := []fault{}
	c.find(one[collection], nil, &bad)
	if len(bad) == 0 {
		bad = append(bad, fault{text: wrong.Error()})
	}
	for i := range bad {
		bad[i].text = c.Name + " " + bad[i].text
	}
	return bad, nil
}

func (n *node) real() *node {
	if n.Ref != "" {
		r := root.Defs[strings.TrimPrefix(n.Ref, "#/$defs/")].real()
		if n.MaxLength == nil && len(n.Not) == 0 {
			return r
		}
		// The limit of a text and its bad examples stand beside the reference to what a text is.
		one := *r
		one.Not = n.Not
		if n.MaxLength != nil {
			one.MaxLength = n.MaxLength
		}
		return &one
	}
	if n.rest == nil && !n.closed && len(n.Additional) > 0 {
		n.closed = string(n.Additional) == "false"
		if n.Additional[0] == '{' {
			n.rest = &node{}
			if json.Unmarshal(n.Additional, n.rest) != nil {
				n.rest = nil
			}
		}
	}
	return n
}

var kinds = map[string]string{"object": "まとまり（{}）", "array": "リスト（[]）", "string": "文字", "integer": "整数", "number": "数値", "boolean": "true か false", "null": "null"}

func is(v any, kind string) bool {
	switch v := v.(type) {
	case nil:
		return kind == "null"
	case bool:
		return kind == "boolean"
	case string:
		return kind == "string"
	case []any:
		return kind == "array"
	case map[string]any:
		return kind == "object"
	case float64:
		return kind == "number" || kind == "integer" && v == float64(int64(v))
	}
	return false
}

func types(t any) []string {
	switch t := t.(type) {
	case string:
		return []string{t}
	case []any:
		l := []string{}
		for _, x := range t {
			l = append(l, fmt.Sprint(x))
		}
		return l
	}
	return nil
}

// find walks the document and its schema together and names each place by the
// words of the page.
func (n *node) find(v any, at []string, bad *[]fault) {
	n = n.real()
	place := strings.Join(at, " の ")
	say := func(form string, a ...any) { *bad = append(*bad, fault{text: place + "：" + fmt.Sprintf(form, a...)}) }
	if len(n.AnyOf) > 0 {
		var least []fault
		for i, o := range n.AnyOf {
			l := []fault{}
			o.find(v, at, &l)
			if len(l) == 0 {
				least = nil
				break
			}
			// The kinds of the other forms say nothing about what was meant: null, for one that isn't.
			if i == 0 || len(o.real().Properties) > 0 && v != nil {
				least = l
			}
		}
		*bad = append(*bad, least...)
		return
	}
	if t := types(n.Type); len(t) > 0 && !slices.ContainsFunc(t, func(k string) bool { return is(v, k) }) {
		names := []string{}
		for _, k := range t {
			names = append(names, kinds[k])
		}
		say("%sで入力してください", strings.Join(names, "か"))
		return
	}
	if len(n.Enum) > 0 && !slices.Contains(n.Enum, v) {
		l := []string{}
		for _, e := range n.Enum {
			l = append(l, fmt.Sprint(e))
		}
		say("使用できる値は、%s です", strings.Join(l, "、"))
	}
	switch v := v.(type) {
	case string:
		switch size := utf8.RuneCountInString(v); {
		case n.MinLength != nil && size == 0:
			say("入力してください")
		case n.MinLength != nil && size < *n.MinLength:
			say("%d文字以上で入力してください", *n.MinLength)
		case n.MaxLength != nil && size > *n.MaxLength:
			say("%d文字以内で入力してください（現在 %d文字）", *n.MaxLength, size)
			(*bad)[len(*bad)-1].long = true
		}
		if n.Pattern != "" {
			if p, err := regexp.Compile(n.Pattern); err == nil && !p.MatchString(v) {
				say("「%.40s」は、決められた書き方（%s）と一致しません", v, n.Pattern)
			}
		}
	case float64:
		if n.Minimum != nil && v < *n.Minimum || n.Maximum != nil && v > *n.Maximum {
			say("値が範囲の外です：%v", v)
		}
	case []any:
		if n.MinItems != nil && len(v) < *n.MinItems {
			say("%d件以上を入力してください", *n.MinItems)
		}
		if n.MaxItems != nil && len(v) > *n.MaxItems {
			say("%d件以内で入力してください", *n.MaxItems)
		}
		for i, x := range v {
			if i < len(n.Prefix) {
				n.Prefix[i].find(x, last(at, i), bad)
			} else if n.Items != nil {
				n.Items.find(x, last(at, i), bad)
			}
		}
	case map[string]any:
		for _, k := range n.Required {
			if _, there := v[k]; !there {
				say("「%s」（%s）を入力してください", n.label(k), k)
			}
		}
		for _, k := range slices.Sorted(maps.Keys(v)) {
			if p := n.Properties[k]; p != nil {
				p.find(v[k], append(slices.Clone(at), n.label(k)), bad)
				continue
			}
			if n.closed {
				say("%s は、使用できない名前です", k)
				continue
			}
			if n.Names != nil {
				n.Names.find(k, append(slices.Clone(at), k), bad)
			}
			if n.rest != nil {
				n.rest.find(v[k], append(slices.Clone(at), k), bad)
			}
		}
	}
}

func (n *node) label(k string) string {
	if p := n.Properties[k]; p != nil && p.Name != "" {
		return p.Name
	}
	return k
}

// last counts the entry of a list from 1, as the page does.
func last(at []string, i int) []string {
	l := slices.Clone(at)
	if len(l) == 0 {
		return []string{fmt.Sprintf("%d件目", i+1)}
	}
	l[len(l)-1] += fmt.Sprintf("の%d件目", i+1)
	return l
}
