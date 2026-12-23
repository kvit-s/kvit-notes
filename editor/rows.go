package editor

// The rows' tops and heights. Measuring a note works out the height of each
// of its rows and stacks them. A long note has tens of thousands of rows and
// a key changes one of them, so measure keeps what it found for each row and
// works a height out again only where it can have changed:
//
//   - where the block is not the one the height was worked out from. Every
//     block is compared, so a change made in any way is found, by an edit, by
//     undo, or by a program that writes to Doc.Blocks;
//   - where the caret is or was, where the selection is or was, and where the
//     find bar's matches have changed, since each changes how a block is laid
//     out;
//   - in a code block whose long lines have been wrapped or unwrapped
//     (codewrap.go);
//   - in a block drawn from something besides its own text (keepsHeight): a
//     picture, a diagram, a task board, a query's results, a table of contents.
//
// When something every row depends on has changed (rowBasis), every row is
// measured. The rows below one that changed height are stacked again by the
// same additions as before, so a row is at exactly the place a measure of
// the whole note gives it.

import (
	"maps"
	"slices"

	"github.com/kvit-s/kvit-notes/internal/realign"
	"github.com/kvit-s/kvit-notes/mathtex"
)

// rowBasis is what the rows' heights and the space between them depend on
// besides the blocks, the caret, the selection and the matches.
type rowBasis struct {
	generation  int // the theme, the typography and the pictures (Editor.generation)
	embedding   *Embedding
	scale       int // the interface size, as px reads it
	width       float32
	left, right float32 // the body's edges
	margin, gap float32
	lineHeight  float64
	printing    bool
	lineNumbers bool
	math        bool // the math library is there
}

func (e *Editor) rowBasis() rowBasis {
	b := rowBasis{generation: e.generation, scale: e.ui.Interface.Px(100), width: e.width(), left: e.bodyLeft(), right: e.bodyRight(),
		margin: e.margin(), gap: e.gap(), lineHeight: e.lineHeight(), printing: e.Printing, lineNumbers: e.LineNumbers,
		math: mathtex.Available()}
	if e.seams != nil {
		b.embedding = e.seams.emb
	}
	return b
}

// measuredRows is what the last measure worked the rows out from: for each
// row its block, and whether its height stands for as long as that block and
// the basis do.
type measuredRows struct {
	known     bool // false until the first measure, and to have every row measured
	basis     rowBasis
	blocks    []Block
	keeps     []bool
	contained bool // a container was drawn between the rows
	// changed are the blocks to measure again though they are the same: those
	// whose matches SetMarks has changed since, and the code blocks wrapped or
	// unwrapped since.
	changed map[int64]bool
}

// remeasure has the next measure work out block id's height again.
func (r *measuredRows) remeasure(id int64) {
	if r.changed == nil {
		r.changed = map[int64]bool{}
	}
	r.changed[id] = true
}

// keepsHeight reports whether a block's row keeps its height while the block,
// its matches and the rowBasis are the same and the caret, the selection and a
// table's live cell are elsewhere. The others are drawn from something that
// can change without them: a picture that loads, a diagram that is rendered,
// the notes a query finds, a board's filter, the note's headings, the list item
// a paragraph is in.
func keepsHeight(b *Block) bool {
	switch b.Kind {
	case Paragraph:
		return b.Indent == 0
	case Image, Media:
		return false
	case Code:
		return !isToc(b) && !isBoard(b) && !isQuery(b) && !isMermaid(b)
	}
	return true
}

// measure brings the top and height of every row up to date at the current
// width.
func (e *Editor) measure() {
	d, r := e.Doc, &e.rows
	n := len(d.Blocks)
	// from is the first row that may have moved or changed height, and gone
	// whether a block may have left the note.
	from, gone := n, false
	if basis := e.rowBasis(); !r.known || basis != r.basis {
		r.basis = basis
		r.blocks = slices.Clone(d.Blocks)
		r.keeps = make([]bool, n)
		e.heights = make([]float32, n)
		from, gone = 0, true
	} else if len(r.blocks) != n {
		from, gone = e.alignRows(), true
	}

	caret, selFrom, selTo := e.caretRows()
	tops := e.tops
	// No row has a top while the heights are worked out (rowTop), and until
	// they all are, what is known is half of the old and half of the new: a
	// query or a picture that panics here leaves every row to be measured.
	e.tops, r.known = e.tops[:0], false
	for i := range d.Blocks {
		b := &d.Blocks[i]
		apart := i != caret && (i < selFrom || i > selTo) && !e.rowInUse(b.ID)
		if apart && r.keeps[i] && *b == r.blocks[i] && !r.changed[b.ID] {
			continue
		}
		h := e.rowHeight(i)
		if h != e.heights[i] || b.Kind != r.blocks[i].Kind {
			e.heights[i] = h
			from = min(from, i)
		}
		gone = gone || b.ID != r.blocks[i].ID
		r.blocks[i], r.keeps[i] = *b, apart && keepsHeight(b)
	}
	space := e.measureContainers()
	if r.contained || space != nil {
		from = 0
	}
	r.contained = space != nil
	e.tops, r.known = e.stackRows(tops, from, space), true
	r.changed = nil

	e.pruneDiagrams()
	if gone {
		e.forgetGoneBlocks()
	}
	e.afterMeasure()
}

// alignRows fits what is known of the rows to a list of blocks that has
// become longer or shorter: the rows before and after the part that changed
// keep what is known of them, and measure finds which of the rows between
// hold another block than they did. It answers the first of those.
func (e *Editor) alignRows() int {
	r, now := &e.rows, e.Doc.Blocks
	was := r.blocks
	head, tail := realign.Ends(len(was), len(now), func(i, j int) bool { return was[i] == now[j] })
	before, after := len(was)-head-tail, len(now)-head-tail
	r.blocks = realign.Respan(r.blocks, head, before, after)
	r.keeps = realign.Respan(r.keeps, head, before, after)
	e.heights = realign.Respan(e.heights, head, before, after)
	return head
}

// caretRows are the row with the caret, -1 for none, and the rows the
// selection is in, from the first to the last, as layout reads both.
func (e *Editor) caretRows() (caret, selFrom, selTo int) {
	d := e.Doc
	caret, selFrom, selTo = -1, 0, -1
	if d.Focused {
		caret = d.Index(d.Caret.Block)
	}
	if d.HasSelection() {
		a, b := d.SelRange()
		selFrom, selTo = d.Index(a.Block), d.Index(b.Block)
	}
	return caret, selFrom, selTo
}

// rowInUse reports whether block id is a table with a live cell or a column
// being dragged.
func (e *Editor) rowInUse(id int64) bool {
	return e.tableCellIn(id) || e.tableResize != nil && e.tableResize.blockID == id
}

// stackRows gives each row from from on its top, below the rows above it:
// their heights, the containers drawn after them and the space between.
func (e *Editor) stackRows(tops []float32, from int, space map[int]float32) []float32 {
	n := len(e.heights)
	if len(tops) > n {
		tops = tops[:n]
	} else {
		tops = append(tops, make([]float32, n-len(tops))...)
	}
	if from >= n {
		return tops
	}
	// The space under the row above can change with the kind of the first
	// row that did.
	from = max(0, from-1)
	y := e.margin()
	if from > 0 {
		y = tops[from]
	}
	gap, tight := e.gap(), e.seams.tightRows()
	for i := from; i < n; i++ {
		tops[i] = y
		if tight {
			gap = e.gapAfter(i)
		}
		y += e.heights[i] + space[i] + gap
	}
	return tops
}

// forgetGoneBlocks drops what is kept for blocks that have left the note:
// their layouts, once there are many, and how far across they were scrolled.
func (e *Editor) forgetGoneBlocks() {
	n := len(e.Doc.Blocks)
	layouts := len(e.layouts) > 2*n+16
	if !layouts && len(e.codeScroll)+len(e.boardScroll) == 0 {
		return
	}
	live := make(map[int64]bool, n)
	for i := range e.Doc.Blocks {
		live[e.Doc.Blocks[i].ID] = true
	}
	if layouts {
		maps.DeleteFunc(e.layouts, func(id int64, _ cachedLayout) bool { return !live[id] })
	}
	gone := func(id int64, _ float32) bool { return !live[id] }
	maps.DeleteFunc(e.codeScroll, gone)
	maps.DeleteFunc(e.boardScroll, gone)
}
