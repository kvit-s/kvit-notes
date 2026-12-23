package editor

// Sideways scrolling for a task board wider than the note: its columns stop
// getting narrower at boardColMin, and a board with more of them than fit
// scrolls inside its block, as a code block's long lines do (codescroll.go),
// with the same scrollbar, wheel and scrollbar drag. The offset is kept apart
// from the block's code offset, since the block shows its Markdown while the
// caret is in it.
//
// Everything that maps a point to a card or a column goes through
// boardOrigin, which follows the offset, and refuses a point outside the view
// (inBoardView). A card or a column dragged to either side of the view
// scrolls the board there, for as long as the pointer stays.

import (
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// The scrolling of a board while something is dragged on it, in design
// pixels: how near a side of the view the pointer has to be, and how far each
// step goes.
const (
	boardEdge     = 28
	boardEdgeStep = 6
)

// boardBarGap is the space between a board's bottom edge and its scrollbar,
// in design pixels: room for the card under the pointer to grow by a line, so
// the scrollbar stays where it is while the pointer goes to it.
const boardBarGap = boardChipH + 4 - boardPad + 2

// boardEdgeEvery is the time between two such steps.
const boardEdgeEvery = 16 * time.Millisecond

// boardScrolls reports whether block i is a board drawn as its columns and
// wider than the note's text.
func (e *Editor) boardScrolls(i int) bool {
	return !e.Printing && i >= 0 && i < len(e.Doc.Blocks) && e.boardShows(i) && e.board(i).width > e.boardRoom(i)+0.5
}

// boardRoom is the width block i's board is laid out for and seen through.
func (e *Editor) boardRoom(i int) float32 { return e.bodyRight() - e.rowLeft(i) }

// boardView is the part of the editor block i's board is seen through.
func (e *Editor) boardView(i int) geom.Rect {
	return geom.NewRect(e.rowLeft(i), e.tops[i], e.boardRoom(i), e.heights[i])
}

// inBoardView reports whether where is on block i's board as it is seen,
// rather than beside it, where a column scrolled out of view lies.
func (e *Editor) inBoardView(i int, where geom.Point) bool {
	v := e.boardView(i)
	return where.X >= v.X && where.X < v.Right()
}

// boardBarRect is the scrollbar track under block i's board, from the first
// column's left edge, or false when the board fits.
func (e *Editor) boardBarRect(i int) (geom.Rect, bool) {
	if !e.boardScrolls(i) {
		return geom.Rect{}, false
	}
	v := e.boardView(i)
	pad := e.px(boardPad)
	return geom.NewRect(v.X+pad, e.tops[i]+e.px(codeRowTop)+e.boardBarTop(i), v.Width-2*pad, e.px(codeBarH)), true
}

// boardBarTop is how far below its top a board's scrollbar is.
func (e *Editor) boardBarTop(i int) float32 { return e.board(i).rest + e.px(boardBarGap) }

// revealColumn scrolls block i's board so a column shows, moving the board as
// little as it can.
func (e *Editor) revealColumn(i, col int) {
	if !e.boardScrolls(i) {
		return
	}
	cols := e.board(i).cols
	if col < 0 || col >= len(cols) {
		return
	}
	r, id, pad := cols[col].r, e.Doc.Blocks[i].ID, e.px(boardPad)
	scroll := max(e.codeScrollOf(id), r.Right()+pad-e.boardRoom(i))
	e.setCodeScroll(id, min(scroll, r.X-pad))
}

// placeBoardField is where a field or a picker over a board goes: at r, at
// least width wide, and inside the window's right edge.
func placeBoardField(bounds, r geom.Rect, width, height float32) geom.Rect {
	w := max(r.Width, width)
	return geom.NewRect(max(bounds.X, min(r.X, bounds.Right()-w)), r.Y, w, height)
}

// endBoardFields closes what is open over a board, before the board moves
// under it: a card's or a column's field keeps what was typed.
func (e *Editor) endBoardFields() {
	if done := e.boardField; done != nil {
		e.boardField = nil
		done()
	}
	e.closeTagEdit()
	e.closeDuePicker()
}

// boardDragged is the board a card or a column is being dragged on and where
// the pointer is, or false.
func (e *Editor) boardDragged() (i int, at geom.Point, ok bool) {
	var id int64
	switch {
	case e.cardDrag != nil && e.cardDrag.active:
		id, at = e.cardDrag.block, e.cardDrag.at
	case e.colDrag != nil && e.colDrag.active:
		id, at = e.colDrag.block, e.colDrag.at
	default:
		return 0, at, false
	}
	i = e.Doc.Index(id)
	return i, at, i >= 0
}

// boardDragPoint is a pointer dragging something on block i's board, kept
// inside the view of a board that scrolls, so a drag past the view goes to
// the column at its edge.
func (e *Editor) boardDragPoint(i int, where geom.Point) geom.Point {
	if e.boardScrolls(i) {
		v := e.boardView(i)
		where.X = min(max(where.X, v.X), v.Right()-1)
	}
	return where
}

// scrollDraggedBoard scrolls the board by a step when the pointer drags
// something at a side of its view, and reports whether it moved.
func (e *Editor) scrollDraggedBoard() bool {
	i, at, ok := e.boardDragged()
	if !ok || !e.boardScrolls(i) {
		return false
	}
	v, id := e.boardView(i), e.Doc.Blocks[i].ID
	before := e.codeScrollOf(id)
	switch {
	case at.X > v.Right()-e.px(boardEdge):
		e.setCodeScroll(id, before+e.px(boardEdgeStep))
	case at.X < v.X+e.px(boardEdge):
		e.setCodeScroll(id, before-e.px(boardEdgeStep))
	}
	return e.codeScrollOf(id) != before
}

// keepScrollingBoard scrolls the board step after step while the pointer
// stays at a side of it with something dragged, and has the drag follow.
func (e *Editor) keepScrollingBoard() {
	if e.boardScrolling || !e.scrollDraggedBoard() {
		return
	}
	e.boardScrolling = true
	unison.InvokeTaskAfter(func() {
		e.boardScrolling = false
		if _, at, ok := e.boardDragged(); ok {
			if e.cardDrag != nil {
				e.dragCard(at)
			} else {
				e.dragColumn(at)
			}
			e.MarkForRedraw()
		}
	}, boardEdgeEvery)
}
