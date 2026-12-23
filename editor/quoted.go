package editor

// Quotes that hold more than text. A quote is one block, a Quote, holding its
// lines without their "> ". A list, a table, code, a heading, an equation, a
// picture or a divider in it is then text like the rest and shows as its
// Markdown. With SetQuotedBlocks a quote that holds one of those is read as
// blocks instead: its text as Quote blocks and each of the others as the block
// it is, all with the same number in Block.Quoted. They are drawn one under
// the other, inset, along one bar, and written back with "> " before each line
// and a line holding only ">" between two blocks.
//
// A quote of text alone is still one Quote block, and so is a quote inside a
// quote, whose lines keep their second ">". A callout's body stays text.

import (
	"strings"
	"sync/atomic"
)

var quotedBlocks atomic.Bool

// SetQuotedBlocks has every text the program reads from now on, by
// ParseMarkdown and everything that uses it, read a quote holding a list, a
// table, code or another block that is not text as blocks of their own
// (Block.Quoted). It is off until a program sets it, since it changes how many
// blocks a text has: a program that keeps places in a text as block numbers
// sets it alike everywhere it reads the text. Set it as the program starts.
func SetQuotedBlocks(on bool) { quotedBlocks.Store(on) }

// QuotedBlocks reports whether SetQuotedBlocks is on.
func QuotedBlocks() bool { return quotedBlocks.Load() }

// quoteText reports whether a block read from a quote's lines is part of its
// text: a paragraph, or a quote or callout inside the quote.
func quoteText(b *Block) bool {
	return b.Kind == Paragraph && b.Indent == 0 || b.Kind == Quote || b.Kind == Callout
}

// quotedParts reads a quote's lines, without their "> ", as blocks, with the
// lines each came from. It answers none for a quote that is only text.
func quotedParts(lines []string) ([]Block, []lineRange) {
	blocks, ranges := parseLines(lines, true)
	more := false
	for i := range blocks {
		more = more || !quoteText(&blocks[i])
	}
	if !more {
		return nil, nil
	}
	quote := newID()
	var out []Block
	var at []lineRange
	for i := 0; i < len(blocks); i++ {
		b, r := blocks[i], ranges[i]
		if quoteText(&b) {
			// Paragraphs one after another are one Quote, as in a quote of
			// text alone, and a quote among them keeps its ">".
			for i+1 < len(blocks) && quoteText(&blocks[i+1]) {
				i++
			}
			r.end = ranges[i].end
			b = NewBlock(Quote, "")
			var text []string
			for _, line := range lines[r.first:r.end] {
				l, attrs := stripTag(line)
				if attrs != "" {
					b.Attrs = attrs
				}
				text = append(text, l)
			}
			b.Text = strings.Join(text, "\n")
		}
		b.Quoted = quote
		out = append(out, b)
		at = append(at, r)
	}
	return out, at
}

// quoteLines is Markdown with a quote's mark before each line, an empty line
// as ">" so that no line ends in a space.
func quoteLines(md string) string {
	lines := strings.Split(md, "\n")
	for i, l := range lines {
		if l == "" {
			lines[i] = ">"
		} else {
			lines[i] = "> " + l
		}
	}
	return strings.Join(lines, "\n")
}

// sameQuote reports whether two blocks, one straight after the other, are in
// one quote.
func sameQuote(above, below *Block) bool { return above.Quoted != 0 && above.Quoted == below.Quoted }

// Separator is what Serialize writes between two blocks: a line end between
// two items of a list, a blank line between any others, and between two blocks
// of one quote a line holding its mark.
func Separator(above, below Block) string {
	switch {
	case above.Quoted == below.Quoted && above.Kind.IsList() && below.Kind.IsList():
		return "\n"
	case sameQuote(&above, &below):
		return "\n>\n"
	}
	return "\n\n"
}

// copySeparator is what is written between blocks i-1 and i of a selection
// copied: a blank line, or what Separator gives inside a quote. above is false
// when the first of them is written without its marks.
func copySeparator(blocks []Block, i int, above bool) string {
	if above && sameQuote(&blocks[i-1], &blocks[i]) {
		return Separator(blocks[i-1], blocks[i])
	}
	return "\n\n"
}

// settleQuoted keeps the blocks of a quote to what a quote is read as: its
// text is a Quote, and a callout is one of its own.
func settleQuoted(b *Block) {
	switch {
	case b.Quoted == 0:
	case b.Kind == Callout:
		b.Quoted = 0
	case b.Kind == Paragraph && b.Indent == 0:
		b.Kind = Quote
	}
}

// joinQuote puts blocks from up to to, just inserted by a paste, in the quote
// they were pasted into.
func (d *Doc) joinQuote(quote int64, from, to int) {
	if quote == 0 {
		return
	}
	for i := from; i < to; i++ {
		d.Blocks[i].Quoted = quote
	}
}

// quoteInset is how much further in than a block outside a quote a block of a
// quote is drawn, which leaves room for the quote's bar: a Quote's own text is
// that far in already.
func (e *Editor) quoteInset(b *Block) float32 {
	if b.Quoted == 0 || b.Kind == Quote {
		return 0
	}
	return e.px(quoteMarker - quoteShift)
}

// rowLeft is where the content of row i starts: the body's left edge, or
// further in inside a quote.
func (e *Editor) rowLeft(i int) float32 {
	return e.bodyLeft() + e.quoteInset(&e.Doc.Blocks[i])
}
