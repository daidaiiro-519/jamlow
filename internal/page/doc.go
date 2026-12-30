package page

import (
	"encoding/json"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

func field(d backup.Doc, k string) string { s, _ := d[k].(string); return s }

func object(d backup.Doc, k string) backup.Doc { o, _ := d[k].(map[string]any); return o }

func array(d backup.Doc, k string) []backup.Doc {
	l := []backup.Doc{}
	all, _ := d[k].([]any)
	for _, v := range all {
		if o, is := v.(map[string]any); is {
			l = append(l, o)
		}
	}
	return l
}

func number(d backup.Doc, k string) (int64, bool) {
	switch n := d[k].(type) {
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	// What Claude gives to store comes as this.
	case float64:
		return int64(n), true
	}
	return 0, false
}
