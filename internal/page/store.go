package page

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/format"
	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// Change is a document Claude wrote itself: a result, how far the work is, a wish.
type Change struct {
	Op   string     `json:"op" jsonschema:"set (the whole document), merge (some fields) or delete"`
	Path string     `json:"path" jsonschema:"collection/id"`
	Data backup.Doc `json:"data,omitempty"`
}

// Store checks what Claude wrote before it goes to the database: the form of
// each document, and that the backlog has no fault it did not have before.
func (p *Page) Store(all []Change, t int64) (Result, error) {
	return p.store(all, nil, rules.Event{At: t, Kind: "store", By: rules.Claude})
}

// store takes, beside what Claude wrote, what an operation has already decided:
// own names these documents, and x is the operation.
func (p *Page) store(all []Change, own map[string]bool, x rules.Event) (Result, error) {
	if len(all) == 0 {
		return Result{}, fmt.Errorf("docs に、保存するデータを指定してください")
	}
	before, err := faults(p.data)
	if err != nil {
		return Result{}, err
	}
	all = p.named(all)
	then, writes, whole, gone := backup.Data{}, []Write{}, []Write{}, []Write{}
	fresh := []string{} // merges into data that the lists do not hold
	for c, docs := range p.data {
		then[c] = maps.Clone(docs)
	}
	for _, w := range all {
		c, id, _ := strings.Cut(w.Path, "/")
		if id == "" || !slices.Contains(format.Collections(), c) {
			return Result{}, fmt.Errorf("path は「種類/ID」で指定してください: %q", w.Path)
		}
		if c == "events" {
			return Result{Refused: "イベントは、変更も削除もできません。操作のたびに、自動で追加されます：" + w.Path, Writes: []Write{}}, nil
		}
		if then[c] == nil {
			return Result{}, fmt.Errorf("%s の一覧も files に指定してください", c)
		}
		doc := then[c][id]
		switch w.Op {
		case "set":
			doc = w.Data
		case "merge":
			if doc == nil {
				fresh = append(fresh, w.Path)
			}
			doc = merged(doc, w.Data)
		case "delete":
			delete(then[c], id)
			writes, gone = append(writes, Write{Op: "delete", Path: w.Path}), append(gone, Write{Op: "delete", Path: w.Path})
			continue
		default:
			return Result{}, fmt.Errorf("op は set、merge、delete のどれかを指定してください: %q", w.Op)
		}
		if doc == nil {
			doc = backup.Doc{}
		}
		then[c][id] = doc
		whole = append(whole, Write{Op: "set", Path: w.Path, Data: doc})
		writes = append(writes, Write{Op: w.Op, Path: w.Path, Data: w.Data})
	}
	if bad, err := wrong(whole); err != nil || bad != "" {
		fresh = slices.DeleteFunc(fresh, func(s string) bool { return !strings.Contains(bad, s[strings.Index(s, "/")+1:]) })
		if len(fresh) > 0 {
			bad += "\n" + strings.Join(fresh, "、") + " は、渡された一覧にありません。保存済みのときは、一覧を読み直して files に指定してください"
		}
		return Result{Refused: bad, Writes: []Write{}}, err
	}
	if bad, err := p.unkept(whole, then); err != nil || bad != "" {
		return Result{Refused: bad, Writes: []Write{}}, err
	}
	after, err := faults(then)
	if err != nil {
		return Result{}, err
	}
	added, again := slices.DeleteFunc(after, func(s string) bool { return slices.Contains(before, s) }), []string{}
	// What changes has to be compared again. That comes once it is stored, and no plan is adopted before.
	added = slices.DeleteFunc(added, func(s string) bool {
		at, _, _ := strings.Cut(s, " ")
		id := strings.TrimPrefix(at, "items/")
		old := strings.HasSuffix(s, backup.Unread) && p.data["items"][id] != nil
		if old && !slices.Contains(again, id) {
			again = append(again, id)
		}
		return old
	})
	if len(added) > 0 {
		return Result{Refused: "保存を中止しました。\n" + strings.Join(added, "\n"), Writes: []Write{}}, nil
	}
	if bad, err := p.broken(slices.DeleteFunc(slices.Concat(whole, gone), func(w Write) bool { return own[w.Path] }), then); err != nil || bad != "" {
		return Result{Refused: bad, Writes: []Write{}}, err
	}
	writes = p.counted(p.ended(writes, then), then)
	text := fmt.Sprintf(formed, len(all)) + repeated(all, then["remarks"]) + unproven(all, then) + p.unmeasured(writes, then)
	told := []string{}
	for _, w := range all {
		if c, id, _ := strings.Cut(w.Path, "/"); (c == "plans" || c == "runs") && !slices.Contains(told, id) {
			told, text = append(told, id), text+untold(id, then)
		}
	}
	if len(again) > 0 {
		text += "\n内容が変わったため、保存の後に、重複と矛盾を、もう一度 compare で照合してください：" + strings.Join(again, "、")
	}
	if x.Kind == "store" {
		x = p.stored(x, writes)
	}
	x.Failed = p.failed(writes, then)
	kept, err := p.evented(x, writes...)
	if err != nil {
		return Result{}, err
	}
	return p.settled(Result{Text: text, Writes: kept}.spoken(writes))
}

const formed = "%d件のデータの形式を確認しました。"

// unproven tells how the page will show results that do not all match, so that a
// pass in other words, or a failure stored as not run, is put right at once.
func unproven(all []Change, then backup.Data) (text string) {
	next, err := then.State()
	if err != nil {
		return ""
	}
	for _, w := range all {
		if c, id, _ := strings.Cut(w.Path, "/"); c == "runs" && w.Op != "delete" {
			if l := next.Shown(id); l != "" {
				text += "\n" + id + " の検証結果は、画面に次のように表示されます。実際と違うときは、直して保存し直してください。合格した条件は want と got を同じ文にし、失敗した条件は got に実際の結果を書いて rest を書かず、実行していない条件だけ rest に理由を書きます。\n" + l
			}
		}
	}
	return text
}

// broken tells what would no longer hold for the items that Claude writes to. An
// adoption that could not be read has no status to compare with.
func (p *Page) broken(whole []Write, then backup.Data) (string, error) {
	next, err := then.State()
	if err != nil {
		return "", nil // The faults of the form have been told already.
	}
	paths := []string{}
	for _, w := range whole {
		if c, id, _ := strings.Cut(w.Path, "/"); c != "answers" || p.data[c][id] == nil || p.rules.Sent[id] != nil {
			paths = append(paths, w.Path)
		}
	}
	bad := p.rules.Broken(next, paths)
	if len(bad) == 0 {
		return "", nil
	}
	return "保存を中止しました。\n" + strings.Join(bad, "\n"), nil
}

// ended takes the work away from the items that wait for acceptance now.
func (p *Page) ended(writes []Write, then backup.Data) []Write {
	for _, w := range slices.Clone(writes) {
		c, id, _ := strings.Cut(w.Path, "/")
		if c == "answers" && field(then[c][id], "state") == "check" && then["doing"][id] != nil {
			writes = append(writes, Write{Op: "delete", Path: "doing/" + id})
		}
	}
	return writes
}

// unmeasured asks to look up later what a work used, where it is handed over and
// no log tells the total. In the cloud the total is there only after the first
// answer has ended.
func (p *Page) unmeasured(writes []Write, then backup.Data) (s string) {
	for _, w := range writes {
		c, id, _ := strings.Cut(w.Path, "/")
		if c != "answers" || field(then[c][id], "state") != "check" || field(p.data[c][id], "state") == "check" {
			continue
		}
		u := object(then["items"][id], "usage")
		for _, o := range writes {
			if d, _ := o.Data.(backup.Doc); o.Path == "items/"+id {
				u = object(merged(then["items"][id], d), "usage")
			}
		}
		if u["used"] == nil && u["unknown"] == nil {
			s += fmt.Sprintf("\n%s：使用量の合計は、まだ分かりません。get_session を使える環境では、受け入れの連絡を受けた後、save の前に1回呼び出してください。合計は自動で保存されるため、書き写さないでください。", id)
		}
	}
	return s
}

// counted adds what the work used to the items that are handed over, or that
// come into use and wait for their effect.
func (p *Page) counted(writes []Write, then backup.Data) []Write {
	for _, w := range slices.Clone(writes) {
		c, id, _ := strings.Cut(w.Path, "/")
		since, _ := number(object(then["items"][id], "improve"), "since")
		handed := c == "answers" && field(then[c][id], "state") == "check" && field(p.data[c][id], "state") != "check"
		if used := c == "items" && since > 0 && !p.inUse(id); !handed && !used {
			continue
		}
		add, _ := p.spent(id, then)
		if add == nil {
			continue
		}
		// One document is written once in a call.
		if i := slices.IndexFunc(writes, func(o Write) bool { return o.Path == "items/"+id }); i >= 0 {
			d, _ := writes[i].Data.(backup.Doc)
			writes[i].Data = merged(d, add)
		} else {
			writes = append(writes, Write{Op: "merge", Path: "items/" + id, Data: add})
		}
	}
	return writes
}

// short tells what a new proposal does not say yet. One stored before stays as it is.
func (p *Page) short(x rules.Principle) (bad []string) {
	if s := p.rules.Principles; !x.Open() || s != nil && slices.ContainsFunc(s.List, func(o rules.Principle) bool { return o.ID == x.ID }) {
		return nil
	}
	for _, m := range []struct {
		no   bool
		text string
	}{
		{x.Aim == "", "実現したいこと（aim）がない"},
		{!prefers.MatchString(x.First), "大事にすること（first）を、「AよりBを優先する」の形で書く"},
		{len(x.Scenes) < 3, "判断が決まる場面（scenes）が3つない。3つ書けない内容は、原則にせず、アイテムか設計の文書にする"},
	} {
		if m.no {
			bad = append(bad, x.ID+"："+m.text)
		}
	}
	return bad
}

// prefers is the form of what comes first: one thing over another.
var prefers = regexp.MustCompile(`より.+優先`)

// unkept tells which principles a result says nothing about, and refuses one
// that Claude would add by itself: that is the person's press. A finished item
// stays as it was accepted.
func (p *Page) unkept(all []Write, then backup.Data) (string, error) {
	bad := []string{}
	for _, w := range all {
		c, id, _ := strings.Cut(w.Path, "/")
		if w.Path == "product/harness" {
			for _, n := range undrawn(w.Data.(backup.Doc)) {
				bad = append(bad, fmt.Sprintf("product/harness：areas の has にある「%s」が、部分の made にない", n))
			}
		}
		if w.Path == "product/principles" {
			now, err := (backup.Data{"product": {"principles": w.Data.(backup.Doc)}}).State()
			if err != nil {
				return "", err
			}
			for _, x := range now.Principles.List {
				bad = append(bad, p.short(x)...)
			}
			for _, x := range now.Principles.Active() {
				if p.rules.Principles == nil || !slices.ContainsFunc(p.rules.Principles.List, func(o rules.Principle) bool { return o.ID == x.ID && o.Added == x.Added }) {
					bad = append(bad, fmt.Sprintf("%s：原則の追加は、人が画面で行う。added を外し、追加案として保存する（会話で依頼されたときは press を使う）", x.ID))
				}
			}
		}
		if c == "plans" {
			if err := p.undone(); err != nil {
				return "", err
			}
		}
		for _, why := range p.aimed(c, id, then) {
			bad = append(bad, w.Path+"："+why)
		}
		// A picture that shows another range than the text would mislead.
		if plan := then["plans"][id]; (c == "plans" || c == "items") && object(plan, "change") != nil && object(then["items"][id], "scope") != nil {
			for _, n := range unpictured(object(then["items"][id], "scope"), plan) {
				bad = append(bad, fmt.Sprintf("plans/%s：change.now に、変更する範囲の「%s」（data-scope）がない。範囲と絵を一緒に直す", id, n))
			}
		}
		if c == "plans" {
			if why := alone(then[c][id]); why != "" && !reflect.DeepEqual(then[c][id], p.data[c][id]) {
				bad = append(bad, fmt.Sprintf("plans/%s：%s", id, why))
			}
		}
		if c == "plans" {
			for _, why := range stale(p.data[c][id], then[c][id]) {
				bad = append(bad, fmt.Sprintf("plans/%s：絵を変えた後に、%s", id, why))
			}
		}
		if c == "plans" && !reflect.DeepEqual(object(then[c][id], "change"), object(p.data[c][id], "change")) {
			for _, why := range unclear(object(then[c][id], "change")) {
				bad = append(bad, fmt.Sprintf("plans/%s の change：%s", id, why))
			}
		}
		if c == "runs" && !reflect.DeepEqual(then[c][id], p.data[c][id]) {
			for _, why := range unlike(object(object(then[c][id], "inside"), "diff")) {
				bad = append(bad, fmt.Sprintf("runs/%s の inside.diff：%s", id, why))
			}
		}
		// The person sees what changes only in the pictures.
		if st := field(then["answers"][id], "state"); c == "plans" && object(then[c][id], "change") == nil && object(then["items"][id], "scope") != nil && (st == "" || st == "open") {
			bad = append(bad, fmt.Sprintf("plans/%s：変更する範囲（scope）があるアイテムの案に、変更前と変更後の絵（change）がない", id))
		}
		if c == "answers" && field(then["answers"][id], "state") == "check" && field(p.data["answers"][id], "state") != "check" {
			bad = append(bad, kept(id, then)...)
			bad = append(bad, p.unapplied(id, then)...)
			if p.data["product"] != nil {
				bad = append(bad, p.undrawnRuns(id, then)...)
			}
			if why := unmeasured(object(then["plans"][id], "change"), object(object(then["runs"][id], "inside"), "diff")); why != "" {
				bad = append(bad, fmt.Sprintf("runs/%s：%s", id, why))
			}
			if _, why := p.spent(id, then); why != "" {
				bad = append(bad, why)
			}
		}
		if c == "answers" && p.data["product"] != nil && field(then["answers"][id], "state") == "check" && field(p.data["answers"][id], "state") != "check" {
			inside := object(then["runs"][id], "inside")
			for _, x := range p.rules.Principles.Active() {
				if !slices.ContainsFunc(array(inside, "principles"), func(k backup.Doc) bool { return field(k, "id") == x.ID }) {
					bad = append(bad, fmt.Sprintf("runs/%s：inside.principles に、%s「%s」への対応を書いてから、受け入れを依頼する", id, x.ID, x.Name))
				}
			}
		}
		if c == "runs" && field(then["answers"][id], "state") != "done" {
			bad = append(bad, unmarked(w, array(p.data["runs"][id], "list"))...)
			for _, why := range outdatedRuns(p.data["runs"][id], then["runs"][id]) {
				bad = append(bad, w.Path+"："+why)
			}
		}
		inside := object(w.Data.(backup.Doc), "inside")
		if c != "runs" || inside == nil || field(then["answers"][id], "state") == "done" {
			continue
		}
		if p.data["product"] == nil {
			return "", fmt.Errorf("product の一覧も files に指定してください。変更の中身に、プロダクトの原則ごとの対応を書くためです")
		}
		said := map[string]bool{}
		for i, k := range array(inside, "principles") {
			switch id, name := field(k, "id"), field(k, "name"); {
			case id != "" && name == "":
				said[id] = true
			// One that stands only in a document of the repository has no id.
			case id != "" || name == "":
				bad = append(bad, fmt.Sprintf("%s：inside.principles の%d件目に、画面の原則は id だけを、文書だけにある原則は name だけを書く", w.Path, i+1))
			}
		}
		for _, x := range p.rules.Principles.Active() {
			if !said[x.ID] {
				bad = append(bad, fmt.Sprintf("%s：inside.principles に、%s「%s」への対応がない", w.Path, x.ID, x.Name))
			}
			delete(said, x.ID)
		}
		for _, id := range slices.Sorted(maps.Keys(said)) {
			bad = append(bad, fmt.Sprintf("%s：inside.principles の %s は、使用中の原則ではない", w.Path, id))
		}
	}
	if len(bad) == 0 {
		return "", nil
	}
	return "保存を中止しました。\n" + strings.Join(bad, "\n"), nil
}

// unmarked tells which results show a picture without saying where in it the
// person has to look. A result stored before stays as it is.
func unmarked(w Write, before []backup.Doc) (bad []string) {
	for i, r := range array(w.Data.(backup.Doc), "list") {
		view, points := object(r, "view"), array(r, "points")
		say := func(s string) { bad = append(bad, fmt.Sprintf("%s：検証結果の%d件目：%s", w.Path, i+1, s)) }
		if view == nil {
			if len(points) > 0 {
				say("絵（view）がないため、印（points）を付けられない")
			}
			continue
		}
		if len(points) == 0 && !slices.ContainsFunc(before, func(o backup.Doc) bool { return sameRun(o, r) }) {
			say("絵のどこで何を確認できたかを、points に書く")
		}
		panes, rows := array(view, "panes"), array(object(view, "draw"), "rows")
		for _, k := range points {
			line, in := k["line"].(float64)
			pane, _ := k["pane"].(float64)
			switch {
			case in && line >= 0 && int(line) < len(rows):
			case in && (line < 0 || pane < 0 || int(pane) >= len(panes) || int(line) >= len(array(panes[int(pane)], "lines"))):
				say(fmt.Sprintf("印を付ける行（line）が、絵にない：%v", k["text"]))
			case !in && field(view, "shot") == "":
				say(fmt.Sprintf("文字の結果と draw の印は、位置（at）ではなく行（line）で指定する：%v", k["text"]))
			case field(k, "text") == field(r, "want"):
				say("印の説明（text）に、期待する結果と同じ文を書かない。確認できた事実を書く")
			}
		}
	}
	return bad
}

// repeated asks, at the moment a wish is stored, whether it says what an earlier
// one said: that is a judgement of meaning, which Claude makes. What somebody
// else sent on GitHub is no remark of the people who build the product.
func repeated(all []Change, remarks map[string]backup.Doc) string {
	in := func(wish string) bool {
		for _, r := range remarks {
			list, _ := r["list"].([]any)
			for _, l := range list {
				if m, _ := l.(map[string]any); m["wish"] == wish {
					return true
				}
			}
		}
		return false
	}
	alone := []string{}
	for _, w := range all {
		if c, id, _ := strings.Cut(w.Path, "/"); c == "wishes" && w.Op != "delete" && w.Data["issue"] == nil && !in(id) {
			alone = append(alone, id)
		}
	}
	if len(alone) == 0 {
		return ""
	}
	known := []string{}
	for _, id := range slices.Sorted(maps.Keys(remarks)) {
		known = append(known, fmt.Sprintf("%s %v", id, remarks[id]["name"]))
	}
	s := fmt.Sprintf("\n%s：過去の要望に同じ内容の指摘があれば、remarks にも保存してください。なければ、保存は不要です。", strings.Join(alone, "、"))
	if len(known) > 0 {
		s += "今ある指摘：" + strings.Join(known, "、")
	}
	return s
}

// wrong tells what is wrong with the form of documents that are to be stored.
func wrong(all []Write) (string, error) {
	bad := []string{}
	for _, w := range all {
		c, id, _ := strings.Cut(w.Path, "/")
		l, err := format.Faults(c, id, w.Data)
		if err != nil {
			return "", err
		}
		bad = append(bad, l...)
	}
	if len(bad) == 0 {
		return "", nil
	}
	return "保存を中止しました。\n" + strings.Join(bad, "\n"), nil
}

// spoken adds the words and the looks to go over again in what is to be stored.
func (r Result) spoken(all []Write) Result {
	add := func(to *[]string, l []string) {
		for _, s := range l {
			if !slices.Contains(*to, s) {
				*to = append(*to, s)
			}
		}
	}
	for _, w := range all {
		c, _, _ := strings.Cut(w.Path, "/")
		wrong, common := format.Words(c, w.Data)
		add(&r.Words, wrong)
		add(&r.Common, common)
		add(&r.Look, format.Looks(c, w.Data))
	}
	return r
}

// merged is what a merge leaves in the database: fields at any depth, where
// {"__delete__": true} takes one away.
func merged(old, with backup.Doc) backup.Doc {
	doc := maps.Clone(old)
	if doc == nil {
		doc = backup.Doc{}
	}
	for k, v := range with {
		in, is := v.(map[string]any)
		if gone, _ := in["__delete__"].(bool); gone {
			delete(doc, k)
			continue
		}
		if was, both := doc[k].(map[string]any); is && both {
			v = merged(was, in)
		}
		doc[k] = v
	}
	return doc
}
