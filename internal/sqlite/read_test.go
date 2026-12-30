package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The two kinds of files that older versions made, with the tables they had.
const events = `CREATE TABLE relay_events (seq INTEGER PRIMARY KEY, stream TEXT NOT NULL, version INTEGER NOT NULL, kind TEXT NOT NULL, payload TEXT NOT NULL, created_at TEXT NOT NULL, UNIQUE(stream,version));
INSERT INTO relay_events VALUES(1,'P-02',1,'CandidateProposed','{"title":"本の検索"}','t1'),(2,'P-01',1,'CandidateProposed','{}','t2'),(3,'P-02',2,'CandidateAdopted','null','t3');`
const journal = `PRAGMA journal_mode=DELETE;
CREATE TABLE jamlow_journal (revision INTEGER PRIMARY KEY, kind TEXT NOT NULL, focus TEXT NOT NULL, note TEXT NOT NULL, created_at TEXT NOT NULL);
CREATE TABLE jamlow_reviews (item TEXT NOT NULL, revision INTEGER NOT NULL, payload TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(item,revision));
CREATE TABLE jamlow_selection (slot INTEGER PRIMARY KEY, item TEXT NOT NULL);
INSERT INTO jamlow_journal VALUES(1,'saved','product','{"next":"案の比較"}','t4');
INSERT INTO jamlow_reviews VALUES('H-01',1,'{"choice":"続行"}','t5');
INSERT INTO jamlow_selection VALUES(1,'P-02');` + events

func TestRead(t *testing.T) {
	saved := []Row{{"events", "P-02", 1, "CandidateProposed", `{"title":"本の検索"}`, "t1"}, {"events", "P-01", 1, "CandidateProposed", "{}", "t2"}, {"events", "P-02", 2, "CandidateAdopted", "null", "t3"}}
	for name, x := range map[string]struct {
		made string
		want []Row
	}{
		"journal": {journal, append(saved[:3:3], Row{"reviews", "H-01", 1, "", `{"choice":"続行"}`, "t5"}, Row{"notes", "product", 1, "saved", `{"next":"案の比較"}`, "t4"}, Row{"selection", "item", 0, "", "P-02", ""})},
		"relay":   {"PRAGMA journal_mode=WAL;" + events, saved},
		"empty":   {"", nil},
	} {
		path := filepath.Join(t.TempDir(), "日本語 "+name+".sqlite3")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", path)
		if err == nil {
			_, err = db.Exec(x.made)
		}
		if err == nil {
			err = db.Close()
		}
		if err != nil {
			t.Fatal(name, err)
		}
		before, _ := os.ReadFile(path)
		got, err := Read(context.Background(), path)
		if err != nil || !reflect.DeepEqual(got, x.want) {
			t.Errorf("%s: %+v %v", name, got, err)
		}
		if after, _ := os.ReadFile(path); string(before) != string(after) {
			t.Errorf("%s: the file was changed", name)
		}
	}
	if _, err := Read(context.Background(), filepath.Join(t.TempDir(), "none.sqlite3")); err == nil {
		t.Error("a file that is not there was read")
	}
}
