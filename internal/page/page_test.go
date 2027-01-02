package page

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

const item = `{"id":"P-90","version":4,"data":{"title":"検索","kind":"product","trouble":"見つからない","rank":"r","at":1}}`
const plan = `{"id":"P-90","version":2,"data":{"ask":"検索","trouble":"見つからない","accept":[{"name":"検索できる","given":"g","do":"d","see":"s"}],"answers":[{"name":"一覧","out":"o","said":"一覧で検索","picture":"<p>"}]}}`

func rows(t *testing.T, with map[string]string) []File {
	t.Helper()
	dir, l := t.TempDir(), []File{}
	for _, c := range append([]string{"imports", "product", "doing", "remarks"}, Needs...) {
		path := filepath.Join(dir, c)
		if err := os.WriteFile(path, []byte(with[c]), 0600); err != nil {
			t.Fatal(err)
		}
		l = append(l, File{c, path})
	}
	return l
}

const now = int64(1811811600000)

func read(t *testing.T, with map[string]string) *Page {
	t.Helper()
	p, err := Read(rows(t, with))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAWriteNamesTheVersionItWasDecidedOn(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan})
	r := p.Press(rules.Press{Do: "adopt", ID: "P-90", Name: "一覧"}, 7)
	if r.Refused != "" || len(stateOf(r.Writes)) != 2 || r.Writes[0].Version != nil {
		t.Fatalf("a new adoption: %+v", r)
	}
	p = read(t, map[string]string{"items": item, "plans": plan, "answers": `{"id":"P-90","version":9,"data":{"answer":"一覧","at":1,"state":"check","step":2,"log":[]}}`, "runs": `{"id":"P-90","version":1,"data":{"list":[{"accept":0,"want":"s","got":"s"}]}}`})
	if got := p.List()[0].Status; got != "受け入れ" {
		t.Error(got)
	}
	r = p.Press(rules.Press{Do: "step", ID: "P-90", What: "refuse", Text: "遅い"}, 7)
	if b, _ := json.Marshal(r.Writes); !strings.Contains(string(b), `"ifVersion":9`) || !strings.Contains(string(b), `"miss":"遅い"`) {
		t.Errorf("%s", b)
	}
	if r = p.Press(rules.Press{Do: "step", ID: "P-90", What: "undone"}, 7); r.Refused == "" || len(r.Writes) != 0 {
		t.Errorf("an operation that is not possible: %+v", r)
	}
}

func TestNothingIsDecidedOnHalfOfTheData(t *testing.T) {
	if _, err := Read(rows(t, nil)[:4]); err == nil {
		t.Error("a missing collection was accepted")
	}
	none := rows(t, nil)
	none[0].Path = ""
	if _, err := Read(none, "imports"); err != nil {
		t.Error("a collection that holds nothing was refused:", err)
	}
	if _, err := Read(rows(t, map[string]string{"plans": plan})); err == nil {
		t.Error("a plan without its item was accepted")
	}
	if _, err := Read(rows(t, map[string]string{"items": strings.Replace(item, `"version":4,`, "", 1)})); err == nil {
		t.Error("a document without a version was accepted")
	}
}

func TestANewItemGetsTheNextNumber(t *testing.T) {
	other := strings.NewReplacer("P-90", "P-95", "検索", "廃止").Replace(item)
	p := read(t, map[string]string{"items": item + "\n" + other})
	r, err := p.Propose(Proposal{Title: "並べ替え", Kind: "product", Trouble: "x", Rank: "y"}, now)
	if err != nil || r.Writes[0].Path != "items/P-96" {
		t.Errorf("%+v %v", r, err)
	}
	if r, _ = p.Propose(Proposal{Title: "検索", Kind: "product", Trouble: "x", Rank: "y"}, now); r.Refused == "" {
		t.Error("the same item was added twice")
	}
	if _, err = p.Propose(Proposal{Title: "z", Kind: "product", Trouble: "x", Rank: "y", Plan: backup.Doc{"accept": []any{}}}, now); err == nil {
		t.Error("half a plan was accepted")
	}
}

func TestAProductKeepsItsPrefix(t *testing.T) {
	r, err := read(t, map[string]string{"items": strings.ReplaceAll(item, "P-90", "AC-09")}).Propose(Proposal{Title: "新しいアイテム", Kind: "product", Trouble: "x", Rank: "y"}, now)
	if err != nil || r.Writes[0].Path != "items/AC-10" {
		t.Errorf("%+v %v", r, err)
	}
}

func TestTheFirstItemOfANewProduct(t *testing.T) {
	whole := `{"accept":[{"name":"n","given":"g","do":"d","see":"s"}],"answers":[{"name":"a","out":"o","said":"s","picture":"<p>a</p>"}],"aim":{"none":"最初の画面"},"checked":{"blind":[{"none":"文言だけの変更"}]}}`
	var plan backup.Doc
	if err := json.Unmarshal([]byte(whole), &plan); err != nil {
		t.Fatal(err)
	}
	r, err := read(t, nil).Propose(Proposal{Title: "支出の入力", Kind: "product", Trouble: "x", Rank: "y", Plan: plan}, now)
	if err != nil || len(stateOf(r.Writes)) != 2 || r.Writes[0].Path != "items/P-01" {
		t.Errorf("%+v %v", r, err)
	}
	plan["answers"].([]any)[0].(map[string]any)["picture"] = nil
	if _, err = read(t, nil).Propose(Proposal{Title: "支出の入力", Kind: "product", Trouble: "x", Rank: "y", Plan: plan}, now); err == nil {
		t.Error("a plan without a picture was accepted")
	}
}

func TestWhatClaudeWritesIsCheckedBeforeItIsStored(t *testing.T) {
	const run = `{"accept":0,"label":"操作","act":"開く","want":"表示される","got":"表示される","at":1811811600000,"by":"確認","blind":{"none":"文言だけの変更"}}`
	p := read(t, map[string]string{"items": item, "plans": plan, "answers": `{"id":"P-90","version":9,"data":{"answer":"一覧","at":1811811600000,"state":"working","step":1,"log":[]}}`})
	doc := func(s string) (d backup.Doc) {
		if err := json.Unmarshal([]byte(s), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	marked := func(points string) string {
		if points != "" {
			points = `"points":[` + points + `],`
		}
		return strings.Replace(run, `"by"`, points+`"view":{"alt":"会話","panes":[{"title":"会話","look":"talk","lines":[{"t":"表示して","k":"you"},{"t":"2件です"}]}]},"by"`, 1)
	}
	if r, err := p.Store([]Change{{"set", "runs/P-90", doc(`{"list":[` + marked(`{"line":1,"text":"2件と答えている"}`) + `]}`)}}, now0); err != nil || r.Refused != "" {
		t.Errorf("a marked picture: %+v %v", r, err)
	}
	// A picture stored before may be stored again as it is.
	p.data["runs"] = map[string]backup.Doc{"P-90": doc(`{"list":[` + marked("") + `]}`)}
	if r, err := p.Store([]Change{{"set", "runs/P-90", doc(`{"list":[` + marked("") + `]}`)}}, now0); err != nil || r.Refused != "" {
		t.Errorf("an earlier picture: %+v %v", r, err)
	}
	delete(p.data["runs"], "P-90")
	// The third write says that the usage is known not to have been measured.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	results, check := Change{"set", "runs/P-90", doc(`{"list":[` + run + `]}`)}, Change{"merge", "answers/P-90", doc(`{"state":"check","step":2}`)}
	r, err := p.Store([]Change{results, check}, now0)
	if err != nil || r.Refused != "" || len(stateOf(r.Writes)) != 3 || r.Writes[0].Version != nil || r.Writes[1].Version == nil || r.Writes[1].Op != "merge" {
		t.Errorf("a result: %+v %v", r, err)
	}
	for name, c := range map[string]struct {
		docs []Change
		want string
	}{
		"a value is missing":      {[]Change{{"set", "runs/P-90", doc(`{"list":[` + strings.Replace(run, `"got":"表示される",`, "", 1) + `]}`)}}, "「実際の結果」（got）を入力してください"},
		"something is untested":   {[]Change{{"set", "runs/P-90", doc(`{"list":[` + strings.Replace(run, `"by"`, `"rest":"iPhone","by"`, 1) + `]}`)}, check}, "未検証が残っているのに、受け入れを依頼済み"},
		"nothing is tested":       {[]Change{check}, "検証結果がない条件があります：検索できる"},
		"an acceptance":           {[]Change{{"merge", "answers/P-90", doc(`{"state":"done"}`)}}, "人の操作（press）だけで保存できます"},
		"a picture says nothing":  {[]Change{{"set", "runs/P-90", doc(`{"list":[` + marked("") + `]}`)}}, "検証結果の1件目：絵のどこで何を確認できたかを、points に書く"},
		"a mark is nowhere":       {[]Change{{"set", "runs/P-90", doc(`{"list":[` + marked(`{"line":2,"text":"2件ある"}`) + `]}`)}}, "印を付ける行（line）が、絵にない：2件ある"},
		"a mark has no line":      {[]Change{{"set", "runs/P-90", doc(`{"list":[` + marked(`{"at":[50,50],"text":"2件ある"}`) + `]}`)}}, "行（line）で指定する：2件ある"},
		"a mark says it again":    {[]Change{{"set", "runs/P-90", doc(`{"list":[` + marked(`{"line":0,"text":"表示される"}`) + `]}`)}}, "期待する結果と同じ文を書かない"},
		"a mark has two places":   {[]Change{{"set", "runs/P-90", doc(`{"list":[` + marked(`{"line":0,"at":[1,1],"text":"2件ある"}`) + `]}`)}}, "points"},
		"marks without a picture": {[]Change{{"set", "runs/P-90", doc(`{"list":[` + strings.Replace(run, `"by"`, `"points":[{"line":0,"text":"2件ある"}],"by"`, 1) + `]}`)}}, "絵（view）がないため"},
		"a required value goes":   {[]Change{{"merge", "answers/P-90", doc(`{"at":{"__delete__":true}}`)}}, "「採用した日時」（at）を入力してください"},
	} {
		if r, err := p.Store(c.docs, now0); err != nil || !strings.Contains(r.Refused, c.want) || len(r.Writes) != 0 {
			t.Errorf("%s: %+v %v", name, r, err)
		}
	}
	p.data["remarks"] = map[string]backup.Doc{}
	wish := func(id, said string) Change {
		return Change{"set", "wishes/" + id, backup.Doc{"said": said, "at": 1798423115492}}
	}
	group := func(list string) Change {
		return Change{"set", "remarks/R-01", doc(`{"name":"文字の小ささ","at":1798423115492,"list":[` + list + `]}`)}
	}
	two := []Change{wish("W-91", "文字が小さい"), wish("W-92", "読みにくい。文字も小さい")}
	if r, err := p.Store(two, now0); err != nil || !strings.Contains(r.Text, "W-91、W-92：過去の要望に同じ内容の指摘があれば") {
		t.Errorf("a wish alone: %+v %v", r, err)
	}
	if r, err := p.Store(append(two, group(`{"wish":"W-91"},{"wish":"W-92","said":"文字も小さい"}`)), now0); err != nil || r.Refused != "" || len(stateOf(r.Writes)) != 3 || strings.Contains(r.Text, "remarks") {
		t.Errorf("the same remark: %+v %v", r, err)
	}
	for list, want := range map[string]string{
		`{"wish":"W-91"}`:                                "要望：2件以上",
		`{"wish":"W-91"},{"wish":"W-93"}`:                "要望がない：W-93",
		`{"wish":"W-91"},{"wish":"W-91"}`:                "同じ要望が重複：W-91",
		`{"wish":"W-91"},{"wish":"W-92","said":"字が細かい"}`: "要望の原文と異なる：W-92",
	} {
		if r, err := p.Store(append(two, group(list)), now0); err != nil || !strings.Contains(r.Refused, want) {
			t.Errorf("%s: %+v %v", want, r, err)
		}
	}
	if _, err := p.Store([]Change{{"set", "talk/x", doc(`{}`)}}, now0); err == nil || !strings.Contains(err.Error(), "talk の一覧も") {
		t.Error("a collection that wasn't read:", err)
	}
}

func TestEveryRowOfAPCIsKeptOnce(t *testing.T) {
	pc := []Kept{{In: "product", Table: "events", Key: "P-01", Version: 1, Kind: "CandidateProposed", Payload: `{"title":"<髙>"}`, At: "a"}, {In: "harness", Table: "reviews", Key: "H-01", Version: 1, Payload: strings.Repeat("長", 40_000)}, {In: "product", Table: "notes", Key: "product", Version: 1, Payload: strings.Repeat("x", 100_000)}}
	p := read(t, nil)
	r, err := p.Import(pc, 7)
	if err != nil || len(r.Writes) != 2 {
		t.Fatalf("%d %v", len(r.Writes), err)
	}
	stored := []string{}
	for _, w := range r.Writes {
		b, _ := json.Marshal(map[string]any{"id": strings.TrimPrefix(w.Path, "imports/"), "version": 1, "data": w.Data})
		stored = append(stored, string(b))
	}
	p = read(t, map[string]string{"imports": strings.Join(stored, "\n")})
	if r, err = p.Import(pc, 8); err != nil || len(r.Writes) != 0 || !strings.Contains(r.Text, "3件は、すべて") {
		t.Errorf("again: %+v %v", r, err)
	}
	if r, _ = p.Import(append(pc, Kept{In: "relay", Table: "events", Key: "R-1", Version: 1}), 8); len(r.Writes) != 1 || r.Writes[0].Path != "imports/003" {
		t.Errorf("one more: %+v", r)
	}
}

// ArtifactData saves a file per document and shows the versions only in its answer.
func TestFoldersAreWrittenBackWithTheOtherTool(t *testing.T) {
	dir, l := t.TempDir(), []File{}
	for _, line := range []string{"items " + item, "plans " + plan, `answers {"id":"P-90","data":{"answer":"一覧","at":1,"state":"check","step":2,"log":[]}}`} {
		c, raw, _ := strings.Cut(line, " ")
		var r backup.Row
		if err := json.Unmarshal([]byte(raw), &r); err != nil {
			t.Fatal(err)
		}
		if err := backup.Write(dir, c, r.ID, r.Data); err != nil {
			t.Fatal(err)
		}
		l = append(l, File{c, filepath.Join(dir, c)})
	}
	for _, c := range []string{"runs", "mixes", "order", "goals", "wishes", "events"} {
		l = append(l, File{c, ""})
	}
	p, err := Read(l)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(p.Press(rules.Press{Do: "step", ID: "P-90", What: "refuse", Text: "遅い"}, 7).Writes)
	if s := string(b); !strings.Contains(s, `"collection":"answers","doc_id":"P-90"`) || !strings.Contains(s, `"if_version":"`+Shown) || strings.Contains(s, `,"path":"answers/P-90","data"`) {
		t.Error(s)
	}
	r, _ := p.Propose(Proposal{Title: "並べ替え", Kind: "product", Trouble: "遅い", Rank: "r"}, 7)
	if b, _ = json.Marshal(r.Writes); strings.Contains(string(b), "if_version") {
		t.Errorf("a new document has no version: %s", b)
	}
	l[0].Path = dir
	if p, err = Read(l); err != nil || len(p.List()) != 1 {
		t.Error("the folder that holds the collections was refused:", err)
	}
	l[0].Path = t.TempDir()
	if _, err = Read(l); err == nil {
		t.Error("an empty folder was accepted")
	}
}

func TestWhatWasSentBackIsListed(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan, "answers": `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1,"state":"working","step":1,"log":[{"at":1,"said":"一覧で検索"},{"at":2,"said":"差し戻し","reason":"遅い"},{"at":3,"said":"差し戻し","reason":"まだ遅い"}]}}`})
	r := p.Listed("P-90").Returned
	if len(r) != 2 || r[0].Feedback != "まだ遅い" || r[0].Title == "" {
		t.Errorf("%+v", r)
	}
	if r = read(t, map[string]string{"items": item, "plans": plan}).Listed().Returned; r != nil {
		t.Errorf("%+v", r)
	}
}

func TestAnItemWithAnOpenWishGoesBackToClaude(t *testing.T) {
	wish := `{"id":"m1","version":3,"data":{"said":"大きく","at":1,"of":"P-90"}}`
	p := read(t, map[string]string{"items": item, "plans": plan, "wishes": wish})
	if i := p.List()[0]; i.Status != "案の作成" || len(i.Held) != 1 || i.Held[0] != "m1：大きく" {
		t.Errorf("%+v", i)
	}
	if r := p.Press(rules.Press{Do: "adopt", ID: "P-90", Name: "一覧"}, 7); !strings.Contains(r.Refused, "要望の対応中") || len(r.Writes) != 0 {
		t.Errorf("%+v", r)
	}
	if r := p.Press(rules.Press{Do: "takeBack", ID: "P-90"}, 7); len(stateOf(r.Writes)) != 1 || r.Writes[0].Path != "wishes/m1" || r.Writes[0].Version == nil {
		t.Errorf("%+v", r)
	}
	p = read(t, map[string]string{"items": item, "plans": plan, "wishes": wish, "answers": `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1,"state":"check","step":2,"log":[]}}`})
	if s := p.List()[0].Status; s != "実装" {
		t.Error(s)
	}
}

func TestANewerPageIsOffered(t *testing.T) {
	file := filepath.Join(t.TempDir(), "index.html")
	if err := os.WriteFile(file, []byte("page"), 0o600); err != nil {
		t.Fatal(err)
	}
	at := func(version string) *Page {
		return read(t, map[string]string{"items": item, "plans": plan, "product": `{"id":"page","version":1,"data":{"version":"` + version + `","at":1}}`})
	}
	if u := at("0.9.3").Newer("0.10.0", file); u == nil || u.From != "0.9.3" || u.To != "0.10.0" || u.File != file {
		t.Errorf("%+v", u)
	}
	// What changed since the page's version is told to the page once, and what the person asked for there is known afterwards.
	history := `[{"version":"0.10.0","at":2,"list":[{"kind":"追加","text":"a","art":1}]},{"version":"0.9.4","at":1,"list":[{"kind":"修正","text":"b","art":1}]},{"version":"0.9.3","at":1,"list":[{"kind":"修正","text":"c","art":1}]}]`
	if err := os.WriteFile(filepath.Join(filepath.Dir(file), "changes.json"), []byte(history), 0o600); err != nil {
		t.Fatal(err)
	}
	u := at("0.9.3").Newer("0.10.0", file)
	if u.Asked || len(stateOf(u.Writes)) != 1 || u.Writes[0].Path != "product/update" {
		t.Fatalf("%+v", u)
	}
	if list := u.Writes[0].Data.(rules.Doc)["list"].([]map[string]any); len(list) != 2 || list[1]["version"] != "0.9.4" {
		t.Errorf("%+v", list)
	}
	told := read(t, map[string]string{"items": item, "plans": plan, "product": `{"id":"page","version":1,"data":{"version":"0.9.3","at":1}}` + "\n" + `{"id":"update","version":2,"data":{"version":"0.10.0","at":2,"asked":3,"list":[{"version":"0.10.0","at":2,"list":[{"kind":"追加","text":"a","art":1}]}]}}`})
	if u := told.Newer("0.10.0", file); !u.Asked || len(u.Writes) != 0 {
		t.Errorf("%+v", u)
	}
	if u := told.Newer("0.10.1", file); u.Asked || len(stateOf(u.Writes)) != 1 || fmt.Sprint(u.Writes[0].Version) != "2" {
		t.Errorf("%+v", u)
	}
	for _, same := range []string{"0.10.0", "0.10.1", "1.0.0"} {
		if u := at(same).Newer("0.10.0", file); u != nil {
			t.Errorf("%s: %+v", same, u)
		}
	}
	// A page made from the repository names no version, and a plugin without a page has nothing to offer.
	if u := read(t, map[string]string{"items": item, "plans": plan}).Newer("0.10.0", file); u != nil {
		t.Errorf("%+v", u)
	}
	if u := at("0.9.3").Newer("0.10.0", file+"x"); u != nil {
		t.Errorf("%+v", u)
	}
}

func TestAFaultInWhatWasReadIsNamed(t *testing.T) {
	long := strings.Replace(item, "検索", strings.Repeat("長", 60), 1)
	sent := `{"id":"m1","version":3,"data":{"said":"大きく","at":1811811600000,"of":"P-90"}}`
	ms := func(s string) string { return strings.Replace(s, `"at":1}`, `"at":1811811600000}`, 1) }
	if f := read(t, map[string]string{"items": ms(long), "plans": plan, "wishes": sent}).Listed().Faults; len(f) != 0 {
		t.Errorf("an older text and a wish from the page are right: %q", f)
	}
	press := func(p *Page) Result {
		r, err := p.Told(func() (Result, error) { return p.Press(rules.Press{Do: "adopt", ID: "P-90", Name: "一覧"}, 7), nil })
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// The rules can read this one: the operation goes on, and the fault is told.
	p := read(t, map[string]string{"items": ms(strings.Replace(item, `"rank":"r",`, "", 1)), "plans": plan})
	if l := p.Listed(); len(l.Items) != 1 || len(l.Faults) != 1 || !strings.HasPrefix(l.Faults[0], "アイテム P-90：") || !strings.Contains(l.Faults[0], "（rank）を入力してください") {
		t.Errorf("%+v", l)
	}
	if r := press(p); len(stateOf(r.Writes)) != 2 || len(r.Faults) != 1 {
		t.Errorf("%+v", r)
	}
	// They can't read this one: nothing is decided until it is corrected, and store takes the correction.
	p = read(t, map[string]string{"items": ms(item), "plans": plan[:strings.Index(plan, `"answers"`)] + `"answers":"x"}}`})
	if l := p.Listed(); len(l.Items) != 1 || l.Items[0].Status != "案の作成" || !strings.Contains(strings.Join(l.Faults, ""), "P-90 の 案：リスト（[]）で入力してください") {
		t.Errorf("%+v", l)
	}
	if r := press(p); r.Refused == "" || len(r.Writes) != 0 || len(r.Faults) == 0 {
		t.Errorf("%+v", r)
	}
	var right struct{ Data backup.Doc }
	if err := json.Unmarshal([]byte(plan), &right); err != nil {
		t.Fatal(err)
	}
	if r, err := p.Store([]Change{{"set", "plans/P-90", right.Data}}, now0); err != nil || r.Refused != "" || len(stateOf(r.Writes)) != 1 {
		t.Errorf("%+v %v", r, err)
	}
}

// now0 is the time of the operations that do not ask for one.
const now0 = int64(1798800000000)

// stateOf are the writes without the event that goes with them.
func stateOf(all []Write) []Write {
	return slices.DeleteFunc(slices.Clone(all), func(w Write) bool { return strings.HasPrefix(w.Path, "events/") || w.Collection == "events" })
}

// A goal whose items are all finished stays unjudged while something is left: list names it, so that it gets settled.
func TestWhatIsLeftOfAGoalIsListed(t *testing.T) {
	goal := `{"id":"product","version":1,"data":{"text":"届く","why":"見落とす","at":1798000000000,"log":[],"conds":[{"name":"通知が届く","items":["P-90"],"now":{"short":"通知","icon":"M1 1h9","level":"part","at":1798000000000,"have":[],"left":[%s]}}]}}`
	done := `{"id":"P-90","version":3,"data":{"answer":"一覧","at":1798000000000,"state":"done","step":3,"note":"","doneAt":1798000000000,"log":[]}}`
	with := func(left string) Listed {
		return read(t, map[string]string{"items": strings.Replace(item, `"at":1`, `"at":1798000000000`, 1), "plans": plan, "answers": done, "goals": fmt.Sprintf(goal, left)}).Listed()
	}
	l := with(`{"text":"実際の端末で確認"}`)
	if len(l.Faults) > 0 || len(l.Remains) != 1 || l.Remains[0].Cond != "通知が届く" || l.Remains[0].Left[0] != "実際の端末で確認" {
		t.Errorf("%+v %v", l.Remains, l.Faults)
	}
	if l := with(""); l.Remains != nil {
		t.Errorf("%+v", l.Remains)
	}
}
