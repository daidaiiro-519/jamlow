package page

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// A result says at once how it will read: a pass in other words is shown as a
// failure, and a condition without a result is named.
func TestResultsTellHowTheyAreShown(t *testing.T) {
	p := read(t, map[string]string{"items": one("P-90", "検索", ""), "plans": planned("P-90"), "answers": adopted("P-90", "working", "")})
	said := func(want, got, rest string) string {
		t.Helper()
		data := map[string]any{}
		if err := json.Unmarshal([]byte(fmt.Sprintf(`{"list":[{"accept":0,"label":"操作","act":"開く","want":"%s","got":"%s","at":%d,"by":"テスト"%s}]}`, want, got, t0+60000, rest)), &data); err != nil {
			t.Fatal(err)
		}
		r, err := p.Store([]Change{{"set", "runs/P-90", data}}, t0)
		if err != nil || r.Refused != "" {
			t.Fatal(err, r.Refused)
		}
		return r.Text
	}
	for _, c := range []struct{ want, got, rest, text string }{
		{"2件", "2件と表示", "", "：不一致（期待「2件」、実際「2件と表示」）"},
		{"印刷", "未確認", `,"rest":"プリンターがない"`, "：未検証（rest がある）"},
	} {
		if s := said(c.want, c.got, c.rest); !strings.Contains(s, c.text) {
			t.Errorf("%s: %s", c.text, s)
		}
	}
	if s := said("2件", "2件", ""); strings.Contains(s, "：一致") != strings.Contains(s, "：結果なし") || strings.Contains(s, "不一致") {
		t.Error(s)
	}
}
