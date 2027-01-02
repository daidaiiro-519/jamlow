package page

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// After five items about the product Tune's document comes with the next work,
// whatever it is about, and before that it does not.
func TestTuneComesWhereItIsTimeToLookBack(t *testing.T) {
	page := `{"id":"page","version":1,"data":{"version":"0.1.0","at":1}}`
	for n, want := range map[int][]string{4: {"dig"}, 5: {"tune", "dig"}} {
		d := spentBy(n, page, "")
		d["items"] += one("P-90", "次の機能", "")
		r, err := with(t, d, "").Work(rules.Operation{Do: "begin", ID: "P-90"}, nil, t0+9)
		if err != nil || r.Refused != "" || !slices.Equal(r.Roles, want) {
			t.Errorf("%d: %v %v %s", n, r.Roles, err, r.Refused)
		}
	}
}

// Whoever takes a stage gets what it said itself, and only that.
func TestWhoeverTakesAStageGetsItsMemories(t *testing.T) {
	d := spentBy(1, "", "")
	d["items"] += one("P-90", "次の機能", fmt.Sprintf(`,"lines":[{"who":"dig","say":"探すのに3分","kind":"bad","data":{"kind":"adopt","id":"P-10"},"at":%d},{"who":"live","say":"迷わない","kind":"good","data":{"kind":"adopt","id":"P-10"},"at":%d}]`, t0, t0+1))
	r, err := with(t, d, "").Work(rules.Operation{Do: "begin", ID: "P-90"}, nil, t0+9)
	if err != nil || r.Refused != "" || len(r.Memories) != 1 || len(r.Memories["dig"]) != 1 || r.Memories["dig"][0].Say != "探すのに3分" {
		t.Errorf("%v %v %s", r.Memories, err, r.Refused)
	}
}

// What is said in the look back of this very begin is remembered in it.
func TestTheLookBackOfTheDayIsRememberedAtOnce(t *testing.T) {
	d := spentBy(1, "", "")
	d["items"] += one("P-90", "次の機能", "")
	on, l := []rules.Ref{{Kind: "adopt", ID: "P-10"}}, []rules.Said{}
	for _, m := range []string{"dig", "jam", "mix", "flow", "live", "tune"} {
		l = append(l, rules.Said{Who: m, Kind: "good", Say: m + "の今日の感想", Data: on})
	}
	r, err := with(t, d, "").Work(rules.Operation{Do: "begin", ID: "P-90", Playback: &rules.Replay{Say: l, Next: &rules.Change{Who: "flow", Say: "1回で決める", Measure: "tokens"}}}, nil, t0+86400000)
	if err != nil || r.Refused != "" || len(r.Memories["dig"]) == 0 || r.Memories["dig"][0].Say != "digの今日の感想" {
		t.Errorf("%v %v %s", r.Memories, err, r.Refused)
	}
}

// The six are told once, in members.json: their documents, the questions for a
// plan and the way they talk are made from it. Whoever changes it there and
// makes the documents again changes all of them.
func TestTheDocumentsTellTheSixFromTheirOneDefinition(t *testing.T) {
	var six []map[string]string
	b, err := os.ReadFile("../format/members.json")
	if err != nil || json.Unmarshal(b, &six) != nil || len(six) != 6 {
		t.Fatal(err, len(six))
	}
	read := func(name string) string {
		b, err := os.ReadFile("../../plugins/jamlow/skills/jamlow/details/" + map[bool]string{true: "data/", false: "members/"}[name == "page"] + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, m := range six {
		for name, want := range map[string][]string{m["id"]: {m["job"], m["loves"], m["keeps"], m["asks"], m["thinks"], m["weak"], m["helps"]}, "jam": {m["asks"], m["thinks"]}, "page": {m["part"], m["is"], m["loves"], m["example"]}} {
			for _, w := range want {
				if w == "" || !strings.Contains(read(name), w) {
					t.Errorf("%s.md does not say %q of %s", name, w, m["id"])
				}
			}
		}
	}
}
