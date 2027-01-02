package page

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// contents are the kinds whose documents tell no status: stored without the
// rest of their operation they change nothing, and the same operation goes on.
var contents = []string{"plans", "runs", "shots"}

// Filed puts the writes of an answer into files, with the versions they were
// decided on, so that Claude hands them on without writing them out again. Only
// what takes something away can't be told by a file: then the status stays in
// one call that keeps all or none (rest), and only the contents go before it.
// Where the lists came without versions, everything is left as it is.
func (p *Page) Filed(top string, all []Write) (calls [][]FileWrite, rest []Write, err error) {
	if p.folder || len(all) == 0 {
		return nil, all, nil
	}
	dir, err := p.desk(top)
	if err != nil {
		return nil, nil, err
	}
	gone := slices.ContainsFunc(all, func(w Write) bool { return w.Op == "delete" })
	out := &filed{dir: dir, size: callBytes}
	rest = []Write{}
	if all, err = p.single(all); err != nil {
		return nil, nil, err
	}
	type file struct {
		FileWrite
		doc backup.Doc
	}
	var first, then []file
	n := 0
	for _, w := range all {
		c, id := w.at()
		content := slices.Contains(contents, c)
		// Of what was not read, nobody knows here what the document holds.
		if gone && !content || w.Op == "delete" || p.data[c] == nil {
			rest = append(rest, w)
			continue
		}
		d, err := p.after(w)
		if err != nil {
			return nil, nil, err
		}
		f := file{FileWrite{Op: "set", Path: c + "/" + id, Version: w.Version}, d}
		if content {
			first = append(first, f)
			continue
		}
		b, err := json.Marshal(d)
		if err != nil {
			return nil, nil, err
		}
		then, n = append(then, f), n+len(b)
	}
	for _, l := range [][]file{first, then} {
		for i, f := range l {
			// The status and its event go into one call, as long as one can hold them.
			if last := len(out.calls) - 1; i == 0 && len(then) > 0 && f.Path == then[0].Path && last >= 0 && (len(out.calls[last])+len(then) > callFiles || out.size+n > callBytes) {
				out.calls, out.size = append(out.calls, nil), 0
			}
			if err := out.put(f.FileWrite, f.doc); err != nil {
				return nil, nil, err
			}
		}
	}
	return out.calls, rest, nil
}

// single has one write for a document that is written more than once: each goes
// on from what the one before leaves, and a file holds all of it.
func (p *Page) single(all []Write) ([]Write, error) {
	at, l := map[string]int{}, []Write{}
	for _, w := range all {
		c, id := w.at()
		path := c + "/" + id
		i, again := at[path]
		if !again || w.Op == "delete" || l[i].Op == "delete" || p.data[c] == nil {
			at[path] = len(l)
			l = append(l, w)
			continue
		}
		next, err := numbered(w.Data)
		if err != nil {
			return nil, err
		}
		if w.Op != "set" {
			was, err := p.after(l[i])
			if err != nil {
				return nil, err
			}
			next = merged(was, next)
		}
		l[i].Op, l[i].Data = "set", next
	}
	return l, nil
}

// desk is a new folder for the files of one answer. Another conversation may
// still have to send its own.
func (p *Page) desk(top string) (string, error) {
	if top == "" {
		return os.MkdirTemp("", "jamlow-writes-")
	}
	dir := filepath.Join(top, ".jamlow", "writes")
	if err := unseen(dir); err != nil {
		return "", err
	}
	sweep(dir)
	return os.MkdirTemp(dir, "set-")
}

// after is the whole document once this write is stored.
func (p *Page) after(w Write) (backup.Doc, error) {
	d, err := numbered(w.Data)
	if err != nil || w.Op == "set" {
		return d, err
	}
	c, id := w.at()
	return merged(p.data[c][id], d), nil
}

// numbered is a document with its numbers as the lists and the backup have them.
func numbered(v any) (backup.Doc, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	d, n := backup.Doc{}, json.NewDecoder(bytes.NewReader(b))
	n.UseNumber()
	if err := n.Decode(&d); err != nil {
		return nil, fmt.Errorf("保存するデータを読み取れません: %w", err)
	}
	return d, nil
}
