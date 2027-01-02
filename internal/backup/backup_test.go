package backup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func parse(t *testing.T, text string) Data {
	t.Helper()
	var d Data
	if err := decode([]byte(text), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func file(t *testing.T, text string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

const sound = `{
"items":{
 "P-90":{"title":"通知","trouble":"届かない","kind":"product","at":1,"from":[{"wish":"W-01"}]},
 "P-91":{"title":"一覧","trouble":"見落とす","kind":"product","at":2,"from":[]}},
"plans":{
 "P-90":{"answers":[{"name":"即時"},{"name":"毎朝"}],"pick":{"name":"即時"},"accept":[{"name":"届く","see":"表示される"}]},
 "P-91":{"answers":[{"name":"表"}],"accept":[{"name":"並ぶ","see":"3件ある"}]}},
"answers":{},"runs":{},"wishes":{"W-01":{"said":"知らせて"}},"mixes":{},
"order":{"now":{"ids":["P-90","P-91"]}},"goals":{"product":{"conds":[{"items":["P-90"]}]}}}`

func TestADocumentIsKeptAsItIs(t *testing.T) {
	dir := t.TempDir()
	d := must[Data](t)(Dumps([]string{"items=" + file(t, `{"id":"A","data":{"b":1.50,"a":"<通知>","c":[]}}`+"\n\n"+`{"id":"B","data":{"n":1811811600000}}`)}))
	if err := Save(dir, d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "items/A.json")); string(b) != "{\n \"a\": \"<通知>\",\n \"b\": 1.50,\n \"c\": []\n}\n" {
		t.Fatalf("%s", b)
	}
	if diff := must[[]string](t)(Diff(dir, d)); len(diff) != 0 {
		t.Fatal(diff)
	}
	delete(d["items"], "A")
	d["items"]["B"]["n"], d["items"]["C"] = "2", Doc{}
	if diff := must[[]string](t)(Diff(dir, d)); !slices.Equal(diff, []string{"items/A", "items/B", "items/C"}) {
		t.Fatal(diff)
	}
	if err := Save(dir, d); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "items/A.json")); !os.IsNotExist(err) {
		t.Fatal("a document that is gone keeps its file")
	}
	if _, err := Dumps([]string{"items=" + file(t, `{"id":"../A","data":{}}`)}); err == nil {
		t.Fatal("an id leads out of the backup")
	}
}

func TestEveryFaultIsNamed(t *testing.T) {
	compared := func(d Data) {
		s, _ := d.State()
		d["items"]["P-91"]["compared"] = Doc{"P-90": s.Mark("P-91") + "-" + s.Mark("P-90")}
	}
	for want, change := range map[string]func(Data){
		"": func(Data) {},
		"items/P-91 「通知」（P-90）との重複を照合していない": func(d Data) { delete(d["items"]["P-91"], "compared") },
		"plans/P-90 推奨が案にない":                func(d Data) { sub(d["plans"]["P-90"], "pick")["name"] = "毎晩" },
		"plans/P-91 判定できない条件：並ぶ":            func(d Data) { docs(d["plans"]["P-91"], "accept")[0]["see"] = "正しく並ぶ" },
		"plans/P-92 アイテムがない":                func(d Data) { d["plans"]["P-92"] = Doc{} },
		"answers/P-90 採用した案が、案の一覧にない":       func(d Data) { d["answers"]["P-90"] = Doc{"answer": "毎晩", "state": "working"} },
		"answers/P-90 無効だが、置き換えた採用がない":      func(d Data) { d["answers"]["P-90"] = Doc{"answer": "即時", "state": "void"} },
		"items/P-90 元の要望がない：W-01":           func(d Data) { delete(d["wishes"], "W-01") },
		"items/P-90 統合先がない":                 func(d Data) { d["items"]["P-90"]["merged"] = Doc{"into": "P-99", "kind": "out"} },
		"items/P-90 統合先に、取り込みの内容がない":        func(d Data) { d["items"]["P-90"]["merged"] = Doc{"into": "P-91", "kind": "in"} },
		"order/now アイテムがない：P-99":            func(d Data) { d["order"]["now"]["ids"] = []any{"P-99"} },
		"goals/product アイテムがない：P-99":        func(d Data) { docs(d["goals"]["product"], "conds")[0]["items"] = []any{"P-99"} },
		"answers/P-90 未検証が残っているのに、受け入れを依頼済み：1件": func(d Data) {
			d["answers"]["P-90"] = Doc{"answer": "即時", "state": "check"}
			d["runs"]["P-90"] = Doc{"list": []any{Doc{"accept": 0, "want": "a", "got": "a"}, Doc{"accept": 0, "want": "a", "got": "a", "rest": "iPhone"}}}
		},
		"mixes/M-01 アイテムの内容が変わったため、組み合わせの見直しが必要": func(d Data) {
			d["mixes"]["M-01"] = Doc{"ids": []any{"P-90", "P-91"}, "kind": "near", "marks": Doc{"P-90": "x", "P-91": "y"}}
		},
	} {
		d := parse(t, sound)
		compared(d)
		change(d)
		if got := strings.Join(must[[]string](t)(d.Faults()), "\n"); got != want {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	}
}

func TestFormNamesTheDocument(t *testing.T) {
	bad := must[[]string](t)(parse(t, `{"wishes":{"W-01":{"said":"a","at":1811811600000},"W-02":{"said":"b"}},"other":{"C":{}}}`).Form())
	if len(bad) != 2 || !strings.Contains(bad[0], "other") || !strings.Contains(bad[1], "W-02") {
		t.Fatal(bad)
	}
}

func TestItemsAreMarkedOnceTheyWereRead(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, parse(t, sound)); err != nil {
		t.Fatal(err)
	}
	if left := must[[]string](t)(Compare(dir, nil)); len(left) != 1 || !strings.Contains(left[0], "P-90 通知 ／ 届かない ／ 届く") {
		t.Fatal(left)
	}
	if left := must[[]string](t)(Compare(dir, []string{"P-91"})); len(left) != 0 {
		t.Fatal(left)
	}
	m := Mix{Kind: "near", IDs: []string{"P-91", "P-90"}, Name: "通知", Shared: "s", Why: "w"}
	if id := must[string](t)(m.Put(dir, time.UnixMilli(1811811600000))); id != "M-01" {
		t.Fatal(id)
	}
	d := must[Data](t)(Load(dir))
	d["mixes"]["M-01"]["state"] = "apart"
	if err := Save(dir, d); err != nil {
		t.Fatal(err)
	}
	m.IDs = []string{"P-90", "P-91"}
	if id := must[string](t)(m.Put(dir, time.UnixMilli(1811811600001))); id != "M-01" {
		t.Fatal("the same items get a second mix", id)
	}
	d = must[Data](t)(Load(dir))
	if f := must[[]string](t)(d.Faults()); len(f) != 0 || str(d["mixes"]["M-01"], "state") != "apart" {
		t.Fatal(f, d["mixes"])
	}
	if _, err := (Mix{Kind: "same", IDs: []string{"P-90", "P-91"}, Into: "P-99"}).Put(dir, time.Now()); err == nil {
		t.Fatal("merged into an item outside the mix")
	}
}

func TestADatabaseIsBroughtLevelWithoutDeleting(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, parse(t, `{"answers":{"A":{"state":"done","seen":1},"B":{"state":"open"},"C":{"state":"open"}}}`)); err != nil {
		t.Fatal(err)
	}
	live := must[[]Row](t)(Rows(file(t, `{"id":"A","version":3,"data":{"state":"check","seen":9,"note":"n"}}
{"id":"C","version":1,"data":{"state":"open"}}
{"id":"D","version":1,"data":{}}`)))
	ops, only, err := Behind(dir, map[string][]Row{"answers": live})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Encode(ops)
	if got := strings.Join(strings.Fields(string(b)), ""); got != `[{"op":"merge","path":"answers/A","data":{"state":"done"},"ifVersion":3},{"op":"set","path":"answers/B","data":{"state":"open"}}]` {
		t.Fatal(got)
	}
	if !slices.Equal(only, []string{"answers/D", "answers/A note"}) {
		t.Fatal(only)
	}
}

func TestAConversationIsKeptBeforeItIsSummedUp(t *testing.T) {
	home := t.TempDir()
	talk := `{"id":"t2","version":2,"data":{"about":"通知","said":"b","at":20,"reply":"r","replyAt":25}}
{"id":"t1","version":1,"data":{"about":"通知","said":"a","at":10,"reply":"r"}}
{"id":"t3","version":1,"data":{"about":"一覧","said":"c","at":30}}`
	ops, err := Digest(home, "P-90", "通知", file(t, talk), file(t, " 要約\n"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Encode(ops)
	if got := strings.Join(strings.Fields(string(b)), ""); got != `[{"op":"set","path":"talk/sP-90","data":{"about":"通知","at":20,"count":2,"reply":"要約","replyAt":25,"said":"会話の要約","shown":20}},{"op":"delete","path":"talk/t1","ifVersion":1},{"op":"delete","path":"talk/t2","ifVersion":2}]` {
		t.Fatal(got)
	}
	if b, _ := os.ReadFile(filepath.Join(home, "conversations/P-90.json")); !strings.Contains(string(b), `"said": "a"`) {
		t.Fatalf("%s", b)
	}
	if _, err := Digest(home, "P-91", "一覧", file(t, talk), file(t, "s")); err == nil {
		t.Fatal("a message without a reply is lost")
	}
}

func TestProposalsMayWaitTogether(t *testing.T) {
	p := func(id, more string) string {
		return `{"id":"` + id + `","name":"n","short":"s","text":"t","at":1` + more + `}`
	}
	for list, want := range map[string]string{
		p("PR-01", `,"added":2,"group":"見た目"`) + "," + p("PR-02", "") + "," + p("PR-03", ""): "",
		p("PR-01", `,"group":"操作"`): "分類がない：操作",
		p("PR-01", `,"added":2`) + "," + p("PR-02", `,"with":"PR-01"`) + "," + p("PR-03", ""):                "",
		p("PR-01", `,"added":2`) + "," + p("PR-02", `,"with":"PR-01"`) + "," + p("PR-03", `,"with":"PR-01"`): "同じ原則の変更案が、2件ある：PR-01",
		p("PR-01", `,"added":2,"from":"R-01"`) + "," + p("PR-02", `,"from":"R-02","also":["R-01"]`):          "同じ指摘から作成した原則がある",
	} {
		var doc Doc
		if err := json.Unmarshal([]byte(`{"groups":[{"name":"見た目","means":"そろう"}],"list":[`+list+`]}`), &doc); err != nil {
			t.Fatal(err)
		}
		d := Data{"product": {"principles": doc}}
		l, err := d.Faults()
		all := strings.Join(l, "\n")
		if err != nil || (want == "") == strings.Contains(all, "product/principles") || !strings.Contains(all, want) {
			t.Errorf("%s: %v %s", want, err, all)
		}
	}
}

// The table of the patterns follows the data, in the words of the page, and
// what a person wrote around it stays.
func TestPatternsAreMadeFromTheData(t *testing.T) {
	top, product := t.TempDir(), func(patterns string) Data {
		return parse(t, `{"product":{"structure":{"at":1,"parts":[{"id":"app","name":"画面","role":"貸出","box":[0,0,1,1]}],"links":[]`+patterns+`}}}`)
	}
	at := filepath.Join(top, "docs", "ARCHITECTURE.md")
	put := func(d Data) string {
		t.Helper()
		for _, doc := range must[[]Document](t)(Documents(d)) {
			if _, err := doc.Put(top); err != nil {
				t.Fatal(err)
			}
		}
		return string(must[[]byte](t)(os.ReadFile(at)))
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	const own = "# 構成\n\n手書きの説明\n"
	if err := os.WriteFile(at, []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}
	none := put(product(""))
	if !strings.HasPrefix(none, own) || strings.Contains(none, "デザインパターン") || put(product(`,"patterns":[]`)) != none {
		t.Fatalf("without patterns there is no table:\n%s", none)
	}
	const table = `,"patterns":[{"name":"リポジトリ","note":"保存を1か所に|まとめる","url":"https://example.com/loans.ts","rows":[{"name":"貸出","note":"loans.ts"},{"name":"使用箇所","note":"%s"}]},{"name":"状態遷移"}]`
	one := put(product(strings.Replace(table, "%s", "受付", 1)))
	for _, want := range []string{"| [リポジトリ](https://example.com/loans.ts) | 保存を1か所に\\|まとめる | 貸出：loans.ts<br>受付 |\n", "| 状態遷移 |  |  |\n"} {
		if !strings.Contains(one, want) {
			t.Errorf("missing %q in\n%s", want, one)
		}
	}
	two := put(product(strings.Replace(table, "%s", "窓口", 1)))
	if two != strings.Replace(one, "<br>受付", "<br>窓口", 1) {
		t.Errorf("more than the row changed:\n%s", two)
	}
	odd := put(product(`,"patterns":[{"name":"集約","url":" https://example.com/a (b)|c.ts ","rows":[{"name":"貸出","note":"loans.ts"},{"name":""},{"name":"使用箇所","note":""},{"name":"","note":"受付"}]}]`))
	if want := "| [集約](https://example.com/a%20%28b%29%7Cc.ts) |  | 貸出：loans.ts<br>受付 |\n"; !strings.Contains(odd, want) {
		t.Errorf("missing %q in\n%s", want, odd)
	}
	if put(product("")) != none {
		t.Error("the table stays after the last pattern is gone")
	}
}
