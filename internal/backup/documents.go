package backup

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

// The documents of a product that are made from its data: whoever works in the
// repository reads them, with or without Jamlow. Only the part between the two
// marks is written, so that a document can hold more than that.

// Document is one part, and the file it goes to where none has its marks yet.
type Document struct{ name, title, file, text string }

func line(s string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(s), " "), "|", `\|`)
}

// address is a link that neither ends early nor breaks the table it stands in.
var address = strings.NewReplacer("(", "%28", ")", "%29", "|", "%7C", " ", "%20", "\t", "%20", "\r", "", "\n", "")

// Documents makes the text of every document from the data.
func Documents(d Data) ([]Document, error) {
	s, err := (Data{"product": d["product"]}).State()
	if err != nil {
		return nil, err
	}
	return []Document{
		{"principles", "プロダクトの原則", "docs/PRINCIPLES.md", principles(s.Principles)},
		{"structure", "プロダクトの構成", "docs/ARCHITECTURE.md", structure(d["product"]["structure"])},
	}, nil
}

func principles(all *rules.Principles) string {
	b := strings.Builder{}
	for _, p := range all.Active() {
		fmt.Fprintf(&b, "\n### %s %s\n\n", p.ID, line(p.Name))
		for _, v := range [][2]string{{"", p.Text}, {"実現したいこと：", p.Aim}, {"大事にすること：", p.First}, {"してはいけないこと：", p.Never}, {"当てはまる場面：", strings.Join(p.Scenes, "／")}} {
			if v[1] != "" {
				fmt.Fprintf(&b, "- %s%s\n", v[0], line(v[1]))
			}
		}
	}
	return b.String()
}

func structure(s Doc) string {
	b, names := strings.Builder{}, map[string]string{}
	if l := docs(s, "parts"); len(l) > 0 {
		b.WriteString("\n| 部分 | 役割 |\n|---|---|\n")
		for _, p := range l {
			names[str(p, "id")] = strings.ReplaceAll(str(p, "name"), "\n", "")
			fmt.Fprintf(&b, "| %s | %s |\n", line(names[str(p, "id")]), line(str(p, "role")))
		}
	}
	links := []string{}
	for _, l := range docs(s, "links") {
		ends := []string{}
		for _, e := range texts(l, "ends") {
			ends = append(ends, line(names[e]))
		}
		links = append(links, "- "+strings.Join(ends, " → ")+"\n")
	}
	if len(links) > 0 {
		b.WriteString("\n### つながり\n\n" + strings.Join(links, ""))
	}
	if l := docs(s, "stack"); len(l) > 0 {
		b.WriteString("\n### 使用中の技術\n\n| 用途 | 技術 | 版 | 内容 |\n|---|---|---|---|\n")
		for _, u := range l {
			for _, t := range docs(u, "list") {
				fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", line(str(u, "name")), line(str(t, "name")), line(str(t, "version")), line(str(t, "note")))
			}
		}
	}
	if l := docs(s, "patterns"); len(l) > 0 {
		b.WriteString("\n### デザインパターン\n\n| 名前 | 内容 | 使用箇所 |\n|---|---|---|\n")
		for _, p := range l {
			name := line(str(p, "name"))
			if u := str(p, "url"); u != "" {
				name = "[" + name + "](" + address.Replace(strings.TrimSpace(u)) + ")"
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", name, line(str(p, "note")), strings.Join(used(p), "<br>"))
		}
	}
	return b.String()
}

// used tells where a pattern is used, in the words of the page.
func used(p Doc) []string {
	l := []string{}
	for _, r := range docs(p, "rows") {
		name, note := line(str(r, "name")), line(str(r, "note"))
		if name == "使用箇所" { // the head of the column says it
			name = ""
		}
		switch {
		case name == "" && note == "":
		case note == "":
			l = append(l, name)
		case name == "":
			l = append(l, note)
		default:
			l = append(l, name+"："+note)
		}
	}
	return l
}

func (d Document) marks() (string, string) {
	return "<!-- jamlow:" + d.name + " 画面のデータから作成。直接編集しない -->", "<!-- /jamlow:" + d.name + " -->"
}

// part finds what stands between the marks, wherever they were put.
var part = func(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)<!-- jamlow:` + name + `\b[^>]*-->.*?<!-- /jamlow:` + name + ` -->`)
}

// papers are the documents of a repository: those at its top and in docs/.
func papers(top string) []string {
	l := []string{}
	for _, dir := range []string{"", "docs"} {
		all, _ := os.ReadDir(filepath.Join(top, dir))
		for _, f := range all {
			if !f.IsDir() && strings.EqualFold(filepath.Ext(f.Name()), ".md") {
				l = append(l, filepath.Join(dir, f.Name()))
			}
		}
	}
	return l
}

// Put writes the document and answers with its file, empty where nothing changed.
func (d Document) Put(top string) (string, error) {
	open, end := d.marks()
	file, old := "", []byte(nil)
	for _, f := range papers(top) {
		b, err := os.ReadFile(filepath.Join(top, f))
		if err != nil {
			continue
		}
		if part(d.name).Match(b) {
			file, old = f, b
			break
		}
		if strings.EqualFold(filepath.ToSlash(f), d.file) {
			file, old = f, b
		}
	}
	found := part(d.name).Match(old)
	if d.text == "" && !found {
		return "", nil
	}
	own := open + "\n" + strings.TrimSuffix(d.text, "\n") + "\n\n" + end
	text := ""
	switch {
	case found:
		// A document written on Windows keeps its ends of lines.
		if bytes.Contains(old, []byte("\r\n")) {
			own = strings.ReplaceAll(own, "\n", "\r\n")
		}
		text = part(d.name).ReplaceAllLiteralString(string(old), own)
	case old != nil:
		text = strings.TrimRight(string(old), "\r\n") + "\n\n## " + d.title + "\n\n" + own + "\n"
	default:
		file, text = filepath.FromSlash(d.file), "# "+d.title+"\n\n"+own+"\n"
	}
	if text == string(old) {
		return "", nil
	}
	if err := os.MkdirAll(filepath.Dir(filepath.Join(top, file)), 0o755); err != nil {
		return "", err
	}
	return filepath.ToSlash(file), os.WriteFile(filepath.Join(top, file), []byte(text), 0o644)
}

// Written finds a document with principles that a person wrote: one of that
// name that says more than what was made from the data.
func Written(top string) string {
	for _, f := range papers(top) {
		if !strings.EqualFold(filepath.Base(f), "PRINCIPLES.md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(top, f))
		if err != nil {
			continue
		}
		for l := range strings.Lines(part("principles").ReplaceAllString(string(b), "")) {
			if l = strings.TrimSpace(l); l != "" && l[0] != '#' {
				return filepath.Join(top, f)
			}
		}
	}
	return ""
}

// links lead to a page or a conversation. An example is too short to be one, or says that it is.
var links = regexp.MustCompile(`https://claude\.ai/(?:artifact|public/artifacts|code|chat|project|share)/[A-Za-z0-9_/-]{16,}`)

// shortest is how much of a wish has to be repeated to count: shorter words are
// said by anybody.
const shortest = 16

// Private is what must not be in a public repository.
type Private struct{ said [][]byte }

// Said takes what the person said from the data.
func Said(d Data) Private {
	p := Private{}
	add := func(s string) {
		for l := range strings.Lines(s) {
			if b := bare([]byte(l)); utf8.RuneCount(b) >= shortest {
				p.said = append(p.said, b)
			}
		}
	}
	for _, c := range []string{"wishes", "talk"} {
		for _, id := range sorted(d[c]) {
			add(str(d[c][id], "said"))
			add(str(d[c][id], "reply"))
		}
	}
	for _, id := range sorted(d["answers"]) {
		add(str(d["answers"][id], "reason"))
		for _, l := range docs(d["answers"][id], "log") {
			add(str(l, "reason"))
		}
	}
	for _, id := range sorted(d["events"]) {
		l, _ := d["events"][id]["list"].(map[string]any)
		for _, x := range l {
			if x, is := x.(map[string]any); is {
				add(str(x, "reason"))
			}
		}
	}
	for _, id := range sorted(d["remarks"]) {
		for _, l := range docs(d["remarks"][id], "list") {
			add(str(l, "said"))
		}
	}
	return p
}

// bare is a text without what changes on its way into a document: the spaces,
// the ends of lines, and the sign that keeps a table whole.
func bare(b []byte) []byte {
	return bytes.Join(bytes.Fields(bytes.ReplaceAll(b, []byte(`\|`), []byte("|"))), nil)
}

// In tells what of it a text holds.
func (p Private) In(text []byte) string {
	for _, l := range links.FindAll(text, -1) {
		if !bytes.Contains(bytes.ToLower(l), []byte("example")) {
			return "画面か会話のリンク"
		}
	}
	text = bare(text)
	for _, s := range p.said {
		if bytes.Contains(text, s) {
			return "発言の原文"
		}
	}
	return ""
}

// Found looks through every file that git has or would take.
func (p Private) Found(top string) ([]string, error) {
	c, err := git(top, "ls-files", "-co", "--exclude-standard", "-z")
	if err != nil {
		return nil, fmt.Errorf("公開するファイルの一覧を読み取れません: %w", err)
	}
	l := []string{}
	for f := range strings.SplitSeq(strings.Trim(c, "\x00"), "\x00") {
		at, err := os.Lstat(filepath.Join(top, f))
		if err != nil || !at.Mode().IsRegular() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(top, f))
		if err != nil {
			return nil, err
		}
		if what := p.In(b); what != "" {
			if f == ".jamlow/page.json" {
				what = "画面との接続の設定。内容は変えず、git rm --cached でGitからだけ外してください"
			}
			l = append(l, f+"："+what)
		}
	}
	slices.Sort(l)
	return l, nil
}

// Clean tells what a document must not say in a public repository.
func (d Document) Clean(p Private) string {
	if what := p.In([]byte(d.text)); what != "" {
		return d.title + "：" + what
	}
	return ""
}
