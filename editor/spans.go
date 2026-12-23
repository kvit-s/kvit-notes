package editor

// Where each block's Markdown is in the text it was read from, for a program
// that writes a file back as the file's own bytes wherever its blocks are
// unchanged. Kvit Works does this when the owner edits a file of an agent's
// by hand and the save is committed: the commit then changes the blocks the
// owner changed, and none of the places where BlockMarkdown would write a
// block differently from how the file has it (a "+" bullet, a list item
// indented three spaces, a list numbered from 0).

import "strings"

// Span is where a block's Markdown is in the text it was parsed from: the
// bytes from Start up to End, without the blank lines that separate it from
// the blocks around it.
//
// A span is whole lines. It starts where the block's first line starts and
// ends where its last line ends, before the line feed; a carriage return
// before that line feed is inside the span. Every line the parser read into
// the block is inside it: a list item's continuation lines, a fence's closing
// line, and a "<!--kvit ...-->" comment holding the block's Attrs. A code
// fence or a display equation that is never closed runs to the end of the
// text, and so does its span.
//
// Spans are in increasing order and do not overlap. What lies between two of
// them is the line feed that ends the first and any blank lines (lines of
// nothing but white space); before the first span and after the last there
// are blank lines only.
type Span struct{ Start, End int }

// ParseMarkdownSpans parses src as ParseMarkdown does, and gives each
// block's Span in src, in the same order as the blocks. The blocks are those
// ParseMarkdown gives for src, field for field, with their IDs taken from the
// same counter in the same order.
//
// A program that writes the text back as its spans wherever a block is as it
// was loaded (Block.ID says which block is which) has one thing to watch
// besides the block's fields: a numbered item's number comes from the items
// above it. An item that was "3. c" under two others, and is alone once they
// are deleted, has the fields it was loaded with, while the editor shows it
// as 1; it is written again when its ListNumber is not what it was at load. A
// paragraph of a list item (Block.Indent) also needs its item: its span parsed
// alone is a paragraph outside a list, with the indentation in its text.
func ParseMarkdownSpans(src string) ([]Block, []Span) {
	blocks, ranges := parseMarkdown(src)
	// Where each line of src starts. The parser turns each "\r\n" into "\n"
	// before it cuts the text into lines, which keeps every line feed, so its
	// line k is line k of src without the carriage return at its end.
	starts := []int{0}
	for at := 0; ; {
		n := strings.IndexByte(src[at:], '\n')
		if n < 0 {
			break
		}
		at += n + 1
		starts = append(starts, at)
	}
	lineEnd := func(k int) int {
		if k+1 < len(starts) {
			return starts[k+1] - 1
		}
		return len(src)
	}
	spans := make([]Span, len(ranges))
	for k, r := range ranges {
		spans[k] = Span{Start: starts[r.first], End: lineEnd(r.end - 1)}
	}
	return blocks, spans
}
