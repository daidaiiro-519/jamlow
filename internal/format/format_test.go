package format

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Each document lacks one thing; the answer has to name it.
func TestAFaultIsNamedInTheWordsOfThePage(t *testing.T) {
	const run = `{"list":[{"accept":0,"label":"操作","act":"開く","want":"表示される","at":1798423115492,"by":"確認"}]}`
	for _, c := range []struct{ collection, id, doc, want string }{
		{"runs", "P-12", run, "検証結果 P-12 の 検証結果の1件目：「実際の結果」（got）を入力してください"},
		{"wishes", "W-30", `{"said":"見たい","at":"今日"}`, "要望 W-30 の 日時：整数で入力してください"},
		{"wishes", "W-30", `{"said":"見たい","at":1798423115492,"name":"十六文字を超える長さの短い名前の例"}`, "16文字以内"},
		{"wishes", "x30", `{"said":"見たい","at":1798423115492}`, "決められた書き方"},
		{"items", "P-12", `{"title":"検索","kind":"app","trouble":"a","rank":"b","at":1798423115492}`, "使用できる値は、product、harness です"},
		{"items", "P-12", `{"title":"","kind":"product","trouble":"a","rank":"b","at":1798423115492}`, "P-12 の タイトル：入力してください"},
		{"plans", "P-12", `{"ask":"a","trouble":"b","accept":[{"name":"a","given":"b","do":"c","see":"d"}],"answers":[{"name":"a","out":"b","said":"c"}]}`, "「完成イメージ」（picture）を入力してください"},
		{"goals", "product", `{"text":"a","why":"b","at":1798423115492,"conds":[],"next":{"text":"c"}}`, "ゴール プロダクトのゴール の 次の案：「作成した日時」（at）を入力してください"},
		{"doing", "P-12", `{"steps":["調査"],"step":0,"at":1798423115492,"beat":1798423115492,"title":"x"}`, "title は、使用できない名前です"},
		{"other", "a", `{}`, "「other」というデータの種類はありません"},
	} {
		var doc any
		if err := json.Unmarshal([]byte(c.doc), &doc); err != nil {
			t.Fatal(err)
		}
		bad, err := Faults(c.collection, c.id, doc)
		if err != nil || len(bad) != 1 || !strings.Contains(bad[0], c.want) {
			t.Errorf("%s/%s: %q, %v; want %q", c.collection, c.id, bad, err, c.want)
		}
	}
}

func TestADocumentOfTheRightFormHasNoFault(t *testing.T) {
	for _, c := range [][3]string{
		{"doing", "product", `{"steps":["調査","実装"],"step":1,"at":1798423115492,"beat":1798423115492}`},
		{"goals", "product", `{"text":"a","why":"b","at":1798423115492,"conds":[],"next":null,"lack":null,"done":null}`},
		{"order", "now", `{"ids":["P-12"]}`},
	} {
		var doc any
		if err := json.Unmarshal([]byte(c[2]), &doc); err != nil {
			t.Fatal(err)
		}
		if bad, err := Faults(c[0], c[1], doc); err != nil || len(bad) > 0 {
			t.Errorf("%s: %q, %v", c[0], bad, err)
		}
	}
}

// Every field has a name to be called by, in the messages and in the skill.
func TestEveryFieldHasAName(t *testing.T) {
	var walk func(n *node, at string)
	walk = func(n *node, at string) {
		if n == nil {
			return
		}
		for k, p := range n.Properties {
			if p.Name == "" {
				t.Errorf("%s.%s has no x-name", at, k)
			}
			walk(p, at+"."+k)
		}
		walk(n.Items, at)
		if n.Ref == "" {
			walk(n.real().rest, at)
		}
	}
	walk(root, "")
	for k, d := range root.Defs {
		walk(d, k)
	}
}

func TestAWordThePageHasAnotherOneForIsNamed(t *testing.T) {
	const plan = `{"ask":"a","trouble":"b","accept":[{"name":"%s","given":"b","do":"c","see":"d"}],"answers":[{"name":"%s","out":"b","said":"c","picture":"<p>検索</p>"}]}`
	for _, c := range [][]string{
		{"支出を検索できる", "ホームで検索"},
		{"支出を適切に検索できる", "ホームで検索", "受け入れ条件の1件目 の 条件：「適切」では、満たしたかどうかを判断できない"},
		{"支出を検索できる", "一覧で検索", "「一覧」は、「バックログ」の意味なら「バックログ」に変更：案の1件目 の 案の名前"},
		{"支出を検索できる", "利用場面で検索", "案の1件目 の 案の名前：「利用場面」は、「ユースケース」に変更"},
		{"意思決定を残せる", "ホームで検索"},
	} {
		var doc any
		if err := json.Unmarshal(fmt.Appendf(nil, plan, c[0], c[1]), &doc); err != nil {
			t.Fatal(err)
		}
		wrong, common := Words("plans", doc)
		found := append(wrong, common...)
		if len(found) != len(c)-2 || len(found) > 0 && !strings.Contains(found[0], c[2]) {
			t.Errorf("%v: %q", c, found)
		}
	}
}

// A picture is judged by the words it shows, whether its markup or its script
// writes them, and never by its comments and styles.
func TestTheWordsOfAPictureAreNamedToBeJudged(t *testing.T) {
	const place = "「一覧」は、「バックログ」の意味なら「バックログ」に変更：案の1件目 の 完成イメージ"
	for picture, want := range map[string]string{
		// A 一覧 of the product's own things is no other word for the バックログ.
		"<p>支出の一覧</p>":                                               "",
		`<jam-step name="延滞の一覧">表示</jam-step>`:                       "",
		"<p>アイテムの一覧</p>":                                             place,
		`<jam-step name="一覧">表示</jam-step>`:                          place,
		`<div id="r"></div><script>r.innerHTML='<p>一覧</p>'</script>`: place,
		"<p>&#19968;覧</p>":                                           place,
		"<p>利用場面</p>":                                                "「利用場面」は、「ユースケース」の意味なら「ユースケース」に変更：案の1件目 の 完成イメージ",
		"<!-- 一覧 --><style>/* 一覧 */p::before{content:'一覧'}</style><script>// 一覧\n/* 一覧\n一覧 */let a=1 // 一覧\n</script><p>検索</p>": "",
		"<script>const a='https://example.com/',b='一覧'</script>":    place,
		"<script>let a=1 // x</script><p>一覧</p>":                    place,
		`<input accept="image/*"><p>一覧</p><script>/* x */</script>`: place,
		"<script>const a='image/*',b=`<p>一覧</p>` /* x */</script>":  place,
		"<script>const a=' // '+`一覧`</script>":                      place,
		"<script>const a='<style>',b='一覧'</script>":                 place,
		"<ul><li>確認</li><li>待ち</li></ul><p>意思決定</p>":                "",
	} {
		plan := map[string]any{"answers": []any{map[string]any{"name": "ホームで検索", "picture": picture}}}
		wrong, common := Words("plans", plan)
		if len(wrong) > 0 || strings.Join(common, "") != want {
			t.Errorf("%s: %q %q", picture, wrong, common)
		}
	}
	// What was there before keeps its words; what it changes into is judged.
	_, common := Words("plans", map[string]any{"change": map[string]any{"was": "<p>記録</p>", "now": "<p>一覧</p>"}})
	if len(common) != 1 || !strings.Contains(common[0], "「一覧」") || !strings.HasSuffix(common[0], "変更後") {
		t.Errorf("%q", common)
	}
}
