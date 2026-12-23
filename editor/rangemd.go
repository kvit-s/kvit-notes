package editor

// A selection as Markdown that stands on its own: what "comment", "send to
// chat" and "ask in" quote, and what a drawn document copies from more than
// one block.

import (
	"slices"
	"strings"
)

// TextRange is a selection as block indexes and Markdown offsets, start before
// end. StartIndex and EndIndex are -1 when nothing is selected.
type TextRange struct {
	StartIndex, StartPos, EndIndex, EndPos int
}

// NoRange is what SelectionRange answers when nothing is selected.
var NoRange = TextRange{StartIndex: -1, EndIndex: -1}

// SelectionRange is the text selection as block indexes and Markdown
// offsets, NoRange when there is none.
func (d *Doc) SelectionRange() TextRange {
	if !d.HasSelection() {
		return NoRange
	}
	a, b := d.SelRange()
	ia, ib := d.Index(a.Block), d.Index(b.Block)
	if ia < 0 || ib < 0 {
		return NoRange
	}
	return TextRange{StartIndex: ia, StartPos: a.Off, EndIndex: ib, EndPos: b.Off}
}

// HasSelection reports whether the editor has text or whole blocks
// selected: what a host offering actions on a selection asks.
func (e *Editor) HasSelection() bool {
	return e.Doc.HasSelection() || len(e.blockSel) > 0
}

// SelectionRange is the editor's selection as block indexes and Markdown
// offsets: the text selection, or for blocks selected whole, the run from
// the start of the first to the end of the last; NoRange when nothing is
// selected.
func (e *Editor) SelectionRange() TextRange {
	if len(e.blockSel) > 0 {
		idx := e.IndexesOf(e.SelectedBlocks())
		if len(idx) == 0 {
			return NoRange
		}
		last := idx[len(idx)-1]
		return TextRange{StartIndex: idx[0], EndIndex: last, EndPos: len(runes(e.Doc.Blocks[last].Text))}
	}
	return e.Doc.SelectionRange()
}

// SelectionMarkdown is the editor's selection as Markdown that stands on its
// own (RangeMarkdown), "" when nothing is selected.
func (e *Editor) SelectionMarkdown() string {
	r := e.SelectionRange()
	if r.StartIndex < 0 {
		return ""
	}
	return e.Doc.markdownOf(r)
}

// CopiedText is what copying the editor's selection puts on the clipboard,
// and whether that is Markdown: blocks selected whole as SelectionMarkdown
// writes them, and a text selection as Doc.CopiedText gives it.
func (e *Editor) CopiedText() (text string, markdown bool) {
	if len(e.blockSel) > 0 {
		return e.SelectionMarkdown(), true
	}
	return e.Doc.CopiedText()
}

// ClearSelection drops the text selection and the block selection, and
// leaves the caret where it is.
func (e *Editor) ClearSelection() {
	if !e.HasSelection() {
		return
	}
	e.clearBlockSel()
	e.Doc.Anchor = e.Doc.Caret
	e.changed()
}

// RangeMarkdown is the selection as Markdown: a whole block written with its
// prefix, fence or number, and a partly selected block as a fragment whose
// inline markers are balanced, so a sweep starting inside a bold phrase
// comes back as "**phrase**" rather than "phrase**". Two whole list items
// are one line apart and everything else a blank line apart. It is "" when
// nothing is selected.
func (d *Doc) RangeMarkdown() string {
	r := d.SelectionRange()
	if r.StartIndex < 0 {
		return ""
	}
	return d.markdownOf(r)
}

// CopiedText is what copying the text selection puts on the clipboard, and
// whether that is Markdown. Across blocks it is Markdown, as RangeMarkdown
// writes it. Inside one block it is plain text: the characters drawn between
// the selection's ends, without the block's fence, prefix or number and
// without the markers of its inline spans, since none of them was on the
// screen to select; inside one cell of a table, the characters the cell
// draws. Selected code comes back as it stands, a link as its
// words, and an inline formula, which is drawn as a picture, as its TeX
// between $ signs. It is "" when nothing is selected.
func (d *Doc) CopiedText() (text string, markdown bool) {
	r := d.SelectionRange()
	if r.StartIndex < 0 {
		return "", false
	}
	if r.StartIndex != r.EndIndex {
		return d.markdownOf(r), true
	}
	blk := d.Blocks[r.StartIndex]
	src := runes(blk.Text)
	from, to := min(max(0, r.StartPos), len(src)), min(max(0, r.EndPos), len(src))
	if from >= to {
		return "", false
	}
	if blk.Kind == Table {
		// Characters of one cell are what the cell draws.
		if s, ok := tableCellCopy(blk, from, to); ok {
			return s, false
		}
	}
	if verbatim(blk.Kind) {
		return string(src[from:to]), false
	}
	p := project(src, parseInline(src), func(sp span) bool { return sp.Kind == sMath })
	return string(p.Disp[p.S2D[from]:p.S2D[to]]), false
}

// fragmentOf is the characters of block b's text src between Markdown
// offsets from and to: as they stand in a block with no inline Markdown,
// and with the markers of the spans they touch balanced in any other and in
// one cell of a table.
func fragmentOf(b Block, src []rune, from, to int) string {
	if b.Kind == Table {
		if s, ok := tableCellFragment(b, from, to); ok {
			return s
		}
	}
	if verbatim(b.Kind) {
		return string(src[from:to])
	}
	return inlineFragment(src, from, to)
}

// markdownOf writes a range of the document as RangeMarkdown does.
func (d *Doc) markdownOf(r TextRange) string {
	if r.StartIndex == r.EndIndex && r.StartPos == r.EndPos {
		return ""
	}
	var out strings.Builder
	have, prevList, prevWhole := false, false, false
	for i := r.StartIndex; i <= r.EndIndex && i < len(d.Blocks); i++ {
		blk := d.Blocks[i]
		src := runes(blk.Text)
		from, to := 0, len(src)
		if i == r.StartIndex {
			from = min(max(0, r.StartPos), len(src))
		}
		if i == r.EndIndex {
			to = min(max(0, r.EndPos), len(src))
		}
		if from >= to && len(src) > 0 {
			continue
		}
		whole := from == 0 && to == len(src)
		text := BlockMarkdown(blk, numberAmong(d.Blocks, i, func(j int) bool { return j > r.StartIndex || j == r.StartIndex && r.StartPos == 0 }))
		if !whole {
			text = fragmentOf(blk, src, from, to)
		}
		list := whole && blk.Kind.IsList()
		if have {
			switch {
			case i > 0 && prevWhole && whole && sameQuote(&d.Blocks[i-1], &blk):
				out.WriteString(Separator(d.Blocks[i-1], blk))
			case prevList && list:
				out.WriteString("\n")
			default:
				out.WriteString("\n\n")
			}
		}
		out.WriteString(text)
		have, prevList, prevWhole = true, list, whole
	}
	return out.String()
}

// inlineFragment is the characters of src between Markdown offsets from and
// to as Markdown of their own. Marker characters in the range never count: a
// span whose visible text is wholly inside the range is written as it stands,
// nested markers and all, and one only partly inside has its markers written
// around each piece of it, so every piece parses on its own. An escaped
// character is written with its backslash wherever it is.
func inlineFragment(src []rune, from, to int) string {
	marker := make([]bool, len(src))
	escaped := make([]bool, len(src))
	var spans []span
	for _, sp := range parseInline(src) {
		if sp.Kind == sEscape {
			marker[sp.Start], escaped[sp.CStart] = true, true
			continue
		}
		spans = append(spans, sp)
		for k := sp.Start; k < sp.CStart; k++ {
			marker[k] = true
		}
		for k := sp.CEnd; k < sp.End; k++ {
			marker[k] = true
		}
	}
	// Each span's parent is the innermost span whose text holds it; spans
	// come outer first.
	parent := make([]int, len(spans))
	for j := range spans {
		parent[j] = -1
		for p := j - 1; p >= 0; p-- {
			if spans[p].CStart <= spans[j].Start && spans[j].End <= spans[p].CEnd {
				parent[j] = p
				break
			}
		}
	}
	root := func(j int) int {
		for parent[j] >= 0 {
			j = parent[j]
		}
		return j
	}
	// The span a visible character belongs to: the innermost whose text
	// holds it.
	owner := func(k int) int {
		o := -1
		for j, sp := range spans {
			if sp.CStart <= k && k < sp.CEnd {
				o = j
			}
		}
		return o
	}
	total := make([]int, len(spans))
	covered := make([]int, len(spans))
	for k := range src {
		if marker[k] {
			continue
		}
		if o := owner(k); o >= 0 {
			top := root(o)
			total[top]++
			if from <= k && k < to {
				covered[top]++
			}
		}
	}
	var out strings.Builder
	var open []int
	sync := func(target []int) {
		if slices.Equal(open, target) {
			return
		}
		for k := len(open) - 1; k >= 0; k-- {
			sp := spans[open[k]]
			out.WriteString(string(src[sp.CEnd:sp.End]))
		}
		for _, j := range target {
			sp := spans[j]
			out.WriteString(string(src[sp.Start:sp.CStart]))
		}
		open = target
	}
	writeChar := func(k int) {
		if escaped[k] {
			out.WriteRune('\\')
		}
		out.WriteRune(src[k])
	}
	lastWhole := -1
	for k := from; k < to; k++ {
		if marker[k] {
			continue
		}
		o := owner(k)
		if o < 0 {
			sync(nil)
			writeChar(k)
			continue
		}
		top := root(o)
		if covered[top] == total[top] {
			sync(nil)
			if lastWhole != top {
				sp := spans[top]
				out.WriteString(string(src[sp.Start:sp.End]))
				lastWhole = top
			}
			continue
		}
		var chain []int
		for j := o; j >= 0; j = parent[j] {
			chain = append([]int{j}, chain...)
		}
		sync(chain)
		writeChar(k)
	}
	sync(nil)
	return out.String()
}
