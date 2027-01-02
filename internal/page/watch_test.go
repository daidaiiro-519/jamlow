package page

import (
	"fmt"
	"strings"
	"testing"
)

// What a changed way of working did not bring about in a real work is a reason
// to look back by itself, and is told only once.
func TestWhatAChangeDidNotBringAboutReachesTheLookBack(t *testing.T) {
	saw := func(ok bool) string {
		return fmt.Sprintf(`,"watched":[{"id":"H-10-1","say":"撮影してから保存","stage":"案の作成","at":%d,"ok":%t,"got":"作業中の検査：画像0枚","why":"撮影しなかった","done":%d}]`, t0, ok, t0+10)
	}
	d := func(ok bool) map[string]string {
		return map[string]string{"items": found("H-10", "案の確かめ方", "") + one("P-90", "検索", saw(ok)), "plans": planned("H-10", "P-90"), "answers": adopted("H-10", "done", "") + adopted("P-90", "working", ""), "product": reviewed(t0)}
	}
	r := read(t, d(false)).Listed().Review
	if r == nil || len(r.Unmet) != 1 || r.Unmet[0] != (Unmet{"H-10", "案の確かめ方", "撮影してから保存", "P-90", "案の作成", "撮影しなかった", "作業中の検査：画像0枚", t0 + 10}) || r.Room == 0 {
		t.Fatalf("%+v", r)
	}
	if r := read(t, d(true)).Listed().Review; r != nil {
		t.Errorf("what was so needs no look back: %+v", r)
	}
	again := d(false)
	again["product"] = reviewed(t0 + 20)
	if r := read(t, again).Listed().Review; r != nil {
		t.Errorf("told twice: %+v", r)
	}
}

func TestAPlanIsNotHandedOverBeforeWhatItWasToLookAtIsAnswered(t *testing.T) {
	d := map[string]string{"items": item, "plans": plan, "doing": fmt.Sprintf(`{"id":"P-90","version":3,"data":{"steps":["要望の確認","案の作成","案の比較"],"step":2,"at":%d,"beat":%d,"watched":[{"id":"H-10-1","say":"撮影してから保存","stage":"案の比較","at":%d}]}}`, now, now, now)}
	r, err := read(t, d).Compared("P-90", nil, now+1)
	if err != nil || !strings.Contains(r.Refused, "H-10-1「撮影してから保存」") || len(r.Writes) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	d["answers"] = `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1,"state":"working","step":1,"log":[]}}`
	g := read(t, d).Listed().Going
	if len(g) != 1 || len(g[0].Watch) != 1 || g[0].Watch[0].ID != "H-10-1" {
		t.Errorf("a new conversation has to know of it: %+v", g)
	}
}
