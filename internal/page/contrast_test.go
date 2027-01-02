package page

import (
	"strings"
	"testing"
)

const waited = `{"name":"検索を待つ時間","was":{"bar":{"n":9,"text":"9秒"}},"now":{"bar":{"n":2,"text":"約2秒"%s}}}`

func TestAPictureShowsWhatBecomesDifferent(t *testing.T) {
	guess := strings.Replace(waited, "%s", `,"guess":true`, 1)
	for name, c := range map[string]struct{ change, want string }{
		"a time":              {`{"scenes":[` + guess + `]}`, ""},
		"a screen":            {`{"was":"<p>a</p>","now":"<p>b</p>"}`, ""},
		"a screen and parts":  {`{"was":"<p>a</p>","now":"<p>b</p>","build":{"name":"検索","was":[[{"name":"一覧"}]],"now":[[{"name":"索引"}]]}}`, ""},
		"both kinds":          {`{"was":"<p>a</p>","now":"<p>b</p>","scenes":[` + guess + `]}`, "どちらか1つ"},
		"half a screen":       {`{"now":"<p>b</p>"}`, "両方"},
		"only parts":          {`{"build":{"name":"検索","was":[[{"name":"一覧"}]],"now":[[{"name":"索引"}]]}}`, "scenes を書く"},
		"a chart of words":    {`{"was":"<jam-flow></jam-flow>","now":"<jam-flow></jam-flow>"}`, "流れ図"},
		"two kinds of sides":  {`{"scenes":[{"name":"予約","was":{"marks":["ok"]},"now":{"rows":[{"name":"本","state":"残る"}]}}]}`, "同じ1つ"},
		"nothing drawn":       {`{"scenes":[{"name":"予約","was":{"say":"前"},"now":{"say":"後"}}]}`, "同じ1つ"},
		"nothing different":   {`{"scenes":[{"name":"予約","was":{"marks":["ok"],"say":"前"},"now":{"marks":["ok"],"say":"後"}}]}`, "絵が同じ"},
		"parts that are same": {`{"scenes":[` + guess + `],"build":{"name":"検索","was":[[{"name":"一覧"}]],"now":[[{"name":"一覧"}]]}}`, "build を書かない"},
	} {
		got := strings.Join(unclear(document(t, c.change)), "。")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
	if unclear(nil) != nil {
		t.Error("a plan without pictures has none to check")
	}
}

func TestAnExpectedNumberGivesWayToTheMeasuredOne(t *testing.T) {
	guess, real := strings.Replace(waited, "%s", `,"guess":true`, 1), strings.Replace(waited, "%s", "", 1)
	change := document(t, `{"scenes":[`+guess+`]}`)
	for diff, left := range map[string]bool{`{}`: true, `{"scenes":[` + guess + `]}`: true, `{"scenes":[` + real + `]}`: false} {
		if got := unmeasured(change, document(t, diff)); strings.Contains(got, "検索を待つ時間") != left {
			t.Errorf("%s: %q", diff, got)
		}
	}
	// Nothing was expected: there is nothing to replace.
	if got := unmeasured(document(t, `{"scenes":[`+real+`]}`), nil); got != "" {
		t.Error(got)
	}
	// The whole way: the item cannot be given to the person before the number is measured.
	run := `{"id":"P-90","version":1,"data":{"list":[{"accept":0,"label":"操作","act":"開く","want":"c","got":"c","at":1,"by":"確認","blind":{"none":"文言だけの変更"}}],"inside":{"parts":["検索"],"how":[],"tech":[],"made":[],"keeps":[{"name":"画面","note":"比べた"}],"diff":{"was":{"says":"遅い","flow":[]},"now":{"says":"速い","flow":[]}%s}}}}` + "\n"
	for more, refused := range map[string]bool{"": true, `,"scenes":[` + real + `]`: false} {
		d := map[string]string{"items": one("P-90", "検索", `,"scope":{"change":["検索"],"keep":["画面"]}`), "plans": planned("P-90"), "answers": adopted("P-90", "working", ""), "runs": strings.Replace(run, "%s", more, 1)}
		p := read(t, d)
		p.data["plans"]["P-90"]["change"] = map[string]any(change)
		r, err := p.Store([]Change{{Op: "merge", Path: "answers/P-90", Data: map[string]any{"state": "check", "step": 2}}}, now0)
		if err != nil || strings.Contains(r.Refused, "見込みの数が残っている") != refused {
			t.Errorf("%q: %v %s", more, err, r.Refused)
		}
	}
}
