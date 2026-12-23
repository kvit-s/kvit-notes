package editor

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Where each block's Markdown is in the text it was read from
// (ParseMarkdownSpans).

// spanPart is one block of spanNote: its kind, its Markdown as the note has
// it, and what separates it from the next block.
type spanPart struct {
	kind Kind
	md   string
	gap  string
}

// spanParts is a note holding every kind of block the parser makes, each
// written in a form Serialize would write differently, so a span that comes
// from the block's Markdown as Serialize writes it would be noticed.
var spanParts = []spanPart{
	{Raw, "---\ntitle: Spans\ntags: [a, b]\n---", "\n\n"},
	{Heading1, "# A heading  <!--kvit align=center-->", "\n  \n\t\n"},
	{Paragraph, "A paragraph\nover three\nlines.\n<!--kvit align=right-->", "\n\n"},
	{Bullet, "- a bullet\n  continued  <!--kvit x-->", "\n"},
	{Bullet, "   - three spaces in", "\n"},
	{Bullet, "+ a plus item", "\n"},
	{Bullet, "* a star item", "\n"},
	{Bullet, "    - four spaces in", "\n\n"},
	{Numbered, "0. zero", "\n"},
	{Numbered, "1. one", "\n"},
	{Numbered, "7) seven", "\n\n"},
	{Todo, "- [ ] to do", "\n"},
	{Todo, "   - [x] done, three spaces in", "\n\n"},
	{Quote, "> a quote\n>\n> over three lines", "\n\n"},
	{Callout, "> [!note] A callout\n> its body", "\n\n"},
	{Code, "```go  <!--kvit wrap-->\nfunc main() {}\n```", "\n\n"},
	{Code, "~~~\nno language\n\n~~~", "\n\n"},
	{Code, "```\n┌───────┐\n│  one   │\n└───┬───┘\n    │\n    ▼\n┌───────┐\n│  two  │\n└───────┘\n```  <!--kvit legacy-->", "\n\n"},
	{Table, "| a | b |\n|---|---|\n| 1 | 2 |", "\n\n"},
	{Math, "$$\nE = mc^2\n$$", "\n\n"},
	{Math, "$$x^2$$", "\n\n"},
	{Divider, "***", "\n\n"},
	{Image, "![a picture](pictures/pic.png)", "\n\n"},
	{Media, "![](sound.mp3)", "\n\n"},
	{Heading2, "## Next", "\n"},
	{Paragraph, "Right under a heading.", "\n"},
}

func spanNote(eol string) string {
	var sb strings.Builder
	for _, p := range spanParts {
		sb.WriteString(p.md + p.gap)
	}
	return strings.ReplaceAll(sb.String(), "\n", eol)
}

// checkSpans holds the spans of src to what the request for them asked:
// the blocks are ParseMarkdown's, the spans are whole lines in order with
// only blank lines between them, and each span's Markdown, read on its own,
// is the block.
func checkSpans(t *testing.T, name, src string) ([]Block, []Span) {
	t.Helper()
	plain := ParseMarkdown(src)
	blocks, spans := ParseMarkdownSpans(src)
	if len(blocks) != len(plain) || len(spans) != len(blocks) {
		t.Fatalf("%s: %d blocks and %d spans, where ParseMarkdown gives %d blocks", name, len(blocks), len(spans), len(plain))
	}
	for k := range blocks {
		// The IDs come from one counter, taken in the same order.
		if blocks[k].ID-plain[k].ID != blocks[0].ID-plain[0].ID {
			t.Errorf("%s: block %d's ID was not taken in ParseMarkdown's order", name, k)
		}
		b := blocks[k]
		b.ID = plain[k].ID
		if b != plain[k] {
			t.Errorf("%s: block %d is %+v where ParseMarkdown gives %+v", name, k, blocks[k], plain[k])
		}
	}
	blankLines := func(what, s string) {
		if strings.TrimSpace(s) != "" {
			t.Errorf("%s: %s holds more than blank lines: %q", name, what, s)
		}
	}
	for k, s := range spans {
		if s.Start < 0 || s.End > len(src) || s.Start >= s.End {
			t.Fatalf("%s: span %d is %v in %d bytes", name, k, s, len(src))
		}
		if s.Start > 0 && src[s.Start-1] != '\n' {
			t.Errorf("%s: span %d starts inside a line", name, k)
		}
		if s.End < len(src) && src[s.End] != '\n' {
			t.Errorf("%s: span %d ends inside a line", name, k)
		}
		if k == 0 {
			blankLines("the text before the first block", src[:s.Start])
		} else {
			prev := spans[k-1]
			if s.Start <= prev.End {
				t.Fatalf("%s: span %d %v does not follow span %d %v", name, k, s, k-1, prev)
			}
			blankLines("the text between two blocks", src[prev.End:s.Start])
		}
		md := src[s.Start:s.End]
		if s.End < len(src) {
			md += "\n" // the line feed, which with a carriage return in the span makes "\r\n"
		}
		alone := ParseMarkdown(md)
		if j := itemOf(blocks, k); j >= 0 {
			// A paragraph of a list item is one only under its item.
			alone = ParseMarkdown(src[spans[j].Start:spans[j].End] + "\n\n" + md)[1:]
		}
		if len(alone) != 1 {
			t.Errorf("%s: span %d %q reads as %d blocks", name, k, md, len(alone))
			continue
		}
		a := alone[0]
		a.ID = blocks[k].ID
		if blocks[k].Kind == Numbered && listRunFirst(blocks, k) != k {
			// Only the first item of a list takes the number written.
			a.Start = blocks[k].Start
		}
		if a != blocks[k] {
			t.Errorf("%s: span %d %q reads as %+v, not %+v", name, k, md, a, blocks[k])
		}
	}
	if n := len(spans); n > 0 {
		blankLines("the text after the last block", src[spans[n-1].End:])
	}
	return blocks, spans
}

func TestSpansHoldEachKindOfBlockAsTheFileHasIt(t *testing.T) {
	src := spanNote("\n")
	blocks, spans := checkSpans(t, "note", src)
	if len(blocks) != len(spanParts) {
		t.Fatalf("%d blocks for %d parts", len(blocks), len(spanParts))
	}
	for k, p := range spanParts {
		if blocks[k].Kind != p.kind {
			t.Errorf("block %d is a %v, not a %v", k, blocks[k].Kind, p.kind)
		}
		if got := src[spans[k].Start:spans[k].End]; got != p.md {
			t.Errorf("block %d's span is %q, not %q", k, got, p.md)
		}
	}
	// The ones Serialize writes differently, and the tags.
	if b := blocks[4]; b.Indent != 1 {
		t.Errorf("a three-space item is at indent %d", b.Indent)
	}
	if b := blocks[8]; b.Start != 0 || BlockMarkdown(b, ListNumber(blocks, 8)) != "1. zero" {
		t.Errorf("a list from 0: start %d, written %q", b.Start, BlockMarkdown(b, ListNumber(blocks, 8)))
	}
	// A box drawing in a bare fence is tagged and straightened (its first
	// box's right side is a column too far), and its span is the drawing
	// as the file has it.
	if b := blocks[17]; b.Lang != "diagram" || b.Attrs != "legacy" || strings.Contains(b.Text, "│  one   │") {
		t.Errorf("a box drawing in a bare fence: language %q, attributes %q, text\n%s", b.Lang, b.Attrs, b.Text)
	}
	for k, attrs := range map[int]string{1: "align=center", 2: "align=right", 3: "x", 15: "wrap"} {
		if blocks[k].Attrs != attrs {
			t.Errorf("block %d's attributes are %q, not %q", k, blocks[k].Attrs, attrs)
		}
	}
}

// A carriage return before a line feed is inside the span of the line it
// ends, and the blocks are those of the same note with plain line feeds.
func TestSpansKeepACarriageReturnWithItsLine(t *testing.T) {
	src := spanNote("\r\n")
	blocks, spans := checkSpans(t, "note with \\r\\n", src)
	lf := ParseMarkdown(spanNote("\n"))
	if len(blocks) != len(lf) {
		t.Fatalf("%d blocks, %d with plain line feeds", len(blocks), len(lf))
	}
	for k, p := range spanParts {
		want := strings.ReplaceAll(p.md, "\n", "\r\n") + "\r"
		if got := src[spans[k].Start:spans[k].End]; got != want {
			t.Errorf("block %d's span is %q, not %q", k, got, want)
		}
		b := blocks[k]
		b.ID = lf[k].ID
		if b != lf[k] {
			t.Errorf("block %d is %+v, with plain line feeds %+v", k, blocks[k], lf[k])
		}
	}
}

func TestSpansAtTheEdgesOfTheText(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"nothing", "", nil},
		{"blank lines", "\n  \n\t\r\n", nil},
		{"blank lines first", "\n\n  \n# Title\n", []string{"# Title"}},
		{"no line feed at the end", "one\n\ntwo", []string{"one", "two"}},
		{"several line feeds at the end", "one\n\n\n\n", []string{"one"}},
		{"a fence never closed", "text\n\n```\ncode\n\n", []string{"text", "```\ncode\n\n"}},
		{"an equation never closed", "$$\nx\n", []string{"$$\nx\n"}},
		{"front matter never closed", "---\ntitle: x\n", []string{"---", "title: x"}},
		{"a carriage return inside a line", "a\rb\n", []string{"a\rb"}},
		{"a carriage return at the end", "one\r", []string{"one\r"}},
		{"mixed line ends", "- a\r\n- b\n\r\nc\r\n", []string{"- a\r", "- b", "c\r"}},
		{"a paragraph under a list item", "- item\nnot indented\n", []string{"- item", "not indented"}},
		{"a tag alone on a line", "<!--kvit align=center-->\n", []string{"<!--kvit align=center-->"}},
		{"a table straight after a paragraph", "words\n| a |\n|---|\n", []string{"words", "| a |\n|---|"}},
	} {
		_, spans := checkSpans(t, c.name, c.src)
		var got []string
		for _, s := range spans {
			got = append(got, c.src[s.Start:s.End])
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") || len(got) != len(c.want) {
			t.Errorf("%s: spans %q, want %q", c.name, got, c.want)
		}
	}
}

// Over this repository's own Markdown: the spans keep to their rules in
// every file, and in a file Serialize writes back byte for byte each span is
// what BlockMarkdown writes for its block, so the file is its spans joined
// by the separators Serialize puts between blocks.
func TestSpansRebuildTheRepositorysMarkdown(t *testing.T) {
	var files, same int
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch name := d.Name(); {
			case path == "..":
			case strings.HasPrefix(name, "."), name == "build", name == "dist", name == "planning":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(data)
		files++
		blocks, spans := checkSpans(t, path, src)
		if Serialize(blocks) != src {
			return nil
		}
		same++
		var sb strings.Builder
		for k, b := range blocks {
			md := BlockMarkdown(b, ListNumber(blocks, k))
			if got := src[spans[k].Start:spans[k].End]; got != md {
				t.Errorf("%s: block %d's span is %q where it is written %q", path, k, got, md)
			}
			if k > 0 {
				sb.WriteString(src[spans[k-1].End:spans[k].Start])
			}
			sb.WriteString(src[spans[k].Start:spans[k].End])
		}
		if len(spans) > 0 && (spans[0].Start != 0 || src[spans[len(spans)-1].End:] != "\n") {
			t.Errorf("%s: the first span starts at %d, and %q follows the last", path, spans[0].Start, src[spans[len(spans)-1].End:])
		}
		if sb.String()+"\n" != src {
			t.Errorf("%s: the spans joined are not the file", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d Markdown files, %d written back byte for byte", files, same)
	if files < 10 || same < 3 {
		t.Fatalf("too few files to check: %d, of which %d written back byte for byte", files, same)
	}
}
