package editor

// The further paragraphs of a list item. In Markdown a paragraph after a blank
// line belongs to the item above it when it is indented as far as the item's
// text:
//
//	1. The item.
//
//	   Its second paragraph.
//
// Such a paragraph is a block of its own whose Indent is one more than the
// item's. It is drawn under the item's text and written back indented, and the
// numbering of the list goes on past it. A code block, a table, an equation or
// a picture between the item and the paragraph does not end the list, though
// the editor has those at the margin.

import (
	"slices"
	"strings"
)

// openItem is a list item that a paragraph read after it can belong to.
type openItem struct {
	column  int // where its marker starts
	content int // where its text starts
	indent  int // its block's Indent
}

// openItems are the items above the line being read, each inside the one
// before it.
type openItems []openItem

// bulletColumns is the width of a bullet's and a to-do's marker.
const bulletColumns = len("- ")

// open takes an item whose line starts with ws and whose marker is wide
// characters wide with its space.
func (o *openItems) open(ws string, wide, indent int) {
	col := columnsOf(ws)
	for n := len(*o); n > 0 && (*o)[n-1].column >= col; n = len(*o) {
		*o = (*o)[:n-1]
	}
	*o = append(*o, openItem{col, col + wide, indent})
}

// paragraph is the Indent of a paragraph with these lines, 0 when it belongs
// to no item, which ends the list. The lines of a paragraph that belongs to
// one lose the item's indentation. Two characters past the item's marker are
// enough under a number too, whose text starts at the third, as they are for
// an item nested in it (indentOf).
func (o *openItems) paragraph(lines []string) int {
	first := columnsOf(lines[0][:len(lines[0])-len(strings.TrimLeft(lines[0], " \t"))])
	n := len(*o)
	for n > 0 && (*o)[n-1].column+bulletColumns > first {
		n--
	}
	*o = (*o)[:n]
	if n == 0 {
		return 0
	}
	item := (*o)[n-1]
	// Four characters more than the item's text is an indented code block,
	// whose own indentation stays.
	take := first
	if first >= item.content+4 {
		take = item.content
	}
	for k, line := range lines {
		lines[k] = dropColumns(line, take)
	}
	return item.indent + 1
}

// columnsOf is how far white space at the start of a line reaches, a tab
// counting as four characters, as indentOf counts it.
func columnsOf(ws string) int { return len(ws) + 3*strings.Count(ws, "\t") }

// dropColumns is a line without its first n columns of white space, or
// without all it has when that is less.
func dropColumns(line string, n int) string {
	for n > 0 && line != "" && (line[0] == ' ' || line[0] == '\t') {
		n -= columnsOf(line[:1])
		line = line[1:]
	}
	return line
}

// itemOf is the index of the list item that paragraph i belongs to: the
// nearest one above it at a level under its Indent that no other paragraph
// between them has ended. It is -1 for a paragraph that belongs to none.
func itemOf(blocks []Block, i int) int {
	if blocks[i].Kind != Paragraph || blocks[i].Indent <= 0 {
		return -1
	}
	under := blocks[i].Indent
	for j := i - 1; j >= 0; j-- {
		switch b := &blocks[j]; {
		case b.Quoted != blocks[i].Quoted:
			return -1
		case b.Kind.IsList():
			if b.Indent < under {
				return j
			}
		case b.Kind == Paragraph && b.Indent > 0:
			under = min(under, b.Indent)
		case b.Kind == Code || b.Kind == Table || b.Kind == Math || b.Kind == Image || b.Kind == Media:
		default:
			return -1
		}
	}
	return -1
}

// itemNumber is ListNumber for a paragraph.
func itemNumber(blocks []Block, i int) int {
	j := itemOf(blocks, i)
	if j < 0 {
		return -1
	}
	if blocks[j].Kind != Numbered {
		return 0
	}
	n := ListNumber(blocks, j)
	if n > 9 && slices.ContainsFunc(blocks[j+1:i], func(b Block) bool { return b.Kind.IsList() }) {
		// The width of "10. " is where the text of an item nested in this one
		// starts, so the paragraph would read back as the nested item's.
		return 9
	}
	return n
}

// itemPad is the indentation a paragraph is written with, number being what
// ListNumber gives for it.
func itemPad(b Block, number int) string {
	if b.Indent <= 0 || number < 0 {
		return ""
	}
	wide := bulletColumns
	if number > 0 {
		wide = len(itemMarker(number))
	}
	return strings.Repeat("  ", b.Indent-1) + strings.Repeat(" ", wide)
}

// settleBlocks keeps each paragraph's Indent true to the items above it after
// an edit, so that saving the note and opening it again changes nothing: a
// paragraph whose item is gone is outside the list, and one whose item moved
// to a lower level goes with it. It also settles the blocks of quotes.
func (d *Doc) settleBlocks() {
	for i := range d.Blocks {
		b := &d.Blocks[i]
		settleQuoted(b)
		if b.Kind != Paragraph || b.Indent == 0 {
			continue
		}
		if j := itemOf(d.Blocks, i); j >= 0 {
			b.Indent = d.Blocks[j].Indent + 1
		} else {
			b.Indent = 0
			settleQuoted(b)
		}
	}
}

// numberAmong is ListNumber for block i written among some of the blocks, the
// ones written tells of, as a selection copied is: a paragraph whose item is
// not among them is written as one outside a list.
func numberAmong(blocks []Block, i int, written func(j int) bool) int {
	if j := itemOf(blocks, i); j >= 0 && !written(j) {
		return -1
	}
	return ListNumber(blocks, i)
}
