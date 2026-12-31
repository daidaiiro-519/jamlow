package page

import (
	"slices"
	"strings"
	"testing"
)

// An accepted item of the product that stands in no scene is named, until it is
// placed or the product is not to be shown at all.
func TestAcceptedItemsWithoutAScene(t *testing.T) {
	second := strings.NewReplacer("P-90", "P-91", "検索", "貸出").Replace
	of := func(product string) []string {
		return read(t, map[string]string{
			"items":   item + "\n" + second(item) + "\n" + strings.NewReplacer("P-90", "P-92", "検索", "返却").Replace(item) + "\n" + strings.NewReplacer("P-90", "P-93", "検索", "手順", `"product"`, `"harness"`).Replace(item),
			"plans":   plan + "\n" + second(plan) + "\n" + strings.ReplaceAll(plan, "P-90", "P-93"),
			"answers": `{"id":"P-90","version":1,"data":{"answer":"一覧","at":1,"state":"done","doneAt":2}}` + "\n" + `{"id":"P-91","version":1,"data":{"answer":"一覧","at":1,"state":"done","doneAt":2}}` + "\n" + `{"id":"P-93","version":1,"data":{"answer":"一覧","at":1,"state":"done","doneAt":2}}`,
			"product": product,
		}).Listed().Unplaced
	}
	for name, c := range map[string]struct {
		product string
		want    []string
	}{
		"no scenes yet": {"", []string{"P-90", "P-91"}},
		"one is placed": {`{"id":"scenes","version":1,"data":{"list":[{"name":"探す","art":7,"items":["P-90"]}]}}`, []string{"P-91"}},
		"not shown":     {`{"id":"scenes","version":1,"data":{"list":[]}}`, nil},
	} {
		if got := of(c.product); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v", name, got)
		}
	}
}
