package rules

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// The rules read only a part of a document. A field they read that no document
// can have would be read as empty, without anybody noticing.
func TestTheRulesReadOnlyWhatADocumentCanHave(t *testing.T) {
	raw, err := os.ReadFile("../format/format.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	// The id is the document's name, not a field of it. The plans built into the page know more than a stored one.
	also := map[string]string{"plan": "live undo", "choice": "was"}
	for name, v := range map[string]any{"item": Entry{}, "plan": Words{}, "choice": Plan{}, "answer": Status{}, "past": Past{}, "wish": Wish{}, "source": Origin{}, "over": Over{}, "taken": Taken{}, "mix": Mix{}, "run": Run{}} {
		typ := reflect.TypeOf(v)
		for i := range typ.NumField() {
			f, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			if f == "" || f == "-" || f == "id" && name != "taken" || strings.Contains(" "+also[name]+" ", " "+f+" ") {
				continue
			}
			if _, there := schema.Defs[name].Properties[f]; !there {
				t.Errorf("%s has no %q", name, f)
			}
		}
	}
}
