package backup

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Compare marks these items as compared with every other unfinished one, and
// keeps the marks in the backup. It answers with the pairs still to be read,
// with what they say. Claude reads them first: do they overlap, and does
// adopting one change the plan of the other?
func Compare(dir string, read []string) ([]string, error) {
	d, err := Load(dir)
	if err != nil {
		return nil, err
	}
	for _, id := range read {
		if d["items"][id] == nil {
			return nil, fmt.Errorf("%s: no such item", id)
		}
	}
	s, err := d.State()
	if err != nil {
		return nil, err
	}
	left := []string{}
	unread := s.Unread()
	for _, b := range slices.Sorted(maps.Keys(unread)) {
		e, marked := d["items"][b], false
		for _, a := range unread[b] {
			if !slices.Contains(read, a) && !slices.Contains(read, b) {
				left = append(left, b+" × "+a+"\n   "+d.words(b)+"\n   "+d.words(a))
				continue
			}
			if sub(e, "compared") == nil {
				e["compared"] = Doc{}
			}
			sub(e, "compared")[a] = s.Mark(b) + "-" + s.Mark(a)
			marked = true
		}
		if marked {
			if err := Write(dir, "items", b, e); err != nil {
				return nil, err
			}
		}
	}
	return left, nil
}

func (d Data) words(id string) string {
	names := []string{}
	for _, a := range docs(d["plans"][id], "accept") {
		names = append(names, str(a, "name"))
	}
	return strings.Join([]string{id + " " + str(d["items"][id], "title"), str(d["items"][id], "trouble"), strings.Join(names, " ・ ")}, " ／ ")
}

// Mix is what Claude writes when items are better decided together ("near") or
// are one and the same ("same", where Into stays).
type Mix struct {
	Kind, Name, Shared, Why, Into string
	IDs                           []string
}

// Put keeps a mix in the backup, over an earlier one of the same items. What
// the person pressed stays.
func (m Mix) Put(dir string, at time.Time) (string, error) {
	if m.Kind != "near" && m.Kind != "same" || len(m.IDs) < 2 || (m.Kind == "same") != slices.Contains(m.IDs, m.Into) {
		return "", errors.New("a mix is near A,B … or same A,B … INTO, where INTO is one of them")
	}
	d, err := Load(dir)
	if err != nil {
		return "", err
	}
	s, err := d.State()
	if err != nil {
		return "", err
	}
	ids, last, key := slices.Sorted(slices.Values(m.IDs)), 0, ""
	for k, o := range d["mixes"] {
		if n, err := strconv.Atoi(strings.TrimPrefix(k, "M-")); err == nil {
			last = max(last, n)
		}
		if slices.Equal(slices.Sorted(slices.Values(texts(o, "ids"))), ids) {
			key = k
		}
	}
	if key == "" {
		key = fmt.Sprintf("M-%02d", last+1)
	}
	doc, marks := Doc{}, Doc{}
	for _, k := range []string{"state", "pressed", "seen"} {
		if v, is := d["mixes"][key][k]; is {
			doc[k] = v
		}
	}
	for _, id := range m.IDs {
		if d["items"][id] == nil {
			return "", fmt.Errorf("%s: no such item", id)
		}
		marks[id] = s.Mark(id)
	}
	maps.Copy(doc, Doc{"ids": m.IDs, "kind": m.Kind, "name": m.Name, "shared": m.Shared, "why": m.Why, "marks": marks,
		"at": json.Number(strconv.FormatInt(at.UnixMilli(), 10))})
	if m.Kind == "same" {
		doc["into"] = m.Into
	}
	return key, Write(dir, "mixes", key, doc)
}
