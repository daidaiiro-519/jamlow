package page

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/backup"
)

// unclear tells what the pictures of a change lack for the person to see from them alone what changes.
func unclear(change backup.Doc) (l []string) {
	if change == nil {
		return nil
	}
	was, now, scenes := field(change, "was"), field(change, "now"), array(change, "scenes")
	switch {
	case len(scenes) > 0 && was+now != "":
		l = append(l, "画面が変わるなら was と now、画面のない変更なら scenes の、どちらか1つだけを書く")
	case len(scenes) == 0 && (was == "" || now == ""):
		l = append(l, "画面が変わるなら was と now の両方、画面のない変更なら scenes を書く")
	}
	// A chart of boxes with words has to be read: nobody sees from it what becomes different.
	if strings.Contains(was+now, "<jam-flow") {
		l = append(l, "流れ図では、何が変わるかが絵から分からない。画面のない変更は、体験を scenes、構成を build に書く")
	}
	return append(l, unlike(change)...)
}

// unlike tells where the two sides of a picture cannot be compared, or show no difference.
func unlike(d backup.Doc) (l []string) {
	for _, s := range array(d, "scenes") {
		name, was, now := field(s, "name"), object(s, "was"), object(s, "now")
		a, b := drawnWith(was), drawnWith(now)
		switch {
		case len(a) != 1 || !reflect.DeepEqual(a, b):
			l = append(l, fmt.Sprintf("「%s」は、変更前と変更後を、bar、rows、marks、pic のうち同じ1つで描く", name))
		case reflect.DeepEqual(was[a[0]], now[a[0]]):
			l = append(l, fmt.Sprintf("「%s」は、変更前と変更後の絵が同じ。変わる数か状態を描く", name))
		}
	}
	if b := object(d, "build"); b != nil && reflect.DeepEqual(b["was"], b["now"]) {
		l = append(l, "構成の絵は、変更前と変更後が同じ。構成が変わらないときは build を書かない")
	}
	return l
}

func drawnWith(side backup.Doc) (l []string) {
	for _, k := range []string{"bar", "rows", "marks", "pic"} {
		if side[k] != nil {
			l = append(l, k)
		}
	}
	return l
}

// unmeasured tells which expected numbers of the adopted pictures were not replaced by what was measured.
func unmeasured(change, diff backup.Doc) string {
	real := map[string]bool{}
	for _, s := range array(diff, "scenes") {
		real[field(s, "name")] = !guessed(s)
	}
	left := []string{}
	expected := false
	for _, s := range array(change, "scenes") {
		expected = expected || guessed(s)
	}
	for _, s := range array(change, "scenes") {
		if ok, in := real[field(s, "name")]; in && !ok || expected && !in {
			left = append(left, "「"+field(s, "name")+"」")
		}
	}
	if len(left) == 0 {
		return ""
	}
	return "見込みの数が残っている。案の scenes と同じ場面を、測った数で inside.diff.scenes に書く（guess は付けない）：" + strings.Join(left, "、")
}

func guessed(scene backup.Doc) bool {
	for _, k := range []string{"was", "now"} {
		if object(object(scene, k), "bar")["guess"] == true {
			return true
		}
	}
	return false
}
