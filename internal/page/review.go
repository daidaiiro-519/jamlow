package page

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Review is the data of the work done since it was last looked at, and the
// items for working better whose effect can be told now.
type Review struct {
	Data
	// Drafts are what the checks call for, one for each cause to look for.
	Drafts []Draft `json:"drafts,omitempty" jsonschema:"what repeats and slow call for, begun with the numbers that the page counted: find the cause, and propose each one with everything in it as it is"`
	// Room is how many new proposals there may be beside those that wait.
	Room int `json:"room" jsonschema:"how many new items with improve to propose at most"`
	// Former are the proposals of before, so that none is made twice.
	Former  []string `json:"former,omitempty" jsonschema:"proposed before, also those the person withdrew: don't propose these again"`
	Effects []Due    `json:"effects,omitempty" jsonschema:"items for working better that are in use, and five more finished since: count the last figure of proof again from now, and store it as the result of the condition in runs"`
}

// Draft is an improvement up to what has to be thought about: its title, the
// cause, the range, and what to do about it.
type Draft struct {
	Kind    string        `json:"kind"`
	Trouble string        `json:"trouble" jsonschema:"what happened, with the numbers: add the cause after it"`
	Rank    string        `json:"rank"`
	Improve rules.Improve `json:"improve"`
	Accept  []Condition   `json:"accept" jsonschema:"plan.accept: how the effect is told later"`
}

// Data is what the finished items tell, since some time.
type Data struct {
	Items    int        `json:"items" jsonschema:"finished items"`
	Works    []Work     `json:"works,omitempty" jsonschema:"what they used in tokens, the most first"`
	Remarks  []Repeated `json:"remarks,omitempty" jsonschema:"remarks that came again although something was done about them"`
	Returned []Returned `json:"returned,omitempty" jsonschema:"what the person sent back, or withdrew after adopting it"`
	// Unmet is what a change of how the work is done did not bring about in a real work.
	Unmet   []Unmet  `json:"unmet,omitempty" jsonschema:"what a changed way of working was to bring about and did not, in a real work: find the cause in the stage named, and propose an item that removes it"`
	Stopped []Halted `json:"stopped,omitempty" jsonschema:"items whose work had stopped, so that the person had to ask for it to go on"`
	// Heavy are the works that used far more than usual, and that nothing came of yet.
	Heavy []Heavy  `json:"heavy,omitempty" jsonschema:"works that used at least twice as much as usual: find out why, and propose an item that removes the cause, or store in usage.needed why it could not be done with less"`
	Waste []Wasted `json:"waste,omitempty" jsonschema:"kinds of waste that each of the last three works had: propose an item that removes the cause"`
	// Repeats and Slow are the same about the time of the checks.
	Repeats *rules.Pace  `json:"repeats,omitempty" jsonschema:"checks that each of the last three works repeated, in seconds and by reason (main = mainの取り込み, fix = 修正の後, again = 同じコミットの再実行, local = 変更のない検査の繰り返し): propose an item that removes the cause"`
	Slow    []rules.Slow `json:"slow,omitempty" jsonschema:"checks that took at least twice as long as usual, in seconds: find out why"`
	Checks  []rules.Slow `json:"checks,omitempty" jsonschema:"how many seconds each check usually takes, the longest first: look at the longest ones too, since what always takes long stands out nowhere else"`
}

// Heavy is a work that used far more than the last ones usually did.
type Heavy struct {
	Items []string `json:"items"`
	Title string   `json:"title"`
	Times float64  `json:"times" jsonschema:"how many times the usual amount"`
	By    string   `json:"by" jsonschema:"what was compared: used (tokens), or requests where the tokens are not known"`
	Cause string   `json:"cause,omitempty" jsonschema:"what there was more of: requests (応答の回数), each (1回あたりの量), or checks (GitHubでの検証)"`
	Also  bool     `json:"also,omitempty" jsonschema:"checks on GitHub are a cause too"`
	Now   Took     `json:"now"`
	Usual Took     `json:"usual" jsonschema:"the median of the last ten finished items"`
	// Proof is counted here, so that the effect is later told by the same number.
	Proof rules.Proof `json:"proof" jsonschema:"the proof of the improvement: put it in improve.proof as it is, and add rest"`
	// Wishes and Returned are where more requests often come from.
	Wishes   int `json:"wishes,omitempty" jsonschema:"what the person asked for about it"`
	Returned int `json:"returned,omitempty" jsonschema:"how often the person sent it back"`
}

// Took is what one item took: the requests in all and by phase, and tokens.
type Took struct {
	Total    int64 `json:"total,omitempty" jsonschema:"tokens in all: used and checks"`
	Used     int64 `json:"used,omitempty" jsonschema:"tokens of the conversations"`
	Requests int64 `json:"requests,omitempty"`
	Each     int64 `json:"each,omitempty" jsonschema:"tokens of one request"`
	Plan     int64 `json:"plan,omitempty" jsonschema:"requests up to the adoption"`
	Build    int64 `json:"build,omitempty" jsonschema:"requests while it was made and checked"`
	After    int64 `json:"after,omitempty" jsonschema:"requests once it waited for acceptance"`
	Checks   int64 `json:"checks,omitempty" jsonschema:"tokens of checks on GitHub"`
	Runs     int64 `json:"runs,omitempty" jsonschema:"how many of these checks there were"`
}

// Wasted is a kind of waste that came back in work after work.
type Wasted struct {
	Name  string  `json:"name"`
	Rate  float64 `json:"rate" jsonschema:"percent of all tokens of these works"`
	Works []Share `json:"works" jsonschema:"the last works, the newest first"`
}

// Share is what one work spent on one kind of waste.
type Share struct {
	Items  []string `json:"items"`
	Tokens int64    `json:"tokens"`
	Rate   float64  `json:"rate" jsonschema:"percent of the tokens of this work"`
}

// Work is what was done together, so that its tokens are one number.
type Work struct {
	Items    []string `json:"items"`
	Used     int64    `json:"used" jsonschema:"tokens of all of these items together"`
	Reread   int64    `json:"reread,omitempty" jsonschema:"the part of used that only read the same conversation again"`
	Requests int64    `json:"requests,omitempty" jsonschema:"how often Claude was asked for all of these items together"`
	Estimate int64    `json:"estimate,omitempty"`
	Why      string   `json:"why,omitempty" jsonschema:"why it used more than estimated"`
	// Waste tells what came of an improvement too, when a kind hardly occurs any more.
	Time  *rules.Pace  `json:"time,omitempty" jsonschema:"how many seconds its checks took: total, again = the part for repeated ones, by = by reason"`
	Waste *rules.Waste `json:"waste,omitempty" jsonschema:"about what of used was read for nothing: read = 同じファイルの読み直し, check = 変更のない検査の繰り返し, retry = 失敗した操作のやり直し, long = 長すぎる出力の読み込み. Absent where it was not noted"`
}

// Unmet is one of them: what was expected, where it was seen and what proves it.
type Unmet struct {
	ID    string `json:"id" jsonschema:"the item whose change it belongs to"`
	Title string `json:"title"`
	Say   string `json:"say" jsonschema:"what was to happen"`
	In    string `json:"in" jsonschema:"the item in whose work it did not"`
	Stage string `json:"stage" jsonschema:"the stage it was seen at"`
	Why   string `json:"why" jsonschema:"what was said of it"`
	Got   string `json:"got" jsonschema:"what proves it"`
	At    int64  `json:"at"`
}

// Halted is work that had stopped, and at which stage.
type Halted struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Stage string `json:"stage,omitempty"`
}

// Repeated is a remark, counted before and after the last thing done about it.
type Repeated struct {
	Name   string `json:"name"`
	Fix    string `json:"fix" jsonschema:"the last thing that was done about it"`
	Before int    `json:"before"`
	After  int    `json:"after"`
}

// Due is an item for working better whose effect can be told.
type Due struct {
	ID    string      `json:"id"`
	Title string      `json:"title"`
	Data  string      `json:"data"`
	Proof rules.Proof `json:"proof"`
	Now   Data        `json:"now" jsonschema:"the data since the change came into use"`
}

// after is how many finished items make it worth looking again.
const after = 5

// lasting is in how many works in a row a kind of waste has to come back, and
// much is the part of the tokens, in percent, from which on it counts.
const (
	lasting = 3
	much    = 1.0
)

// waiting is how many of them stand before the person at most.
const waiting = 3

// review is what to look at now: after five more finished items, when the same
// waste came back in three works, and when a goal has been achieved. There is none where the data tells nothing.
func (p *Page) review() *Review {
	if p.data["product"] == nil || p.data["goals"] == nil {
		return nil
	}
	r, since := Review{Room: waiting}, int64(0)
	if known := p.rules.Review; known != nil {
		since = known.At
	}
	for _, e := range p.rules.Entries {
		if e.Improve == nil {
			continue
		}
		title, st := field(p.data["items"][e.ID], "title"), p.rules.Sent[e.ID]
		r.Former = append(r.Former, title)
		if p.undecided(e) {
			r.Room = max(0, r.Room-1)
		}
		if st == nil || st.State != "working" || e.Merged != nil || e.Improve.Since == 0 || p.checked(e.ID, e.Improve.Since) {
			continue
		}
		if now := p.told(e.Improve.Since); now.Items >= after {
			r.Effects = append(r.Effects, Due{e.ID, title, e.Improve.Data, e.Improve.Proof, now})
		}
	}
	d := p.told(since)
	d.Heavy = p.heavy()
	if d.Items >= after || len(d.Waste)+len(d.Heavy)+len(d.Slow)+len(d.Unmet) > 0 || d.Repeats != nil || d.Items > 0 && p.achieved(since) {
		r.Data, r.Drafts = d, drafts(d.Repeats, d.Slow)
	} else {
		r.Room = 0
	}
	if nothing := len(d.Works)+len(d.Remarks)+len(d.Returned)+len(d.Unmet)+len(d.Stopped)+len(d.Waste)+len(d.Heavy)+len(d.Slow)+len(d.Checks) == 0 && d.Repeats == nil; len(r.Effects) == 0 && (r.Room == 0 || nothing) {
		return nil
	}
	return &r
}

// short is how much of the name of a check a draft takes, so that the cause
// still has room beside it.
const short = 16

// drafts are begun here, so that the numbers and how the effect is told are the
// same whoever writes the rest.
func drafts(repeats *rules.Pace, slow []rules.Slow) (l []Draft) {
	n := func(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }
	add := func(said, rank, name, see string, proof *rules.Proof) {
		l = append(l, Draft{"harness", said, rank, rules.Improve{Data: "検査の時間", Proof: *proof},
			[]Condition{{Name: name, Given: "変更を使い始めた後に、作業を5件終えた", Do: "「振り返り」の「使用量」を開く", See: see}}})
	}
	if repeats != nil {
		r := repeats.Proof.Rows[0]
		said := fmt.Sprintf("「%s」による検査のやり直し", strings.TrimPrefix(r.Name, rules.Repeated))
		add(said+"に、1件平均"+n(r.N)+"分。", "検査を待つ時間を減らすため", "検査のやり直しの削減", said+"が、1件平均"+n(r.N)+"分から減っている", repeats.Proof)
	}
	for _, s := range slow {
		name, now := []rune(s.Name), n(s.Proof.Rows[1].N)
		if len(name) > short {
			name = append(name[:short-1:short-1], '…')
		}
		add(fmt.Sprintf("検査「%s」に、いつもの%s倍の%s分。", string(name), n(s.Times), now), "検査を待つ時間を減らすため", "検査の時間の短縮", fmt.Sprintf("検査「%s」の時間が、%s分から減っている", string(name), now), s.Proof)
	}
	return l
}

// told is what the data since then tells.
func (p *Page) told(since int64) (d Data) {
	known, ends, times := map[string]bool{}, []ended{}, p.rules.Checking(since)
	d.Repeats, d.Slow, d.Checks = times.Lasting, times.Slow, times.Usual
	for _, e := range p.rules.Entries {
		st, title := p.rules.Sent[e.ID], field(p.data["items"][e.ID], "title")
		if at, _ := number(p.data["items"][e.ID], "asked"); at > since && field(p.data["items"][e.ID], "stage") != rules.Released {
			d.Stopped = append(d.Stopped, Halted{e.ID, title, field(p.data["items"][e.ID], "stage")})
		}
		for _, x := range e.Watched {
			if x.OK != nil && !*x.OK && x.Done > since {
				d.Unmet = append(d.Unmet, Unmet{x.Of(), field(p.data["items"][x.Of()], "title"), x.Say, e.ID, x.Stage, x.Why, x.Got, x.Done})
			}
		}
		if st == nil {
			continue
		}
		for _, m := range p.rules.History(e.ID) {
			if m.At > since && (m.Kind == rules.SentBack || m.Kind == rules.Reopened) {
				d.Returned = append(d.Returned, Returned{e.ID, title, m.At, m.Reason})
			}
		}
		if at, _ := number(p.data["answers"][e.ID], "doneAt"); st.State != "done" || at <= since {
			continue
		}
		d.Items++
		if e.Usage == nil || e.Usage.Used == 0 {
			continue
		}
		ids := append([]string{e.ID}, e.Usage.With...)
		slices.Sort(ids)
		if key := strings.Join(ids, " "); !known[key] {
			known[key] = true
			n, _ := p.rules.Estimate(e.ID)
			w := Work{ids, e.Usage.Used, e.Usage.Reread, asked(e.Usage), n, e.Usage.Why, nil, e.Usage.Waste}
			if i := slices.IndexFunc(times.Works, func(t rules.Pace) bool { return slices.Contains(t.Items, e.ID) }); i >= 0 {
				w.Time = &times.Works[i]
			}
			d.Works = append(d.Works, w)
			if e.Usage.Waste != nil {
				at, _ := number(p.data["answers"][e.ID], "doneAt")
				ends = append(ends, ended{at, ids, e.Usage})
			}
		}
	}
	d.Waste = wastes(ends)
	slices.SortStableFunc(d.Works, func(a, b Work) int { return cmp.Compare(b.Used, a.Used) })
	// A remark behind a principle comes back as a change of the principle.
	kept := []string{}
	for _, x := range p.rules.Principles.Active() {
		kept = append(kept, x.Remarks()...)
	}
	for _, id := range slices.Sorted(maps.Keys(p.data["remarks"])) {
		if slices.Contains(kept, id) {
			continue
		}
		r := p.data["remarks"][id]
		last, fix := int64(0), ""
		for _, f := range array(r, "fixes") {
			if at, _ := number(f, "at"); at > last {
				last, fix = at, field(f, "text")
			}
		}
		if n := p.since(r, last); last > 0 && p.since(r, max(last, since)) > 0 {
			d.Remarks = append(d.Remarks, Repeated{field(r, "name"), fix, p.since(r, 0) - n, n})
		}
	}
	return d
}

// asked is how often Claude was asked in all conversations of a work.
func asked(u *rules.Usage) (n int64) {
	for _, t := range u.Talks {
		n += t.Plan + t.Build + t.After
	}
	return n
}

// heavy are the works that stand out and that neither a proposal nor a reason
// was stored for.
func (p *Page) heavy() (l []Heavy) {
	usual, works := p.rules.Loads()
	took := func(a rules.Amount, runs float64) Took {
		n := func(v float64) int64 { return int64(math.Round(v)) }
		return Took{n(a.Total), n(a.Used), n(a.Requests), n(a.Each), n(a.Plan), n(a.Build), n(a.After), n(a.Checks), n(runs)}
	}
	for _, w := range works {
		if !w.Heavy && !w.Redone || slices.ContainsFunc(p.rules.Entries, func(e *rules.Entry) bool {
			return slices.Contains(w.Items, e.ID) && e.Usage != nil && e.Usage.Needed != "" || e.Improve != nil && slices.Contains(w.Items, e.Improve.Of)
		}) {
			continue
		}
		h := Heavy{Items: w.Items, Title: field(p.data["items"][w.Items[0]], "title"), Times: w.Times, By: w.By, Cause: w.Cause, Also: w.Also, Now: took(w.Amount, w.Runs), Usual: took(usual, 0)}
		if !w.Heavy { // Only its checks stand out, which were run again: they are compared.
			h.By, h.Cause, h.Also, h.Times = "used", "checks", false, math.Round(w.Checks/usual.Checks*100)/100
		}
		h.Proof = proof(h.Cause, h.Usual, h.Now)
		for _, x := range p.rules.Wishes {
			if slices.Contains(w.Items, x.Of) && x.Off == 0 {
				h.Wishes++
			}
		}
		for _, id := range w.Items {
			h.Returned += len(p.rules.Returns(id))
		}
		l = append(l, h)
	}
	slices.SortStableFunc(l, func(a, b Heavy) int { return cmp.Compare(b.Times, a.Times) })
	return l
}

// proof sets the number that grew beside the usual one.
func proof(cause string, usual, now Took) rules.Proof {
	pair := func(unit, name string, a, b, per float64) rules.Proof {
		n := func(v float64) float64 { return math.Round(v/per*10) / 10 }
		return rules.Proof{Unit: unit, Rows: []rules.Figure{{Name: "いつもの" + name, N: n(a)}, {Name: "この作業の" + name, N: n(b)}}}
	}
	switch cause {
	case "requests":
		return pair("回", "応答の回数", float64(usual.Requests), float64(now.Requests), 1)
	case "each":
		return pair("万トークン", "1回あたりの量", float64(usual.Each), float64(now.Each), 1e4)
	case "checks":
		return pair("万トークン", "GitHubでの検証", float64(usual.Checks), float64(now.Checks), 1e4)
	}
	return pair("万トークン", "使用量", float64(usual.Total), float64(now.Total), 1e4)
}

// ended is a work whose waste is known.
type ended struct {
	at    int64
	ids   []string
	usage *rules.Usage
}

// wastes are the kinds that each of the last works had, the largest first.
func wastes(l []ended) (found []Wasted) {
	if len(l) < lasting {
		return nil
	}
	slices.SortStableFunc(l, func(a, b ended) int { return cmp.Compare(b.at, a.at) })
	percent := func(part, all int64) float64 { return math.Round(float64(part)/float64(all)*1000) / 10 }
	for k, name := range rules.WasteKinds {
		w, part, all := Wasted{Name: name}, int64(0), int64(0)
		for _, e := range l[:lasting] {
			n := e.usage.Waste.Each()[k]
			if r := percent(n, e.usage.Used); r >= much {
				w.Works = append(w.Works, Share{e.ids, n, r})
			}
			part, all = part+n, all+e.usage.Used
		}
		if len(w.Works) == lasting {
			w.Rate = percent(part, all)
			found = append(found, w)
		}
	}
	slices.SortStableFunc(found, func(a, b Wasted) int { return cmp.Compare(b.Rate, a.Rate) })
	return found
}

// achieved tells whether the person judged a goal as achieved since then.
func (p *Page) achieved(since int64) bool {
	for _, g := range p.data["goals"] {
		for _, d := range append([]backup.Doc{g}, array(g, "log")...) {
			if at, _ := number(d, "done"); at > since {
				return true
			}
		}
	}
	return false
}

// undecided tells whether an item still waits for the person's first decision.
func (p *Page) undecided(e *rules.Entry) bool {
	st := p.rules.Sent[e.ID]
	return e.Merged == nil && (st == nil || st.State == "open")
}

// checked tells whether the effect was looked at: a result stored after five
// more items finished. The results of making the change itself are older.
func (p *Page) checked(id string, since int64) bool {
	ends := []int64{}
	for _, a := range p.data["answers"] {
		if at, _ := number(a, "doneAt"); at > since && field(a, "state") == "done" {
			ends = append(ends, at)
		}
	}
	if len(ends) < after {
		return false
	}
	slices.Sort(ends)
	return slices.ContainsFunc(array(p.data["runs"][id], "list"), func(r backup.Doc) bool {
		at, _ := number(r, "at")
		return at >= ends[after-1]
	})
}

// improves refuses an item for working better that the person has seen before,
// or that would stand beside too many others.
func (p *Page) improves(title string) string {
	waits := 0
	for _, e := range p.rules.Entries {
		if e.Improve == nil {
			continue
		}
		if field(p.data["items"][e.ID], "title") == title {
			return "同じ改善案があります: " + e.ID
		}
		if p.undecided(e) {
			waits++
		}
	}
	if waits >= waiting {
		return "採用を判断していない改善案が3件あります。採用か取り下げの後に追加してください"
	}
	return ""
}
