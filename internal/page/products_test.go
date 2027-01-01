package page

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/format"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

const books, arts = "https://claude.ai/artifact/library", "https://claude.ai/artifact/museum"

func laid(t *testing.T, name, text string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

type shownAll struct {
	At       string    `json:"at"`
	Products []feed    `json:"products"`
	Off      []Sibling `json:"off"`
	feed
}

func together(t *testing.T, part, live string, stop bool) (shownAll, string) {
	t.Helper()
	l, err := Together(laid(t, "part.json", part), laid(t, "live.json", live), laid(t, "widget.js", "a\n"+named+"\nb"), stop)
	if err != nil {
		t.Fatal(err)
	}
	var d shownAll
	if err = readJSON(l[0].Path, &d); err != nil {
		t.Fatal(err)
	}
	js := ""
	if len(l) > 1 {
		b, _ := os.ReadFile(l[1].Path)
		js = string(b)
	}
	return d, js
}

// What one conversation publishes leaves the other products as they are.
func TestTheOtherProductsStay(t *testing.T) {
	other := `"others":[{"name":"図書館","page":"` + books + `"}]`
	first := `{"at":"2027-06-01T01:00:00Z","page":"` + books + `","wait":1,"you":[{"id":"P-1","title":"検索","status":"採用待ち","who":"mix"}],"play":[]}`
	// The second product joins: its name can be chosen, and the first stays first.
	d, js := together(t, `{"name":"美術館","at":"2027-06-02T01:00:00Z","page":"`+arts+`","wait":0,"you":[],"play":[],`+other+`}`, first, false)
	if len(d.Products) != 2 || d.Products[0].Name != "図書館" || d.Products[0].Wait != 1 || d.Products[1].Name != "美術館" || d.Products[1].Others != nil || d.At != "2027-06-02T01:00:00Z" {
		t.Fatalf("%+v", d)
	}
	// An iPhone that still has the widget.js for a single product goes on showing that one.
	if d.Page != books || d.Wait != 1 || len(d.You) != 1 || d.Name != "" {
		t.Errorf("%+v", d.feed)
	}
	if js != "a\nconst PRODUCTS = [\"図書館\",\"美術館\"];\nb" {
		t.Error(js)
	}
	// Later only the data is published, in the same order.
	b, _ := json.Marshal(map[string]any{"at": d.At, "products": d.Products})
	d, js = together(t, `{"name":"図書館","at":"2027-06-03T01:00:00Z","page":"`+books+`","wait":4,"you":[],"play":[],"others":[{"name":"美術館","page":"`+arts+`"}]}`, string(b), false)
	if js != "" || d.Products[0].Wait != 4 || d.Products[1].At != "2027-06-02T01:00:00Z" {
		t.Errorf("%+v %s", d, js)
	}
	// A third is there to choose before it has published anything.
	b, _ = json.Marshal(map[string]any{"at": d.At, "products": d.Products})
	d, js = together(t, `{"name":"図書館","at":"2027-06-03T01:00:00Z","page":"`+books+`","wait":4,"you":[],"play":[],"others":[{"name":"美術館","page":"`+arts+`"},{"name":"博物館","page":"https://claude.ai/artifact/third"}]}`, string(b), false)
	if len(d.Products) != 3 || d.Products[2].At != "" || d.Products[2].You == nil || !strings.Contains(js, `"博物館"]`) {
		t.Errorf("%+v %s", d, js)
	}
	// The one that stops is left out, and a single one is shown as before.
	d, js = together(t, `{"name":"美術館","page":"`+arts+`"}`, `{"at":"x","products":[{"name":"図書館","page":"`+books+`","you":[],"play":[]},{"name":"美術館","page":"`+arts+`","you":[],"play":[]}]}`, true)
	if d.Products != nil || d.Page != books || d.Name != "図書館" || !strings.Contains(js, named) {
		t.Errorf("%+v %s", d, js)
	}
}

// A page with a new link takes the place of the old one, however the link is written.
func TestAPageWithANewLink(t *testing.T) {
	live := `{"at":"x","products":[{"name":"図書館","page":"` + books + `","wait":1,"you":[],"play":[]},{"name":"美術館","at":"2027-06-01T01:00:00Z","page":"` + arts + `","wait":2,"you":[],"play":[]}]}`
	d, js := together2(t, `{"name":"美術館","page":"`+arts+`2","wait":5,"you":[],"play":[],"others":[{"name":"図書館","page":"`+books+`?v=2"}]}`, live)
	if len(d.Products) != 2 || js != "" || d.Products[1].Page != arts+"2" || d.Products[1].Wait != 5 || d.Products[0].Wait != 1 {
		t.Errorf("%+v %s", d, js)
	}
	d, js = together2(t, `{"name":"図書館","page":"`+books+`","wait":3,"you":[],"play":[],"others":[{"name":"美術館","page":"`+arts+`2"}]}`, live)
	// What the product published itself counts, until it publishes again.
	if len(d.Products) != 2 || js != "" || d.Products[1].Page != arts || d.Products[1].Wait != 2 {
		t.Errorf("%+v %s", d, js)
	}
}

// One that stopped stays away, though the others still name it, until it publishes again.
func TestTheOneThatStoppedStaysAway(t *testing.T) {
	live := `{"at":"x","products":[{"name":"図書館","page":"` + books + `","you":[],"play":[]},{"name":"美術館","page":"` + arts + `","you":[],"play":[]}]}`
	first := `{"name":"図書館","at":"y","page":"` + books + `","wait":3,"you":[],"play":[],"others":[{"name":"美術館","page":"` + arts + `"}]}`
	d, _ := together(t, `{"page":"`+arts+`"}`, live, true)
	for range 2 {
		b, _ := json.Marshal(d.feed)
		b = []byte(strings.Replace(string(b), `{`, `{"off":[{"name":"美術館","page":"`+arts+`"}],`, 1))
		if len(d.Off) != 1 {
			t.Fatalf("%+v", d)
		}
		var js string
		if d, js = together(t, first, string(b), false); d.Products != nil || d.Wait != 3 || js != "" {
			t.Fatalf("%+v %s", d, js)
		}
	}
	d, js := together(t, `{"name":"美術館","page":"`+arts+`","you":[],"play":[],"others":[{"name":"図書館","page":"`+books+`"}]}`, `{"page":"`+books+`","you":[],"play":[],"off":[{"name":"美術館","page":"`+arts+`"}]}`, false)
	if len(d.Products) != 2 || d.Off != nil || !strings.Contains(js, "美術館") {
		t.Errorf("%+v %s", d, js)
	}
}

// One whose page was restored is known by its name when it stops.
func TestStoppingWithANewLink(t *testing.T) {
	d, _ := together(t, `{"name":"美術館","page":"`+arts+`2"}`, `{"at":"x","products":[{"name":"図書館","page":"`+books+`","you":[],"play":[]},{"name":"美術館","page":"`+arts+`","you":[],"play":[]}]}`, true)
	if d.Products != nil || d.Page != books || len(d.Off) != 1 {
		t.Errorf("%+v", d)
	}
}

// A new link neither brings back one that stopped nor leaves the old page behind,
// and a name that another product had before is not that product's place.
func TestNewLinksAndOldNames(t *testing.T) {
	first := func(name, page, other, link string) string {
		return `{"name":"` + name + `","at":"y","page":"` + page + `","wait":3,"you":[],"play":[],"others":[{"name":"` + other + `","page":"` + link + `"}]}`
	}
	if d, js := together2(t, first("図書館", books, "美術館", arts+"2"), `{"name":"図書館","at":"x","page":"`+books+`","you":[],"play":[],"off":[{"name":"美術館","page":"`+arts+`"}]}`); d.Products != nil || len(d.Off) != 1 || js != "" {
		t.Errorf("stopped: %+v %s", d, js)
	}
	for _, name := range []string{"", "図書館"} {
		if d, _ := together2(t, first("図書館", books+"2", "美術館", arts), `{"name":"`+name+`","at":"x","page":"`+books+`","you":[],"play":[]}`); len(d.Products) != 2 || d.Products[0].Page != books+"2" || d.Products[1].Page != arts {
			t.Errorf("alone %q: %+v", name, d)
		}
	}
	d, _ := together2(t, first("図書館", books+"2", "旧図書館", books), `{"at":"x","products":[{"name":"図書館","at":"x","page":"`+books+`","wait":7,"you":[],"play":[]},{"name":"美術館","at":"x","page":"`+arts+`","you":[],"play":[]}]}`)
	if len(d.Products) != 3 || d.Products[0].Name != "旧図書館" || d.Products[0].Wait != 7 || d.Products[2].Page != books+"2" {
		t.Errorf("name used again: %+v", d)
	}
}

// A new widget first shows the product it was made for, not one that has published nothing.
func TestTheFirstIsTheOneThatHasTheWidget(t *testing.T) {
	d, js := together2(t, `{"name":"図書館","page":"`+books+`","wait":3,"you":[],"play":[],"others":[{"name":"美術館","page":"`+arts+`"}]}`, `{"page":"`+example+`","wait":3}`)
	if len(d.Products) != 2 || d.Products[0].Name != "図書館" || !strings.Contains(js, `["図書館","美術館"]`) {
		t.Errorf("%+v %s", d, js)
	}
}

func together2(t *testing.T, part, live string) (shownAll, string) {
	t.Helper()
	return together(t, part, live, false)
}

func TestProductsThatCannotBeToldApart(t *testing.T) {
	for name, x := range map[string][2]string{
		"same name":       {`{"name":"図書館","page":"` + arts + `"}`, `{"name":"図書館","page":"` + books + `"}`},
		"same as another": {`{"name":"図書館","page":"` + arts + `","others":[{"name":"図書館","page":"` + books + `"}]}`, `{"page":"` + books + `"}`},
		"no name":         {`{"page":"` + arts + `"}`, `{"page":"` + books + `"}`},
		"broken data":     {`{"page":"` + arts + `"}`, `{`},
	} {
		if l, err := Together(laid(t, "part.json", x[0]), laid(t, "live.json", x[1]), laid(t, "widget.js", named), false); err == nil {
			t.Error(name, l)
		}
	}
	// The plugin's own example is nobody's product.
	if d, _ := together(t, `{"page":"`+arts+`","wait":2}`, `{"page":"`+example+`","wait":3}`, false); d.Page != arts || d.Wait != 2 {
		t.Errorf("%+v", d)
	}
}

// 16 KB hold every product, however much each has to do.
func TestManyProductsFit(t *testing.T) {
	all := []feed{}
	for i := range 12 {
		f := feed{Name: strings.Repeat("長", 19) + string(rune('a'+i)), Page: arts, Wait: 30}
		for range shown {
			f.You = append(f.You, rules.Moving{ID: "P-10", Title: strings.Repeat("長", told), Status: "受け入れ待ち", Who: "live"})
			f.Play = append(f.Play, rules.Moving{ID: "P-10", Title: strings.Repeat("長", told), Status: "実装中", Who: "flow"})
		}
		all = append(all, f)
	}
	b, err := fit(all, nil, "x")
	if err != nil || len(b) > most {
		t.Fatal(len(b), err)
	}
	for _, f := range all {
		if f.Wait != 30 || len(f.You) == 0 {
			t.Errorf("%s %d %d", f.Name, f.Wait, len(f.You))
		}
	}
}

// The widget reads 20: one more would be a name to choose with nothing behind it.
func TestNoMoreProductsThanTheWidgetReads(t *testing.T) {
	for n, ok := range map[int]bool{19: true, 20: false} {
		own, doc := feed{Name: "図書館", Page: books}, map[string]any{"name": "図書館"}
		l := []any{}
		for i := range n {
			o := Sibling{fmt.Sprint("館", i), fmt.Sprint(arts, i)}
			own.Others, l = append(own.Others, o), append(l, map[string]any{"name": o.Name, "page": o.Page})
		}
		doc["others"] = l
		part, _ := json.Marshal(own)
		if _, err := Together(laid(t, "part.json", string(part)), laid(t, "live.json", `{}`), laid(t, "widget.js", named), false); (err == nil) != ok {
			t.Error(n, err)
		}
		if bad, err := format.Faults("product", "products", doc); err != nil || (len(bad) == 0) != ok {
			t.Error(n, bad, err)
		}
	}
}

// The others are told with the widget, and a new one is a reason to publish.
func TestTheWidgetKnowsTheOthers(t *testing.T) {
	data := map[string]string{"items": item, "plans": plan, "product": hung}
	p, err := read(t, data).with(read(t, data).Widget(now).Writes)
	if err != nil || p.Widget(now+1) != nil {
		t.Fatal(err)
	}
	p.data["product"]["products"] = map[string]any{"name": "図書館", "others": []any{map[string]any{"name": "美術館", "page": arts}}}
	w := p.Widget(now + 1)
	if w == nil || len(w.Others) != 1 || w.feed.Name != "図書館" || w.feed.Others[0].Page != arts {
		t.Fatalf("%+v", w)
	}
	// So is a new link of another.
	if p, err = p.with(w.Writes); err != nil || p.Widget(now+2) != nil {
		t.Fatal(err)
	}
	p.data["product"]["products"] = map[string]any{"name": "図書館", "others": []any{map[string]any{"name": "美術館", "page": arts + "2"}}}
	if p.Widget(now+2) == nil {
		t.Error("a new link")
	}
}
