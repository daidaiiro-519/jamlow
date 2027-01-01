package rules

import (
	"slices"
	"strings"
	"testing"
)

const jst = 540

// hour is a time in the morning of the nth day, where the person is.
func hour(n, h int64) int64 { return (20000+n)*day + (h-9)*3600000 }

func acceptedOn(s *State, id string, t int64, log ...Past) {
	title, asked := id+"の機能", id+"の機能"
	s.Entries = append(s.Entries, &Entry{ID: id, Kind: "product", Title: &title, Usage: &Usage{Used: 1000000, Talks: []Talk{{ID: "a", Plan: 20, Build: 80, Checks: 600000, Runs: 2}}}})
	w := &Words{Ask: &asked, Answers: []Plan{{"案1", "案1にします。"}}}
	w.Accept = append(w.Accept, struct {
		Name string `json:"name"`
	}{"貸し出せる"})
	s.Words[id] = w
	s.Sent[id] = &Status{Answer: "案1", State: "done", DoneAt: t, Log: append(log, Past{At: t, Said: "受け入れ"})}
	s.Runs[id] = struct {
		List []Run `json:"list"`
	}{[]Run{{Accept: 0, Want: "a", Got: "a"}}}
}

func library() *State {
	s := &State{Words: map[string]*Words{}, Sent: map[string]*Status{}, Doing: map[string]*Work{}}
	s.Runs = map[string]struct {
		List []Run `json:"list"`
	}{}
	s.Wishes = []*Wish{{ID: "W-01", Said: "予約した本が届いたら知りたい", Done: true}}
	for _, id := range []string{"P-08", "P-09"} {
		asked := id
		s.Entries = append(s.Entries, &Entry{ID: id, Kind: "product", Title: &asked})
		s.Words[id] = &Words{Ask: &asked, Answers: []Plan{{"案1", "案1にします。"}}}
		s.Sent[id] = &Status{Answer: "案1", At: 1, State: "working"}
	}
	return s
}

func words(ids ...string) Replay {
	r := Replay{Next: &Change{Who: "flow", Say: "失敗した検査だけを、やり直す", Measure: "requests"}}
	for _, m := range turns {
		x := Said{Who: m, Kind: "good", Say: "うまくいった"}
		for _, id := range ids {
			x.Data = append(x.Data, Ref{Kind: OfAdopt, ID: id})
		}
		r.Say = append(r.Say, x)
	}
	return r
}

// kept puts what a command writes into the state, as the database would.
func put(s *State, c Command) {
	for _, w := range c.Writes {
		if id, is := strings.CutPrefix(w.Path, "doing/"); is && w.Op == "set" {
			x := w.Data.(Work)
			s.Doing[id] = &x
		}
		if w.Path == "product/playback" && w.Op == "set" {
			s.Playback = w.Data.(*Playback)
		}
		if w.Path == "product/playback" && w.Op == "update" {
			n := w.Data.(Doc)["next"].(Next)
			s.Playback.Next = &n
		}
	}
}

func TestTheSixLookBackOnceADay(t *testing.T) {
	s := library()
	for k, id := range []string{"P-01", "P-02", "P-03"} {
		acceptedOn(s, id, hour(1, int64(10+k)))
	}
	acceptedOn(s, "P-04", hour(2, 8)) // today: that is for tomorrow
	if c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst}); c.Refused != "" || !strings.Contains(c.Text, "3件の振り返りが、まだ") {
		t.Fatalf("not asked for: %+v", c)
	}
	r := words("P-01", "P-02", "P-03")
	first := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r})
	if first.Refused != "" || len(first.Writes) < 2 || first.Writes[1].Path != "product/playback" {
		t.Fatalf("%+v", first)
	}
	put(s, first)
	if p := s.Playback; !slices.Equal(p.Items, []string{"P-01", "P-02", "P-03"}) || p.Next.ID != "N-01" || p.Next.Base != 100 || p.Say[0].Data[0].Label != "採用：P-01の機能（案1）" {
		t.Errorf("%+v", p)
	}
	if s.Due(hour(2, 10), jst) != nil {
		t.Error("due twice a day")
	}
	if c := s.Work(Operation{Do: "begin", ID: "P-09", T: hour(2, 10), Zone: jst, Playback: &r}); c.Refused == "" {
		t.Error("looked back twice a day")
	}
	second := s.Work(Operation{Do: "begin", ID: "P-09", T: hour(2, 10), Zone: jst})
	if second.Refused != "" || strings.Contains(second.Text, "振り返り") || len(second.Writes) != len(first.Writes)-1 {
		t.Errorf("more to do for the second: %+v", second)
	}
	// Both begin with what was handed over.
	for _, c := range []Command{first, second} {
		if c.Handed != r.Next.Say {
			t.Errorf("not handed over: %+v", c)
		}
	}
	// The day after, only what was accepted since.
	if d := s.Due(hour(3, 9), jst); d == nil || !slices.Equal(d.Items, []string{"P-04"}) {
		t.Errorf("%+v", d)
	}
}

func TestADayWithoutAnAcceptanceIsNotLookedBackAt(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(2, 8))
	c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst})
	if c.Refused != "" || strings.Contains(c.Text, "振り返り") || len(c.Writes) != 2 {
		t.Errorf("%+v", c)
	}
	if s.Due(hour(2, 9), jst) != nil {
		t.Error("due")
	}
}

func TestTheDayIsThatOfThePerson(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 23))
	// 08:00 in Japan is still the day before where Claude runs.
	if s.Due(hour(2, 8), 0) != nil {
		t.Error("the fallback is the local time")
	}
	zone := jst
	s.Sent["P-01"].Zone = &zone
	if d := s.Due(hour(2, 8), 0); d == nil || d.Day != "10月5日" {
		t.Errorf("%+v", d)
	}
	s.Sent["P-02"] = &Status{State: "check", Answer: "案1"}
	acceptedOn(s, "P-02", 0)
	s.Sent["P-02"].State = "check"
	if c := s.Do(Press{Do: "step", ID: "P-02", What: "accept", T: 5, Zone: &zone}); c.Refused != "" || c.Writes[0].Data.(Doc)["zone"] != jst {
		t.Errorf("%+v", c)
	}
}

func TestNothingIsSaidWithoutData(t *testing.T) {
	s, n := library(), 0
	acceptedOn(s, "P-01", hour(1, 10))
	for name, change := range map[string]func(*Replay){
		"no data":         func(r *Replay) { r.Say[0].Data = nil },
		"unknown wish":    func(r *Replay) { r.Say[0].Data = []Ref{{Kind: OfWish, ID: "W-99"}} },
		"never sent back": func(r *Replay) { r.Say[0].Data = []Ref{{Kind: OfReturn, ID: "P-01"}} },
		"never failed":    func(r *Replay) { r.Say[0].Kind = "bad"; r.Say[0].Data = []Ref{{Kind: OfResult, ID: "P-01"}} },
		"another item":    func(r *Replay) { r.Say[0].Data = []Ref{{Kind: OfAdopt, ID: "P-08"}} },
		"no kind":         func(r *Replay) { r.Say[0].Data = []Ref{{ID: "P-01"}} },
		"somebody absent": func(r *Replay) { r.Say = r.Say[1:] },
		"too long":        func(r *Replay) { r.Say[0].Say = strings.Repeat("あ", 61) },
		"no next":         func(r *Replay) { r.Next = nil },
		"no such number":  func(r *Replay) { r.Next.Measure = "failures" },
	} {
		r := words("P-01")
		change(&r)
		if c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}); c.Refused == "" || len(c.Writes) > 0 {
			t.Errorf("%s: %+v", name, c)
		} else if strings.Contains(c.Refused, "根拠のデータがない会話と感想は、保存できません") {
			n++
		}
	}
	if n != 5 {
		t.Errorf("only %d say that data is needed", n)
	}
}

// A wish sent from the page keeps the id the page gave it, and proves a talk like any other.
func TestAWishFromThePageProvesATalk(t *testing.T) {
	s := library()
	s.Wishes = append(s.Wishes, &Wish{ID: "m1798808636273", Said: "返却日を大きく", At: 1})
	s.Doing["P-08"] = &Work{Steps: []string{"設計", "実装", "検証"}, Step: 1, At: 1, Beat: 1}
	c := s.Work(Operation{Do: "beat", ID: "P-08", T: 5, Talk: []Line{{Who: "dig", To: "flow", Say: "返却日が小さくて、読めないんだって", Kind: "see", Data: &Ref{Kind: OfWish, ID: "m1798808636273", Label: "x"}}, {Who: "flow", To: "dig", Say: "18pxにした"}}})
	if c.Refused != "" {
		t.Fatal(c.Refused)
	}
	if l := c.Writes[0].Data.(Work).Lines; len(l) != 2 || l[0].Data.Label != "" || l[1].At != 6 {
		t.Errorf("%+v", l)
	}
}

// The look back gets what was said on the stage, also what an older version kept apart.
func TestTheTalkReachesTheLookBack(t *testing.T) {
	s, n := library(), 0
	acceptedOn(s, "P-01", hour(1, 10))
	e, seen := s.find("P-01"), Ref{Kind: OfCheck, ID: "P-01", Label: "320pxの幅で1件はみ出した"}
	e.Lines = Conversation{{Who: "live", Say: "320pxで、題名がはみ出すよ", Kind: "bad", Data: &seen, At: 2000}, {Who: "flow", Say: "2行にした", At: 2001}}
	e.Felt = []Felt{{Who: "live", Kind: "bad", Say: "1つ、満たせなかった", Data: Ref{Kind: OfResult, ID: "P-01", Accept: &n}, At: 1000}}
	d := s.Due(hour(2, 9), jst)
	if l := d.Talk["P-01"]; len(l) != 3 || l[0].Say != "1つ、満たせなかった" || l[2].Say != "2行にした" || len(d.Bad) != 1 {
		t.Fatalf("%+v", d)
	}
	r := words("P-01")
	r.Say[4].Kind, r.Say[4].Data = "bad", []Ref{{Kind: OfResult, ID: "P-01"}, seen}
	c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r})
	if c.Refused != "" {
		t.Fatal(c.Refused)
	}
	r.Say[4].Data[1].Label = "言っていない検査"
	refused(t, s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}), "playback.talk")
}

func TestWhatWentWrongIsNotLeftOut(t *testing.T) {
	s, why, n := library(), "文字が小さい", 0
	acceptedOn(s, "P-01", hour(1, 10), Past{At: 5, Said: "差し戻し", Reason: &why})
	s.find("P-01").Felt = []Felt{{Who: "live", Kind: "bad", Say: "1つ、満たせなかった", Data: Ref{Kind: OfResult, ID: "P-01", Accept: &n}}}
	r := words("P-01")
	try := func() Command {
		return s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r})
	}
	if c := try(); !strings.Contains(c.Refused, "差し戻し：P-01の機能「文字が小さい」") {
		t.Errorf("%+v", c)
	}
	r.Say[0].Kind, r.Say[0].Data = "bad", []Ref{{Kind: OfReturn, ID: "P-01"}}
	if c := try(); !strings.Contains(c.Refused, "検証の失敗：P-01の機能（貸し出せる）") {
		t.Errorf("%+v", c)
	}
	r.Say[4].Kind, r.Say[4].Data = "bad", []Ref{{Kind: OfResult, ID: "P-01"}}
	if c := try(); c.Refused != "" {
		t.Errorf("%+v", c)
	}
}

func begun(s *State, next Next) {
	s.Playback = &Playback{At: hour(1, 9), Until: hour(1, 0), Items: []string{"P-00"}, Next: &next}
}

func TestTheChangeIsHandedToWhomItIsFor(t *testing.T) {
	s := library()
	begun(s, Next{ID: "N-01", Who: "live", Say: "評価は1回だけ", Measure: "runs", Base: 3, At: 10})
	c := s.Work(Operation{Do: "begin", ID: "P-08", T: 20})
	if c.Handed != "" {
		t.Errorf("handed to somebody else: %+v", c)
	}
	put(s, c)
	s.Doing["P-08"].Step = 1
	c = s.Work(Operation{Do: "next", ID: "P-08", T: 30})
	if c.Handed != "評価は1回だけ" || c.Writes[0].Data.(Work).Given.ID != "N-01" {
		t.Errorf("%+v", c)
	}
	// It is kept with the item.
	put(s, c)
	given := false
	for _, w := range s.item("P-08").told(nil) {
		_, given = w.Data.(Doc)["given"]
	}
	if !given {
		t.Error("not kept with the item")
	}
	// Taken back, no work gets it, and it cannot be taken back twice.
	off := s.Do(Press{Do: "playback", What: "cancel", T: 40})
	if off.Refused != "" {
		t.Fatal(off.Refused)
	}
	put(s, off)
	s.Doing["P-09"] = &Work{Steps: []string{"実装", "検証"}, At: 50, Beat: 50}
	if c := s.Work(Operation{Do: "next", ID: "P-09", T: 60}); c.Handed != "" || c.Writes[0].Data.(Work).Given != nil {
		t.Errorf("%+v", c)
	}
	if c := s.Do(Press{Do: "playback", What: "cancel", T: 70}); c.Refused == "" {
		t.Error("taken back twice")
	}
}

func TestWhatWentWrongIsForgottenLast(t *testing.T) {
	on := &Ref{Kind: OfAdopt, ID: "P-01"}
	l := Conversation{{Kind: "bad", Say: "first", Data: on}, {Kind: "see", Say: "found", Data: on}}
	for range remembered + 5 {
		l = l.and(Conversation{{Say: "answer"}})
	}
	if len(l) != remembered || l[0].Say != "first" || l[1].Say != "found" {
		t.Errorf("%d %+v", len(l), l)
	}
	for range remembered + 5 {
		l = l.and(Conversation{{Kind: "good", Say: "later", Data: on}})
	}
	if len(l) != remembered || l[0].Say != "first" || l[1].Say != "later" {
		t.Errorf("%d %+v", len(l), l)
	}
}

func TestWhatWasJustSaidIsSeen(t *testing.T) {
	on, l := &Ref{Kind: OfAdopt, ID: "P-01"}, Conversation{}
	for range remembered {
		l = l.and(Conversation{{Who: "live", Kind: "bad", Say: "failed", Data: on}})
	}
	l = l.and(Conversation{{Who: "live", Kind: "good", Say: "works", Data: on}, {Who: "flow", Say: "two lines"}, {Who: "live", Say: "thanks"}})
	if g := l.last(); len(l) != remembered || len(g) != 2 || g[0].Say != "works" || g[1].Say != "two lines" {
		t.Errorf("%d %+v", len(l), g)
	}
}

func TestAnOldFailureOutlivesTheUpdate(t *testing.T) {
	old := func(kind string) Felt {
		return Felt{Who: "live", Kind: kind, Say: kind, Data: Ref{Kind: OfAdopt, ID: "P-01"}}
	}
	on := &Ref{Kind: OfAdopt, ID: "P-01"}
	i := &Item{ID: "P-01", entry: &Entry{Felt: []Felt{old("bad")}, Lines: Conversation{{Kind: "bad", Say: "before", Data: on}}}, work: &Work{}}
	for range remembered + 3 {
		i.work.Felt = append(i.work.Felt, old("good"))
		i.work.Lines = i.work.Lines.and(Conversation{{Kind: "good", Say: "later", Data: on}})
	}
	d := i.told(nil)[0].Data.(Doc)
	if l := d["lines"].(Conversation); len(l) != remembered || l[0].Say != "before" {
		t.Errorf("%d %+v", len(l), l)
	}
	f := d["felt"].([]Felt)
	if len(f) != remembered || f[0].Kind != "bad" {
		t.Errorf("%d %+v", len(f), f)
	}
}

// The app asks for it where a work begins without it: then the same work begins a second time.
func TestABeginThatIsDoneAgainGetsTheChange(t *testing.T) {
	for who, step := range map[string]int{"flow": 0, "live": 2} {
		s := library()
		acceptedOn(s, "P-01", hour(1, 10))
		first := Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst}
		put(s, s.Work(first))
		r := words("P-01")
		r.Next.Who = who
		again := first
		again.T, again.Playback = hour(2, 9)+60000, &r
		c := s.Work(again)
		put(s, c)
		if step > 0 {
			s.Doing["P-08"].Step = step - 1
			c = s.Work(Operation{Do: "next", ID: "P-08", T: hour(2, 10), Zone: jst})
		}
		if c.Refused != "" || c.Handed != r.Next.Say {
			t.Errorf("%s: %+v", who, c)
		}
	}
}

func TestWhatWasTakenBackIsNotHandedOverAgain(t *testing.T) {
	s := library()
	r := words("P-01")
	s.Playback = &Playback{Until: hour(1, 0), Next: &Next{ID: "N-01", Who: "flow", Say: r.Next.Say, Measure: "requests", Base: 100, At: 10, Off: 20}}
	acceptedOn(s, "P-01", hour(1, 10))
	if d := s.Due(hour(2, 9), jst); d == nil || !slices.Contains(d.Past, r.Next.Say) {
		t.Fatalf("not told that it was taken back: %+v", d)
	}
	begin := Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}
	if c := s.Work(begin); !strings.Contains(c.Refused, "取り消された内容") {
		t.Errorf("handed over again: %+v", c)
	}
	if r.Next.Say = "設計を1回で決める"; s.Work(begin).Refused != "" {
		t.Error(s.Work(begin).Refused)
	}
}

func TestAChangeIsTriedThreeTimes(t *testing.T) {
	for name, x := range map[string]struct {
		base float64
		ok   int
		how  string
	}{"better": {200, 2, "improve"}, "no better": {100, 3, "none"}, "seldom done": {200, 1, "none"}} {
		s := library()
		begun(s, Next{ID: "N-01", Who: "flow", Say: "失敗した検査だけ", Measure: "requests", Base: x.base, At: 10})
		for k, id := range []string{"P-01", "P-02", "P-03"} {
			acceptedOn(s, id, hour(1, int64(10+k)))
			s.find(id).Given = &Given{"N-01", "失敗した検査だけ"}
		}
		r := words("P-01", "P-02", "P-03")
		try := func() Command {
			return s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r})
		}
		if c := try(); !strings.Contains(c.Refused, "tried") {
			t.Errorf("%s: %+v", name, c)
		}
		for k, id := range []string{"P-01", "P-02", "P-03"} {
			r.Tried = append(r.Tried, Trial{ID: id, OK: k < x.ok, Say: "守れた"})
		}
		c := try()
		put(s, c)
		p := s.Playback
		if c.Refused != "" || p.Tried == nil || p.Tried.How != x.how || *p.Tried.Tries[0].N != 100 || p.Past[0].How != x.how || p.Next.ID != "N-02" {
			t.Errorf("%s: %s %+v", name, c.Refused, p)
		}
		proven := s.Proven()
		if (len(proven) == 1) != (x.how == "improve") {
			t.Errorf("%s: %+v", name, proven)
		}
		if len(proven) == 1 {
			if l := proven[0].Improve.Proof.Rows; l[0].N != 100 || l[1].N != 200 {
				t.Errorf("%+v", proven)
			}
			s.find("P-09").Improve = &proven[0].Improve
			if len(s.Proven()) > 0 {
				t.Error("proposed twice")
			}
		}
	}
	// One that is still being tried stays.
	s := library()
	begun(s, Next{ID: "N-01", Who: "flow", Say: "失敗した検査だけ", Measure: "requests", Base: 200, At: 10})
	acceptedOn(s, "P-01", hour(1, 10))
	s.find("P-01").Given = &Given{"N-01", "失敗した検査だけ"}
	r := words("P-01")
	r.Tried = []Trial{{ID: "P-01", OK: true, Say: "守れた"}}
	o := Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}
	if c := s.Work(o); !strings.Contains(c.Refused, "試しています") {
		t.Errorf("%+v", c)
	}
	r.Next = nil
	c := s.Work(o)
	put(s, c)
	if c.Refused != "" || s.Playback.Next.ID != "N-01" || len(s.Playback.Next.Tries) != 1 || s.Playback.Tried.How != "" {
		t.Errorf("%s %+v", c.Refused, s.Playback)
	}
}
