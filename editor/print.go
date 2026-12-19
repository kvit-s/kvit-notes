package editor

// Printing a note to pages, for PDF export: the note laid out at the width
// of a page's text, cut into pages, each page drawn as the editor draws the
// note, without the caret, the gutter, the page's side margins or the
// controls a reader presses on screen (a code panel's language menu and
// Copy, a callout's fold arrow and colour dot, a task board's buttons, a web
// page card's Load preview).
//
// A page ends at the lowest place on it where the note may be cut: between
// two rows, between two lines of a row's text (a paragraph, a list item, a
// quote, a callout's body, a code block), between two rows of a table's
// grid, inside a row of the grid between two lines of its cells, where no
// cell's line is cut, or between two rows of a task board's columns
// (boardprint.go). Both pages draw the grid's rule at a cut through a table,
// so the table is closed at the foot of one page and at the head of the
// next, and the page below draws the table's header row again at its top, as
// it does the names of a board's columns at a cut through them. Some cuts are made only when no other fits on the page: one after a
// heading, which would leave it at the foot of a page without what it
// introduces; one that leaves a single line of a block's text or of a
// table's cell on either side, or fewer lines than a drop cap spans; one
// inside a heading; one inside a row of a task board's columns; and one
// after a table's header row, which would leave the header without a row
// under it. Only a single line taller than a whole page, a table's header
// row, or a row drawn whole such as a picture or a diagram, is cut where
// the page ends.

import (
	"slices"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// Page is one page's part of the note, from one y to another in the laid
// out note. A page may end above where the next one starts, when the space
// between two rows does not fit on it, and pages overlap at a cut through a
// table: the page above ends below the cut by the width of the table's
// rule, which both pages draw, and the page below starts above it by the
// height of the header row it draws there (Paginate).
type Page struct{ From, To float32 }

// pageCut is a place where the note may be cut into two pages.
type pageCut struct {
	// fit is how far down the page above must reach to hold what is above
	// the cut, end where that page ends, at most its height below its top,
	// and start where what the page below holds starts.
	fit, end, start float32
	// avoid is a cut made only when no other fits on the page, and card one
	// of those through a task board's card, made only when no other of them
	// fits either.
	avoid, card bool
	// head is the height of what the page below draws again above what it
	// holds: the header row of the table the cut is inside, or the names of
	// the task board's columns it goes through. block is that table's or
	// board's block id; head is 0 for any other cut.
	head  float32
	block int64
}

// pageHead is what a page draws again at its top: the header row of a table
// or the column names of a task board, the block's id and the height.
type pageHead struct {
	block  int64
	height float32
}

// Paginate lays the note out at a width and cuts it into pages of a height.
// A page that starts inside a table's rows draws the table's header row
// again at its top, unless the header row is taller than a quarter of the
// page: its From is then the height of the header row above where what it
// holds starts, so To - From is still the height it is drawn at and a point
// of the note below that is From below the page's top.
func (e *Editor) Paginate(width, height float32) []Page {
	e.Printing = true
	e.Doc.Focused = false
	e.measureAt(width)
	if e.pageHeads == nil || e.headsWidth != e.laidWidth {
		e.pageHeads, e.headsWidth = map[Page]pageHead{}, e.laidWidth
	}
	total := e.total()
	if height <= 0 {
		// No page has room for anything: the note is one page.
		return []Page{{0, total}}
	}
	cuts := e.pageCuts()
	var pages []Page
	// from is the page's top, and at where what it holds starts: below
	// the head it draws again, or at from.
	from, at := float32(0), float32(0)
	var block int64
	add := func(p Page) {
		if at > from {
			e.pageHeads[p] = pageHead{block, at - from}
		}
		pages = append(pages, p)
	}
	next := 0 // the first cut below where the page's content starts
	for total-from > height {
		limit := from + height
		for next < len(cuts) && cuts[next].start <= at {
			next++
		}
		best, avoid, card := -1, -1, -1
		for k := next; k < len(cuts) && cuts[k].fit <= limit; k++ {
			switch {
			case cuts[k].card:
				card = k
			case cuts[k].avoid:
				avoid = k
			default:
				best = k
			}
		}
		if best < 0 {
			best = avoid
		}
		if best < 0 {
			best = card
		}
		if best < 0 {
			// What starts the page and is taller than a page is cut where
			// the page ends.
			add(Page{from, limit})
			from, at = limit, limit
			continue
		}
		c := cuts[best]
		add(Page{from, min(c.end, limit)})
		from, at = c.start, c.start
		if c.head > 0 && c.head <= height/4 {
			from, block = c.start-c.head, c.block
		}
	}
	if len(e.tops) == 0 || total > from {
		add(Page{from, max(total, from)})
	}
	return pages
}

// pageCuts is every place the note may be cut into pages, top to bottom:
// before each row but the first, and inside a row as rowCuts gives.
func (e *Editor) pageCuts() []pageCut {
	var cuts []pageCut
	for i := range e.tops {
		if i > 0 {
			bottom := e.tops[i-1] + e.heights[i-1]
			cuts = append(cuts, pageCut{fit: bottom, end: e.tops[i], start: e.tops[i],
				avoid: e.Doc.Blocks[i-1].Kind.IsHeading()})
		}
		cuts = append(cuts, e.rowCuts(i)...)
	}
	return cuts
}

// rowCuts gives where row i may be cut inside it, top to bottom: a table's
// as gridCuts gives, a task board's as boardCuts gives, and in a row of text,
// at the top of each line but the first. A row drawn as a whole, such as a
// picture, a diagram, an equation or a folded callout, has none.
func (e *Editor) rowCuts(i int) []pageCut {
	b := &e.Doc.Blocks[i]
	if g, ok := e.tableShowsGrid(i); ok {
		return e.gridCuts(i, g)
	}
	if e.boardShows(i) {
		return e.boardCuts(i)
	}
	if b.Kind == Divider || e.tocShows(i) || e.queryShows(i) ||
		(b.Kind == Callout && !e.calloutOpen(b)) {
		return nil
	}
	if _, ok := e.diagramHeight(i); ok {
		return nil
	}
	if _, ok := e.mathHeight(i); ok {
		return nil
	}
	if _, ok, _ := e.pictureBlock(i); ok {
		return nil
	}
	head := 2
	if lines, ok := e.dropCap(b); ok {
		head = max(head, lines)
	}
	l := e.layout(i)
	top, lines := e.textOrigin(i).Y, l.lines()
	var cuts []pageCut
	for k := 1; k < lines; k++ {
		_, _, y, _ := l.text.LineBounds(k)
		cuts = append(cuts, pageCut{fit: top + y, end: top + y, start: top + y,
			avoid: k < head || lines-k < 2 || b.Kind.IsHeading()})
	}
	return cuts
}

// gridCuts gives where table row i may be cut inside its grid, top to
// bottom: between two of its rows, where the page above ends below the
// rule between them, and inside a row but the header row between two lines
// of its cells. A cut inside a row is at the top of a line of one of its
// cells that cuts no line of the others, and DrawPage draws a rule at it on
// both pages.
func (e *Editor) gridCuts(i int, g *grid) []pageCut {
	var cuts []pageCut
	rule, pad, id := e.px(gridLineSize), e.px(cellPadY), e.Doc.Blocks[i].ID
	y := e.gridOrigin(i).Y
	for r, h := range g.rowsH {
		if r == 0 {
			// The header row is never cut, but where the page ends.
			y += h
			continue
		}
		// The cut after the header row leaves it alone.
		cuts = append(cuts, pageCut{fit: y + rule, end: y + rule, start: y, avoid: r == 1,
			head: g.rowsH[0], block: id})
		for _, at := range cellCuts(g.cells[r]) {
			cut := y + pad + at.y
			// One leaving fewer than two lines of a cell on either side is
			// made only when no other fits.
			cuts = append(cuts, pageCut{fit: cut + rule, end: cut + rule, start: cut,
				avoid: at.above < 2 || at.below < 2, head: g.rowsH[0], block: id})
		}
		y += h
	}
	return cuts
}

// cellCut is a place in a row of a table's grid, below the top of its
// cells' text, where no cell's line is cut, with the most lines a cell has
// above it and below it.
type cellCut struct {
	y            float32
	above, below int
}

// cellCuts gives the places a row of cells may be cut between lines, top to
// bottom: the top of each line of a cell but its first, where every other
// cell is between two lines or past its last.
func cellCuts(cells []*text.Layout) []cellCut {
	const near = 0.01
	var ys []float32
	for _, l := range cells {
		for k := 1; k < l.LineCount(); k++ {
			_, _, top, _ := l.LineBounds(k)
			ys = append(ys, top)
		}
	}
	slices.Sort(ys)
	var cuts []cellCut
	for n, y := range ys {
		if n > 0 && y-ys[n-1] < near {
			continue
		}
		at, ok := cellCut{y: y}, true
		for _, l := range cells {
			above, below := 0, 0
			for k := range l.LineCount() {
				_, _, top, h := l.LineBounds(k)
				switch {
				case top+h <= y+near:
					above++
				case top >= y-near:
					below++
				default:
					ok = false
				}
			}
			at.above, at.below = max(at.above, above), max(at.below, below)
		}
		if ok {
			cuts = append(cuts, at)
		}
	}
	return cuts
}

// DrawPage draws one page's part of the note with its top at the canvas's
// origin, under the header row of the table, or the names of the task board's
// columns, it starts inside when Paginate gave it them.
func (e *Editor) DrawPage(gc *unison.Canvas, p Page) {
	gc.Save()
	defer gc.Restore()
	gc.ClipRect(geom.NewRect(0, 0, e.width(), p.To-p.From), pathop.Intersect, true)
	at := p.From
	if i, head, ok := e.headOf(p); ok {
		// The head with its top at the page's top, and what the page holds
		// below it.
		at += head
		gc.Save()
		gc.ClipRect(geom.NewRect(0, 0, e.width(), head), pathop.Intersect, true)
		if g, ok := e.tableShowsGrid(i); ok {
			gc.Translate(geom.NewPoint(0, -e.gridOrigin(i).Y))
			e.drawGrid(gc, i, g)
		} else {
			e.drawColumnNames(gc, i, at)
		}
		gc.Restore()
		gc.ClipRect(geom.NewRect(0, head, e.width(), p.To-at), pathop.Intersect, true)
	}
	gc.Translate(geom.NewPoint(0, -p.From))
	for i := range e.tops {
		if e.tops[i] >= p.To || e.tops[i]+e.heights[i] <= at {
			continue
		}
		e.drawRow(gc, i)
		if g, ok := e.tableShowsGrid(i); ok {
			e.drawGridCut(gc, i, g, p.To-e.px(gridLineSize))
			e.drawGridCut(gc, i, g, at)
		}
	}
}

// headOf is the table or the task board whose header row or column names
// page p draws again at its top, and their height, when Paginate gave it them
// at the width the note is laid out at.
func (e *Editor) headOf(p Page) (i int, height float32, ok bool) {
	head, ok := e.pageHeads[p]
	if !ok || e.headsWidth != e.laidWidth {
		return 0, 0, false
	}
	if i = e.Doc.Index(head.block); i < 0 {
		return 0, 0, false
	}
	_, table := e.tableShowsGrid(i)
	return i, head.height, table || e.boardShows(i)
}

// drawGridCut draws the rule a table's grid has between two rows across it
// at y, where a page's edge cuts one of its rows, so the grid is closed at
// the foot of the page above and at the head of the page below. A page's
// edge between two rows has the grid's own rule.
func (e *Editor) drawGridCut(gc *unison.Canvas, i int, g *grid, y float32) {
	const near = 0.01
	o := e.gridOrigin(i)
	top := o.Y
	for _, h := range g.rowsH {
		if y > top+near && y < top+h-near {
			e.fill(gc, geom.NewRect(o.X, y, g.width(), e.px(gridLineSize)), e.tok().Border)
			return
		}
		top += h
	}
}
