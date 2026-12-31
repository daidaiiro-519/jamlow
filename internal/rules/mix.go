package rules

import (
	"fmt"
	"slices"
	"strings"
)

const changed = "アイテムが、ほかの画面かスレッドで更新されています。"

func (s *State) mix(id string) *Mix {
	for _, m := range s.Mixes {
		if m.ID == id {
			return m
		}
	}
	return nil
}

// merged tells whether duplicates were made one and can still come apart.
func (s *State) merged(m *Mix) bool {
	st := s.Sent[m.Into]
	return m.Kind == "same" && m.State == "mixed" && (st == nil || st.Answer == "") && slices.ContainsFunc(m.IDs, func(id string) bool {
		e := s.find(id)
		return e != nil && e.Merged != nil && e.Merged.Into == m.Into
	})
}

// Mix puts items together that belong together ("mix"), keeps them apart
// ("apart"), or takes that back ("undo"). Nothing is adopted by it.
func (s *State) Mix(id, what string, t int64) Command {
	m := s.mix(id)
	if m == nil {
		return no("この組み合わせは見つかりません。")
	}
	names, into, rest := []string{}, s.find(m.Into), []*Entry{}
	for _, i := range m.IDs {
		names = append(names, "「"+s.title(i)+"」")
		if e := s.find(i); i != m.Into && e != nil {
			rest = append(rest, e)
		}
	}
	all := strings.Join(names, "と")
	press := func(state any) Write { return update("mixes/"+id, Doc{"state": state, "pressed": t}) }
	if what == "undo" {
		return s.unmix(m, all, into, rest, press(nil))
	}
	if !s.Mixable(m) || m.State == "mixed" {
		return no(changed)
	}
	if what == "apart" {
		return Command{Text: all + "は、別々に検討します。", Writes: []Write{press("apart")}}
	}
	if m.Kind == "near" {
		return Command{Text: all + "をまとめて検討します。", Writes: []Write{press("mixed")}}
	}
	if into == nil {
		return no("統合先のアイテムが見つかりません。")
	}
	from, took, writes, say := append([]Origin{}, into.From...), append([]Taken{}, into.Took...), []Write{press("mixed")}, ""
	for _, e := range rest {
		came := []Origin{}
		for _, f := range e.From {
			if !slices.ContainsFunc(from, func(h Origin) bool { return h.Wish == f.Wish }) {
				came = append(came, f)
			}
		}
		from = append(from, came...)
		accept, ok := m.Accept[e.ID]
		if !ok {
			accept = []int{}
			if w := s.Words[e.ID]; w != nil {
				for i := range w.Accept {
					accept = append(accept, i)
				}
			}
		}
		took = append(took, Taken{e.ID, m.Why, accept, came})
		say += "「" + s.title(e.ID) + "」"
		writes = append(writes, s.item(e.ID).decided(update("items/"+e.ID, Doc{"merged": Merged{into.ID, "in", m.Why, t}}))...)
	}
	return Command{Text: say + "を「" + s.title(into.ID) + "」に統合します。", Writes: append(writes, update("items/"+into.ID, Doc{"took": took, "from": from}))}
}

func (s *State) unmix(m *Mix, all string, into *Entry, rest []*Entry, press Write) Command {
	if slices.ContainsFunc(m.IDs, s.stands) {
		return no("採用済みのアイテムが含まれているため、元に戻せません。")
	}
	if m.Kind == "near" {
		if m.State != "mixed" {
			return no("このアイテムは、まとめられていません。")
		}
		return Command{Text: all + "を、別々の採用待ちに戻します。", Writes: []Write{press}}
	}
	writes := []Write{press}
	if into == nil {
		return no("このアイテムは、統合されていません。")
	}
	left, d := *into, Doc{}
	for _, e := range rest {
		if e.Merged == nil || e.Merged.Into != m.Into {
			continue
		}
		writes = append(writes, update("items/"+e.ID, Doc{"merged": nil}))
		for k, v := range without(&left, e.ID) {
			d[k] = v
		}
		left.Took = d["took"].([]Taken)
		if from, ok := d["from"].([]Origin); ok {
			left.From = from
		}
	}
	if len(writes) == 1 {
		return no("このアイテムは、統合されていません。")
	}
	return Command{Text: all + "を、統合する前に戻します。", Writes: append(writes, update("items/"+into.ID, d))}
}

// AdoptMix adopts a plan for each of the items that were put together. If one
// of them cannot be adopted, none is.
func (s *State) AdoptMix(id string, picks map[string]string, folds map[string][]string, t int64) Command {
	m := s.mix(id)
	if m == nil || m.Kind != "near" || m.State != "mixed" || !s.Mixable(m) {
		return no(changed)
	}
	now, say, writes := s, fmt.Sprintf("「%s」の%d件をまとめて採用します。", m.Name, len(m.IDs)), []Write{}
	for _, i := range m.IDs {
		c := now.Adopt(i, picks[i], "", nil, folds[i], t)
		if c.Refused != "" {
			return c
		}
		say += "\n" + c.Text
		writes = append(writes, c.Writes...)
		next, err := now.after(c.Writes)
		if err != nil {
			return no(changed)
		}
		now = next
	}
	return Command{Text: say, Writes: writes}
}
