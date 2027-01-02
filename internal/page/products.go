package page

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Every product has a page of its own. Where the person has several, each page
// names the others, and one widget shows them all: the person chooses in it
// which one. A conversation knows only its own product, so what it publishes is
// laid into what the widget shows of the others.

// Sibling is another product of the person.
type Sibling struct {
	Name string `json:"name"`
	Page string `json:"page"`
}

// products is the name of this product and the others, empty where it is the only one.
func (p *Page) products() (string, []Sibling) {
	doc, l := p.data["product"]["products"], []Sibling{}
	for _, x := range values(doc, "others") {
		if o, ok := x.(map[string]any); ok {
			l = append(l, Sibling{field(o, "name"), field(o, "page")})
		}
	}
	if len(l) == 0 {
		return "", nil
	}
	return field(doc, "name"), l
}

// Publish is a file to publish to the page or to the widget.
type Publish struct {
	To   string `json:"to,omitempty" jsonschema:"the link of the artifact"`
	As   string `json:"as"`
	Path string `json:"path" jsonschema:"absolute path of the file"`
}

// most is what the iPhone takes of data.json.
const most = 16 << 10

// many is how many products widget.js reads: this one and the 19 others that
// product/products can name.
const many = 20

// named is the line of widget.js that holds the products the person can choose.
const named = "const PRODUCTS = [];"

// example is the page of the made-up data that the plugin's data.json holds.
const example = "https://claude.ai/artifact/example"

// Together lays the file of one product (part) into the data.json that the
// widget has now (live), and leaves the product out where it stops using it.
// code is the widget.js of the plugin: it is published too, with the names to
// choose from, where the products are not the same as before.
func Together(part, live, code string, stop bool) ([]Publish, error) {
	var own feed
	if err := readJSON(part, &own); err != nil {
		return nil, err
	}
	var now struct {
		feed
		Products []feed `json:"products"`
	}
	if err := readJSON(live, &now); err != nil {
		return nil, err
	}
	all, was := now.Products, []string{}
	for _, f := range all {
		was = append(was, f.Name)
	}
	if all == nil && now.Page != "" && now.Page != example {
		all = []feed{now.feed}
	}
	if own.Name == "" && len(all) > 0 && !stop && !(len(all) == 1 && all[0].Page == own.Page) {
		return nil, errors.New("このウィジェットは、ほかのプロダクトも表示しています。product/products に、このプロダクトの名前とほかのプロダクトを保存してから、list で返る file を渡してください")
	}
	seen := map[string]bool{own.Name: true}
	for _, o := range own.Others {
		if seen[o.Name] || own.Name == "" {
			return nil, alikeNames(o.Name)
		}
		seen[o.Name] = true
	}
	// A page that was restored has a new link: the product is then known by its
	// name, but never one whose link is that of a product with another name now.
	current := append([]Sibling{{own.Name, own.Page}}, own.Others...)
	taken := func(page string) bool {
		return slices.ContainsFunc(current, func(o Sibling) bool { return bare(o.Page) == bare(page) })
	}
	known := func(name, page string) int {
		if i := slices.IndexFunc(all, func(f feed) bool { return bare(f.Page) == bare(page) }); i >= 0 || len(current) == 1 {
			return i
		}
		return slices.IndexFunc(all, func(f feed) bool { return f.Name == name && !taken(f.Page) })
	}
	// Alone it was shown without a name: with an unknown link it is this one's old page.
	if len(all) == 1 && all[0].Name == "" && !taken(all[0].Page) {
		all[0].Name = own.Name
	}
	// The one that had the widget first stays first: it is what a new widget shows.
	off, others := now.Off, own.Others
	own.Others = nil
	switch i := known(own.Name, own.Page); {
	case stop:
		// It names no others, so a page that was restored is told by the name alone.
		if i < 0 && own.Name != "" {
			i = slices.IndexFunc(all, func(f feed) bool { return f.Name == own.Name })
		}
		if i >= 0 {
			own.Name = all[i].Name
			all = slices.Delete(all, i, i+1)
		}
		off = append(off, Sibling{own.Name, own.Page})
	case i >= 0:
		own.Off, all[i] = all[i].Off, own
	default:
		all = append(all, own)
	}
	if !stop {
		off = slices.DeleteFunc(off, func(x Sibling) bool {
			return x.same(Sibling{own.Name, own.Page}) || !slices.ContainsFunc(others, x.same)
		})
		for _, o := range others {
			if i := slices.IndexFunc(all, func(f feed) bool { return bare(f.Page) == bare(o.Page) }); i >= 0 {
				all[i].Name = o.Name
			} else if i = known(o.Name, o.Page); i >= 0 {
				// What it published itself is newer than what this product knows of it.
				if all[i].At == "" {
					all[i].Page = o.Page
				}
			} else if !slices.ContainsFunc(off, o.same) {
				all = append(all, feed{Name: o.Name, Page: o.Page, You: []tile{}, Play: []tile{}})
			}
		}
	}
	if len(all) == 0 {
		return nil, errors.New("ほかに表示しているプロダクトはありません。widget.md の「使うのをやめる」に従ってください")
	}
	if len(all) > many {
		return nil, fmt.Errorf("ウィジェットに表示できるプロダクトは、%d件までです（今は%d件）", many, len(all))
	}
	names, last := []string{}, ""
	seen = map[string]bool{}
	for _, f := range all {
		if len(all) > 1 && (f.Name == "" || seen[f.Name]) {
			return nil, alikeNames(f.Name)
		}
		names, seen[f.Name], last = append(names, f.Name), true, max(last, f.At)
	}
	body, err := fit(all, off, last)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(filepath.Dir(part), "set-")
	if err != nil {
		return nil, err
	}
	out := []Publish{{As: "data.json", Path: filepath.Join(dir, "data.json")}}
	if err = os.WriteFile(out[0].Path, body, 0o644); err != nil {
		return nil, err
	}
	if len(names) == 1 {
		names = nil
	}
	if slices.Equal(names, was) {
		return out, nil
	}
	js, err := os.ReadFile(code)
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(js, []byte(named)) {
		return nil, fmt.Errorf("%s に「%s」がありません", code, named)
	}
	list := []byte("[]")
	if names != nil {
		if list, err = json.Marshal(names); err != nil {
			return nil, err
		}
	}
	out = append(out, Publish{As: "widget.js", Path: filepath.Join(dir, "widget.js")})
	return out, os.WriteFile(out[1].Path, bytes.Replace(js, []byte(named), []byte("const PRODUCTS = "+string(list)+";"), 1), 0o644)
}

// several is data.json where several products share the widget. Off are
// those that stopped using it: the others still name them, and must not bring them back.
// The iPhone keeps the widget.js it has until the person takes the new one, but
// gets data.json at once: the first product stands at the top too, where the
// widget.js for a single product reads it.
type several struct {
	feed
	At       string    `json:"at"`
	Products []feed    `json:"products"`
	Off      []Sibling `json:"off,omitempty"`
}

// same holds for a product that got a new link or a new name too.
func (s Sibling) same(o Sibling) bool {
	return bare(s.Page) == bare(o.Page) || s.Name != "" && s.Name == o.Name
}

// bare is the link without what may follow it.
func bare(page string) string {
	if i := strings.IndexAny(page, "?#"); i >= 0 {
		page = page[:i]
	}
	return strings.TrimSuffix(page, "/")
}

func alikeNames(name string) error {
	return fmt.Errorf("ウィジェットで選べるように、プロダクトごとに違う名前を product/products に保存してください：「%s」", name)
}

// fit writes the products in 16 KB: the one with the most works gives up its
// last ones first. How many wait is told all the same.
func fit(all []feed, off []Sibling, at string) ([]byte, error) {
	for {
		var b []byte
		var err error
		if len(all) == 1 {
			all[0].Off = off
			b, err = json.Marshal(all[0])
		} else {
			first := all[0]
			first.Name = ""
			b, err = json.Marshal(several{first, at, all, off})
		}
		if err != nil || len(b) <= most {
			return b, err
		}
		i := 0
		for k, f := range all {
			if len(f.You)+len(f.Play) > len(all[i].You)+len(all[i].Play) {
				i = k
			}
		}
		switch f := &all[i]; {
		case len(f.Play) > 0:
			f.Play = f.Play[:len(f.Play)-1]
		case len(f.You) > 0:
			f.You = f.You[:len(f.You)-1]
		default:
			return nil, errors.New("プロダクトが多すぎて、ウィジェットに表示できません")
		}
	}
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("ウィジェットのデータを読み取れません（%s）：%w", path, err)
	}
	return nil
}

// sweep removes what earlier works left in the folder of the widget.
func sweep(dir string) {
	old, _ := os.ReadDir(dir)
	for _, f := range old {
		i, err := f.Info()
		if n := f.Name(); err == nil && (strings.HasPrefix(n, "data-") || strings.HasPrefix(n, "set-")) && time.Since(i.ModTime()) > 24*time.Hour {
			_ = os.RemoveAll(filepath.Join(dir, n))
		}
	}
}
