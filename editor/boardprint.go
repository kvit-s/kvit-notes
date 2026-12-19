package editor

// A task board on paper. Paper does not scroll, so the columns that do not
// fit beside each other go in further rows below, in their order, and a page
// ends between two rows of columns where it can. A row of columns taller than
// a page is cut between two of its cards, or, where no such place fits on the
// page, through a card between two lines of its text; the page below then has
// the names of the columns that go on to it at its top.

import (
	"slices"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/pathop"
)

// printedColumns is how many of a board's n columns go beside each other on
// paper, in a width, and how wide each is; colW is their width when all of
// them do.
func (e *Editor) printedColumns(n int, width, colW float32) (int, float32) {
	pad, gap, least := e.px(boardPad), e.px(boardColGap), e.px(boardColMin)
	fit := max(1, int((width-pad+gap)/(least+gap)))
	if n <= fit {
		return n, colW
	}
	return fit, max(least, min(e.px(boardColW), (width-2*pad-float32(fit-1)*gap)/float32(fit)))
}

// descTop is where a card's description is drawn: at its foot, over the days
// it was added and changed.
func (e *Editor) descTop(c *cardBox) float32 {
	_, h := c.desc.Size()
	y := c.r.Bottom() - e.px(boardCardPad) - h
	if c.foot != "" {
		y -= e.px(boardFootH)
	}
	return y
}

// cardLines is every line a card draws, top to bottom, none of which a page
// may cut: its title's with the done box, its chips, its description's and
// the days at its foot.
func (e *Editor) cardLines(c *cardBox) []geom.Rect {
	lines := []geom.Rect{c.box}
	for k := range c.title.LineCount() {
		_, _, y, h := c.title.LineBounds(k)
		lines = append(lines, geom.NewRect(c.r.X, c.r.Y+e.px(boardCardPad)+y, c.r.Width, h))
	}
	for _, ch := range c.chips {
		lines = append(lines, ch.r)
	}
	if c.desc != nil {
		top := e.descTop(c)
		for k := range c.desc.LineCount() {
			_, _, y, h := c.desc.LineBounds(k)
			lines = append(lines, geom.NewRect(c.r.X, top+y, c.r.Width, h))
		}
	}
	if c.foot != "" {
		h := e.px(boardFootH)
		lines = append(lines, geom.NewRect(c.r.X, c.r.Bottom()-e.px(boardCardPad)-h, c.r.Width, h))
	}
	return lines
}

// boardCuts gives where a printed board, row i, may be cut, top to bottom:
// between two rows of its columns, and inside a row of columns where the cut
// goes through no card's line, which is made only when no cut between rows
// fits, and through a card only when none between cards does either.
func (e *Editor) boardCuts(i int) []pageCut {
	const near = 0.01
	bl, top, id := e.board(i), e.boardOrigin(i).Y, e.Doc.Blocks[i].ID
	var cuts []pageCut
	bottom := float32(0) // the bottom of the row of columns above
	for from := 0; from < len(bl.cols); {
		// The columns from..to are beside each other.
		to, row := from, bl.cols[from].r
		for to < len(bl.cols) && bl.cols[to].r.Y == row.Y {
			row = row.Union(bl.cols[to].r)
			to++
		}
		if from > 0 {
			// Halfway between the rows, so neither page has a border of the
			// other's columns.
			y := top + (bottom+row.Y)/2
			cuts = append(cuts, pageCut{fit: top + bottom + e.px(1), end: y, start: y})
		}
		var cards, lines []geom.Rect
		var ys []float32
		for k := range bl.cards {
			c := &bl.cards[k]
			if c.col < from || c.col >= to {
				continue
			}
			cards = append(cards, c.r)
			if k > 0 && bl.cards[k-1].col == c.col {
				ys = append(ys, c.r.Y-e.px(boardCardGap)/2)
			}
			all := e.cardLines(c)
			lines = append(lines, all...)
			for _, l := range all[1:] {
				ys = append(ys, l.Y)
			}
		}
		through := func(rects []geom.Rect, y float32) bool {
			return slices.ContainsFunc(rects, func(r geom.Rect) bool { return y > r.Y+near && y < r.Bottom()-near })
		}
		slices.Sort(ys)
		for _, y := range slices.Compact(ys) {
			// A cut at the first card's first line would leave the columns'
			// names alone.
			if y > bl.cols[from].head.Bottom()+e.px(boardCardPad)+near && !through(lines, y) {
				cuts = append(cuts, pageCut{fit: top + y, end: top + y, start: top + y,
					avoid: true, card: through(cards, y),
					head: e.px(boardColGap)/2 + bl.cols[from].head.Height, block: id})
			}
		}
		from, bottom = to, row.Bottom()
	}
	return cuts
}

// drawColumnNames draws again, with the top of the gap above them at the
// canvas's origin, the names of the columns of block i's board that a page
// cuts at y and that have cards below it. A column whose last card is above
// has nothing more to name.
func (e *Editor) drawColumnNames(gc *unison.Canvas, i int, y float32) {
	o, half := e.boardOrigin(i), e.px(boardColGap)/2
	for _, c := range e.columnsCut(i, y) {
		r := e.board(i).cols[c].r
		gc.Save()
		gc.ClipRect(geom.NewRect(o.X+r.X-half, 0, r.Width+2*half, half+e.board(i).cols[c].head.Height), pathop.Intersect, true)
		gc.Translate(geom.NewPoint(0, half-o.Y-r.Y))
		e.drawBoard(gc, i)
		gc.Restore()
	}
}

// columnsCut is the columns of block i's board with cards above y and below
// it, or a card y goes through.
func (e *Editor) columnsCut(i int, y float32) []int {
	bl := e.board(i)
	y -= e.boardOrigin(i).Y
	var cut []int
	for c, cb := range bl.cols {
		if cb.r.Y < y && slices.ContainsFunc(bl.cards, func(b cardBox) bool { return b.col == c && b.r.Bottom() > y }) {
			cut = append(cut, c)
		}
	}
	return cut
}
