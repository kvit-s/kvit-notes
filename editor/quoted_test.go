package editor

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// withQuotedBlocks has quotes read as blocks for one test.
func withQuotedBlocks(t testing.TB) {
	t.Helper()
	was := QuotedBlocks()
	SetQuotedBlocks(true)
	t.Cleanup(func() { SetQuotedBlocks(was) })
}

// quotedShapes are blocks as kind, Indent and text, with which quote each is
// in: the quotes counted from 1, in order.
func quotedShapes(blocks []Block) string {
	var out []string
	seen := map[int64]int{}
	for _, b := range blocks {
		in := ""
		if b.Quoted != 0 {
			if seen[b.Quoted] == 0 {
				seen[b.Quoted] = len(seen) + 1
			}
			in = fmt.Sprintf("in quote %d: ", seen[b.Quoted])
		}
		out = append(out, fmt.Sprintf("%s%v %d %q", in, b.Kind, b.Indent, b.Text))
	}
	return strings.Join(out, "\n")
}

const quotedNote = "before\n\n" +
	"> What it said:\n>\n> - a\n>   more of a\n> - b\n>\n>   a second paragraph of b\n>\n" +
	"> | x | y |\n> | --- | --- |\n> | 1 | 2 |\n>\n" +
	"> ```go\n> func f() {\n>\n> \treturn\n> }\n> ```\n>\n> and then this.\n\n" +
	"after\n"

func TestAQuoteWithAListATableAndCodeIsReadAsBlocks(t *testing.T) {
	// Off, a quote is one block, as it always was.
	if got := ParseMarkdown(quotedNote); len(got) != 3 || got[1].Kind != Quote || got[1].Quoted != 0 {
		t.Fatalf("with the switch off the note is\n%s", quotedShapes(got))
	}
	withQuotedBlocks(t)
	for _, tc := range []struct{ name, md, want, saved string }{
		{"list, table and code", quotedNote, `Paragraph 0 "before"
in quote 1: Quote 0 "What it said:"
in quote 1: Bulleted list 0 "a\nmore of a"
in quote 1: Bulleted list 0 "b"
in quote 1: Paragraph 1 "a second paragraph of b"
in quote 1: Table 0 "| x | y |\n| --- | --- |\n| 1 | 2 |"
in quote 1: Code 0 "func f() {\n\n\treturn\n}"
in quote 1: Quote 0 "and then this."
Paragraph 0 "after"`, ""},
		{"text alone stays one block", "> one\n>\n> two\n> three\n", `Quote 0 "one\n\ntwo\nthree"`, ""},
		{"a quote in a quote stays text", "> one\n>\n> > two\n> > - three\n", `Quote 0 "one\n\n> two\n> - three"`, ""},
		{"and beside a list it does too", "> one\n>\n> > two\n>\n> - three\n", `in quote 1: Quote 0 "one\n\n> two"
in quote 1: Bulleted list 0 "three"`, ""},
		{"a callout stays one block", "> [!note] Title\n> - a\n> - b\n", `Callout 0 "- a\n- b"`, ""},
		{"two quotes are two", "> - a\n\n> - b\n", `in quote 1: Bulleted list 0 "a"
in quote 2: Bulleted list 0 "b"`, ""},
		{"a list after a quote's is another", "> 1. a\n> 2. b\n\n1. c\n", `in quote 1: Numbered list 0 "a"
in quote 1: Numbered list 0 "b"
Numbered list 0 "c"`, ""},
		{"no space after the mark", ">- a\n>- b\n", `in quote 1: Bulleted list 0 "a"
in quote 1: Bulleted list 0 "b"`, "> - a\n> - b\n"},
		{"--- first is a divider and not front matter", "> ---\n> a: b\n> ---\n", `in quote 1: Divider 0 ""
in quote 1: Quote 0 "a: b"
in quote 1: Divider 0 ""`, "> ---\n>\n> a: b\n>\n> ---\n"},
		{"code that is not closed ends with the quote", "> ```\n> x\n\nafter\n", `in quote 1: Code 0 "x"
Paragraph 0 "after"`, "> ```\n> x\n> ```\n\nafter\n"},
	} {
		got := ParseMarkdown(tc.md)
		if s := quotedShapes(got); s != tc.want {
			t.Errorf("%s: read as\n%s\nwant\n%s", tc.name, s, tc.want)
			continue
		}
		saved := tc.saved
		if saved == "" {
			saved = tc.md
		}
		if md := Serialize(got); md != saved {
			t.Errorf("%s: saved as\n%s\nwant\n%s", tc.name, md, saved)
		}
	}
}

// Whatever the blocks in and out of quotes are, saving and opening the note
// again gives the same text, and the same blocks once it has been read.
func TestQuotesWithBlocksComeBackTheSame(t *testing.T) {
	withQuotedBlocks(t)
	r := rand.New(rand.NewSource(5))
	kinds := []Kind{Bullet, Numbered, Todo, Paragraph, Paragraph, Heading2, Code, Quote, Table, Divider, Math, Callout}
	for n := range 3000 {
		var blocks []Block
		var quote int64
		for i := range 2 + r.Intn(12) {
			if r.Intn(4) == 0 {
				quote = []int64{0, newID()}[r.Intn(2)]
			}
			k := kinds[r.Intn(len(kinds))]
			b := NewBlock(k, fmt.Sprintf("block %d", i))
			switch k {
			case Bullet, Numbered, Todo, Paragraph:
				b.Indent = r.Intn(3)
			case Table:
				b.Text = "| a |\n| --- |\n| b |"
			case Divider:
				b.Text = ""
			case Callout:
				b.Lang = "note"
			}
			b.Quoted = quote
			blocks = append(blocks, b)
		}
		d := NewDoc(blocks)
		d.Edit("test", func() {})
		md := Serialize(d.Blocks)
		read := ParseMarkdown(md)
		if got := Serialize(read); got != md {
			t.Fatalf("round %d:\n%s\nsaved again as\n%s", n, md, got)
		}
		if got := quotedShapes(ParseMarkdown(Serialize(read))); got != quotedShapes(read) {
			t.Fatalf("round %d:\n%s\nread again as\n%s\nwant\n%s", n, md, got, quotedShapes(read))
		}
	}
}

// Each block of a quote says which lines of the text it came from.
func TestSpansOfAQuotesBlocks(t *testing.T) {
	withQuotedBlocks(t)
	lines := strings.Split(quotedNote, "\n")
	blocks, ranges := parseMarkdown(quotedNote)
	for i, b := range blocks {
		number := ListNumber(blocks, i)
		if got, want := BlockMarkdown(b, number), strings.Join(lines[ranges[i].first:ranges[i].end], "\n"); got != want {
			t.Errorf("block %d is written\n%s\nand its lines are\n%s", i, got, want)
		}
	}
}

// The keys inside a quote of several blocks.
func TestEditingInAQuoteOfBlocks(t *testing.T) {
	withQuotedBlocks(t)
	at := func(md string, i, off int) *Doc {
		d := NewDoc(ParseMarkdown(md))
		if off < 0 {
			off = len(runes(d.Blocks[i].Text))
		}
		d.SetCaret(d.Blocks[i].ID, off)
		return d
	}
	const note = "> said\n>\n> - a\n> - b\n>\n> ```\n> x\n> ```\n"
	for _, tc := range []struct {
		name string
		do   func() *Doc
		want string
	}{
		{"Enter in a list goes on with it", func() *Doc { d := at(note, 2, -1); d.Enter(); d.InsertText("c"); return d },
			"> said\n>\n> - a\n> - b\n> - c\n>\n> ```\n> x\n> ```\n"},
		{"Enter on an empty item goes on in the quote", func() *Doc { d := at(note, 2, -1); d.Enter(); d.Enter(); d.InsertText("c"); return d },
			"> said\n>\n> - a\n> - b\n>\n> c\n>\n> ```\n> x\n> ```\n"},
		{"and once more leaves it", func() *Doc {
			d := at("> - a\n", 0, -1)
			d.Enter()
			d.Enter()
			d.Enter()
			d.InsertText("c")
			return d
		},
			"> - a\n\nc\n"},
		{"Backspace at the start of its text takes that out", func() *Doc { d := at(note, 0, 0); d.Backspace(); return d },
			"said\n\n> - a\n> - b\n>\n> ```\n> x\n> ```\n"},
		{"Backspace at the start of an item leaves the list", func() *Doc { d := at(note, 1, 0); d.Backspace(); return d },
			"> said\n>\n> a\n>\n> - b\n>\n> ```\n> x\n> ```\n"},
		{"the first item turned into a heading", func() *Doc { d := at(note, 1, 0); d.Convert(d.Blocks[1].ID, Heading2); return d },
			"> said\n>\n> ## a\n>\n> - b\n>\n> ```\n> x\n> ```\n"},
		{"lines pasted into an item", func() *Doc { d := at(note, 2, -1); d.Paste("c\nd", false); return d },
			"> said\n>\n> - a\n> - bc\n>\n> d\n>\n> ```\n> x\n> ```\n"},
		{"blocks pasted into an item", func() *Doc { d := at(note, 2, -1); d.Paste("c\n\n- d", false); return d },
			"> said\n>\n> - a\n> - bc\n> - d\n>\n> ```\n> x\n> ```\n"},
	} {
		d := tc.do()
		if got := Serialize(d.Blocks); got != tc.want {
			t.Errorf("%s:\n%s\nwant\n%s", tc.name, got, tc.want)
		}
		for d.Undo() {
		}
	}
	// What is copied has the marks of a quote where whole blocks are.
	d := at(note, 0, 0)
	d.Anchor, d.Caret = Pos{d.Blocks[0].ID, 0}, Pos{d.Blocks[2].ID, 1}
	if got, want := d.SelectedMarkdown(), "> said\n>\n> - a\n> - b"; got != want {
		t.Errorf("copied\n%s\nwant\n%s", got, want)
	}
}

// Every block of a quote is drawn inset along one bar.
func TestAQuotesBlocksAreDrawnInsetAlongOneBar(t *testing.T) {
	withQuotedBlocks(t)
	plain := strings.NewReplacer("> ", "", ">\n", "\n").Replace(quotedNote)
	var e, p *Editor
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 900}, func(ui *kvitui.UI) unison.Paneler {
		e, p = New(ui, NewDoc(ParseMarkdown(quotedNote))), New(ui, NewDoc(ParseMarkdown(plain)))
		e.Doc.ReadOnly, p.Doc.ReadOnly = true, true
		return kvitui.NewRegion(ui, e)
	})
	s.Sync()
	s.Do(func() {
		p.measureAt(e.width())
		inset := e.px(quoteMarker - quoteShift)
		for i := range e.Doc.Blocks {
			b := &e.Doc.Blocks[i]
			if got, want := e.textLeft(b), p.textLeft(&p.Doc.Blocks[i]); b.Quoted != 0 && got != want+inset {
				t.Errorf("block %d (%v) starts at %v, and outside a quote at %v: want %v further in", i, b.Kind, got, want, inset)
			}
		}
		if _, ok := e.tableShowsGrid(5); !ok || e.gridHome(5).X != p.gridHome(5).X+inset {
			t.Errorf("the table is at %v, and outside a quote at %v", e.gridHome(5), p.gridHome(5))
		}
	})
	s.Do(func() {
		w, h := int(e.width()), int(e.tops[8]+e.heights[8])+8
		drawn, err := unison.NewImageFromDrawing(w, h, 72, func(gc *unison.Canvas) {
			e.draw(gc, geom.NewRect(0, 0, float32(w), float32(h)))
		})
		if err != nil {
			t.Fatal(err)
		}
		img, err := drawn.ToNRGBA()
		if err != nil {
			t.Fatal(err)
		}
		// Down the middle of the bar there is one colour from the quote's
		// first row to its last.
		x := int(e.bodyLeft() + e.px(contentLeft-quoteShift) + e.px(quoteBarWidth)/2)
		top, bottom := int(e.tops[1])+4, int(e.tops[7]+e.heights[7])-4
		want := img.At(x, top)
		for y := top; y < bottom; y++ {
			if img.At(x, y) != want {
				t.Fatalf("the bar has a gap at %d of %d to %d", y, top, bottom)
			}
		}
		if img.At(x, int(e.tops[8])+4) == want || img.At(x, int(e.tops[0])+4) == want {
			t.Error("the bar goes on beside a block outside the quote")
		}
	})
}
