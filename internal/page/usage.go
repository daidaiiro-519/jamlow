package page

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
	"github.com/daidaiiro-519/jamlow/internal/waste"
)

// Usage is what the work on an item uses, in tokens.
type Usage struct {
	Estimate int64 `json:"estimate,omitempty" jsonschema:"tokens, the mean of similar finished items; absent where there is none. Going beyond it is no reason to stop"`
	Items    int   `json:"items,omitempty" jsonschema:"how many finished items the estimate comes from"`
	SoFar    int64 `json:"soFar,omitempty" jsonschema:"tokens the work has used until now"`
	Used     int64 `json:"used,omitempty" jsonschema:"tokens a finished item used, its share where several were done together: name items like this one in usage.from of a new item"`
}

func (p *Page) usage(e *rules.Entry, alone bool) *Usage {
	u, st, used := Usage{}, p.rules.Sent[e.ID], int64(0)
	if e.Usage != nil {
		used = e.Usage.Used / int64(len(e.Usage.With)+1)
	}
	if st != nil && st.State == "done" {
		u.Used = used
	} else if alone {
		u.Estimate, u.Items = p.rules.Estimate(e.ID)
		if st != nil && st.State == "working" {
			u.SoFar = used
			if !p.inUse(e.ID) {
				n, _ := measured(e.ID, p.began(e.ID))
				u.SoFar += n
			}
		}
	}
	if u == (Usage{}) {
		return nil
	}
	return &u
}

// began is when the work on an item began: with its stages, or with the adoption.
func (p *Page) began(id string) int64 {
	if at, is := number(p.data["doing"][id], "at"); is {
		return at
	}
	at, _ := number(p.data["answers"][id], "at")
	return at
}

// inUse tells whether an item for working better is already in use. Its own work
// has been counted then; what follows in the conversation belongs to other items.
func (p *Page) inUse(id string) bool {
	at, _ := number(object(p.data["items"][id], "improve"), "since")
	return at > 0
}

// spent adds what the work used to an item that is handed over, or that comes into
// use as an item for working better. Where the log
// of the conversation holds no numbers, nothing is written in their place: the
// page then says 未計測.
func (p *Page) spent(id string, then backup.Data) (backup.Doc, string) {
	e, was := then["items"][id], object(p.data["items"][id], "usage")
	if e == nil {
		return nil, ""
	}
	now := object(e, "usage")
	add := backup.Doc{}
	before, _ := number(was, "used")
	used, _ := number(now, "used")
	// What Claude looked up itself stays.
	told := used != before
	if used == before && !p.inUse(id) {
		if n, again := measured(id, p.began(id)); n > 0 {
			// A second round of work adds to the first one.
			reread, _ := number(was, "reread")
			if _, stages := number(p.data["doing"][id], "at"); stages {
				used, reread = used+n, reread+again
			} else if n > used {
				used, reread = n, again
			}
			add["used"], add["reread"] = used, reread
		}
	}
	w, repeats, noted := wasted(id, p.began(id))
	if noted && !p.inUse(id) {
		// Where the first round of a work was noted, the second one adds to it.
		if _, stages := number(p.data["doing"][id], "at"); stages {
			if i := slices.IndexFunc(p.rules.Entries, func(e *rules.Entry) bool { return e.ID == id && e.Usage != nil && e.Usage.Waste != nil }); i >= 0 {
				w = w.Add(*p.rules.Entries[i].Usage.Waste)
			}
		}
		add["waste"] = map[string]any{"read": w.Read, "check": w.Check, "retry": w.Retry, "long": w.Long}
	}
	if _, stages := number(p.data["doing"][id], "at"); stages && !p.inUse(id) {
		add["time"] = plainly(backup.Doc{"time": p.timed(id, repeats)})["time"]
	}
	// The notes of the conversation tell more than its log: the plan too, and the total in the cloud.
	own := p.tallied(id)
	if n, is := own["used"].(int64); is && !told {
		used = n
	} else {
		delete(own, "used")
		delete(own, "reread")
	}
	maps.Copy(add, own)
	if with := p.together(id); len(with) > 0 && now["with"] == nil && used > 0 {
		add["with"] = with
	}
	state, err := then.State()
	if err != nil {
		return nil, ""
	}
	with := len(values(now, "with"))
	if l, is := add["with"].([]string); is {
		with = len(l)
	}
	if n, _ := state.Estimate(id); n > 0 && used/int64(with+1) > n && field(now, "why") == "" {
		return nil, fmt.Sprintf("items/%s：実績（約%s）が見込み（約%s）を超えている。超えた理由を usage.why に書いてから、受け入れを依頼する", id, tokens(used/int64(with+1)), tokens(n))
	}
	if now != nil && len(add) == 0 {
		return nil, ""
	}
	return backup.Doc{"usage": map[string]any(add)}, ""
}

func values(d backup.Doc, k string) []any { l, _ := d[k].([]any); return l }

// tokens says a number as the page does.
func tokens(n int64) string {
	return fmt.Sprintf("%d万トークン", max(1, int64(math.Round(float64(n)/10000))))
}

// together are the other items that are being done in the same work.
func (p *Page) together(id string) []string {
	l := []string{}
	for _, e := range p.rules.Entries {
		if d := p.data["doing"][e.ID]; e.ID != id && d != nil && p.rules.Sent[e.ID] != nil && p.rules.Sent[e.ID].State == "working" {
			if a, b := p.began(id), p.began(e.ID); max(a, b)-min(a, b) < int64(time.Hour/time.Millisecond) {
				l = append(l, e.ID)
			}
		}
	}
	return l
}

var plain = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)

// worked are the logs of the conversations that have worked on an item since then:
// this one, and those of the same folder that worked on it. There are none where
// Claude Code keeps no log, as in the cloud.
func worked(id string, since int64) (files []string) {
	here := os.Getenv("CLAUDE_CODE_SESSION_ID")
	base := os.Getenv("CLAUDE_CONFIG_DIR")
	if base == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		base = filepath.Join(h, ".claude")
	}
	if since == 0 || !plain.MatchString(here) {
		return nil
	}
	found, _ := filepath.Glob(filepath.Join(base, "projects", "*", here+".jsonl"))
	if len(found) == 0 {
		return nil
	}
	all, _ := filepath.Glob(filepath.Join(filepath.Dir(found[0]), "*.jsonl"))
	for _, f := range all {
		if at, err := os.Stat(f); err != nil || at.ModTime().Before(time.UnixMilli(since)) {
			continue
		}
		if f == found[0] || mentions(f, "doing/"+id) {
			files = append(files, f)
		}
	}
	return files
}

// timed is how long the checks of a work took, up to now: those of the rounds
// before, and what Claude has read on GitHub for this one.
func (p *Page) timed(id string, repeats rules.Repeats) (t rules.Time) {
	if i := slices.IndexFunc(p.rules.Entries, func(e *rules.Entry) bool { return e.ID == id && e.Usage != nil && e.Usage.Time != nil }); i >= 0 {
		t = *p.rules.Entries[i].Usage.Time
	}
	for _, pull := range p.pulls {
		t = t.Read(pull, p.began(id))
	}
	if t.Local != nil {
		repeats.N, repeats.Took = repeats.N+t.Local.N, repeats.Took+t.Local.Took
	}
	if t.Local = nil; repeats.Took > 0 {
		t.Local = &repeats
	}
	return t
}

// Timed takes in what scripts/checks.mjs read on GitHub, for the work that is
// handed over next. The app itself never reaches the network.
func (p *Page) Timed(file string) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	in := struct {
		Pulls [][]rules.Commit `json:"pulls"`
	}{}
	if err := json.Unmarshal(b, &in); err != nil {
		return fmt.Errorf("checks は、scripts/checks.mjs が作成したファイルを指定してください: %w", err)
	}
	p.pulls = in.Pulls
	return nil
}

// wasted is what the conversations about an item read for nothing since then,
// and the checks that they repeated without a change.
func wasted(id string, since int64) (rules.Waste, rules.Repeats, bool) {
	here := os.Getenv("CLAUDE_CODE_SESSION_ID")
	if since == 0 || here == "" {
		return rules.Waste{}, rules.Repeats{}, false
	}
	sessions := []string{here}
	for _, f := range worked(id, since) {
		if s := strings.TrimSuffix(filepath.Base(f), ".jsonl"); s != here {
			sessions = append(sessions, s)
		}
	}
	return waste.Of(sessions, since)
}

// measured is how many tokens the work on an item has used since then: the sum
// of what Claude Code notes for every answer in the logs of the conversations
// and of their subagents. again is the part that only read the conversation once
// more. Both are 0 where there is no such log. Nothing but the numbers is read
// from it.
func measured(id string, since int64) (sum, again int64) {
	start := time.UnixMilli(since)
	return logged(worked(id, since), func(at time.Time) bool { return !at.Before(start) })
}

// logged sums up the answers in these logs, and in those of their subagents, from the times that count.
func logged(files []string, counts func(time.Time) bool) (sum, again int64) {
	seen := map[string]spending{}
	for _, f := range files {
		count(f, counts, seen)
		_ = filepath.WalkDir(strings.TrimSuffix(f, ".jsonl"), func(sub string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(sub, ".jsonl") {
				count(sub, counts, seen)
			}
			return nil
		})
	}
	for _, n := range seen {
		sum += n.all
		again += n.again
	}
	return sum, again
}

// spending is what one answer used, and how much of it read the conversation again.
type spending struct{ all, again int64 }

func mentions(file, what string) bool {
	return lines(file, func(l []byte) bool { return bytes.Contains(l, []byte(what)) })
}

// count adds the answers in one log. One answer may stand on several lines,
// each with the numbers so far, so that the largest counts.
func count(file string, counts func(time.Time) bool, seen map[string]spending) {
	lines(file, func(l []byte) bool {
		if !bytes.Contains(l, []byte(`"usage"`)) {
			return false
		}
		var a struct {
			At      time.Time `json:"timestamp"`
			Message struct {
				ID    string `json:"id"`
				Usage struct {
					In    int64 `json:"input_tokens"`
					Out   int64 `json:"output_tokens"`
					Write int64 `json:"cache_creation_input_tokens"`
					Read  int64 `json:"cache_read_input_tokens"`
				} `json:"usage"`
			} `json:"message"`
		}
		if json.Unmarshal(l, &a) == nil && a.Message.ID != "" && counts(a.At) {
			u := a.Message.Usage
			if n := u.In + u.Out + u.Write + u.Read; n > seen[a.Message.ID].all {
				seen[a.Message.ID] = spending{n, u.Read}
			}
		}
		return false
	})
}

// lines reads a file line by line until one is what was looked for.
func lines(file string, is func([]byte) bool) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		l, err := r.ReadBytes('\n')
		if len(l) > 0 && is(l) {
			return true
		}
		if err != nil {
			return false
		}
	}
}

// Stopped is a work that no longer moves.
type Stopped struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Stage   string `json:"stage,omitempty" jsonschema:"the stage it stopped at"`
	Minutes int64  `json:"minutes" jsonschema:"since the last word"`
	Wait    string `json:"wait,omitempty" jsonschema:"it waits for the person to do this"`
	Asked   bool   `json:"asked,omitempty" jsonschema:"the person pressed 再開を依頼 and nobody went on yet"`
}

// Stopped are the works that wait for the person to do something, and those
// without a word for longer than rules.Quiet, as the screens show them.
func (p *Page) Stopped(now int64) (l []Stopped) {
	if p.data["doing"] == nil {
		return nil
	}
	for _, w := range p.rules.Works(now) {
		if w.Act != rules.Silent && w.Turn != rules.ToAct && !w.Asked {
			continue
		}
		e, last := p.data["items"][w.ID], w.Since
		if d := p.rules.Doing[cmp.Or(w.Wish, w.ID)]; d != nil && !w.Begin {
			last = d.Due()
		}
		asked, _ := number(e, "asked")
		s := Stopped{ID: cmp.Or(w.Wish, w.ID), Title: w.Title, Stage: w.Task, Minutes: max(0, now-last) / 60000, Asked: asked > last}
		if w.Act == rules.Yours {
			s.Wait, s.Minutes, s.Asked = w.For, max(0, now-w.Since)/60000, false
		}
		l = append(l, s)
	}
	return l
}

// kept tells which parts that had to stay as they are were not looked at.
func kept(id string, then backup.Data) (bad []string) {
	for _, k := range values(object(then["items"][id], "scope"), "keep") {
		if !slices.ContainsFunc(array(object(then["runs"][id], "inside"), "keeps"), func(r backup.Doc) bool { return r["name"] == k && field(r, "note") != "" }) {
			bad = append(bad, fmt.Sprintf("runs/%s：変更しない範囲の「%v」が変わっていないことを確かめ、方法と結果を inside.keeps に書いてから、受け入れを依頼する", id, k))
		}
	}
	return bad
}
