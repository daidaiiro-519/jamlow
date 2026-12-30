package main

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

const item = `{"id":"T-1","title":"日本語の表示","outcome":"読める","criterion":"一覧に「髙﨑😀」が表示される"}`

func utf16Bytes(order binary.AppendByteOrder, s string) []byte {
	b := order.AppendUint16(nil, 0xFEFF)
	for _, u := range utf16.Encode([]rune(s)) {
		b = order.AppendUint16(b, u)
	}
	return b
}

func TestReadInput(t *testing.T) {
	for name, raw := range map[string][]byte{
		"UTF-8":          []byte(item),
		"UTF-8 with BOM": append([]byte{0xEF, 0xBB, 0xBF}, item...),
		"UTF-16 LE":      utf16Bytes(binary.LittleEndian, item),
		"UTF-16 BE":      utf16Bytes(binary.BigEndian, item),
	} {
		path := filepath.Join(t.TempDir(), "日本語.json")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		for from, file := range map[string]string{"file": path, "stdin": ""} {
			got, err := readInput(file, strings.NewReader(string(raw)))
			if err != nil || string(got) != item {
				t.Errorf("%s %s: %q %v", name, from, got, err)
			}
		}
	}
}

func TestUnreadable(t *testing.T) {
	for name, raw := range map[string][]byte{
		"Shift_JIS":         []byte("{\"title\":\"\x93\xfa\x96{\"}"),
		"question marks":    []byte(`{"title":"??????"}`),
		"replaced":          []byte(`{"title":"日�"}`),
		"half of a UTF-16":  utf16Bytes(binary.LittleEndian, item)[:21],
		"UTF-16, no signal": utf16Bytes(binary.LittleEndian, item)[2:],
	} {
		if got, err := toUTF8(raw); !errors.Is(err, errUnreadable) {
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
	if _, err := toUTF8([]byte(`{"title":"Really?? 日本語???"}`)); err != nil {
		t.Error(err)
	}
	for given, want := range map[string]string{`{"title":"\ud800"}`: errUnreadable.Error(), item + item: "1件だけ"} {
		if _, err := readJSON(given, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", given, err)
		}
	}
}
