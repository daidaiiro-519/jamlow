package page

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

const hung = `{"id":"widget","version":7,"data":{"link":"https://claude.ai/artifact/widget","page":"https://claude.ai/artifact/x"}}`

// The widget is published once for each change of what it shows, and not again.
func TestTheWidgetFollowsTheStatus(t *testing.T) {
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	data := map[string]string{"items": item, "plans": plan, "product": hung}
	w := read(t, data).Widget(now)
	if w == nil || w.feed.Wait != 1 || w.feed.You[0].Status != "採用・操作待ち" || w.feed.At != "2027-06-01T01:00:00Z" {
		t.Fatalf("%+v", w)
	}
	if len(w.Writes) != 1 || w.Writes[0].Path != "product/widget" || w.Writes[0].Op != "merge" || w.Writes[0].Version == nil {
		t.Errorf("%+v", w.Writes)
	}
	p, err := read(t, data).with(w.Writes)
	if err != nil {
		t.Fatal(err)
	}
	if p.Widget(now+1) != nil {
		t.Error("nothing changed")
	}
	// What a press leaves is known before it is stored.
	r, err := p.Shown(p.Press(rules.Press{Do: "adopt", ID: "P-90", Name: "一覧"}, now), now+2)
	if err != nil || r.Refused != "" || r.Widget == nil || r.Widget.feed.Wait != 0 || len(r.Widget.feed.Play) != 1 || r.Widget.feed.Play[0].Status != "実装・待機中" || r.Widget.feed.Play[0].Then != "実装・停止中" {
		t.Errorf("%+v %v", r, err)
	}
	if r, _ := p.Shown(Result{Refused: "x"}, now); r.Widget != nil {
		t.Error("refused")
	}
}

// A work that goes on is never shown as stopped, and a word of it alone is no reason to publish.
func TestTheWidgetTellsNoWorkThatGoesOnAsStopped(t *testing.T) {
	const minute = int64(60_000)
	data := map[string]string{"items": item, "plans": plan, "product": hung}
	p := read(t, data)
	after := func(writes []Write) {
		t.Helper()
		next, err := p.with(writes)
		if err != nil {
			t.Fatal(err)
		}
		p = next
	}
	after(p.Press(rules.Press{Do: "adopt", ID: "P-90", Name: "一覧"}, now).Writes)
	work := func(at int64) {
		t.Helper()
		after([]Write{{Op: "set", Path: "doing/P-90", Data: map[string]any{"at": now, "beat": at, "steps": []any{"設計", "実装"}, "step": 0, "roles": []any{"flow"}}}})
	}
	work(now)
	w := p.Widget(now)
	if w == nil || w.feed.Play[0].Status != "実装・作業中" {
		t.Fatalf("%+v", w)
	}
	until, published := w.feed.Play[0].Turns, 1
	after(w.Writes)
	for at := now + 8*minute; at < now+10*60*minute; at += 8 * minute {
		work(at)
		if w := p.Widget(at); w != nil {
			until, published = w.feed.Play[0].Turns, published+1
			after(w.Writes)
		}
		if stops := at + rules.Quiet; until < stops {
			t.Fatalf("after %d minutes the widget stops %d minutes too early", (at-now)/minute, (stops-until)/minute)
		}
	}
	if published > 12 {
		t.Errorf("published %d times in 10 hours", published)
	}
	// It stops by itself, and that is no reason to publish. Once it is published as stopped, going on is.
	end := now + 20*60*minute
	if w := p.Widget(end); w != nil {
		t.Errorf("it turns by itself: %+v", w.feed.Play)
	}
	after([]Write{{Op: "merge", Path: "product/widget", Data: map[string]any{"at": nil}}})
	if w = p.Widget(end); w == nil || w.feed.Play[0].Status != "実装・停止中" || w.feed.Play[0].Turns != 0 {
		t.Fatalf("%+v", w)
	}
	after(w.Writes)
	if p.Widget(end+minute) != nil {
		t.Error("still stopped")
	}
	work(end + 2*minute)
	if w = p.Widget(end + 2*minute); w == nil || w.feed.Play[0].Status != "実装・作業中" {
		t.Errorf("it goes on again: %+v", w)
	}
}

// Nobody without a widget is told about one.
func TestWithoutAWidgetNothingIsSaid(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan})
	r, err := p.Shown(Result{Writes: []Write{}}, now)
	if b, _ := json.Marshal(r); err != nil || strings.Contains(string(b), "widget") || p.Widget(now) != nil {
		t.Errorf("%s %v", b, err)
	}
}

func TestTheWidgetFileIsKeptOutOfGit(t *testing.T) {
	top := t.TempDir()
	w := read(t, map[string]string{"items": item, "plans": plan, "product": hung}).Widget(now)
	if err := w.Keep(top); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(w.File)
	if want := `{"at":"2027-06-01T01:00:00Z","page":"https://claude.ai/artifact/x","wait":1,"you":[{"id":"P-90","title":"検索","status":"採用・操作待ち","who":"mix"}],"play":[]}`; err != nil || string(b) != want {
		t.Errorf("%s %v", b, err)
	}
	if b, _ = os.ReadFile(filepath.Join(top, ".jamlow", ".gitignore")); string(b) != "widget/\n" {
		t.Errorf("%q", b)
	}
	if err := w.Keep(""); err != nil || !filepath.IsAbs(w.File) || strings.HasPrefix(w.File, top) {
		t.Errorf("%s %v", w.File, err)
	}
}

// The widget takes 16 KB at most, however long the titles are, and counts all.
func TestTheWidgetFileStaysSmall(t *testing.T) {
	items, plans := []string{}, []string{}
	for i := 10; i < 60; i++ {
		id := "P-" + string(rune('0'+i/10)) + string(rune('0'+i%10))
		items = append(items, strings.Replace(strings.Replace(item, "P-90", id, 1), `"data":{`, `"data":{"merged":null,`, 1))
		plans = append(plans, strings.Replace(strings.ReplaceAll(plan, "P-90", id), `"ask":"検索"`, `"ask":"`+strings.Repeat("長", 200)+`"`, 1))
	}
	p := read(t, map[string]string{"items": strings.Join(items, "\n"), "plans": strings.Join(plans, "\n"), "product": hung})
	for _, e := range p.rules.Entries {
		e.Compared = map[string]string{}
	}
	for _, e := range p.rules.Entries {
		e.Lines = rules.Conversation{{Who: "live", To: "flow", Say: strings.Repeat("長", 30), Look: "sad"}, {Who: "flow", To: "live", Say: strings.Repeat("長", 30), Look: "sad"}}
		for _, o := range p.rules.Uncompared(e.ID) {
			e.Compared[o] = p.rules.Mark(e.ID) + "-" + p.rules.Mark(o)
		}
	}
	w := p.Widget(now)
	w.feed.Play = w.feed.You
	if b, _ := json.Marshal(w.feed); w.feed.Wait != 50 || len(w.feed.You) != shown || len(b) > 16<<10 {
		t.Errorf("%d %d %d", w.feed.Wait, len(w.feed.You), len(b))
	}
}

// What the widget shows right now is no reason for a backup.
func TestTheWidgetAloneIsNotSaved(t *testing.T) {
	top, data := repo(t, filepath.Join(t.TempDir(), "app"), "app"), library()
	data["product"] += "\n" + hung
	save(t, all(t, data), top, Saving{Visibility: "private"}, 5)
	data["product"] = strings.Replace(data["product"], `"page":"https://claude.ai/artifact/x"`, `"at":1,"shown":["P-90 採用・操作待ち"],"page":"https://claude.ai/artifact/x"`, 1)
	if u := all(t, data).Unsaved(top); u != "" {
		t.Error(u)
	}
	data["product"] = strings.Replace(data["product"], "artifact/widget", "artifact/other", 1)
	if all(t, data).Unsaved(top) == "" {
		t.Error("another widget")
	}
}

// What a person did is kept, also where the widget can't be worked out after it.
func TestTheWidgetStopsNoOperation(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan, "product": hung})
	r, err := p.Shown(Result{Writes: []Write{{Op: "set", Path: "answers/P-90", Data: map[string]any{"state": make(chan int)}}}}, now)
	if err != nil || r.Widget != nil || len(r.Writes) != 1 {
		t.Errorf("%+v %v", r, err)
	}
}

// The version of the widget's own document is known only once it is stored.
func TestTheWidgetWaitsForItsOwnWrite(t *testing.T) {
	p := read(t, map[string]string{"items": item, "plans": plan, "product": hung})
	r, err := p.Shown(Result{Writes: []Write{{Op: "set", Path: "product/widget", Data: map[string]any{"link": "https://claude.ai/artifact/other", "page": "https://claude.ai/artifact/x?v=2"}}}}, now)
	if err != nil || r.Widget != nil {
		t.Errorf("%+v %v", r.Widget, err)
	}
}

// A page that was lost takes its links with it: the widget opens the new one.
func TestTheWidgetOpensTheRestoredPage(t *testing.T) {
	top := repo(t, filepath.Join(t.TempDir(), "app"), "app")
	with := library()
	with["product"] += "\n" + strings.Replace(hung, `"page"`, `"at":1,"shown":["P-90 採用・操作待ち"],"page"`, 1)
	p := all(t, with)
	save(t, p, top, Saving{Visibility: "private"}, 5)
	r := restore(t, top, all(t, map[string]string{}))
	if got := sent(t, r)["product"]; !strings.Contains(got, `{"data":{"link":"https://claude.ai/artifact/widget","page":"https://claude.ai/`+`artifact/New"},"id":"widget"`) {
		t.Error(got)
	}
	if r = restore(t, top, p); len(r.Different) != 0 {
		t.Error(r.Different)
	}
}

// Saving after that restore, from another folder, asks nobody which page is newer.
func TestTheWidgetOfARestoredPageIsNoQuestion(t *testing.T) {
	before := backup.Data{"product": {"widget": {"link": "l", "page": "old", "at": 1.}, "scenes": {"a": "b"}}}
	after := backup.Data{"product": {"widget": {"link": "l", "page": "new"}, "scenes": {"a": "c"}}}
	if l := behind(before, after); len(l) != 1 || l[0] != "product/scenes" {
		t.Error(l)
	}
}
