package page

import (
	"fmt"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

const made95, came = int64(1811811000000), int64(1811811500000) // P-95 was made, and a wish about it came after

// reserving is the library app: the search was accepted ten days ago, and the plan
// of the reservation is made from a wish of today.
func reserving(t *testing.T, aim string, more map[string]string) *Page {
	t.Helper()
	w, _ := wishes(3)
	with := map[string]string{
		"items": strings.Replace(item, `"at":1`, `"at":1767000000000`, 1) + "\n" + strings.Replace(item, "P-90", "P-80", 1) + "\n" +
			strings.NewReplacer("P-90", "P-95", "検索", "予約", `"at":1`, fmt.Sprintf(`"at":%d,"madeAt":%d,"from":[{"wish":"W-95"}]`, made95, made95)).Replace(item),
		"wishes":  w + fmt.Sprintf(`{"id":"W-95","version":1,"data":{"said":"探した本を、その場で予約したい","of":"P-95","at":%d,"answered":%d}}`, made95-1000, made95),
		"answers": fmt.Sprintf(`{"id":"P-90","version":9,"data":{"answer":"一覧","at":%d,"state":"done","doneAt":%d,"log":[]}}`, now-11*86400000, now-10*86400000),
	}
	c := looked + "," + uses
	with["plans"] = plan + "\n" + strings.Replace(strings.NewReplacer("P-90", "P-95", "検索", "予約").Replace(plan), `"ask"`, `"aim":{`+aim+`},"checked":{`+c+`},"ask"`, 1)
	for k, v := range more {
		with[k] = v
	}
	return learned(t, with)
}

func write(t *testing.T, p *Page, path, data string) Result {
	t.Helper()
	r, err := p.Store([]Change{{"merge", path, backup.Doc(document(t, data))}}, now)
	if err != nil {
		t.Fatal(path, err)
	}
	return r
}

func thenIs(t *testing.T, p *Page, r Result) *Page {
	t.Helper()
	if r.Refused != "" {
		t.Fatal(r.Refused)
	}
	n, err := p.with(r.Writes)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Whoever makes the plan hears the aim of what was accepted, no matter how long
// ago, and no plan is shown before it says what that still lacked.
func TestAPlanGoesBackToWhatWasDelivered(t *testing.T) {
	begun := fmt.Sprintf(`{"id":"P-95","version":1,"data":{"steps":["要望の確認","案の作成","案の比較"],"step":0,"at":%d,"beat":%d}}`, now, now)
	p := reserving(t, aim, map[string]string{"doing": begun})
	r, err := p.Work(rules.Operation{Do: "next", ID: "P-95", Past: []string{"P-90", "P-80"}}, nil, now)
	if err != nil || len(r.Delivered) != 1 || r.Delivered[0].ID != "P-90" || r.Delivered[0].Title != "検索" {
		t.Fatalf("%+v %v", r, err)
	}
	p = thenIs(t, p, r)
	if c, err := p.Compared("P-95", []string{"P-80"}, now0); err != nil || !strings.Contains(c.Refused, "前に届けた物の見直し") || !strings.Contains(c.Refused, "P-90「検索」") || strings.Contains(c.Refused, "P-80「") {
		t.Errorf("shown without a word about it: %+v %v", c, err)
	}
	if w := write(t, p, "plans/P-95", `{"trouble":"予約の場所が分からない"}`); !strings.Contains(w.Refused, "P-90「検索」") {
		t.Errorf("%+v", w)
	}
	if w := write(t, p, "plans/P-95", `{"aim":{"before":[{"item":"P-90"},{"item":"P-80"}]}}`); !strings.Contains(w.Refused, "P-80 は、受け入れ済み") {
		t.Errorf("never delivered: %+v", w)
	}
	if w := write(t, p, "plans/P-95", `{"aim":{"before":[{"item":"P-90","lacks":"探した後に、予約できない"}]}}`); !strings.Contains(w.Refused, "（from）を書く") {
		t.Errorf("without the wish that showed it: %+v", w)
	}
	for _, said := range []string{`{"item":"P-90","lacks":"探した後に、予約できない","from":["W-95"]}`, `{"item":"P-90"}`} {
		n := thenIs(t, p, write(t, p, "plans/P-95", `{"aim":{"before":[`+said+`]}}`))
		c, err := n.Compared("P-95", []string{"P-80"}, now0)
		if err != nil || thenIs(t, n, c).List("P-95")[0].Status != "採用" {
			t.Errorf("%s: %+v %v", said, c, err)
		}
	}
	// The work on a wish names them too, before there is an item.
	on := reserving(t, aim, map[string]string{"doing": strings.Replace(strings.Replace(begun, "P-95", "W-95", 1), `"step":0`, `"step":1,"past":["P-90"]`, 1)})
	if w := write(t, on, "plans/P-95", `{"trouble":"予約の場所が分からない"}`); !strings.Contains(w.Refused, "P-90「検索」") {
		t.Errorf("%+v", w)
	}
	in := Proposal{Title: "予約の一覧", Kind: "product", Trouble: "x", Rank: "y", Plan: merged(p.data["plans"]["P-95"], document(t, `{"aim":{"from":["W-95"]}}`))}
	if r, err := on.Propose(in, now); err != nil || !strings.Contains(r.Refused, "P-90「検索」") {
		t.Errorf("a new item: %+v %v", r, err)
	}
	// Where nothing was chosen, nothing is asked for.
	if w := write(t, reserving(t, aim, map[string]string{"doing": begun}), "plans/P-95", `{"trouble":"予約の場所が分からない"}`); w.Refused != "" {
		t.Error(w.Refused)
	}
}

// A wish that came after the plan holds it up until the aim was gone back to.
func TestAWishGoesBackToTheAim(t *testing.T) {
	late := func(id, said string, at int64) string {
		return fmt.Sprintf("\n"+`{"id":"%s","version":1,"data":{"said":"%s","of":"P-95","at":%d}}`, id, said, at)
	}
	for name, sent := range map[string]string{"before the adoption": "", "while it is made": fmt.Sprintf("\n"+`{"id":"P-95","version":2,"data":{"answer":"一覧","at":%d,"state":"working","log":[]}}`, came-1000)} {
		w, _ := wishes(3)
		own := fmt.Sprintf(`{"id":"W-95","version":1,"data":{"said":"探した本を、その場で予約したい","of":"P-95","at":%d,"answered":%d}}`, made95-1000, made95)
		p := reserving(t, aim, map[string]string{
			"wishes":  w + own + late("W-96", "予約の一覧は、青くして欲しい", came) + late("W-97", "待っている人の数が知りたい", came+1000),
			"answers": fmt.Sprintf(`{"id":"P-90","version":9,"data":{"answer":"一覧","at":%d,"state":"done","doneAt":%d,"log":[]}}`, now-11*86400000, now-10*86400000) + sent,
		})
		done := fmt.Sprintf(`{"answered":%d,"note":"直しました"}`, came+5000)
		if r := write(t, p, "wishes/W-96", done); !strings.Contains(r.Refused, "予約の一覧は、青くして欲しい") || len(r.Writes) > 0 {
			t.Errorf("%s: %+v", name, r)
		}
		// The aim stays the same: one word is enough, and the sentence does not change.
		if r := write(t, p, "plans/P-95", `{"aim":{"from":["W-01","W-96"]}}`); !strings.Contains(r.Refused, "same に書く") {
			t.Errorf("%s: %+v", name, r)
		}
		p = thenIs(t, p, write(t, p, "plans/P-95", `{"aim":{"same":["W-96"]}}`))
		p = thenIs(t, p, write(t, p, "wishes/W-96", done))
		if s := field(object(p.data["plans"]["P-95"], "aim"), "say"); s != "予約した本が、すぐに分かる" {
			t.Error(s)
		}
		// The next one is not overlooked because the one before was seen to.
		if r := write(t, p, "wishes/W-97", done); !strings.Contains(r.Refused, "待っている人の数が知りたい") {
			t.Errorf("%s: %+v", name, r)
		}
		if sent == "" {
			if c := p.rules.Adopt("P-95", "一覧", "", nil, nil, now); !strings.Contains(c.Refused, "待っている人の数が知りたい") || strings.Contains(c.Refused, "青くして") {
				t.Errorf("%+v", c)
			}
			// Another aim is written anew, in any order of the two.
			p = thenIs(t, p, write(t, p, "plans/P-95", `{"aim":{"say":"借りられる日が、すぐに分かる","from":["W-01","W-97"]}}`))
		} else {
			if c := p.rules.Work(rules.Operation{Do: "finish", ID: "P-95", T: now}); !strings.Contains(c.Refused, "待っている人の数が知りたい") {
				t.Errorf("%+v", c)
			}
			// What the person adopted keeps its aim: another one is theirs to adopt.
			if r := write(t, p, "plans/P-95", `{"aim":{"say":"借りられる日が、すぐに分かる","from":["W-01","W-97"]}}`); !strings.Contains(r.Refused, "redo") {
				t.Errorf("%+v", r)
			}
			p = thenIs(t, p, write(t, p, "plans/P-95", `{"aim":{"same":["W-96","W-97"]}}`))
		}
		p = thenIs(t, p, write(t, p, "wishes/W-97", done))
		if s := p.rules.Waiting("P-95"); s != "" {
			t.Error(s)
		}
	}
}

// What an older version stored goes on without another word.
func TestAnOlderPlanGoesOnAsItIs(t *testing.T) {
	w, _ := wishes(3)
	p := reserving(t, aim, map[string]string{"wishes": w + fmt.Sprintf(`{"id":"W-96","version":1,"data":{"said":"青くして欲しい","of":"P-95","at":%d,"answered":%d}}`, came, came+1)})
	for path, data := range map[string]string{"plans/P-95": `{"trouble":"予約の場所が分からない"}`, "wishes/W-96": `{"note":"青くしました"}`} {
		if r := write(t, p, path, data); r.Refused != "" {
			t.Errorf("%s: %s", path, r.Refused)
		}
	}
}
