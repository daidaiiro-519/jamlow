package rules

import (
	"fmt"
	"slices"
	"strings"
)

const elsewhere = "このアイテムは、ほかの画面かスレッドで更新されています。"

// Adopt adopts a plan. Olds are the earlier adoptions it replaces, folds the
// duplicates it settles; both are named, so that a stale screen cannot leave
// two adoptions that contradict each other.
func (s *State) Adopt(id, name, reason string, olds, folds []string, t int64) Command {
	w, p, e := s.Words[id], s.plan(id, name), s.find(id)
	switch {
	case p == nil:
		return no("この案は見つかりません。")
	case e != nil && e.Merged != nil:
		return no("このアイテムは終了しています。")
	case s.state(id) == "void" || s.state(id) == "redo":
		return no("このアイテムは、案を採用できる状態ではありません。")
	case len(s.waiting(id)) > 0:
		return no("「" + s.title(id) + "」は、要望の対応中です。対応後に採用できます。まだ見直していない要望：" + s.Waiting(id) + "。")
	}
	if left := append(s.Uncompared(id), s.outdated(id)...); len(left) > 0 {
		return no("「" + s.title(left[0]) + "」との重複を照合していません。")
	}
	// Another plan can take its place at every stage, and the making begins again. The same one is in force already.
	if at := s.item(id).Stage(); s.stands(id) && s.Sent[id].Answer == p.Name {
		return no("この案は採用済みで、「" + stages[at] + "」の段階です。")
	}
	for _, x := range s.Clash(id, p.Name) {
		if !slices.Contains(olds, x) {
			return no("過去の採用「" + s.title(x) + "」と矛盾しています。")
		}
	}
	say, writes := "「"+text(w.Ask)+"」に「"+p.Name+"」を採用します。", s.item(id).adopt(p, reason, t)
	for _, o := range olds {
		say += "\n過去の採用「" + s.said(o) + "」は無効にします。"
		writes = append(writes, s.item(o).replaced(id)...)
	}
	took, names := []Taken{}, []string{}
	if e != nil {
		took = append(took, e.Took...)
	}
	for _, f := range folds {
		d := s.find(f)
		if d == nil || d.Merged != nil || s.stands(f) {
			continue
		}
		i := slices.IndexFunc(d.Over, func(o Over) bool { return o.By == id })
		if i < 0 {
			continue
		}
		o := d.Over[i]
		names = append(names, text(d.Title))
		writes = append(writes, s.item(f).decided(update("items/"+f, Doc{"merged": Merged{id, o.Kind, o.Why, t}}))...)
		if o.Kind == "in" {
			took = append(took, Taken{ID: f, What: o.Why, Accept: o.Accept})
		}
	}
	if len(names) > 0 {
		say += fmt.Sprintf("\n採用前の重複%d件（%s）を整理します。", len(names), strings.Join(names, "、"))
		writes = append(writes, update("items/"+id, Doc{"took": took}))
	}
	if reason != "" {
		say += "\n理由：" + reason
	}
	if next, err := s.after(writes); err == nil {
		if b := next.start(id); b != nil && b.Line != "" {
			say += "\n開始の条件：" + b.Line
		}
	}
	return Command{Text: say, Writes: writes}
}

// outdated are the standing adoptions that were compared with this item before it
// changed. Only the newer of two items keeps the comparison, so it is asked for there.
func (s *State) outdated(id string) []string {
	l := []string{}
	for _, e := range s.Entries {
		if e.ID != id && e.Compared[id] != "" && s.stands(e.ID) && s.unfinished(e) && slices.Contains(s.Uncompared(e.ID), id) {
			l = append(l, e.ID)
		}
	}
	return l
}

// Clash are the standing adoptions this plan contradicts. Either of the two may
// say so: which of them was written first makes no difference.
func (s *State) Clash(id, plan string) []string {
	l := []string{}
	add := func(o string) {
		if e := s.find(o); o != id && s.stands(o) && (e == nil || e.Merged == nil) && !slices.Contains(l, o) {
			l = append(l, o)
		}
	}
	if e := s.find(id); e != nil {
		for _, x := range e.Against {
			if x.Plan == "" || x.Plan == plan {
				add(x.ID)
			}
		}
	}
	for _, e := range s.Entries {
		for _, x := range e.Against {
			if st := s.Sent[e.ID]; x.ID == id && st != nil && (x.Plan == "" || x.Plan == st.Answer) {
				add(e.ID)
			}
		}
	}
	return l
}

// barred tells why an adoption cannot count again: another one that it
// contradicts was adopted meanwhile. But names the one that gives way to it.
func (s *State) barred(id, but string) string {
	st := s.Sent[id]
	if st == nil {
		return ""
	}
	for _, x := range s.Clash(id, st.Answer) {
		if x != but {
			return "採用済みの「" + s.title(x) + "」と矛盾するため、「" + s.title(id) + "」の採用を有効に戻せません。先に、「" + s.title(x) + "」を採用前に戻してください。"
		}
	}
	return ""
}

// Folds are the undecided items that adopting this one takes in or makes
// needless.
func (s *State) Folds(id string) []string {
	l := []string{}
	for _, e := range s.Entries {
		if e.Merged == nil && !s.stands(e.ID) && s.state(e.ID) != "void" && slices.ContainsFunc(e.Over, func(o Over) bool { return o.By == id }) {
			l = append(l, e.ID)
		}
	}
	return l
}

// Left is what the last check of each condition left open. Only an item with
// nothing left can be accepted.
func (s *State) Left(id string) []Run { return s.item(id).left() }

// Unverified is how many conditions were left unverified by their last check.
func (s *State) Unverified(id string) int {
	n := 0
	for _, r := range s.Left(id) {
		if r.Rest != "" {
			n++
		}
	}
	return n
}

// Keep withdraws an item, because what was adopted before stays, or for the
// reason the person gives.
func (s *State) Keep(id, old, why string, t int64) Command {
	if e := s.find(id); e == nil || e.Merged != nil {
		return no("このアイテムは終了しています。")
	}
	if s.stands(id) {
		return no("「" + s.title(id) + "」は採用済みです。取り下げる場合は、先に採用前に戻してください。")
	}
	if why = trim(why); why != "" {
		if old == "" {
			old = id
		}
		return Command{Text: "「" + s.title(id) + "」を取り下げます。\n理由：" + why, Writes: s.item(id).decided(update("items/"+id, Doc{"merged": Merged{old, "out", why, t}}))}
	}
	if s.find(old) == nil {
		return Command{Refused: "取り下げる理由を入力してください。"}
	}
	return Command{Text: "「" + s.title(id) + "」は採用せず、過去の採用「" + s.said(old) + "」を維持します。",
		Writes: s.item(id).decided(update("items/"+id, Doc{"merged": Merged{old, "out", "過去の採用を維持", t}}))}
}

// Restore puts an ended item back as it was. Where another plan replaced it,
// that one returns to the undecided: only one of the two can stand.
func (s *State) Restore(id string, t int64) Command {
	if e := s.find(id); e != nil && e.Merged != nil {
		if why := s.barred(id, ""); s.stands(id) && why != "" {
			return Command{Refused: why}
		}
		writes := []Write{update("items/"+id, Doc{"merged": nil})}
		if to := s.find(e.Merged.Into); to != nil && slices.ContainsFunc(to.Took, func(x Taken) bool { return x.ID == id }) {
			writes = append(writes, update("items/"+to.ID, without(to, id)))
		}
		if i := s.item(id); i.state() == "working" && i.going() == nil {
			writes = append(writes, i.awaiting(t, t))
		}
		return Command{Text: "「" + s.title(id) + "」の取り下げか統合を取り消します。", Writes: writes}
	}
	st := s.Sent[id]
	if st == nil || st.State != "void" {
		return no("このアイテムは終了していません。")
	}
	if why := s.barred(id, st.By); why != "" {
		return Command{Refused: why}
	}
	was := st.Was
	if was == "" {
		was = "done"
	}
	writes := []Write{update("answers/"+id, Doc{"state": was, "by": nil})}
	if was == "working" {
		writes = append(writes, s.item(id).awaiting(t, t))
	}
	if !s.stands(st.By) {
		return Command{Text: "「" + s.title(id) + "」の採用を有効に戻します。", Writes: writes}
	}
	if s.Sent[st.By] != nil {
		by := s.item(st.By)
		writes = append(writes, by.decided(update("answers/"+st.By, Doc{"state": "open"}))...)
	}
	return Command{Text: "「" + s.title(id) + "」の採用を有効に戻します。「" + s.title(st.By) + "」は採用前に戻します。", Writes: writes}
}

// without is an item less the one it had taken in, and less the wishes that
// had come with it.
func without(to *Entry, id string) Doc {
	took, came := []Taken{}, []Origin{}
	for _, x := range to.Took {
		if x.ID == id {
			came = x.From
		} else {
			took = append(took, x)
		}
	}
	d := Doc{"took": took}
	if len(came) > 0 && to.From != nil {
		from := []Origin{}
		for _, f := range to.From {
			if !slices.ContainsFunc(came, func(c Origin) bool { return c.Wish == f.Wish }) {
				from = append(from, f)
			}
		}
		d["from"] = from
	}
	return d
}

// Step is what can happen to an adoption: redo and its undone, reopen, why,
// refuse and accept.
func (s *State) Step(id, what, words string, t int64) Command {
	if why := s.barred(id, ""); what == "undone" && s.state(id) == "redo" && why != "" {
		return Command{Refused: why}
	}
	// What uses the result of another one is accepted after it.
	if l := s.first(id); what == "accept" && len(l) > 0 && s.item(id).Stage() == Checking {
		return Command{Refused: "先に、" + titled(l) + "を受け入れてください。「" + s.title(id) + "」は、その結果を使っています。"}
	}
	c := s.item(id).step(what, words, t)
	if say := s.falls(id); what == "refuse" && c.Refused == "" && say != "" {
		c.Text += "\n結果を使う" + say + "は、検証に戻ります。"
	}
	return c
}

// Reorder keeps a place for every item; those not named follow the others.
func (s *State) Reorder(ids, moved []string, t int64) Command {
	say, all := "優先順位を変更します。", append([]string{}, ids...)
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return no("優先順位が重複しています。")
		}
		if s.find(id) == nil {
			return no("アイテムが見つかりません。")
		}
		say += fmt.Sprintf("\n%d. %s", i+1, s.title(id))
	}
	for _, id := range s.Order.IDs {
		if !slices.Contains(ids, id) {
			all = append(all, id)
		}
	}
	return Command{Text: say, Writes: []Write{set("order/now", Doc{"ids": all, "moved": append([]string{}, moved...), "at": t})}}
}

// Correct asks for a change of how Claude put an item together.
func (s *State) Correct(id, words string) Command {
	if s.find(id) == nil {
		return no("アイテムが見つかりません。")
	}
	if trim(words) == "" {
		return Command{Refused: "内容を入力してください。"}
	}
	return Command{Text: "「" + s.title(id) + "」の整理を修正します：" + words, Writes: []Write{update("items/"+id, Doc{"fix": words})}}
}

// Hurry asks for the plans of an item before those of others.
func (s *State) Hurry(id string, t int64) Command {
	if s.find(id) == nil {
		return no("アイテムが見つかりません。")
	}
	return Command{Text: "「" + s.title(id) + "」の案を優先して作成してください。", Writes: []Write{update("items/"+id, Doc{"want": t})}}
}
