package page

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Review is the data of the work done since it was last looked at, and the
// items for working better whose effect can be told now.
type Review struct {
	Data
	// Room is how many new proposals there may be beside those that wait.
	Room int `json:"room" jsonschema:"how many new items with improve to propose at most"`
	// Former are the proposals of before, so that none is made twice.
	Former  []string `json:"former,omitempty" jsonschema:"proposed before, also those the person withdrew: don't propose these again"`
	Effects []Due    `json:"effects,omitempty" jsonschema:"items for working better that are in use, and five more finished since: count the last figure of proof again from now, and store it as the result of the condition in runs"`
}

// Data is what the finished items tell, since some time.
type Data struct {
	Items    int        `json:"items" jsonschema:"finished items"`
	Works    []Work     `json:"works,omitempty" jsonschema:"what they used in tokens, the most first"`
	Remarks  []Repeated `json:"remarks,omitempty" jsonschema:"remarks that came again although something was done about them"`
	Returned []Returned `json:"returned,omitempty" jsonschema:"what the person sent back, or withdrew after adopting it"`
	Stopped  []Halted   `json:"stopped,omitempty" jsonschema:"items whose work had stopped, so that the person had to ask for it to go on"`
	Waste    []Wasted   `json:"waste,omitempty" jsonschema:"kinds of waste that each of the last three works had: propose an item that removes the cause"`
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
	Estimate int64    `json:"estimate,omitempty"`
	Why      string   `json:"why,omitempty" jsonschema:"why it used more than estimated"`
	// Waste tells what came of an improvement too, when a kind hardly occurs any more.
	Waste *rules.Waste `json:"waste,omitempty" jsonschema:"about what of used was read for nothing: read = 同じファイルの読み直し, check = 変更のない検査の繰り返し, retry = 失敗した操作のやり直し, long = 長すぎる出力の読み込み. Absent where it was not noted"`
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
	if d.Items >= after || len(d.Waste) > 0 || d.Items > 0 && p.achieved(since) {
		r.Data = d
	} else {
		r.Room = 0
	}
	if nothing := len(d.Works)+len(d.Remarks)+len(d.Returned)+len(d.Stopped)+len(d.Waste) == 0; len(r.Effects) == 0 && (r.Room == 0 || nothing) {
		return nil
	}
	return &r
}

// told is what the data since then tells.
func (p *Page) told(since int64) (d Data) {
	known, ends := map[string]bool{}, []ended{}
	for _, e := range p.rules.Entries {
		st, title := p.rules.Sent[e.ID], field(p.data["items"][e.ID], "title")
		if at, _ := number(p.data["items"][e.ID], "asked"); at > since {
			d.Stopped = append(d.Stopped, Halted{e.ID, title, field(p.data["items"][e.ID], "stage")})
		}
		if st == nil {
			continue
		}
		for _, l := range st.Log {
			if l.At > since && (l.Said == "差し戻し" || l.Said == "採用待ちに戻す") {
				why := ""
				if l.Reason != nil {
					why = *l.Reason
				}
				d.Returned = append(d.Returned, Returned{e.ID, title, l.At, why})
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
			d.Works = append(d.Works, Work{ids, e.Usage.Used, e.Usage.Reread, n, e.Usage.Why, e.Usage.Waste})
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
		return "採用待ちの改善案が3件あります。採用か取り下げの後に追加してください"
	}
	return ""
}
