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
		return no("「" + s.title(id) + "」は、要望の対応中です。対応後に採用できます。")
	}
	if left := s.Uncompared(id); len(left) > 0 {
		return no("「" + s.title(left[0]) + "」との重複を照合していません。")
	}
	for _, x := range s.Clash(id, p.Name) {
		if !slices.Contains(olds, x) {
			return no("過去の採用「" + s.title(x) + "」と矛盾しています。")
		}
	}
	save := Doc{"answer": p.Name, "at": t, "note": "", "reason": reason, "log": s.logged(id, t, p.Said, reason), "state": "working", "step": 0}
	say, writes := "「"+text(w.Ask)+"」に「"+p.Name+"」を採用します。", []Write{set("answers/"+id, save)}
	for _, o := range olds {
		was := s.state(o)
		if was == "" {
			was = "done"
		}
		say += "\n過去の採用「" + s.said(o) + "」は無効にします。"
		writes = append(writes, update("answers/"+o, Doc{"state": "void", "was": was, "by": id, "log": s.logged(o, t, "「"+s.title(id)+"」の採用により無効", "")}))
	}
	took, names := []Taken{}, []string{}
	if e != nil {
		took = append(took, e.Took...)
	}
	for _, f := range folds {
		d := s.find(f)
		if d == nil || d.Merged != nil {
			continue
		}
		i := slices.IndexFunc(d.Over, func(o Over) bool { return o.By == id })
		if i < 0 {
			continue
		}
		o := d.Over[i]
		names = append(names, text(d.Title))
		writes = append(writes, update("items/"+f, Doc{"merged": Merged{id, o.Kind, o.Why, t}}))
		if o.Kind == "in" {
			took = append(took, Taken{ID: f, What: o.Why, Accept: o.Accept})
		}
	}
	if len(names) > 0 {
		say += fmt.Sprintf("\n重複する採用待ち%d件（%s）を整理します。", len(names), strings.Join(names, "、"))
		writes = append(writes, update("items/"+id, Doc{"took": took}))
	}
	if reason != "" {
		say += "\n理由：" + reason
	}
	return Command{Text: say, Writes: writes}
}

// Clash are the standing adoptions this plan contradicts.
func (s *State) Clash(id, plan string) []string {
	l := []string{}
	if e := s.find(id); e != nil {
		for _, x := range e.Against {
			o := s.find(x.ID)
			if (x.Plan == "" || x.Plan == plan) && s.stands(x.ID) && (o == nil || o.Merged == nil) {
				l = append(l, x.ID)
			}
		}
	}
	return l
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
func (s *State) Left(id string) []Run {
	last, order := map[int]Run{}, []int{}
	for _, r := range s.Runs[id].List {
		if _, seen := last[r.Accept]; !seen {
			order = append(order, r.Accept)
		}
		last[r.Accept] = r
	}
	l := []Run{}
	for _, n := range order {
		if r := last[n]; r.Rest != "" || !r.Matches() {
			l = append(l, r)
		}
	}
	return l
}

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

// Keep withdraws an item, because what was adopted before stays.
func (s *State) Keep(id, old string, t int64) Command {
	if e := s.find(id); e == nil || e.Merged != nil {
		return no("このアイテムは終了しています。")
	}
	return Command{Text: "「" + s.title(id) + "」は採用せず、過去の採用「" + s.said(old) + "」を維持します。",
		Writes: []Write{update("items/"+id, Doc{"merged": Merged{old, "out", "過去の採用を維持", t}})}}
}

// Restore puts an ended item back as it was. Where another plan replaced it,
// that one returns to the undecided: only one of the two can stand.
func (s *State) Restore(id string, t int64) Command {
	if e := s.find(id); e != nil && e.Merged != nil {
		writes := []Write{update("items/"+id, Doc{"merged": nil})}
		if to := s.find(e.Merged.Into); to != nil && slices.ContainsFunc(to.Took, func(x Taken) bool { return x.ID == id }) {
			writes = append(writes, update("items/"+to.ID, without(to, id)))
		}
		return Command{Text: "「" + s.title(id) + "」を採用待ちに戻します。", Writes: writes}
	}
	st := s.Sent[id]
	if st == nil || st.State != "void" {
		return no("このアイテムは終了していません。")
	}
	was := st.Was
	if was == "" {
		was = "done"
	}
	writes := []Write{update("answers/"+id, Doc{"state": was, "by": nil, "log": s.logged(id, t, "採用を有効に戻す", "")})}
	if s.Sent[st.By] != nil {
		writes = append(writes, update("answers/"+st.By, Doc{"state": "open", "log": s.logged(st.By, t, "採用待ちに戻す", "")}))
	}
	return Command{Text: "「" + s.title(id) + "」の採用を有効に戻します。「" + s.title(st.By) + "」は採用待ちに戻します。", Writes: writes}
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
	w, e, st, say := s.Words[id], s.find(id), s.state(id), trim(words)
	if w == nil || e != nil && e.Merged != nil || st == "void" {
		return no("このアイテムは終了しています。")
	}
	if (what == "accept" || what == "refuse") && st != "check" {
		return no("このアイテムは、受け入れ待ちではありません。")
	}
	if what == "accept" && len(s.waiting(id)) > 0 {
		return no("「" + s.title(id) + "」は、要望の対応中です。対応後に受け入れできます。")
	}
	if (what == "redo" || what == "refuse" || what == "why") && say == "" {
		return Command{Refused: "内容を入力してください。"}
	}
	if what == "undone" && st != "redo" || what != "undone" && (st == "redo" || st == "open") {
		return no(elsewhere)
	}
	with := func(tail, said, reason string, d Doc) Command {
		d["log"] = s.logged(id, t, said, reason)
		return Command{Text: "「" + text(w.Ask) + "」" + tail, Writes: []Write{update("answers/"+id, d)}}
	}
	switch what {
	case "redo":
		return with("の新しい案を依頼します。\nフィードバック："+say, "新しい案を依頼", say, Doc{"state": "redo", "miss": say, "note": ""})
	case "undone":
		return with("の新しい案の依頼を取り消します。", "新しい案の依頼を取り消し", "", Doc{"state": "done"})
	case "reopen":
		tail := "の採用を取り消し、採用待ちに戻します。"
		if say != "" {
			tail += "\n理由：" + say
		}
		return with(tail, "採用待ちに戻す", say, Doc{"state": "open"})
	case "why":
		return with("の採用理由："+say, "採用理由を更新", say, Doc{"reason": say})
	case "refuse":
		return with("を差し戻します。\nフィードバック："+say, "差し戻し", say, Doc{"state": "working", "step": 0, "miss": say, "note": ""})
	case "accept":
		if len(s.Left(id)) > 0 {
			return no("検証が終わっていない条件があります。")
		}
		return with("を受け入れます。", "受け入れ", "", Doc{"state": "done", "doneAt": t, "seen": t, "note": ""})
	}
	return no("この操作はありません。")
}

// Reorder keeps a place for every item; those not named follow the others.
func (s *State) Reorder(ids, moved []string, t int64) Command {
	say, all := "優先順位を変更します。", append([]string{}, ids...)
	for i, id := range ids {
		if slices.Contains(ids[:i], id) {
			return no("優先順位が重複しています。")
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
