package rules

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func liveSays(s *State) Said {
	return s.Playback.Say[slices.IndexFunc(s.Playback.Say, func(x Said) bool { return x.Who == live })]
}

func all(p *Playback) (n int) {
	for _, x := range p.Say {
		n += utf8.RuneCountInString(x.Say)
		if x.Who == live {
			for _, r := range x.Data {
				if r.Kind == OfEcho {
					n += utf8.RuneCountInString(r.Label)
				}
			}
		}
	}
	return n + utf8.RuneCountInString(p.Next.Say)
}

// Two were accepted, a wish came from one: that is told, and the other one is not told as a success.
func TestWhatCameBackIsToldTheDayAfter(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 10))
	acceptedOn(s, "P-02", hour(1, 11))
	s.Wishes = append(s.Wishes, &Wish{ID: "W-02", Of: "P-01", Said: "返却日が、まだ小さい", At: hour(1, 15)}, &Wish{ID: "W-03", Said: "どこかが使いにくい", At: hour(1, 16)}, &Wish{ID: "W-04", Of: "P-01", Said: "受け入れの前の要望", At: hour(1, 9)})
	d := s.Due(hour(2, 9), jst)
	if d == nil || d.Echoes == nil || len(d.Echoes.List) != 2 || d.Echoes.Rest != 0 {
		t.Fatalf("%+v", d)
	}
	if a, b := d.Echoes.List[0], d.Echoes.List[1]; a.ID != "P-01" || !slices.Equal(a.Wishes, []string{"W-02"}) || b.ID != "P-02" || len(b.Said) != 0 {
		t.Errorf("%+v", d.Echoes)
	}
	if !slices.Equal(d.Echoes.Loose, []string{"W-03"}) {
		t.Errorf("a wish that names no item: %v", d.Echoes.Loose)
	}
	r := words("P-01", "P-02")
	c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r})
	if c.Refused != "" {
		t.Fatal(c.Refused)
	}
	put(s, c)
	l := []string{}
	for _, x := range liveSays(s).Data {
		if x.Kind == OfEcho {
			l = append(l, x.Label)
		}
	}
	if len(l) != 2 || !strings.Contains(l[0], "反応1件「返却日が、まだ小さい」") || !strings.Contains(l[1], "反応の記録がまだない") {
		t.Errorf("%v", l)
	}
}

// Claude can't add what came back itself.
func TestAnEchoIsNotWrittenByClaude(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 10))
	r := words("P-01")
	r.Say[0].Data = []Ref{{Kind: OfEcho, ID: "P-01", Label: "とても喜ばれた"}}
	if c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}); c.Refused == "" {
		t.Error("made up")
	}
}

func TestADayWithManyEchoesStaysShort(t *testing.T) {
	s, ids := library(), []string{"P-01", "P-02", "P-03", "P-04", "P-05"}
	for k, id := range ids {
		acceptedOn(s, id, hour(1, int64(10+k)))
		long := strings.Repeat(id+"の返却日が小さくて読めない", 2)
		s.find(id).Title = &long
		s.Wishes = append(s.Wishes, &Wish{ID: fmt.Sprintf("W-1%d", k), Of: id, Said: long, At: hour(1, int64(16+k))})
	}
	r := words(ids...)
	for k := range r.Say {
		r.Say[k].Data, r.Say[k].Say = r.Say[k].Data[:1], strings.Repeat("あ", 60)
	}
	begin := Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}
	c := s.Work(begin)
	if c.Refused != "" {
		t.Fatal(c.Refused)
	}
	put(s, c)
	n, last := 0, ""
	for _, x := range liveSays(s).Data {
		if x.Kind == OfEcho {
			n, last = n+1, x.Label
		}
	}
	if n != 3 || !strings.HasSuffix(last, "ほか2件") {
		t.Errorf("%d, %s", n, last)
	}
	if got := all(s.Playback); got > daily {
		t.Errorf("%d letters", got)
	}
}

// What was accepted longer than a week ago is left alone.
func TestHowLongSomebodyListens(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 10))
	acceptedOn(s, "P-02", hour(9, 10))
	s.Wishes = append(s.Wishes, &Wish{ID: "W-02", Of: "P-01", Said: "遅い要望", At: hour(9, 11)})
	s.Playback = &Playback{At: hour(8, 9), Until: hour(8, 0)}
	if d := s.Due(hour(10, 9), jst); d == nil || len(d.Echoes.List) != 1 || d.Echoes.List[0].ID != "P-02" {
		t.Errorf("%+v", d)
	}
	s.Playback.At = hour(3, 9)
	s.Sent["P-01"].DoneAt = hour(4, 10)
	s.Sent["P-01"].Log[len(s.Sent["P-01"].Log)-1].At = hour(4, 10)
	s.Playback.Until = hour(5, 0)
	s.Playback.At = hour(5, 9)
	if d := s.Due(hour(10, 9), jst); d == nil || len(d.Echoes.List) != 2 || d.Echoes.List[0].ID != "P-01" {
		t.Errorf("%+v", d.Echoes)
	}
}

// None of these may be told as if nothing had come back.
func TestAnEchoIsNotLost(t *testing.T) {
	// It came before the item was accepted a second time.
	s := library()
	acceptedOn(s, "P-01", hour(1, 15), Past{At: hour(1, 10), Said: "受け入れ"})
	s.Wishes = append(s.Wishes, &Wish{ID: "W-02", Of: "P-01", Said: "返却日が小さい", At: hour(1, 11)})
	if x := s.Due(hour(2, 9), jst).Echoes; len(x.List) != 1 || len(x.List[0].Said) != 1 {
		t.Errorf("fixed since: %+v", x)
	}
	// Nobody worked for more than a week.
	s.Playback = &Playback{At: hour(1, 9), Until: hour(1, 0)}
	if x := s.Due(hour(12, 9), jst).Echoes; len(x.List) != 1 || len(x.List[0].Said) != 1 {
		t.Errorf("after a break: %+v", x)
	}
	// It was told the day before, with the item not looked back at yet.
	s.Playback = &Playback{At: hour(1, 16), Until: hour(1, 0)}
	if x := s.Due(hour(2, 9), jst).Echoes; len(x.List) != 0 {
		t.Errorf("told already: %+v", x)
	}
}

// What was made again and sent back was not delivered yet.
func TestAResultSentBackIsNoEcho(t *testing.T) {
	s, why := library(), "文字が小さい"
	acceptedOn(s, "P-01", hour(1, 15), Past{At: hour(1, 10), Said: "受け入れ"}, Past{At: hour(1, 12), Said: "差し戻し", Reason: &why})
	if x := s.Due(hour(2, 9), jst).Echoes; len(x.List) != 1 || len(x.List[0].Said) != 0 {
		t.Errorf("%+v", x)
	}
}

// The first refusal already tells how many Live can name beside what came back.
func TestLiveLeavesRoomForWhatCameBack(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 10))
	r := words("P-01")
	for k := range r.Say {
		if r.Say[k].Who == live {
			for len(r.Say[k].Data) < 6 {
				r.Say[k].Data = append(r.Say[k].Data, r.Say[k].Data[0])
			}
		}
	}
	if c := s.Work(Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst, Playback: &r}); !strings.Contains(c.Refused, "1〜5件") {
		t.Error(c.Refused)
	}
}

// What the rules add themselves never refuses a look back.
func TestTheEchoesTakeWhatTheWordsLeave(t *testing.T) {
	x := &Echoes{Rest: 2}
	for _, id := range []string{"P-01", "P-02", "P-03"} {
		x.List = append(x.List, Echo{ID: id, Title: strings.Repeat("長い題名", 9), Said: []string{strings.Repeat("長い感想", 9)}})
	}
	if few, many := lettersOf(x.refs(90)), lettersOf(x.refs(600)); few > 90 || many <= few {
		t.Errorf("%d, %d", few, many)
	}
}

func TestTuneComesWithTheLookBackOfTheDay(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 10))
	first := Operation{Do: "begin", ID: "P-08", T: hour(2, 9), Zone: jst}
	if c := s.Work(first); !slices.Equal(c.Roles, []string{"tune", "flow"}) {
		t.Errorf("due: %v", c.Roles)
	}
	r := words("P-01")
	r.Next.Who = tune
	first.Playback = &r
	c := s.Work(first)
	if !slices.Equal(c.Roles, []string{"tune", "flow"}) || c.Handed == "" {
		t.Errorf("with it: %v %q", c.Roles, c.Handed)
	}
	put(s, c)
	if c := s.Work(Operation{Do: "begin", ID: "P-09", T: hour(2, 10), Zone: jst}); !slices.Equal(c.Roles, []string{"flow"}) || c.Handed == "" {
		t.Errorf("after it: %v %q", c.Roles, c.Handed)
	}
	// What is built already can try nothing any more.
	if c := s.Work(Operation{Do: "begin", ID: "P-01", T: hour(2, 11), Zone: jst, Steps: []string{"マージ"}}); c.Refused != "" || c.Handed != "" {
		t.Errorf("only the merge is left: %s %q", c.Refused, c.Handed)
	}
}

// A wish that a new item was made from names that one. What it came back to is
// told by the aim of its plan, once, in the words of the person.
func TestAWishThatBecameAnItemIsHeardToo(t *testing.T) {
	s := library()
	acceptedOn(s, "P-01", hour(1, 10))
	acceptedOn(s, "P-02", hour(1, 11))
	s.Wishes = append(s.Wishes, &Wish{ID: "W-02", Said: "返却日が、まだ小さい", At: hour(1, 15)}, &Wish{ID: "W-03", Of: "P-08", Said: "前からの要望", At: hour(1, 9)})
	made := s.find("P-08")
	s.Words["P-08"].Aim = &struct {
		Before []Before `json:"before"`
	}{[]Before{{Item: "P-01", Lacks: "返却日が、ひと目で分からない", From: []string{"W-02", "W-03"}}, {Item: "P-02"}}}
	d := s.Due(hour(2, 9), jst)
	if d == nil || len(d.Echoes.List) != 2 || !slices.Equal(d.Echoes.List[0].Said, []string{"返却日が、まだ小さい"}) || d.Echoes.List[0].ID != "P-01" || len(d.Echoes.List[1].Said) != 0 || len(d.Echoes.Loose) != 0 {
		t.Fatalf("%+v", d)
	}
	made.Merged = &Merged{Into: "P-08", Kind: "out"}
	if d = s.Due(hour(2, 9), jst); len(d.Echoes.List[0].Said) != 0 {
		t.Errorf("withdrawn: %+v", d.Echoes)
	}
}
