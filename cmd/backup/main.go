// Command backup keeps and checks the backup of a Jamlow page. A dump is the
// list of a collection as the tools for the page save it, one document a line.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/daidaiiro-519/jamlow/internal/backup"
	"github.com/daidaiiro-519/jamlow/internal/format"
)

const usage = `backup save    DIR collection=dump …          keep the documents, one file each
backup diff    DIR collection=dump …          compare them with the files, for example after a restore
backup check   DIR | collection=dump …        their form (internal/format), references and rules
backup look    DIR | collection=dump …        the colours and sizes of text that the pictures of the plans write by themselves, with the nearest token
backup compare DIR [ITEM …]                   list the pairs nobody compared; after reading them, mark these items as compared
backup mix     DIR near|same A,B NAME SHARED WHY [INTO]
backup behind  DIR OUT collection=dump …      the writes that bring a database level with the files, each document in OUT
backup digest  HOME ITEM TITLE talk-dump summary.txt   one summary for a finished conversation`

func main() {
	log.SetFlags(0)
	if len(os.Args) < 3 {
		log.Fatal(usage)
	}
	good, err := run(os.Args[1], os.Args[2], os.Args[3:])
	if err != nil {
		log.Fatal(err)
	}
	if !good {
		os.Exit(1)
	}
}

func run(what, dir string, args []string) (good bool, err error) {
	switch {
	case (what == "save" || what == "diff") && len(args) > 0:
		d, err := backup.Dumps(args)
		if err != nil {
			return false, err
		}
		if what == "save" {
			fmt.Println("save", d.Count(), "documents")
			return true, backup.Save(dir, d)
		}
		diff, err := backup.Diff(dir, d)
		fmt.Println("diff", d.Count(), "documents", len(diff), "different")
		return show(diff), err
	case what == "check":
		return check(dir, args)
	case what == "look":
		d, err := read(dir, args)
		if err != nil {
			return false, err
		}
		l := []string{}
		for _, id := range slices.Sorted(maps.Keys(d["plans"])) {
			for _, s := range format.Looks("plans", d["plans"][id]) {
				l = append(l, id+" "+s)
			}
		}
		fmt.Println(len(d["plans"]), "plans", len(l), "values outside the tokens")
		return show(l), nil
	case what == "compare":
		left, err := backup.Compare(dir, args)
		show(left)
		fmt.Println(len(left), "pairs left")
		return true, err
	case what == "mix" && (len(args) == 5 || len(args) == 6):
		m := backup.Mix{Kind: args[0], IDs: strings.Split(args[1], ","), Name: args[2], Shared: args[3], Why: args[4]}
		if len(args) == 6 {
			m.Into = args[5]
		}
		id, err := m.Put(dir, time.Now())
		fmt.Println(id)
		return true, err
	case what == "behind" && len(args) > 1:
		return true, behind(dir, args[0], args[1:])
	case what == "digest" && len(args) == 4:
		ops, err := backup.Digest(dir, args[0], args[1], args[2], args[3])
		if err != nil {
			return false, err
		}
		return true, json.NewEncoder(os.Stdout).Encode(ops)
	}
	return false, fmt.Errorf("%s", usage)
}

func show(lines []string) bool {
	for _, l := range lines {
		fmt.Println(l)
	}
	return len(lines) == 0
}

// read takes a folder of files, or dumps in its place.
func read(dir string, more []string) (backup.Data, error) {
	if strings.Contains(dir, "=") {
		return backup.Dumps(append([]string{dir}, more...))
	}
	return backup.Load(dir)
}

func check(dir string, more []string) (bool, error) {
	d, err := read(dir, more)
	if err != nil {
		return false, err
	}
	form, err := d.Form()
	if err != nil {
		return false, err
	}
	faults, err := d.Faults()
	if err != nil && len(form) == 0 {
		return false, err
	}
	if err != nil {
		faults = []string{"形式の問題を直すまで、参照とルールは検査できない"}
	}
	fmt.Println(d.Count(), "documents", len(form)+len(faults), "problems")
	return show(append(form, faults...)), nil
}

func behind(dir, out string, dumps []string) error {
	live := map[string][]backup.Row{}
	for _, a := range dumps {
		name, file, _ := strings.Cut(a, "=")
		rows, err := backup.Rows(file)
		if err != nil {
			return err
		}
		live[name] = rows
	}
	ops, only, err := backup.Behind(dir, live)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, o := range ops {
		b, err := json.Marshal(o.Data)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, strings.ReplaceAll(o.Path, "/", "-")+".json"), b, 0o644); err != nil {
			return err
		}
		fmt.Println(o.Op, o.Path, o.IfVersion)
	}
	for _, o := range only {
		fmt.Println("only in the database:", o)
	}
	return nil
}
