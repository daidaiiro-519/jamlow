package rules

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Once a day, before the first work, the six look back at what was accepted
// since the last time. They hand one thing to change to the works that follow.
const (
	// feels is how long a word at the end of a stage is, looks one of the look back.
	feels = 40
	looks = 60
	// daily is how much all of the look back may say.
	daily = 600
	// rests is how many data one word may rest on.
	rests = 6
	// trials is in how many works the change is tried before it is judged.
	trials = 3
	day    = int64(24 * 60 * 60000)
)

// What a word rests on. Nothing is kept that rests on none of them.
const (
	OfWish   = "wish"
	OfAdopt  = "adopt"
	OfReturn = "return"
	OfResult = "result"
	OfUsage  = "usage"
	// OfCheck is a check during the work, of which nothing else is stored: its words are the proof.
	OfCheck = "check"
)

const proofs = "要望（wish）、採用（adopt）、差し戻し（return）、検証結果（result）、使用量（usage）、作業中の検査の結果（check）"

// Ref names the data that a word rests on.
type Ref struct {
	Kind string `json:"kind" jsonschema:"wish (要望), adopt (採用), return (差し戻し), result (検証結果), usage (使用量) or check (作業中の検査の結果)"`
	ID   string `json:"id" jsonschema:"of the wish, or of the item"`
	// Accept is the condition that failed, for a word said before the results are stored.
	Accept *int   `json:"accept,omitempty" jsonschema:"only with result in talk: the condition, from 0. With bad it counts as a failed check"`
	Label  string `json:"label,omitempty" jsonschema:"only with check, and needed there: what was checked and what came of it, at most 60 letters, as it was seen"`
}

// Felt is what one of the six said at the end of its stage in an older version.
// It is only read: now it is a line of the conversation.
type Felt struct {
	Who  string `json:"who"`
	Kind string `json:"kind"`
	Say  string `json:"say"`
	Data Ref    `json:"data"`
	At   int64  `json:"at,omitempty"`
}

// Said is what one of the six says in the look back.
type Said struct {
	Who  string `json:"who"`
	Kind string `json:"kind" jsonschema:"good (良かった), bad (だめだった) or see (気づいた)"`
	Say  string `json:"say" jsonschema:"at most 60 letters, in the manner of who says it"`
	Data []Ref  `json:"data" jsonschema:"what it rests on, 1 to 6"`
}

// Trial is what came of the change in one work.
type Trial struct {
	ID  string   `json:"id" jsonschema:"of the item"`
	OK  bool     `json:"ok" jsonschema:"whether it was done as handed over"`
	Say string   `json:"say" jsonschema:"at most 40 letters, by the one it was handed to"`
	N   *float64 `json:"n,omitempty" jsonschema:"leave out"`
}

// Change is the one thing to do otherwise, as Claude writes it.
type Change struct {
	Who     string `json:"who" jsonschema:"to whom it is handed"`
	Say     string `json:"say" jsonschema:"at most 40 letters: what to do otherwise, so that one can tell whether it was done"`
	Measure string `json:"measure" jsonschema:"the number that is to become smaller, one of playback.measures of list"`
}

// Next is that change, handed to one of the six.
type Next struct {
	ID      string  `json:"id"`
	Who     string  `json:"who"`
	Say     string  `json:"say"`
	Measure string  `json:"measure"`
	Base    float64 `json:"base"`
	At      int64   `json:"at"`
	Tries   []Trial `json:"tries,omitempty"`
	Off     int64   `json:"off,omitempty"`
	// How it ended: improve, where it was done and the number got smaller, none, or off.
	How string `json:"how,omitempty"`
}

// Playback is the last look back, as the page shows it.
type Playback struct {
	At    int64    `json:"at"`
	Until int64    `json:"until"`
	Day   string   `json:"day"`
	Items []string `json:"items"`
	Say   []Said   `json:"say"`
	// Tried are the works since the last time that the change was handed to.
	Tried *Next  `json:"tried,omitempty"`
	Next  *Next  `json:"next,omitempty"`
	Past  []Next `json:"past,omitempty"`
}

// Replay is what Claude writes of it. The rest is worked out from the data.
type Replay struct {
	Say   []Said  `json:"say" jsonschema:"one word of each that playback.must of list names"`
	Tried []Trial `json:"tried,omitempty" jsonschema:"one for each item of playback.tried"`
	Next  *Change `json:"next,omitempty" jsonschema:"the one thing to change; left out while one is being tried"`
}

// Given is the change as it was handed to a work.
type Given struct {
	ID  string `json:"id"`
	Say string `json:"say"`
}

// Measure is a number of a work that can become smaller, and its mean before the change.
type Measure struct {
	Key  string  `json:"key"`
	Name string  `json:"name"`
	Unit string  `json:"unit"`
	Base float64 `json:"base"`
}

var measures = []Measure{
	{Key: "requests", Name: "応答の回数", Unit: "回"}, {Key: "tokens", Name: "使用量", Unit: "万トークン"},
	{Key: "runs", Name: "GitHubでの検証", Unit: "回"}, {Key: "checks", Name: "GitHubでの検証の使用量", Unit: "万トークン"},
	{Key: "returns", Name: "差し戻し", Unit: "回"}, {Key: "failures", Name: "検証の失敗", Unit: "件"},
}

// Due is a look back that has not been done yet.
type Due struct {
	Day   string   `json:"day"`
	Items []string `json:"items" jsonschema:"what was accepted since the last look back: read their wishes, decisions, results and usage"`
	Must  []string `json:"must" jsonschema:"who has to say something"`
	// Bad is what may not be left out.
	Bad []Ref `json:"bad,omitempty" jsonschema:"every one of these has to be in the data of a word with kind bad"`
	// Talk is what the six said during these works, by the item.
	Talk  map[string]Conversation `json:"talk,omitempty" jsonschema:"what the six said during each of these works: a line with data tells what happened, those after it what was done"`
	Trial *Next                   `json:"trial,omitempty" jsonschema:"what is being tried: no next beside it"`
	Tried []string                `json:"tried,omitempty" jsonschema:"items it was handed to: tell of each whether it was done, in tried"`
	// Measures are those with something to make smaller.
	Measures []Measure `json:"measures,omitempty" jsonschema:"for next.measure"`
	Past     []string  `json:"past,omitempty" jsonschema:"tried or taken back before: don't hand these over again"`
	// Echoes are what came back about what was delivered, which Live tells.
	Echoes   *Echoes `json:"echoes,omitempty" jsonschema:"what came back after the acceptance: Live tells in its word whether the aim was reached. What it rests on is added to that word by itself"`
	from, to int64
	zone     int
}

func voiced(who, kind, say string, most int) string {
	switch {
	case !slices.Contains(six, who):
		return "感想の who は、dig、jam、mix、flow、live、tune から指定してください。"
	}
	if why := sorted(kind); why != "" {
		return why
	}
	return brief(say, most)
}

func sorted(kind string) string {
	if kind != "good" && kind != "bad" && kind != "see" {
		return "kind は、good（良かった）、bad（だめだった）、see（気づいた）から指定してください。"
	}
	return ""
}

func brief(say string, most int) string {
	if n := utf8.RuneCountInString(say); n == 0 || n > most {
		return fmt.Sprintf("感想は、1〜%d文字で書いてください：「%s」", most, say)
	}
	return ""
}

// label says in words what a word rests on, or why there is no such data.
func (s *State) label(r Ref, bad bool) (string, string) {
	none := func(what string) (string, string) {
		if what = r.ID + " に" + what + "がありません。"; r.Kind == "" || r.ID == "" {
			what = ""
		}
		return "", "根拠のデータがない会話と感想は、保存できません。" + what + "data に、" + proofs + "のどれかを指定してください。"
	}
	if r.Kind == OfWish {
		for _, w := range s.Wishes {
			if w.ID == r.ID {
				return "要望：" + cut(first(w.Name, w.Said), 30), ""
			}
		}
		return none("要望")
	}
	if r.Kind == OfCheck {
		if n := utf8.RuneCountInString(r.Label); n == 0 || n > seen {
			return "", fmt.Sprintf("作業中の検査の結果（check）には、何を検査してどうなったかを、label に1〜%d文字で書いてください。", seen)
		}
		return "作業中の検査：" + r.Label, ""
	}
	e, st := s.find(r.ID), s.Sent[r.ID]
	title := "：" + s.title(r.ID)
	switch {
	case e == nil && r.Kind != "" && r.ID != "":
		return none("アイテム")
	case r.Kind == OfAdopt:
		if st == nil || st.Answer == "" {
			return none("採用")
		}
		return "採用" + title + "（" + st.Answer + "）", ""
	case r.Kind == OfReturn:
		l := s.returns(r.ID)
		if len(l) == 0 {
			return none("差し戻し")
		}
		n := ""
		if len(l) > 1 {
			n = fmt.Sprintf("%d回", len(l))
		}
		return "差し戻し" + n + title + "「" + cut(l[len(l)-1], 40) + "」", ""
	case r.Kind == OfResult:
		i := s.item(r.ID)
		if r.Accept != nil {
			// Said before the results are stored, which come with the last step.
			if *r.Accept < 0 || *r.Accept >= len(i.conditions) || !bad && !slices.ContainsFunc(i.runs, func(x Run) bool { return x.Accept == *r.Accept }) {
				return none("その条件の検証結果")
			}
			return "検証結果" + title + "（" + i.conditions[*r.Accept] + "）", ""
		}
		if l := s.failures(r.ID); bad {
			if len(l) == 0 {
				return none("失敗した検証")
			}
			return "検証の失敗" + title + "（" + strings.Join(l, "、") + "）", ""
		}
		if len(i.runs) == 0 {
			return none("検証結果")
		}
		return fmt.Sprintf("検証結果%s（%d条件）", title, len(i.conditions)), ""
	case r.Kind == OfUsage:
		l := []string{}
		for _, m := range measures[:4] {
			if n, ok := s.measured(r.ID, m.Key); ok && n > 0 && m.Key != "runs" {
				l = append(l, m.Name+Say(n, m.Unit))
			}
		}
		if len(l) == 0 {
			return none("使用量")
		}
		return "使用量" + title + "（" + strings.Join(l, "、") + "）", ""
	}
	return none("根拠のデータ")
}

// Say is a number with its unit.
func Say(n float64, unit string) string {
	s := strings.TrimSuffix(fmt.Sprintf("%.1f", n), ".0")
	if unit == "万トークン" {
		return "約" + fmt.Sprintf("%.0f", math.Max(1, n)) + unit
	}
	return s + unit
}

func first(a, b string) string {
	if trim(a) != "" {
		return a
	}
	return b
}

// cut shortens what the person wrote, and shows that it goes on.
func cut(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// returns are the words with which the person sent an item back.
func (s *State) returns(id string) (l []string) {
	for _, m := range s.Returns(id) {
		l = append(l, m.Reason)
	}
	return l
}

// failures are the conditions whose check failed at some time.
func (s *State) failures(id string) (l []string) {
	i := s.item(id)
	add := func(n int) {
		if n >= 0 && n < len(i.conditions) && !slices.Contains(l, i.conditions[n]) {
			l = append(l, i.conditions[n])
		}
	}
	for _, r := range i.runs {
		if !r.Matches() {
			add(r.Accept)
		}
	}
	if i.entry != nil {
		for _, f := range i.entry.Heard().proven() {
			if f.Kind == "bad" && f.Data.Kind == OfResult && f.Data.ID == id && f.Data.Accept != nil {
				add(*f.Data.Accept)
			}
		}
	}
	return l
}

// measured is a number of one item, and whether it is known.
func (s *State) measured(id, key string) (float64, bool) {
	switch key {
	case "returns":
		return float64(len(s.returns(id))), true
	case "failures":
		return float64(len(s.failures(id))), true
	}
	e := s.find(id)
	if e == nil || e.Usage == nil {
		return 0, false
	}
	n, each := 0.0, float64(len(e.Usage.With)+1)
	for _, t := range e.Usage.Talks {
		switch key {
		case "requests":
			n += float64(t.Plan + t.Build + t.After)
		case "runs":
			n += float64(t.Runs)
		case "checks":
			n += float64(t.Checks) / 1e4
		}
	}
	if key == "tokens" {
		return round(float64(e.Usage.Used) / 1e4 / each), e.Usage.Used > 0
	}
	return round(n / each), len(e.Usage.Talks) > 0
}

func round(n float64) float64 { return math.Round(n*10) / 10 }

// mean is that of the items whose number is known.
func (s *State) mean(ids []string, key string) (float64, bool) {
	sum, count := 0.0, 0
	for _, id := range ids {
		if n, ok := s.measured(id, key); ok {
			sum, count = sum+n, count+1
		}
	}
	if count == 0 {
		return 0, false
	}
	return round(sum / float64(count)), true
}

// trial is the change that is handed to the works now.
func (p *Playback) trial() *Next {
	if p == nil || p.Next == nil || p.Next.Off > 0 {
		return nil
	}
	return p.Next
}

// Due tells what to look back at on the day of t, where the person is. zone is
// taken where the page has not told the person's own yet, in minutes east of UTC.
func (s *State) Due(t int64, zone int) *Due {
	last := int64(0)
	for _, st := range s.Sent {
		if st.Zone != nil && st.DoneAt > last {
			last, zone = st.DoneAt, *st.Zone
		}
	}
	d := &Due{zone: zone}
	off := int64(zone) * 60000
	d.to = (t+off)/day*day - off
	if d.from = d.to - day; s.Playback != nil {
		d.from = s.Playback.Until
	}
	type done struct {
		id string
		at int64
	}
	l := []done{}
	for _, e := range s.Entries {
		if st := s.Sent[e.ID]; st != nil && st.State == "done" && e.Merged == nil && st.DoneAt >= d.from && st.DoneAt < d.to {
			l = append(l, done{e.ID, st.DoneAt})
		}
	}
	if len(l) == 0 {
		return nil
	}
	slices.SortStableFunc(l, func(a, b done) int { return int(a.at/1000 - b.at/1000) })
	date := func(at int64) string {
		x := time.UnixMilli(at + off).UTC()
		return fmt.Sprintf("%d月%d日", x.Month(), x.Day())
	}
	if d.Day = date(l[0].at); date(l[len(l)-1].at) != d.Day {
		d.Day += "〜" + date(l[len(l)-1].at)
	}
	d.Must, d.Trial = slices.Clone(six), s.Playback.trial()
	for _, x := range l {
		d.Items = append(d.Items, x.id)
		e := s.find(x.id)
		if c := e.Heard(); len(c) > 0 {
			if d.Talk == nil {
				d.Talk = map[string]Conversation{}
			}
			d.Talk[x.id] = c
		}
		if len(s.returns(x.id)) > 0 {
			d.Bad = append(d.Bad, Ref{Kind: OfReturn, ID: x.id})
		}
		if len(s.failures(x.id)) > 0 {
			d.Bad = append(d.Bad, Ref{Kind: OfResult, ID: x.id})
		}
		if d.Trial != nil && e.Given != nil && e.Given.ID == d.Trial.ID {
			d.Tried = append(d.Tried, x.id)
		}
	}
	for i := range d.Bad {
		d.Bad[i].Label, _ = s.label(d.Bad[i], true)
	}
	for _, m := range measures {
		if n, ok := s.mean(d.Items, m.Key); ok && n > 0 {
			m.Base = n
			d.Measures = append(d.Measures, m)
		}
	}
	d.Echoes = s.echoes(d, t)
	if s.Playback != nil {
		for _, n := range s.Playback.Past {
			d.Past = append(d.Past, n.Say)
		}
		// What was taken back last stands in next until the look back that comes now.
		if n := s.Playback.Next; n != nil && n.Off > 0 {
			d.Past = append(d.Past, n.Say)
		}
	}
	return d
}

// replay checks a look back and makes the document of it.
func (s *State) replay(r Replay, t int64, zone int) (*Playback, string) {
	d := s.Due(t, zone)
	if d == nil {
		return nil, "今日の振り返りは、済んでいるか、対象がありません。playback を外して、もう一度実行してください。"
	}
	p, letters := &Playback{At: t, Until: d.to, Day: d.Day, Items: d.Items}, 0
	named, spoke := map[string]bool{}, []string{}
	for _, x := range r.Say {
		x.Say = trim(x.Say)
		if why := voiced(x.Who, x.Kind, x.Say, looks); why != "" {
			return nil, why
		}
		if slices.Contains(spoke, x.Who) {
			return nil, "振り返りの感想（say）は、1体に1つです：" + x.Who + "。"
		}
		if len(x.Data) == 0 || len(x.Data) > rests {
			return nil, "根拠のデータがない会話と感想は、保存できません。data に、" + proofs + "のどれかを1〜6件指定してください：「" + x.Say + "」"
		}
		refs := []Ref{}
		for _, f := range x.Data {
			f.Accept = nil
			if f.Kind != OfWish && !slices.Contains(d.Items, f.ID) {
				return nil, f.ID + " は、今回の振り返りの対象ではありません。対象：" + strings.Join(d.Items, "、") + "。"
			}
			// A check is proven only by what was said of it during the work.
			if f.Kind == OfCheck && !slices.ContainsFunc(d.Talk[f.ID], func(l Line) bool { return l.Data != nil && l.Data.Kind == OfCheck && l.Data.Label == f.Label }) {
				return nil, "作業中の検査の結果（check）は、playback.talk にある data を、そのまま指定してください：「" + x.Say + "」"
			}
			label, why := s.label(f, x.Kind == "bad")
			if why != "" {
				return nil, why
			}
			f.Label = label
			refs = append(refs, f)
			if x.Kind == "bad" {
				named[f.Kind+f.ID] = true
			}
		}
		if x.Who == live {
			if n := len(d.Echoes.List); len(refs)+n > rests {
				return nil, fmt.Sprintf("リブの感想には、届けた後の反応が%d件付きます。data は%d件以内にしてください。", n, rests-n)
			}
		}
		x.Data = refs
		spoke, letters = append(spoke, x.Who), letters+utf8.RuneCountInString(x.Say)
		p.Say = append(p.Say, x)
	}
	for _, m := range d.Must {
		if !slices.Contains(spoke, m) {
			return nil, "担当した全員の感想が必要です。" + m + " の感想がありません。"
		}
	}
	for _, b := range d.Bad {
		if !named[b.Kind+b.ID] {
			return nil, "「だめだった」（kind が bad）の感想に、次のデータも指定してください：" + b.Label + "。"
		}
	}
	slices.SortStableFunc(p.Say, func(a, b Said) int { return slices.Index(six, a.Who) - slices.Index(six, b.Who) })
	if s.Playback != nil {
		p.Past = slices.Clone(s.Playback.Past)
	}
	over := func(n Next, how string) {
		n.How, n.Tries = how, nil
		p.Past = append(p.Past, n)
		p.Past = p.Past[max(0, len(p.Past)-12):]
	}
	if s.Playback != nil && s.Playback.Next != nil && s.Playback.Next.Off > 0 {
		over(*s.Playback.Next, "off")
	}
	if n := d.Trial; n != nil {
		was := *n
		was.Tries = slices.Clone(n.Tries)
		for _, id := range d.Tried {
			k := slices.IndexFunc(r.Tried, func(x Trial) bool { return x.ID == id })
			if k < 0 {
				return nil, "「" + n.Say + "」を引き継いだ " + id + " で、できたかどうか（tried）を指定してください。"
			}
			x := r.Tried[k]
			if x.Say = trim(x.Say); brief(x.Say, feels) != "" {
				return nil, brief(x.Say, feels)
			}
			letters += utf8.RuneCountInString(x.Say)
			if x.N = nil; true {
				if v, ok := s.measured(id, n.Measure); ok {
					x.N = &v
				}
			}
			was.Tries = append(was.Tries, x)
		}
		if len(was.Tries) >= trials {
			was.How = was.judged()
		}
		if len(d.Tried) > 0 {
			p.Tried = &was
		}
		if was.How == "" {
			p.Next = &was
		} else {
			over(was, was.How)
			// What it proved is needed for the proposal.
			p.Past[len(p.Past)-1].Tries = was.Tries
		}
	} else if len(r.Tried) > 0 {
		return nil, "引き継いだ内容がないため、tried は指定できません。"
	}
	switch {
	case p.Next != nil && r.Next != nil:
		return nil, "「" + p.Next.Say + "」を試しています。3回の作業で試し終えるまで、next は指定できません。"
	case p.Next == nil && r.Next == nil && len(d.Measures) > 0:
		return nil, "「次に変えること」（next）を1つ指定してください。"
	case p.Next == nil && r.Next != nil:
		n := Next{Who: r.Next.Who, Say: trim(r.Next.Say), Measure: r.Next.Measure, At: t}
		if why := voiced(n.Who, "see", n.Say, feels); why != "" {
			return nil, why
		}
		k := slices.IndexFunc(d.Measures, func(m Measure) bool { return m.Key == n.Measure })
		if k < 0 {
			return nil, "「次に変えること」の数値（measure）は、減らせる値がある物から指定してください：" + keys(d.Measures) + "。"
		}
		if slices.Contains(d.Past, n.Say) {
			return nil, "「" + n.Say + "」は、前に試したか、取り消された内容です。別の内容にしてください。"
		}
		n.Base, n.ID = d.Measures[k].Base, fmt.Sprintf("N-%02d", s.Playback.count()+1)
		letters += utf8.RuneCountInString(n.Say)
		p.Next = &n
	}
	if letters > daily {
		return nil, fmt.Sprintf("振り返りの文章は、合計%d文字以内です（今は%d文字）。", daily, letters)
	}
	if k := slices.IndexFunc(p.Say, func(x Said) bool { return x.Who == live }); k >= 0 {
		p.Say[k].Data = append(p.Say[k].Data, d.Echoes.refs(daily-letters)...)
	}
	return p, ""
}

func keys(l []Measure) string {
	out := []string{}
	for _, m := range l {
		out = append(out, m.Key)
	}
	return strings.Join(out, "、")
}

// count is the number of the last change that was handed over.
func (p *Playback) count() (n int) {
	if p == nil {
		return 0
	}
	l := p.Past
	if p.Next != nil {
		l = append(slices.Clone(l), *p.Next)
	}
	for _, x := range l {
		k := 0
		if _, err := fmt.Sscanf(x.ID, "N-%d", &k); err == nil {
			n = max(n, k)
		}
	}
	return n
}

// judged tells what came of a change after its trials: it has to have been done
// in most of them, and the number has to have become smaller.
func (n Next) judged() string {
	if after, ok := n.after(); !ok || after >= n.Base {
		return "none"
	}
	done := 0
	for _, x := range n.Tries {
		if x.OK {
			done++
		}
	}
	if done*2 <= len(n.Tries) {
		return "none"
	}
	return "improve"
}

// after is the mean since the change, where it is known.
func (n Next) after() (float64, bool) {
	sum, count := 0.0, 0
	for _, x := range n.Tries {
		if x.N != nil {
			sum, count = sum+*x.N, count+1
		}
	}
	if count == 0 {
		return 0, false
	}
	return round(sum / float64(count)), true
}

// Proven is a change that worked and that is not proposed as an improvement yet.
type Proven struct {
	Next    string  `json:"next"`
	Improve Improve `json:"improve" jsonschema:"what the proposal rests on: pass it to propose as it is"`
}

// Proven are those changes, with the figures that prove them.
func (s *State) Proven() (l []Proven) {
	if s.Playback == nil {
		return nil
	}
	for _, n := range s.Playback.Past {
		if n.How != "improve" || slices.ContainsFunc(s.Entries, func(e *Entry) bool { return e.Improve != nil && e.Improve.Tried == n.ID }) {
			continue
		}
		after, _ := n.after()
		data := "使用量"
		if n.Measure == "returns" || n.Measure == "failures" {
			data = "やり直し"
		}
		m := measures[slices.IndexFunc(measures, func(m Measure) bool { return m.Key == n.Measure })]
		l = append(l, Proven{n.Say, Improve{Data: data, Tried: n.ID, Proof: Proof{Unit: m.Unit, Rows: []Figure{{fmt.Sprintf("試した%d件の平均", len(n.Tries)), after}, {"試す前の平均", n.Base}}}}})
	}
	return l
}

// hand gives the change to a work where its member takes the stage that begins,
// once for each work. A work that had begun before gets it too, where such a
// stage of it is still to come: its first begin of the day may be a second one.
// Tune has every work from its begin on, but nothing can be tried where only the merge is left.
func (s *State) hand(id string, w *Work, p *Playback, begins bool) string {
	n := p.trial()
	if n == nil || w.Merges() || w.Given != nil && w.Given.ID == n.ID {
		return ""
	}
	on, _ := s.On(id)
	if n.Who != w.Takers(on)[w.Step] && !(n.Who == tune && begins) {
		return ""
	}
	w.Given = &Given{n.ID, n.Say}
	return n.Say
}

// Cancel takes the change back, so that no work gets it any more.
func (s *State) Cancel(what string, t int64) Command {
	n := s.Playback.trial()
	if what != "cancel" {
		return no("この操作はありません。")
	}
	if n == nil {
		return no("引き継ぐ内容がありません。")
	}
	off := *n
	off.Off = t
	return Command{Text: "「" + n.Say + "」を、次の作業に引き継ぎません。", Writes: []Write{update("product/playback", Doc{"next": off})}}
}
