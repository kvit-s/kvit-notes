package editor

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// shapes are blocks as kind, Indent and text.
func shapes(blocks []Block) string {
	var out []string
	for _, b := range blocks {
		out = append(out, fmt.Sprintf("%v %d %q", b.Kind, b.Indent, b.Text))
	}
	return strings.Join(out, "\n")
}

// A paragraph indented under a list item, after a blank line, is the item's,
// and is written back where it is still the item's for other programs.
func TestParagraphsOfAListItem(t *testing.T) {
	for _, tc := range []struct {
		name, md string
		want     []Block
		saved    string // md when ""
	}{
		{"under a bullet", "- one\n\n  more of one\n\n- two\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more of one"}, {Kind: Bullet, Text: "two"}}, ""},
		{"under a number, broken over two lines", "1. one\n\n   more\n   of one\n\n2. two\n", []Block{
			{Kind: Numbered, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more\nof one"}, {Kind: Numbered, Text: "two"}}, ""},
		{"under a wide number", "10. one\n\n    more\n", []Block{
			{Kind: Numbered, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more"}}, ""},
		{"under a to-do", "- [x] one\n\n  more\n", []Block{
			{Kind: Todo, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more"}}, ""},
		{"two of them", "- one\n\n  more\n\n  and more\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more"}, {Kind: Paragraph, Indent: 1, Text: "and more"}}, ""},
		{"of a nested item and then of the outer one", "1. one\n  - in it\n\n    more of it\n\n   more of one\n", []Block{
			{Kind: Numbered, Text: "one"}, {Kind: Bullet, Indent: 1, Text: "in it"},
			{Kind: Paragraph, Indent: 2, Text: "more of it"}, {Kind: Paragraph, Indent: 1, Text: "more of one"}}, ""},
		{"of the outer item under a wide number", "10. one\n  - in it\n\n   more of one\n", []Block{
			{Kind: Numbered, Text: "one"}, {Kind: Bullet, Indent: 1, Text: "in it"}, {Kind: Paragraph, Indent: 1, Text: "more of one"}}, ""},
		{"indented by four", "- one\n\n    more\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more"}}, "- one\n\n  more\n"},
		{"two characters under a number", "1. one\n\n  more\n", []Block{
			{Kind: Numbered, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more"}}, "1. one\n\n   more\n"},
		{"by a tab", "- one\n\n\tmore\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "more"}}, "- one\n\n  more\n"},
		{"an indented code block", "- one\n\n      code\n        more code\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Paragraph, Indent: 1, Text: "    code\n      more code"}}, ""},
		{"after a code block at the margin", "1. one\n\n```go\nx\n```\n\n   more of one\n\n2. two\n", []Block{
			{Kind: Numbered, Text: "one"}, {Kind: Code, Lang: "go", Text: "x"}, {Kind: Paragraph, Indent: 1, Text: "more of one"}, {Kind: Numbered, Text: "two"}}, ""},
		{"not indented", "- one\n\nnot in it\n\n  nor this\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Paragraph, Text: "not in it"}, {Kind: Paragraph, Text: "  nor this"}}, ""},
		{"after a heading", "- one\n\n# title\n\n  not in it\n", []Block{
			{Kind: Bullet, Text: "one"}, {Kind: Heading1, Text: "title"}, {Kind: Paragraph, Text: "  not in it"}}, ""},
		{"no list", "  indented\n", []Block{{Kind: Paragraph, Text: "  indented"}}, ""},
	} {
		got := ParseMarkdown(tc.md)
		if shapes(got) != shapes(tc.want) {
			t.Errorf("%s: read as\n%s\nwant\n%s", tc.name, shapes(got), shapes(tc.want))
			continue
		}
		saved := tc.saved
		if saved == "" {
			saved = tc.md
		}
		if md := Serialize(got); md != saved {
			t.Errorf("%s: saved as\n%q\nwant\n%q", tc.name, md, saved)
		}
	}
	// The numbering goes on past an item's paragraph, whatever number is
	// written after it.
	blocks := ParseMarkdown("3. a\n\n   more\n\n1. b\n\n   more\n\n1. c\n")
	if a, b, c := ListNumber(blocks, 0), ListNumber(blocks, 2), ListNumber(blocks, 4); a != 3 || b != 4 || c != 5 {
		t.Errorf("numbered %d, %d, %d", a, b, c)
	}
}

// Whatever the editor makes of a list with paragraphs in it, saving and
// opening the note again gives the same blocks.
func TestListsWithParagraphsComeBackTheSame(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	kinds := []Kind{Bullet, Numbered, Todo, Paragraph, Paragraph, Paragraph, Heading2, Code, Quote}
	for n := range 3000 {
		var blocks []Block
		for i := range 2 + r.Intn(14) {
			k := kinds[r.Intn(len(kinds))]
			b := NewBlock(k, fmt.Sprintf("block %d", i))
			if k.IsList() || k == Paragraph {
				b.Indent = r.Intn(4)
			}
			blocks = append(blocks, b)
		}
		d := NewDoc(blocks)
		d.Edit("test", func() {})
		md := Serialize(d.Blocks)
		// A quote takes no paragraph under it, and a nested item may stand
		// under no item of the level above it: the levels are kept as they are.
		if got := shapes(ParseMarkdown(md)); got != shapes(d.Blocks) {
			t.Fatalf("round %d:\n%s\nread back as\n%s\nwant\n%s", n, md, got, shapes(d.Blocks))
		}
	}
}

// The keys that make, move and leave an item's paragraph.
func TestEditingAnItemsParagraph(t *testing.T) {
	at := func(md string, i, off int) *Doc {
		d := NewDoc(ParseMarkdown(md))
		d.SetCaret(d.Blocks[i].ID, off)
		return d
	}
	const list = "- one\n\n  more\n\n- two\n"
	for _, tc := range []struct {
		name string
		do   func() *Doc
		want string
	}{
		{"Enter splits it into two of the item's", func() *Doc { d := at(list, 1, 2); d.Enter(); return d }, "- one\n\n  mo\n\n  re\n\n- two\n"},
		{"Enter on an empty one leaves the list", func() *Doc { d := at(list, 1, 4); d.Enter(); d.Enter(); d.InsertText("out"); return d },
			"- one\n\n  more\n\nout\n\n- two\n"},
		{"Backspace at its start takes it out of the list", func() *Doc { d := at(list, 1, 0); d.Backspace(); return d }, "- one\n\nmore\n\n- two\n"},
		{"Tab puts a paragraph under an item into it", func() *Doc { d := at("- one\n\nmore\n", 1, 0); d.Indent([]int64{d.Blocks[1].ID}, 1); return d },
			"- one\n\n  more\n"},
		{"and does nothing with no item above", func() *Doc { d := at("one\n\nmore\n", 1, 0); d.Indent([]int64{d.Blocks[1].ID}, 1); return d },
			"one\n\nmore\n"},
		{"with its item deleted it is outside the list", func() *Doc { d := at("- one\n\n  more\n", 1, 0); d.DeleteBlocks([]int64{d.Blocks[0].ID}); return d }, "more\n"},
		{"with its item outdented it follows", func() *Doc {
			d := at("- one\n  - two\n\n    more\n", 1, 0)
			d.Indent([]int64{d.Blocks[1].ID}, -1)
			return d
		}, "- one\n- two\n\n  more\n"},
		{"it becomes a nested item", func() *Doc { d := at(list, 1, 0); d.Convert(d.Blocks[1].ID, Bullet); return d }, "- one\n  - more\n- two\n"},
		{"and a heading outside the list", func() *Doc { d := at(list, 1, 0); d.Convert(d.Blocks[1].ID, Heading2); return d }, "- one\n\n## more\n\n- two\n"},
	} {
		d := tc.do()
		if got := Serialize(d.Blocks); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
		if got := shapes(ParseMarkdown(Serialize(d.Blocks))); got != shapes(d.Blocks) {
			t.Errorf("%s: read back as\n%s\nwant\n%s", tc.name, got, shapes(d.Blocks))
		}
	}
}

// Copied without its item, a paragraph is not indented; with it, it is.
func TestCopyingAnItemsParagraph(t *testing.T) {
	d := NewDoc(ParseMarkdown("1. one\n\n   more\n\n   last\n"))
	sel := func(i, from, j, to int) string {
		d.Anchor, d.Caret = Pos{d.Blocks[i].ID, from}, Pos{d.Blocks[j].ID, to}
		return d.SelectedMarkdown()
	}
	if got := sel(0, 0, 1, 4); got != "1. one\n\n   more" {
		t.Errorf("with the item: %q", got)
	}
	if got := sel(0, 1, 1, 4); got != "ne\n\nmore" {
		t.Errorf("with part of the item: %q", got)
	}
	if got := sel(1, 0, 2, 4); got != "more\n\nlast" {
		t.Errorf("without the item: %q", got)
	}
}

// The paragraph is drawn under the item's text, wherever the item is and
// whatever its marker, and keeps to it when the marker changes.
func TestAnItemsParagraphIsDrawnUnderItsText(t *testing.T) {
	var e *Editor
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		e = New(ui, NewDoc(ParseMarkdown("1. one\n\n   more\n\n- two\n  - three\n\n    more\n\nplain\n")))
		return e
	})
	under := func(what string, item, par int) {
		t.Helper()
		if a, b := e.textOrigin(item).X, e.textOrigin(par).X; a != b {
			t.Errorf("%s: the item's text is %v across, its paragraph %v", what, a, b)
		}
		if a, b := e.layout(item).width, e.layout(par).width; a != b {
			t.Errorf("%s: the item is laid out %v wide, its paragraph %v", what, a, b)
		}
	}
	s.Do(func() {
		e.measure()
		under("a number", 0, 1)
		under("a nested bullet", 3, 4)
		if e.textOrigin(5).X >= e.textOrigin(1).X {
			t.Error("a paragraph outside the list is drawn as far in as one inside it")
		}
		e.Doc.Convert(e.Doc.Blocks[0].ID, Bullet)
		e.changed()
		under("the number made a bullet", 0, 1)
		e.FocusBlock(1, 0)
	})
	s.Screen.KeyPress(unison.KeyBackspace, mod.None)
	s.Do(func() {
		if e.textOrigin(1).X != e.textOrigin(5).X {
			t.Error("Backspace at its start left the paragraph under the item")
		}
	})
}
