package page

import (
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

const glance = `"got":"検索すると2件出る","at":1811811600000,"edge":1811811600000`

// A plan goes before the person only when its pictures alone say what is written about them.
func TestAPlanWaitsUntilItsPicturesSayTheSame(t *testing.T) {
	two := `{"change":{"was":"<p>前</p>","now":"<p>後</p>"},"answers":[{"name":"一覧","picture":"<p>"}],"checked":{"blind":[%]}}`
	for name, c := range map[string]struct{ blind, want string }{
		"nobody looked":        {``, "「変更点」「一覧」絵だけを見た別の会話の答えがない"},
		"one was left out":     {`{"of":"一覧",` + glance + `}`, "「変更点」絵だけを見た"},
		"it says another":      {`{"of":"一覧",` + glance + `},{"of":"変更点",` + glance + `,"bad":"予約の画面に見える"}`, "「変更点」絵だけを見た答えが、書いてある内容と違う：予約の画面に見える"},
		"it melts away":        {`{"of":"一覧","got":"g","at":1},{"of":"変更点",` + glance + `}`, "「一覧」部品と背景の境界、二重の枠を検査していない"},
		"all say the same":     {`{"of":"一覧",` + glance + `},{"of":"変更点",` + glance + `}`, ""},
		"still another":        {`{"of":"一覧",` + glance + `},{"of":"変更点",` + glance + `,"bad":"予約の画面に見える","again":true}`, ""},
		"nobody can look":      {`{"undone":"別の会話を使えない"}`, ""},
		"only words are other": {`{"none":"文言だけの変更"}`, ""},
		"one is spared":        {`{"of":"一覧","none":"文言だけの変更"}`, "「変更点」絵だけを見た"},
	} {
		if got := unglanced(document(t, strings.Replace(two, "%", c.blind, 1))); c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// The same of what was checked: words alone are no picture.
func TestAResultWaitsUntilItsPictureSaysTheSame(t *testing.T) {
	const draw, panes = `"view":{"alt":"検索の結果","draw":{"rows":[{"name":"検索","mark":"ok","state":"2件"}]}}`, `"view":{"alt":"検索の結果","panes":[{"title":"検索","look":"term","lines":[{"t":"2件"}]}]}`
	for name, c := range map[string]struct{ with, want string }{
		"no picture":       {``, "文字だけで、絵がない"},
		"only words":       {panes + `,"blind":{` + glance + `}`, "文字だけで、絵がない"},
		"words, not seen":  {panes + `,"blind":{"undone":"別の会話を使えない"}`, "文字だけで、絵がない"},
		"nobody looked":    {draw, "絵だけを見た別の会話の答えがない"},
		"it says another":  {draw + `,"blind":{` + glance + `,"bad":"件数が違う"}`, "違う：件数が違う"},
		"it says the same": {draw + `,"blind":{` + glance + `}`, ""},
		"nobody can look":  {draw + `,"blind":{"undone":"別の会話を使えない"}`, ""},
	} {
		with := c.with
		if with != "" {
			with = "," + with
		}
		then := backup.Data{"items": {"P-90": document(t, `{"title":"検索","kind":"product","at":1}`)}, "plans": {"P-90": document(t, `{"accept":[{"name":"検索できる","given":"g","do":"d","see":"s"}],"answers":[{"name":"一覧"}]}`)},
			"answers": {"P-90": document(t, `{"answer":"一覧","at":1,"state":"check","step":2}`)},
			"runs":    {"P-90": document(t, `{"list":[{"accept":0,"label":"操作","act":"検索","want":"s","got":"s","at":5,"by":"確認"`+with+`}]}`)}}
		got := strings.Join((&Page{}).undrawnRuns("P-90", then), "。")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %s", name, got)
		}
		if told := untold("P-90", then); strings.Contains(told, "絵の照合は未実施") != strings.Contains(c.with, "undone") {
			t.Errorf("%s: %s", name, told)
		}
	}
}

// A picture that was drawn again is looked at again.
func TestADrawnPictureIsLookedAtAgain(t *testing.T) {
	plan := func(now, at string) backup.Doc {
		return document(t, `{"change":{"was":"a","now":"`+now+`"},"answers":[],"checked":{"blind":[{"of":"変更点","got":"g","at":`+at+`}]}}`)
	}
	run := func(shot, at string) backup.Doc {
		return document(t, `{"list":[{"accept":0,"view":{"alt":"a","shot":"`+shot+`"},"blind":{"got":"g","at":`+at+`}}]}`)
	}
	for name, c := range map[string]struct {
		got  []string
		want int
	}{
		"a plan drawn again":           {stale(plan("b", "1"), plan("c", "1")), 1},
		"a plan looked at again":       {stale(plan("b", "1"), plan("c", "2")), 0},
		"a plan left alone":            {stale(plan("b", "1"), plan("b", "1")), 0},
		"a result drawn again":         {outdatedRuns(run("b", "1"), run("c", "1")), 1},
		"a result looked at again":     {outdatedRuns(run("b", "1"), run("c", "2")), 0},
		"a result stored as it is now": {outdatedRuns(run("b", "1"), run("b", "1")), 0},
	} {
		if len(c.got) != c.want {
			t.Errorf("%s: %v", name, c.got)
		}
	}
}
