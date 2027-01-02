package rules

import (
	"reflect"
	"slices"
	"strings"
)

// What Claude writes by itself is judged here by what always holds, before it
// is stored. What the person decided changes only by a press: where they ask
// for it in the conversation, Claude runs that press for them.

// moves are the changes of the status that Claude makes by itself. Every other
// one is a decision of the person.
var moves = map[[2]string]bool{{"working", "check"}: true, {"check", "working"}: true, {"redo", "open"}: true, {"stopped", "working"}: true, {"working", "stopped"}: true, {"stopped", "check"}: true}

// only says which press is needed for what.
func only(what, press string) string {
	return what + "は、人の操作（press の " + press + "）だけで変更できます。"
}

// Broken tells what a write of Claude's own would break: next is the data as it
// would stand after it, changed names the documents that are written or deleted.
func (s *State) Broken(next *State, changed []string) (bad []string) {
	terms := false
	for _, path := range changed {
		kind, id, _ := strings.Cut(path, "/")
		say := func(why string) {
			if why != "" {
				bad = append(bad, path+"："+why)
			}
		}
		switch kind {
		case "wishes":
			say(s.reworded(next, id))
			say(s.misjudged(next, id))
		case "goals":
			if a := next.aim(id); a != nil {
				say(a.tampered(s.Goals[id]))
			} else if str(s.Goals[id], "text") != "" {
				say(only("採用したゴール", "goal"))
			}
		case "doing":
			if w := next.Doing[id]; w != nil {
				if w.Step < 0 || w.Step >= len(w.Steps) {
					say("今の段階（step）が、段階（steps）の数を超えています。")
				}
				say(s.unfit(next, id, w))
			} else if i := next.item(id); i.entry != nil && s.Doing[id] != nil && i.Stage() == Making && i.state() == "working" && !i.held {
				say("作業は削除できません。" + impossible(Making, "") + "検証が終わったら、work の finish で受け入れを依頼してください。")
			}
		case "answers":
			say(s.redecided(next, id))
		case "items":
			say(s.regrouped(next, id))
			terms = true
		case "plans":
			terms = true
		case "mixes":
			was, now := s.mix(id), next.mix(id)
			if state := func(m *Mix) string {
				if m == nil {
					return ""
				}
				return m.State
			}; state(was) != state(now) {
				say(only("まとめるか、別々に検討するかの判断", "mix"))
			}
		case "product":
			say(s.overruled(next, id))
		}
	}
	// The conditions of an item can stand in the plans of those it took in.
	if terms {
		bad = append(bad, s.loosened(next)...)
		bad = append(bad, slices.DeleteFunc(next.clashing(), func(l string) bool { return slices.Contains(s.clashing(), l) })...)
	}
	return bad
}

// unfit tells why a work cannot stand as it is written down.
func (s *State) unfit(next *State, id string, w *Work) string {
	if w.Wait != nil {
		if why := w.Wait.wrong(); why != "" {
			return why
		}
		for _, x := range w.Wait.After {
			if x == id || next.find(x) == nil {
				return "待つアイテム「" + x + "」が正しくありません。"
			}
			if next.waitsFor(x, id, nil) {
				return "「" + next.title(x) + "」が、このアイテムの完了を待っています。お互いに待つと、どちらも進みません。"
			}
		}
		if i := next.item(id); w.Wait.Begin {
			if i.entry == nil || i.state() != "working" {
				return "開始を待つことは、採用した後の「" + stages[Making] + "」の段階だけで保存できます。"
			}
			if was := s.item(id); was.begun() && was.state() == "working" {
				return "開始した作業を、開始の前に戻すことはできません。"
			}
			return i.workable(w.Steps)
		}
	}
	return next.workable(id, w.Steps)
}

// waitsFor tells whether an item goes on only after another one is finished, on whatever way.
func (s *State) waitsFor(id, other string, seen []string) bool {
	if id == other {
		return true
	}
	if slices.Contains(seen, id) {
		return false
	}
	// It is not accepted before those whose result it uses either.
	on, i := s.before(id), s.item(id)
	if w := i.going(); w != nil && w.Wait != nil {
		on = append(on, w.Wait.After...)
	}
	return slices.ContainsFunc(on, func(x string) bool { return s.waitsFor(x, other, append(seen, id)) })
}

func (s *State) wish(id string) *Wish {
	for _, w := range s.Wishes {
		if w.ID == id {
			return w
		}
	}
	return nil
}

// reworded tells whether the words of the person would change.
func (s *State) reworded(next *State, id string) string {
	was, now := s.wish(id), next.wish(id)
	switch {
	case was == nil || was.Said == "":
		return ""
	case now == nil || now.Said != was.Said || now.At != was.At:
		return "要望の原文と日時は、変更も削除もできません。内容の追加や変更は、新しい要望として保存してください。"
	case now.Off != was.Off:
		return only("要望の取り消し", "takeBack")
	}
	return ""
}

// redecided tells whether a write changes an adoption, or a status that is the
// person's to change.
func (s *State) redecided(next *State, id string) string {
	was, now := s.Sent[id], next.Sent[id]
	switch {
	case now == nil && was == nil:
		return ""
	case was == nil || now == nil || was.Answer != now.Answer:
		return "採用は、人の操作（press の adopt）だけで保存できます。"
	case was.At != now.At || was.By != now.By || was.Since != now.Since || !slices.Equal(was.Accept, now.Accept) || text(was.Reason) != text(now.Reason) || !slices.EqualFunc(was.Log, now.Log, func(a, b Past) bool { return a.At == b.At && a.Said == b.Said && text(a.Reason) == text(b.Reason) }):
		return "採用の記録（answer、at、since、accept、by、reason、log）は、人の操作（press の adopt か step）だけで変更できます。"
	case was.State == now.State:
		return ""
	case !moves[[2]string{was.State, now.State}]:
		return "「" + was.State + "」から「" + now.State + "」への変更は、人の操作（press）だけで保存できます。"
	case now.State == "check":
		if why := next.item(id).unproven(); why != "" {
			return why + "未検証が残っているため、受け入れを依頼できません。"
		}
	}
	return ""
}

// regrouped tells whether an item would be withdrawn, or merged otherwise than
// the person decided.
func (s *State) regrouped(next *State, id string) string {
	was, now := s.find(id), next.find(id)
	if was == nil {
		was = &Entry{}
	}
	if now == nil {
		if was.ID == "" {
			return ""
		}
		return only("アイテムの取り下げ", "keep。id と、理由の text")
	}
	if !reflect.DeepEqual(was.Merged, now.Merged) || !slices.EqualFunc(was.Took, now.Took, func(a, b Taken) bool {
		return a.ID == b.ID && slices.Equal(a.Accept, b.Accept)
	}) {
		return only("統合、取り下げと、元に戻すこと（merged、took）", "mix、keep、restore")
	}
	return ""
}

// overruled tells what a write to the product's own documents would decide for
// the person.
func (s *State) overruled(next *State, id string) string {
	switch id {
	case "principles":
		now := []Principle{}
		if next.Principles != nil {
			now = next.Principles.List
		}
		if s.Principles == nil {
			return ""
		}
		for _, p := range s.Principles.List {
			if p.Open() {
				continue
			}
			n := slices.IndexFunc(now, func(o Principle) bool { return o.ID == p.ID })
			if n < 0 || now[n].Added != p.Added || now[n].Off != p.Off || now[n].Into != p.Into || now[n].Name != p.Name || now[n].Text != p.Text || now[n].Aim != p.Aim || now[n].First != p.First || now[n].Never != p.Never {
				return p.ID + "：" + only("判断済みの原則", "principle。使用をやめるときは what に end") + "内容を変えるときは、with に今の原則を書いた追加案を保存してください。"
			}
		}
	case "playback":
		if was := s.Playback.trial(); was != nil {
			if now := next.Playback.trial(); now == nil || now.ID != was.ID || now.Say != was.Say || now.Who != was.Who {
				return only("引き継いだ「次に変えること」", "playback")
			}
		}
	case "security":
		was, now := Security{}, Security{}
		if s.Security != nil {
			was = *s.Security
		}
		if next.Security != nil {
			now = *next.Security
		}
		if was.Asked != now.Asked {
			return only("毎日の検査の開始", "guard")
		}
		for _, v := range now.List {
			n := slices.IndexFunc(was.List, func(o Vulnerable) bool { return o.Name == v.Name })
			if v.Merge > 0 && (n < 0 || was.List[n].Merge != v.Merge || was.List[n].URL != v.URL) {
				return v.Name + "：" + only("修正のマージの承認", "mend")
			}
		}
	}
	return ""
}

// loosened tells where the conditions of an adopted item, or the plan that was
// adopted, would be other ones than the person decided on. More conditions are
// no harm while the item is being made: they have to be checked like the others.
func (s *State) loosened(next *State) (bad []string) {
	const again = "採用した後の条件の削除と変更は、人の操作だけで行えます。人に頼まれたときは、press の step（reopen）で採用前に戻し、条件を変えてから、press の adopt で採用し直してください。条件の追加は、そのまま保存できます。"
	for _, e := range s.Entries {
		ended := e.Merged != nil || s.state(e.ID) == "void"
		if !ended && !s.stands(e.ID) {
			continue
		}
		at, was, now := "plans/"+e.ID+"：", s.conditions(e.ID), next.conditions(e.ID)
		if !ended {
			p, n := s.plan(e.ID, s.Sent[e.ID].Answer), next.plan(e.ID, s.Sent[e.ID].Answer)
			if p != nil && (n == nil || n.Said != p.Said) {
				bad = append(bad, at+"採用した案「"+p.Name+"」の名前と内容（said）は変更できません。変えるときは、press の step（redo）で、新しい案として依頼を保存してください。")
			}
		}
		lost := ""
		for _, c := range was {
			if !slices.ContainsFunc(now, func(o placed) bool { return o.ref == c.ref && o.says(c.Condition) }) {
				lost += "「" + c.Name + "」"
			}
		}
		switch {
		case lost != "" && ended:
			bad = append(bad, at+lost+"：終了したアイテムの条件は、変更も削除もできません。")
		case lost != "":
			bad = append(bad, at+lost+"："+again)
		case len(now) > len(was) && (ended || s.state(e.ID) == "done"):
			bad = append(bad, at+"終了したアイテムには、条件を追加できません。新しいアイテムとして追加してください。")
		}
	}
	return bad
}

// Unsound names what does not hold in the data as it is. A write that went past
// this check, straight to the database, is found here at the next look.
func (s *State) Unsound() []string {
	bad := s.clashing()
	for _, e := range s.Entries {
		if s.state(e.ID) != "check" || e.Merged != nil {
			continue
		}
		i := s.item(e.ID)
		// Where what it uses has changed since, its situation tells that it has
		// to be verified again. Here counts only whether it was verified at all.
		i.redo, i.open, i.late, i.fixed = make([]int64, len(i.conditions)), nil, nil, 0
		if why := i.unproven(); why != "" {
			bad = append(bad, e.ID+"：「受け入れ」の段階ですが、"+why+"最後の採用か差し戻しの後に確かめた結果だけを数えます。work の begin で検証を始め、確かめ直してください。")
		}
	}
	return bad
}

// clashing names the adoptions that cannot both count.
func (s *State) clashing() (bad []string) {
	for _, e := range s.Entries {
		if e.Merged != nil || !s.stands(e.ID) {
			continue
		}
		for _, x := range s.Clash(e.ID, s.Sent[e.ID].Answer) {
			if e.ID < x {
				bad = append(bad, e.ID+"、"+x+"：矛盾する2つの採用「"+s.title(e.ID)+"」と「"+s.title(x)+"」が、両方とも有効です。どちらを残すかを人に確認し、もう一方を press の step（reopen）で採用前に戻してください。")
			}
		}
	}
	return bad
}
