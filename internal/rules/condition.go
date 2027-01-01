package rules

import (
	"slices"
	"strconv"
	"strings"
)

// Condition is one that has to hold before an item can be accepted. Its ID
// stays the same as long as its words do, so that a result never stands for
// other words than those it was checked against.
type Condition struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name"`
	Given string `json:"given,omitempty"`
	Do    string `json:"do,omitempty"`
	See   string `json:"see,omitempty"`
}

// says tells whether both ask for the same.
func (c Condition) says(o Condition) bool {
	return c.Name == o.Name && c.Given == o.Given && c.Do == o.Do && c.See == o.See
}

// key names the condition at a place of a plan. One stored before conditions had
// an ID is named after its place.
func (c Condition) key(at int) string {
	if c.ID != "" {
		return c.ID
	}
	return "c" + strconv.Itoa(at+1)
}

// Place is where a condition is written: the item whose plan has it, and its
// place there. An item that took in others has conditions in several plans.
type Place struct {
	Item string `json:"item"`
	At   int    `json:"at"`
}

// placed is a condition of an item, with the name that results refer to it by.
type placed struct {
	Condition
	Place
	ref string
}

// conditions are those of the item and after them those it took in, with what
// these had taken in themselves.
func (s *State) conditions(id string) []placed {
	return s.gathered(id, nil, map[string]bool{})
}

// gathered are the conditions of an item; only names the places that count, nil all.
func (s *State) gathered(id string, only []int, seen map[string]bool) (l []placed) {
	if seen[id] {
		return nil
	}
	seen[id] = true
	if w := s.Words[id]; w != nil {
		for n, c := range w.Accept {
			if only == nil || slices.Contains(only, n) {
				l = append(l, placed{c, Place{id, n}, id + "/" + c.key(n)})
			}
		}
	}
	if e := s.find(id); e != nil {
		for _, t := range e.Took {
			l = append(l, s.gathered(t.ID, append([]int{}, t.Accept...), seen)...)
		}
	}
	return l
}

// Refs are the names of the conditions of an item, in their order.
func (s *State) Refs(id string) []string {
	l := []string{}
	for _, c := range s.conditions(id) {
		l = append(l, c.ref)
	}
	return l
}

// Named gives the conditions of a plan their IDs: one with the same words keeps
// its own, any other gets one that nothing has had before.
func (s *State) Named(id string, now []Condition) []string {
	was, last := []Condition{}, 0
	if w := s.Words[id]; w != nil {
		was = w.Accept
	}
	seen := func(key string) {
		if n, err := strconv.Atoi(strings.TrimPrefix(key, "c")); err == nil {
			last = max(last, n)
		}
	}
	for n, c := range was {
		seen(c.key(n))
	}
	for _, all := range s.Runs {
		for _, r := range all.List {
			if of, key, is := strings.Cut(r.Of, "/"); is && of == id {
				seen(key)
			}
		}
	}
	l, used := []string{}, map[int]bool{}
	for _, c := range now {
		n := -1
		for i, o := range was {
			if !used[i] && o.says(c) {
				n = i
				break
			}
		}
		if n >= 0 {
			used[n] = true
			l = append(l, was[n].key(n))
			continue
		}
		last++
		l = append(l, "c"+strconv.Itoa(last))
	}
	return l
}

// Conditions are all conditions of an item, in the order that results count them.
func (s *State) Conditions(id string) (l []Condition) {
	for _, c := range s.conditions(id) {
		l = append(l, c.Condition)
	}
	return l
}
