// Package backup keeps the documents of a Jamlow page as files, one per
// document, and checks them: their form, the references between them, and the
// rules they have to follow. It never reaches the database itself.
package backup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// Doc is one document. Numbers stay as they were written.
type Doc = map[string]any

// Data is every document by collection and id.
type Data map[string]map[string]Doc

// Row is a document as the database lists it.
type Row struct {
	ID      string `json:"id"`
	Data    Doc    `json:"data"`
	Version any    `json:"version,omitempty"`
}

func decode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return d.Decode(v)
}

// Encode writes a document the way it is kept: sorted, a field on each line.
func Encode(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	err := e.Encode(v)
	return b.Bytes(), err
}

// Load reads the files of a backup.
func Load(dir string) (Data, error) {
	all, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	d := Data{}
	for _, c := range all {
		if c.IsDir() {
			if d[c.Name()], err = collection(filepath.Join(dir, c.Name())); err != nil {
				return nil, err
			}
		}
	}
	return d, nil
}

func collection(dir string) (map[string]Doc, error) {
	docs := map[string]Doc{}
	files, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return docs, nil
	}
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		id, is := strings.CutSuffix(f.Name(), ".json")
		if !is {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}
		var doc Doc
		if err := decode(b, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(dir, f.Name()), err)
		}
		docs[id] = doc
	}
	return docs, nil
}

// Rows reads a list of a collection: a file with one document a line, or a
// folder with one file per document, which tells no version.
func Rows(file string) ([]Row, error) {
	if at, err := os.Stat(file); err == nil && at.IsDir() {
		docs, err := collection(file)
		rows := []Row{}
		for _, id := range slices.Sorted(maps.Keys(docs)) {
			rows = append(rows, Row{ID: id, Data: docs[id]})
		}
		return rows, err
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	rows := []Row{}
	for i, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		var r Row
		if err := decode([]byte(l), &r); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", file, i+1, err)
		}
		if r.ID == "" || r.Data == nil || r.ID != filepath.Base(r.ID) {
			return nil, fmt.Errorf("%s:%d: not a document", file, i+1)
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// Dumps reads lists given as collection=file.
func Dumps(args []string) (Data, error) {
	d := Data{}
	for _, a := range args {
		name, file, is := strings.Cut(a, "=")
		if !is || name == "" || name != filepath.Base(name) {
			return nil, fmt.Errorf("%q is not collection=file", a)
		}
		rows, err := Rows(file)
		if err != nil {
			return nil, err
		}
		d[name] = map[string]Doc{}
		for _, r := range rows {
			d[name][r.ID] = r.Data
		}
	}
	return d, nil
}

// Write puts one document into a backup.
func Write(dir, collection, id string, doc Doc) error {
	b, err := Encode(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, collection), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, collection, id+".json"), b, 0o644)
}

// Save makes the files of these collections the same as the data. A file whose
// document is gone goes too; git keeps what it said.
func Save(dir string, d Data) error {
	for name, docs := range d {
		kept, err := collection(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		for id, doc := range docs {
			if kept[id] != nil && reflect.DeepEqual(doc, kept[id]) {
				continue
			}
			if err := Write(dir, name, id, doc); err != nil {
				return err
			}
		}
		for id := range kept {
			if docs[id] == nil {
				if err := os.Remove(filepath.Join(dir, name, id+".json")); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Diff lists the documents that are not the same in the backup.
func Diff(dir string, d Data) ([]string, error) {
	diff := []string{}
	for name, docs := range d {
		kept, err := collection(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		for id, doc := range docs {
			if !reflect.DeepEqual(doc, kept[id]) {
				diff = append(diff, name+"/"+id)
			}
		}
		for id := range kept {
			if docs[id] == nil {
				diff = append(diff, name+"/"+id)
			}
		}
	}
	slices.Sort(diff)
	return diff, nil
}

// Count is the number of documents.
func (d Data) Count() int {
	n := 0
	for _, docs := range d {
		n += len(docs)
	}
	return n
}
