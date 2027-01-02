package page

import (
	"fmt"
	"slices"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/format"
)

// sample is how many documents tell the kind of a file at most.
const sample = 20

// Named gives every file that came without a collection the one its documents
// have the form of. What can't be told for sure is refused: a wrong guess would
// put documents where they do not belong.
func Named(files []File) ([]File, error) {
	l := slices.Clone(files)
	for i, f := range l {
		if f.Collection != "" {
			continue
		}
		if f.Path == "" {
			return nil, fmt.Errorf("場所が空の files には、collection にデータの種類を指定してください")
		}
		rows, err := backup.Rows(f.Path)
		if err != nil {
			return nil, err
		}
		kinds, err := kinds(rows)
		if err != nil {
			return nil, err
		}
		switch {
		case len(rows) == 0:
			return nil, fmt.Errorf("データがないファイルは、種類を判断できません。collection に種類を指定し、path を空にしてください: %s", f.Path)
		case len(kinds) != 1:
			return nil, fmt.Errorf("データの種類を1つに判断できません（候補：%s）。collection に種類を指定してください: %s", strings.Join(kinds, "、"), f.Path)
		}
		l[i].Collection = kinds[0]
	}
	return l, nil
}

// kinds are the collections that these documents can belong to. One that has the
// form of none, because something in it is wrong, tells nothing.
func kinds(rows []backup.Row) ([]string, error) {
	left := format.Collections()
	for _, r := range rows[:min(len(rows), sample)] {
		fit := []string{}
		for _, c := range left {
			bad, err := format.Unreadable(c, r.ID, r.Data)
			if err != nil {
				return nil, err
			}
			if len(bad) == 0 {
				fit = append(fit, c)
			}
		}
		if len(fit) > 0 {
			left = fit
		}
		if len(left) == 1 {
			break
		}
	}
	return left, nil
}
