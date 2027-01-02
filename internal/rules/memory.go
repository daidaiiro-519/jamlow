package rules

import "slices"

// recalled is how many memories one of the six keeps in mind.
const recalled = 3

// Memory is what one of the six said before. Nothing is stored for it: it is
// read from the look back and from what was said during the works.
type Memory struct {
	Say  string `json:"say"`
	Kind string `json:"kind"`
}

// Memories are the last of one of the six: first its word in the look back,
// then what it said of the works, good or bad, the newest first. What belongs to
// an item that was merged into another one, and what was taken back, is left out.
func (s *State) Memories(who string) (l []Memory) {
	add := func(m Memory) {
		if len(l) < recalled && !slices.ContainsFunc(l, func(o Memory) bool { return o.Say == m.Say }) {
			l = append(l, m)
		}
	}
	if s.Playback != nil {
		for _, x := range s.Playback.Say {
			if x.Who == who {
				add(Memory{x.Say, x.Kind})
			}
		}
	}
	lines := []Line{}
	for _, e := range s.Entries {
		if e.Merged != nil {
			continue
		}
		for _, x := range e.Heard() {
			if x.Who == who && (x.Kind == "good" || x.Kind == "bad") {
				lines = append(lines, x)
			}
		}
	}
	slices.SortStableFunc(lines, func(a, b Line) int { return int(b.At/1000 - a.At/1000) })
	for _, x := range lines {
		add(Memory{x.Say, x.Kind})
	}
	return l
}
