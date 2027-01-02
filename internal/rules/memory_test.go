package rules

import (
	"slices"
	"testing"
)

func says(l []Memory) (out []string) {
	for _, m := range l {
		out = append(out, m.Say)
	}
	return out
}

func TestEachRemembersWhatItSaidItself(t *testing.T) {
	s, on := library(), &Ref{Kind: OfAdopt, ID: "P-08"}
	if l := s.Memories("live"); len(l) != 0 {
		t.Errorf("made up: %v", l)
	}
	// Before the first look back: what went well or wrong during the works, the newest first.
	s.find("P-08").Lines = Conversation{
		{Who: "live", Say: "古い失敗", Kind: "bad", Data: on, At: 1000}, {Who: "live", Say: "気づいただけ", Kind: "see", Data: on, At: 2000},
		{Who: "flow", Say: "直した", At: 3000}, {Who: "live", Say: "動いた", Kind: "good", Data: on, At: 4000}, {Who: "live", Say: "また動いた", Kind: "good", Data: on, At: 5000},
	}
	s.find("P-09").Lines, s.find("P-09").Merged = Conversation{{Who: "live", Say: "まとめた物", Kind: "good", Data: on, At: 9000}}, &Merged{}
	if l := says(s.Memories("live")); !slices.Equal(l, []string{"また動いた", "動いた", "古い失敗"}) {
		t.Errorf("%v", l)
	}
	if l := s.Memories("flow"); len(l) != 0 {
		t.Errorf("an answer is no memory: %v", l)
	}
	// Its word in the look back comes first, and there are three at most.
	s.Playback = &Playback{Say: []Said{{Who: "live", Kind: "good", Say: "見逃さなかった"}, {Who: "flow", Kind: "good", Say: "速かった"}}, Next: &Next{Who: "live", Say: "取り消した内容", Off: 9}}
	if l := says(s.Memories("live")); !slices.Equal(l, []string{"見逃さなかった", "また動いた", "動いた"}) {
		t.Errorf("%v", l)
	}
	if f := s.Facts(1); len(f.Memories["live"]) != 3 || len(f.Memories["flow"]) != 1 || f.Memories["jam"] != nil {
		t.Errorf("%v", f.Memories)
	}
}
