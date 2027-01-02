package rules

import (
	"encoding/json"
	"strings"
	"testing"
)

const now = 1811811600000

// two undecided items made after the comparison became a rule, B after A.
const two = `{"words":{
 "A":{"ask":"通知の追加","trouble":"届かない","answers":[{"name":"即時","said":"すぐに通知する"}],"accept":[{"name":"届く"}]},
 "B":{"ask":"通知の改善","trouble":"見落とす","answers":[{"name":"一覧","said":"一覧に表示する"}],"accept":[{"name":"見える"},{"name":"消える"}]}},
"sent":{},"runs":{},"order":{"ids":["A","B"]},"goals":{},"entries":[
 {"id":"A","title":"通知の追加","trouble":"届かない","at":1811811500000,"from":[{"wish":"W-1"}]},
 {"id":"B","title":"通知の改善","trouble":"見落とす","at":1811811500001,"from":[{"wish":"W-1"},{"wish":"W-2"}]}]}`

func load(t *testing.T, text string) *State {
	t.Helper()
	s := &State{}
	if err := json.Unmarshal([]byte(text), s); err != nil {
		t.Fatal(err)
	}
	return s
}

func compared(s *State) *State {
	s.Entries[1].Compared = map[string]string{"A": s.Mark("B") + "-" + s.Mark("A")}
	return s
}

func refused(t *testing.T, c Command, why string) {
	t.Helper()
	if !strings.Contains(c.Refused, why) || c.Refused == "" || len(c.Writes) != 0 {
		t.Fatalf("want a refusal with %q, got %+v", why, c)
	}
}

func written(t *testing.T, c Command, path, want string) {
	t.Helper()
	if c.Refused != "" {
		t.Fatal(c.Refused)
	}
	for _, w := range c.Writes {
		if b, _ := json.Marshal(w.Data); w.Path == path {
			if string(b) != want {
				t.Fatalf("%s\n got %s\nwant %s", path, b, want)
			}
			return
		}
	}
	t.Fatalf("%s is not written: %+v", path, c.Writes)
}

func TestAnItemIsComparedBeforeItIsAdopted(t *testing.T) {
	s := load(t, two)
	refused(t, s.Adopt("B", "一覧", "", nil, nil, now), "「通知の追加」との重複を照合していません")
	c := compared(s).Adopt("B", "一覧", "", nil, nil, now)
	written(t, c, "answers/B", `{"accept":["c1","c2"],"answer":"一覧","at":1811811600000,"note":"","reason":"","since":1811811600000,"state":"working"}`)
	changed := "別の問題"
	s.Words["A"].Trouble = &changed
	refused(t, s.Adopt("B", "一覧", "", nil, nil, now), "照合していません")
}

func TestTwoAdoptionsNeverContradict(t *testing.T) {
	s := compared(load(t, two))
	if err := json.Unmarshal([]byte(`[{"id":"A"}]`), &s.Entries[1].Against); err != nil {
		t.Fatal(err)
	}
	s.Sent["A"] = &Status{Answer: "即時", State: "done", Log: []Past{}}
	refused(t, s.Adopt("B", "一覧", "", nil, nil, now), "過去の採用「通知の追加」と矛盾しています")
	c := s.Adopt("B", "一覧", "", []string{"A"}, nil, now)
	written(t, c, "answers/A", `{"by":"B","state":"void","was":"done"}`)
}

func TestOnlyWhatIsCheckedInFullIsAccepted(t *testing.T) {
	s := load(t, two)
	s.Sent["A"] = &Status{Answer: "即時", State: "working"}
	refused(t, s.Step("A", "accept", "", now), "「受け入れ」の段階ではありません")
	s.Sent["A"].State = "check"
	run := s.Runs["A"]
	for _, r := range []Run{{Want: "届く", Got: "届かない"}, {Want: "届く", Got: "届く", Rest: "iPhone"}} {
		run.List = append(run.List, r)
		s.Runs["A"] = run
		refused(t, s.Step("A", "accept", "", now), "検証が終わっていない")
	}
	run.List = append(run.List, Run{Want: "届く\n", Got: " 届く"})
	s.Runs["A"] = run
	if c := s.Step("A", "accept", "", now); c.Refused != "" {
		t.Fatal(c.Refused)
	}
}

func TestDuplicatesBecomeOneAndComeApart(t *testing.T) {
	s := compared(load(t, two))
	s.Mixes = []*Mix{{ID: "M", IDs: []string{"A", "B"}, Kind: "same", Why: "重複", Into: "A", Marks: map[string]string{"A": s.Mark("A"), "B": s.Mark("B")}}}
	c := s.Mix("M", "mix", now)
	written(t, c, "items/A", `{"from":[{"wish":"W-1"},{"wish":"W-2"}],"took":[{"id":"B","what":"重複","accept":[0,1],"from":[{"wish":"W-2"}]}]}`)
	s, err := s.after(c.Writes)
	if err != nil {
		t.Fatal(err)
	}
	written(t, s.Mix("M", "undo", now), "items/A", `{"from":[{"wish":"W-1"}],"took":[]}`)
}

func TestItemsAreAdoptedTogetherOrNotAtAll(t *testing.T) {
	s := compared(load(t, two))
	s.Mixes = []*Mix{{ID: "M", IDs: []string{"A", "B"}, Kind: "near", State: "mixed", Name: "通知", Marks: map[string]string{"A": s.Mark("A"), "B": s.Mark("B")}}}
	refused(t, s.AdoptMix("M", map[string]string{"A": "即時", "B": "ない案"}, nil, now), "この案は見つかりません")
	s.Wishes = []*Wish{{ID: "W-01", Of: "B", Said: "大きく"}}
	refused(t, s.AdoptMix("M", map[string]string{"A": "即時", "B": "一覧"}, nil, now), "要望の対応中")
	s.Wishes[0].Answered = now
	if c := s.AdoptMix("M", map[string]string{"A": "即時", "B": "一覧"}, nil, now); len(c.Writes) != 4 {
		t.Fatalf("%+v", c)
	}
}

func TestAGoalKeepsWhatAPressDoesNotChange(t *testing.T) {
	s := load(t, two)
	s.Goals = map[string]Goal{"product": {"text": "g", "why": "w", "at": 1.0, "conds": []any{map[string]any{"name": "c", "items": []any{}, "now": "survey"}}, "other": "kept"}}
	refused(t, s.Judge("product", "adopt", "", now), "すでに処理されています")
	written(t, s.Judge("product", "lack", " 速さ ", now), "goals/product", `{"at":1,"conds":[{"items":[],"name":"c","now":"survey"}],"lack":{"at":1811811600000,"said":"速さ"},"other":"kept","text":"g","why":"w"}`)
}

func TestAWishHoldsUpItsItemUntilItIsAnswered(t *testing.T) {
	s := load(t, two)
	s.Wishes = []*Wish{{ID: "W-01", Of: "A", Said: "大きく"}, {ID: "W-02", Of: "A", Said: "赤く"}, {ID: "W-03", Of: "B", Answered: 5}, {ID: "W-04", Of: "B", Done: true}, {ID: "W-05", Of: "product"}}
	plan := s.Words["A"].Answers[0].Name
	refused(t, s.Adopt("A", plan, "", nil, nil, now), "要望の対応中")
	s.Sent["A"] = &Status{Answer: plan, State: "check"}
	refused(t, s.Step("A", "accept", "", now), "要望の対応中")
	refused(t, s.TakeBack("B", now), "対応中の要望はありません")
	c := s.TakeBack("A", now)
	if len(c.Writes) != 2 || c.Writes[0].Path != "wishes/W-01" || c.Writes[1].Path != "wishes/W-02" {
		t.Fatalf("%+v", c)
	}
	s.Wishes[0].Off, s.Wishes[1].Answered = now, now
	refused(t, s.Step("A", "accept", "", now), "検証結果がない条件があります：届く")
	checked(s, "A", 0)
	if c = s.Step("A", "accept", "", now); c.Refused != "" {
		t.Error(c.Refused)
	}
}

func called(t *testing.T, in, want string) {
	t.Helper()
	got, err := Call([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
}

func TestAScreenAsksTheRulesInsteadOfKnowingThem(t *testing.T) {
	called(t, `{"state":{"words":{
 "A":{"ask":"通知","answers":[{"name":"即時","said":"すぐ"}],"accept":[{"name":"届く"}]},
 "B":{"ask":"一覧","answers":[{"name":"表","said":"表"},{"name":"地図","said":"地図"}],"accept":[{"name":"見える"}]},
 "C":{"ask":"通知音","answers":[{"name":"鐘","said":"鐘"}],"accept":[{"name":"鳴る"}]}},
"sent":{"A":{"answer":"即時","state":"done","at":1}},"order":{"ids":["B","C"]},
"runs":{"B":{"list":[{"accept":0,"want":"出る","got":"出る"},{"accept":0,"want":"出る","got":"出ない"}]}},
"goals":{"product":{"text":"届く","at":1,"conds":[{"name":"通知","items":["A"]},{"name":"一覧","items":["B"]}]}},
"entries":[{"id":"A","title":"通知","at":1},{"id":"B","title":"一覧","at":1,"against":[{"id":"A","plan":"地図"}]},{"id":"C","title":"通知音","at":1,"over":[{"by":"B","kind":"in"}]}]}}`,
		`{"uncompared":{},"left":{"B":[{"accept":0,"want":"出る","got":"出ない","rest":""}]},"clash":{"B":{"地図":["A"],"表":[]}},"folds":{"B":["C"]},"mixes":{},"goals":{"product":{"conds":[{"level":"good","name":"達成","done":1,"of":1,"items":["A"],"left":[]},{"level":"part","name":"途中","done":0,"of":1,"items":["B"],"left":[{"text":"一覧","item":"B"}]}],"ripe":false}},"held":{},"wishes":{},"estimates":{},"usual":{"works":[],"time":{"items":[],"total":0,"again":0,"untold":true,"works":[]}},"items":{"A":{"stage":"done","status":"完了"},"B":{"stage":"choose","status":"採用","act":"you","state":"操作待ち","task":"案の採用","for":"案を比較し、採用する案を判断","turn":"採用"},"C":{"stage":"choose","status":"採用","act":"you","state":"操作待ち","task":"案の採用","for":"案を比較し、採用する案を判断","turn":"採用"}},"works":[{"stage":"choose","status":"採用","act":"you","state":"操作待ち","task":"案の採用","for":"案を比較し、採用する案を判断","turn":"採用","id":"B","kind":"product","title":"一覧","who":"mix","to":"B"},{"stage":"choose","status":"採用","act":"you","state":"操作待ち","task":"案の採用","for":"案を比較し、採用する案を判断","turn":"採用","id":"C","kind":"product","title":"通知音","who":"mix","to":"C"}],"starts":{},"proof":{"A":[-1],"B":[1],"C":[-1]},"conditions":{},"history":{"A":[{"id":"1-adopt","at":1,"kind":"adopt","by":"person","name":"採用","plan":"即時","said":"すぐ"}]},"memories":{}}`)
	// A condition without items is met when a survey found it good and nothing is left.
	called(t, `{"state":{"goals":{
"product":{"text":"g","at":1,"conds":[{"name":"a","items":[],"now":{"level":"good","left":[]}}]},
"harness":{"text":"h","at":1,"conds":[{"name":"a","items":[],"now":{"level":"good","left":[{"text":"x"}]}},{"name":"b","items":[],"now":{"level":"part","left":[]}},{"name":"c","items":[]}]}}}}`,
		`{"uncompared":{},"left":{},"clash":{},"folds":{},"mixes":{},"goals":{"harness":{"conds":[{"level":"part","name":"途中","done":0,"of":1,"items":[],"left":[{"text":"x"}]},{"level":"part","name":"途中","done":0,"of":0,"items":[],"left":[]},{"level":"part","name":"途中","done":0,"of":0,"items":[],"left":[]}],"ripe":false},"product":{"conds":[{"level":"good","name":"達成","done":0,"of":0,"items":[],"left":[]}],"ripe":true}},"held":{},"wishes":{},"estimates":{},"usual":{"works":[],"time":{"items":[],"total":0,"again":0,"untold":true,"works":[]}},"items":{},"works":[{"act":"you","state":"操作待ち","task":"達成の判断","for":"結果を確認し、達成したかを判断","turn":"達成の判断","id":"product","kind":"product","title":"プロダクトゴール","who":"mix","to":"goal"}],"starts":{},"proof":{},"conditions":{},"history":{},"memories":{}}`)
	called(t, `{"goal":{"text":"届く","why":"見落とさない","at":1,"conds":[{"name":"通知","items":[]},{"name":"音","items":[]}],"next":{"text":"届く","conds":[{"name":"通知","items":[]},{"name":"一覧","items":[]}]}}}`,
		`{"usable":true,"sort":"change","added":["一覧"],"removed":["音"]}`)
	called(t, `{"run":{"want":"出る","got":"出る"}}`, `true`)
}

func TestAnUpdateIsAskedForOnce(t *testing.T) {
	s := &State{}
	if c := s.Do(Press{Do: "renew", T: 5}); c.Refused == "" {
		t.Errorf("%+v", c)
	}
	s.Update = &Update{Version: "0.9.0"}
	c := s.Do(Press{Do: "renew", T: 5})
	if c.Text != "Jamlowを0.9.0に更新します。" || len(c.Writes) != 1 || c.Writes[0].Path != "product/update" || c.Writes[0].Data.(Doc)["asked"] != int64(5) {
		t.Errorf("%+v", c)
	}
	s.Update.Asked = 5
	if c := s.Do(Press{Do: "renew", T: 6}); c.Refused == "" {
		t.Errorf("%+v", c)
	}
}

func TestTheDailyCheckIsStartedOnceAndAFixIsMergedOnce(t *testing.T) {
	s := &State{}
	if c := s.Do(Press{Do: "mend", Name: "sample-search", T: 5}); c.Refused == "" {
		t.Errorf("%+v", c)
	}
	c := s.Do(Press{Do: "guard", T: 5})
	if len(c.Writes) != 1 || c.Writes[0].Path != "product/security" || c.Writes[0].Data.(Doc)["asked"] != int64(5) {
		t.Errorf("%+v", c)
	}
	s.Security = &Security{Asked: 5, List: []Vulnerable{{Name: "sample-build", Version: "3.0", Why: "配布しない", IDs: []string{"GHSA-1"}}, {Name: "sample-search", Version: "1.2.0", Hit: true, Why: "本の検索で使用"}}}
	for _, p := range []Press{{Do: "guard", T: 6}, {Do: "mend", Name: "sample-build", T: 6}, {Do: "mend", Name: "sample-search", T: 6}} {
		if c := s.Do(p); c.Refused == "" {
			t.Errorf("%+v: %+v", p, c)
		}
	}
	s.Security.List[1].URL = "https://example.com/1"
	c = s.Do(Press{Do: "mend", Name: "sample-search", T: 6})
	if list := c.Writes[0].Data.(Doc)["list"].([]Vulnerable); list[0].IDs[0] != "GHSA-1" || list[1].Merge != 6 || list[1].Why == "" || s.Security.List[1].Merge != 0 {
		t.Errorf("%+v", c)
	}
	s.Security.List[1].Merge = 6
	if c := s.Do(Press{Do: "mend", Name: "sample-search", T: 7}); c.Refused == "" {
		t.Errorf("%+v", c)
	}
}
