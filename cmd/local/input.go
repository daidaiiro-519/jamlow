package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"unicode/utf16"
	"unicode/utf8"
)

var errUnreadable = errors.New("読み取れない文字があるため、保存しませんでした。UTF-8のJSONファイルに保存し、ファイルの場所を指定してください。例: jamlow propose --item item.json")

// readInput returns the JSON as UTF-8. Windows PowerShell 5.1 replaces Japanese
// by question marks when it pipes text to a program, so a file is the safe way.
func readInput(file string, stdin io.Reader) ([]byte, error) {
	var raw []byte
	var err error
	if file != "" {
		raw, err = os.ReadFile(file)
	} else {
		raw, err = io.ReadAll(stdin)
	}
	if err != nil {
		return nil, err
	}
	return toUTF8(raw)
}

func toUTF8(raw []byte) ([]byte, error) {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}):
		raw = raw[3:]
	case bytes.HasPrefix(raw, []byte{0xFF, 0xFE}): // PowerShell 5.1: > and Out-File
		order = binary.LittleEndian
	case bytes.HasPrefix(raw, []byte{0xFE, 0xFF}):
		order = binary.BigEndian
	}
	if order != nil {
		if len(raw)%2 != 0 {
			return nil, errUnreadable
		}
		units := make([]uint16, 0, len(raw)/2)
		for i := 2; i < len(raw); i += 2 {
			units = append(units, order.Uint16(raw[i:]))
		}
		raw = []byte(string(utf16.Decode(units)))
	}
	if !utf8.Valid(raw) || bytes.ContainsRune(raw, utf8.RuneError) {
		return nil, errUnreadable
	}
	ascii := !bytes.ContainsFunc(raw, func(r rune) bool { return r >= utf8.RuneSelf })
	if ascii && bytes.Contains(raw, []byte("???")) {
		return nil, errUnreadable
	}
	return raw, nil
}
