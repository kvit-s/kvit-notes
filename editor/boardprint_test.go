package editor

// A task board on paper: every column on the page, and pages cut where they
// cut nothing of it.

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/text"
)

// The width of an A4 page's text as Kvit Notes prints it, and of a letter
// page's as Kvit Works does.
const (
	paperA4     = 483
	paperLetter = 666.7
)

// longBoard has columns of so many cards each, of different heights: a title
// of one line or several, labels, a description and the day it was added.
func longBoard(columns ...int) string {
	var b strings.Builder
	b.WriteString("```kanban\n")
	for c, n := range columns {
		fmt.Fprintf(&b, "## Column %d\n", c+1)
		for k := range n {
			fmt.Fprintf(&b, "- [ ] Card %d", k+1)
			switch (k + c) % 4 {
			case 1:
				b.WriteString(" with a title that takes two lines or three #label")
			case 2:
				b.WriteString(" <!-- created:2026-12-01 -->\n  What the card is about, which takes a few lines in a column")
			case 3:
				b.WriteString(" #one #another #onemore")
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("```\n")
	return b.String()
}

// Columns that do not fit beside each other on paper go below, in their
// order, with every one inside the page and none over another.
func TestPrintedBoardShowsEveryColumn(t *testing.T) {
	for _, page := range []struct {
		width           float32
		columns, beside int
	}{
		{paperA4, 2, 2}, {paperA4, 3, 3}, {paperA4, 4, 3}, {paperA4, 5, 3}, {paperA4, 7, 3},
		{paperLetter, 4, 4}, {paperLetter, 5, 4}, {paperLetter, 9, 4}, {100, 2, 1},
	} {
		t.Run(fmt.Sprintf("%d columns at %g", page.columns, page.width), func(t *testing.T) {
			cards := make([]int, page.columns)
			for c := range cards {
				cards[c] = 1 + (page.columns-c)/2 // each row shorter than the last
			}
			s, e := openEditor(t, longBoard(cards...)+"\nAfter.\n")
			s.Do(func() {
				defer func() { e.Printing = false }()
				e.Paginate(page.width, 700)
				bl := e.board(0)
				if len(bl.cols) != page.columns {
					t.Errorf("%d columns are laid out", len(bl.cols))
					return
				}
				for c, cb := range bl.cols {
					if right := e.boardOrigin(0).X + cb.r.Right(); right > e.width() && page.width > 150 {
						t.Errorf("column %d ends at %g, past the page's %g", c+1, right, e.width())
					}
					if c == 0 {
						continue
					}
					prev := bl.cols[c-1].r
					if c%page.beside != 0 {
						if cb.r.Y != prev.Y || cb.r.X < prev.Right() {
							t.Errorf("column %d is at %v, want it right of %v", c+1, cb.r, prev)
						}
						continue
					}
					above := float32(0)
					for k := c - page.beside; k < c; k++ {
						above = max(above, bl.cols[k].r.Bottom())
					}
					if cb.r.X != bl.cols[0].r.X || abs32(cb.r.Y-above-e.px(boardColGap)) > 0.01 {
						t.Errorf("column %d is at %v, want it under the row that ends at %g", c+1, cb.r, above)
					}
				}
				for _, c := range bl.cards {
					if r := bl.cols[c.col].r; !r.Contains(c.r) {
						t.Errorf("card %d of column %d is at %v, outside its column %v", c.index+1, c.col+1, c.r, r)
					}
				}
				if last := bl.cols[len(bl.cols)-1].r.Bottom(); e.tops[1] < e.boardOrigin(0).Y+last {
					t.Errorf("the paragraph after the board is at %g, over its last column, which ends at %g", e.tops[1], last)
				}
			})
		})
	}
}

// A page with room for the first row of a board's columns and not the second
// has the first, and the next page starts with the second.
func TestPageEndsBetweenRowsOfColumns(t *testing.T) {
	s, e := openEditor(t, "# Title\n\n"+longBoard(3, 2, 2, 3, 2)+"\nAfter.\n")
	s.Do(func() {
		defer func() { e.Printing = false }()
		e.Paginate(paperA4, 1<<20)
		bl, top := e.board(1), e.boardOrigin(1).Y
		first, second := top+bl.cols[0].r.Bottom(), top+bl.cols[3].r.Y
		pages := e.Paginate(paperA4, first+40)
		if len(pages) != 2 || pages[0].To < first || pages[1].From < first || pages[1].From > second {
			t.Errorf("the pages are %v, want the second to start between %g and %g", pages, first, second)
		}
	})
}

// A page ends between two rows of a board's columns when one ends on it, and
// otherwise cuts no line of a card, and no card where there is a place
// between cards.
func TestPrintedBoardIsCutBetweenColumnsAndCards(t *testing.T) {
	s, e := openEditor(t, "# Title\n\n"+longBoard(4, 6, 3, 5, 2)+"\nAfter.\n\n"+longBoard(40, 37, 12)+"\n"+longBoard(60)+"\nThe end.\n")
	s.Do(func() {
		defer func() { e.Printing = false }()
		e.Paginate(paperA4, 700)
		for i := range e.tops {
			if !e.boardShows(i) {
				continue
			}
			// No cut leaves the columns' names with no card under them, or
			// a border of one row of columns on the page of another.
			bl := e.board(i)
			for _, cut := range e.boardCuts(i) {
				y := cut.start - e.boardOrigin(i).Y
				for _, cb := range bl.cols {
					if y > cb.r.Y-1 && y < cb.head.Bottom()+e.px(boardBox) || abs32(y-cb.r.Bottom()) < 1 {
						t.Errorf("a cut at %g is at the names or the border of the column at %v", y, cb.r)
					}
				}
			}
		}
		for height := float32(330); height < 1100; height += 23 {
			pages := e.Paginate(paperA4, height)
			checkPages(t, e, pages, height)
			for n, p := range pages[1:] {
				at, before := holds(e, p), holds(e, pages[n])
				i := e.blockAt(at)
				if !e.boardShows(i) || abs32(at-e.tops[i]) < 0.01 {
					continue
				}
				// What the cut goes through, and whether a better one fits.
				bl, y := e.board(i), at-e.boardOrigin(i).Y
				inRow, inCard := false, false
				for _, cb := range bl.cols {
					inRow = inRow || (cb.r.Y < y && y < cb.r.Bottom())
				}
				for _, c := range bl.cards {
					inCard = inCard || (c.r.Y < y && y < c.r.Bottom())
				}
				if inCard && len(bl.cols) == 1 {
					t.Errorf("at %g page %d holds from %g, through a card of a board of one column", height, n+2, at)
				}
				for _, cut := range e.boardCuts(i) {
					if cut.start <= before || cut.fit > pages[n].From+height {
						continue
					}
					if (inRow && !cut.avoid) || (inCard && !cut.card) {
						t.Errorf("at %g page %d holds from %g, through a column (%v) or a card (%v), and %+v fits", height, n+2, at, inRow, inCard, cut)
						return
					}
				}
			}
		}
	})
}

// A page that goes on with a row of columns draws again, at its top, the
// names of those with cards on it, as they are over the columns, and nothing
// over a column that ended before.
func TestColumnNamesRepeatOnEachPage(t *testing.T) {
	s, e := openEditor(t, "# Title\n\n"+longBoard(40, 37, 12, 30)+"\nAfter.\n")
	s.Do(func() {
		defer func() { e.Printing = false }()
		pages := e.Paginate(paperA4, 730)
		bl, o := e.board(1), e.boardOrigin(1)
		half := e.px(boardColGap) / 2
		high := half + bl.cols[0].head.Height
		named, ended := 0, 0
		for n, p := range pages {
			at := holds(e, p)
			_, _, ok := e.headOf(p)
			cut := slices.IndexFunc(bl.cols, func(cb colBox) bool { return cb.r.Y < at-o.Y && at-o.Y < cb.r.Bottom() })
			inside := cut >= 0
			if ok != inside {
				t.Errorf("page %d holds from %g, inside a column %v, has names %v", n+1, at, inside, ok)
			}
			if !inside || !ok {
				continue
			}
			if abs32(at-p.From-high) > 0.01 {
				t.Errorf("page %d holds from %g below its top, want %g", n+1, at-p.From, high)
			}
			img := pageImage(t, e, p)
			for c, cb := range bl.cols {
				if cb.r.Y != bl.cols[cut].r.Y {
					continue // a column of another row
				}
				goesOn := slices.ContainsFunc(bl.cards, func(b cardBox) bool { return b.col == c && o.Y+b.r.Bottom() > at })
				top := o.Y + cb.r.Y - half
				want := pageImage(t, e, Page{top, top + high})
				same, blank := true, true
				for y := range int(high) {
					for x := int(o.X + cb.r.X); x < int(o.X+cb.r.Right()); x++ {
						got := img.NRGBAAt(x, y)
						same = same && sameColour(got, text.Color(want.NRGBAAt(x, y)))
						blank = blank && got == color.NRGBA{R: 255, G: 255, B: 255, A: 255}
					}
				}
				if goesOn {
					named++
				} else {
					ended++
				}
				if same != goesOn || blank == goesOn {
					t.Errorf("page %d: column %d goes on %v, its name is drawn %v, its place is blank %v", n+1, c+1, goesOn, same, blank)
				}
			}
		}
		if named < 3 || ended < 1 {
			t.Errorf("%d names were drawn again and %d columns had ended, want both: %v", named, ended, pages)
		}
		// Pages hardly taller than four times the names draw none.
		for _, p := range e.Paginate(paperA4, 4*high-1) {
			if _, _, ok := e.headOf(p); ok {
				t.Errorf("a page of %g draws names of %g again: %v", 4*high-1, high, p)
			}
		}
	})
}
