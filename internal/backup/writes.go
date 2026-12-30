package backup

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// Op is a write to the database. It is only made here; Claude sends it with the tools
// for the page.
type Op struct {
	Op        string `json:"op"`
	Path      string `json:"path"`
	Data      Doc    `json:"data,omitempty"`
	IfVersion any    `json:"ifVersion,omitempty"`
}

// Behind makes the writes that bring a database level with the backup. It never
// deletes: a field or document that only the database has is named in only.
// When a person last looked ("seen") is theirs and stays.
func Behind(dir string, live map[string][]Row) (ops []Op, only []string, err error) {
	for _, c := range slices.Sorted(maps.Keys(live)) {
		kept, err := collection(filepath.Join(dir, c))
		if err != nil {
			return nil, nil, err
		}
		rows := map[string]Row{}
		for _, r := range live[c] {
			rows[r.ID] = r
			if kept[r.ID] == nil {
				only = append(only, c+"/"+r.ID)
			}
		}
		for _, id := range sorted(kept) {
			path, r := c+"/"+id, rows[id]
			if r.Data == nil {
				ops = append(ops, Op{Op: "set", Path: path, Data: kept[id]})
				continue
			}
			changed := Doc{}
			for k, v := range kept[id] {
				if k != "seen" && !reflect.DeepEqual(v, r.Data[k]) {
					changed[k] = v
				}
			}
			for _, k := range slices.Sorted(maps.Keys(r.Data)) {
				if _, is := kept[id][k]; !is && k != "seen" {
					only = append(only, path+" "+k)
				}
			}
			if len(changed) > 0 {
				ops = append(ops, Op{"merge", path, changed, r.Version})
			}
		}
	}
	return ops, only, nil
}

// Digest turns the conversation about an accepted item into one summary. The
// messages in full go to conversations/ITEM.json beside the backup, which has
// to be pushed before the writes are sent.
func Digest(home, item, title, dump, summary string) ([]Op, error) {
	rows, err := Rows(dump)
	if err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(r Row) bool { return str(r.Data, "about") != title || r.Data["count"] != nil })
	if len(rows) == 0 {
		return nil, errors.New("no conversation")
	}
	at := func(r Row) int64 { n, _ := r.Data["at"].(json.Number); i, _ := n.Int64(); return i }
	slices.SortStableFunc(rows, func(a, b Row) int { return cmp.Compare(at(a), at(b)) })
	words, err := os.ReadFile(summary)
	if err != nil {
		return nil, err
	}
	file, kept := filepath.Join(home, "conversations", item+".json"), Doc{}
	if b, err := os.ReadFile(file); err == nil {
		if err := decode(b, &kept); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	gone := []Op{}
	for _, r := range rows {
		if str(r.Data, "reply") == "" {
			return nil, errors.New("a message has no reply yet")
		}
		kept[r.ID] = r.Data
		gone = append(gone, Op{Op: "delete", Path: "talk/" + r.ID, IfVersion: r.Version})
	}
	if err := Write(home, "conversations", item, kept); err != nil {
		return nil, err
	}
	last := rows[len(rows)-1].Data
	or := func(k string) any {
		if v, is := last[k]; is {
			return v
		}
		return last["at"]
	}
	return append([]Op{{Op: "set", Path: "talk/s" + item, Data: Doc{"said": "会話の要約", "about": title, "at": last["at"],
		"reply": strings.TrimSpace(string(words)), "replyAt": or("replyAt"), "shown": or("shown"), "count": len(kept)}}}, gone...), nil
}
