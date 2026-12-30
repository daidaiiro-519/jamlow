// Package sqlite reads what older versions of the app kept on a PC, so that it
// can be brought to a page. It never writes.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Row is an event (Key = item), a review (Key = item), a note (Key = focus) or
// the item that was selected.
type Row struct {
	Table, Key string
	Version    int
	Kind       string
	Payload    string
	At         string
}

// The columns of the tables, in the order of Row. A file may lack some of them.
var tables = []struct{ name, stored, columns, order string }{
	{"events", "relay_events", "stream,version,kind,payload,created_at", "seq"},
	{"reviews", "jamlow_reviews", "item,revision,'',payload,created_at", "item,revision"},
	{"notes", "jamlow_journal", "focus,revision,kind,note,created_at", "revision"},
	{"selection", "jamlow_selection", "'item',0,'',item,''", "slot"},
}

// Read returns every row of one file, table by table.
func Read(ctx context.Context, path string) (rows []Row, err error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if path = filepath.ToSlash(abs); path[0] != '/' {
		path = "/" + path
	}
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(5000)&mode=ro")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	for _, t := range tables {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", t.stored).Scan(&n); err != nil {
			return nil, err
		}
		if n == 0 {
			continue
		}
		found, err := db.QueryContext(ctx, "SELECT "+t.columns+" FROM "+t.stored+" ORDER BY "+t.order)
		if err != nil {
			return nil, err
		}
		for found.Next() {
			r := Row{Table: t.name}
			if err := found.Scan(&r.Key, &r.Version, &r.Kind, &r.Payload, &r.At); err != nil {
				return nil, errors.Join(err, found.Close())
			}
			rows = append(rows, r)
		}
		if err := found.Err(); err != nil {
			return nil, err
		}
	}
	return rows, nil
}
