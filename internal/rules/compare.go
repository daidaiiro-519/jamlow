package rules

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// Every item made since then is compared with every unfinished one before a
// plan of it can be adopted. Claude compares and keeps the marks of both in
// the item; here it is only looked whether that was done.
var since = time.Date(2026, 12, 27, 0, 30, 0, 0, time.UTC).UnixMilli()

// Mark stands for what an item is about: its name, its trouble and the names of
// its conditions. An old comparison stops counting once one of them changes.
func (s *State) Mark(id string) string {
	var title, trouble *string
	if e := s.find(id); e != nil {
		title, trouble = e.Title, e.Trouble
	}
	w := s.Words[id]
	if w != nil && w.Ask != nil {
		title = w.Ask
	}
	if w != nil && w.Trouble != nil {
		trouble = w.Trouble
	}
	parts := []string{text(title), text(trouble)}
	if w != nil {
		for _, a := range w.Accept {
			parts = append(parts, a.Name)
		}
	}
	h := uint32(0x811c9dc5)
	for _, c := range strings.Join(parts, "|") {
		h = (h ^ uint32(c)) * 0x01000193
	}
	return strconv.FormatUint(uint64(h), 36)
}

func text(t *string) string {
	if t == nil {
		return ""
	}
	return *t
}

func made(e *Entry) int64 {
	if e.MadeAt != nil {
		return *e.MadeAt
	}
	return e.At
}

// Uncompared are the unfinished items this one has not been compared with.
func (s *State) Uncompared(id string) []string {
	if me := s.find(id); me == nil || made(me) < since {
		return []string{}
	}
	return s.unread(id)
}

// Unread are the pairs of unfinished items that nobody has compared, whenever
// they were made, by the newer one. The check of the stored data asks for all.
func (s *State) Unread() map[string][]string {
	pairs := map[string][]string{}
	for _, e := range s.Entries {
		if l := s.unread(e.ID); s.unfinished(e) && len(l) > 0 {
			pairs[e.ID] = l
		}
	}
	return pairs
}

func (s *State) unfinished(e *Entry) bool {
	st := s.state(e.ID)
	return e.Merged == nil && st != "done" && st != "void"
}

func (s *State) unread(id string) []string {
	list, me, mine := []string{}, s.find(id), s.Mark(id)
	for _, o := range s.Entries {
		if o.ID == id || !s.unfinished(o) {
			continue
		}
		earlier := made(o) < made(me) || made(o) == made(me) && o.ID < id
		if earlier && me.Compared[o.ID] != mine+"-"+s.Mark(o.ID) {
			list = append(list, o.ID)
		}
	}
	return list
}

// Mixable tells whether these items can still be decided together: none is
// adopted or ended, and each is about the same as when they were found.
func (s *State) Mixable(m *Mix) bool {
	return len(m.IDs) > 1 && !slices.ContainsFunc(m.IDs, func(id string) bool {
		e, st := s.find(id), s.Sent[id]
		return e == nil || e.Merged != nil || s.Words[id] == nil || st != nil && st.Answer != "" && st.State != "open" ||
			len(s.Uncompared(id)) > 0 || m.Marks[id] != s.Mark(id)
	})
}

// Matches tells whether what came out of a check is what was expected.
func (r Run) Matches() bool { return lines(r.Want) == lines(r.Got) }

func lines(t string) string {
	kept := []string{}
	for l := range strings.SplitSeq(t, "\n") {
		if l = trim(l); l != "" {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}
