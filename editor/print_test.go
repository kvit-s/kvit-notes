package editor

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// A printed code panel has no header or footer strip: its code sits as far
// from the panel's top and bottom as from its side, and the row is shorter
// than on screen by what the two strips took.
func TestPrintedCodePanel(t *testing.T) {
	s, e := openEditor(t, "```go\nq := 7\n```\n")
	s.Sync()
	s.Do(func() {
		screen := e.heights[0]
		e.Paginate(500, 700)
		defer func() { e.Printing = false }()
		p, o, h := e.codePanel(0), e.textOrigin(0), e.layout(0).height()
		near := func(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }
		if top, bottom := o.Y-p.Y, p.Bottom()-(o.Y+h); !near(top, e.px(codePadSide)) || !near(bottom, e.px(codePadSide)) {
			t.Errorf("the code is %g from the panel's top and %g from its bottom, want %g", top, bottom, e.px(codePadSide))
		}
		if want := screen - e.px(codeHeader+codeFooter-2*(codePadSide-codeTextPad)); !near(e.heights[0], want) {
			t.Errorf("the printed row is %g high, want %g (%g on screen)", e.heights[0], want, screen)
		}
	})
}

// printNote is a note with a table of 40 rows, a code block of 120 lines and
// a paragraph of about 80 lines at a printed page's width, each under a
// heading.
func printNote() string {
	var b strings.Builder
	b.WriteString("# Printing\n\nWhat a printed copy holds.\n\n## The pieces\n\n| Piece | What it does |\n|---|---|\n")
	for r := range 40 {
		fmt.Fprintf(&b, "| Piece %d | Cutting a note into pages, row %d, which wraps onto a second line at this width |\n", r, r)
	}
	b.WriteString("\n## The code\n\n```go\n")
	for n := range 120 {
		fmt.Fprintf(&b, "line := %d // the %dth line of the code\n", n, n)
	}
	b.WriteString("```\n\n## The text\n\n")
	for w := range 1100 {
		fmt.Fprintf(&b, "word%d ", w)
	}
	b.WriteString("\n\nThe last paragraph.\n")
	return b.String()
}

// pageSpan is a part of the laid-out note that a page must not cut: a line
// of a block's text, of a table's cell or of a task board's card. A page may start at the top of
// one with starts set; a span of no height is only such a place, the top of
// a row of a table's grid.
type pageSpan struct {
	top, bottom float32
	starts      bool
}

// pageSpans lists every line of the note's text, of its tables' cells and of
// its task boards, and the top of every row of a table's grid.
func pageSpans(e *Editor) []pageSpan {
	var spans []pageSpan
	for i := range e.tops {
		if g, ok := e.tableShowsGrid(i); ok {
			y := e.gridOrigin(i).Y
			for r, h := range g.rowsH {
				spans = append(spans, pageSpan{y, y, true})
				for _, l := range g.cells[r] {
					for k := range l.LineCount() {
						_, _, top, lh := l.LineBounds(k)
						top += y + e.px(cellPadY)
						spans = append(spans, pageSpan{top, top + lh, k > 0})
					}
				}
				y += h
			}
			continue
		}
		if e.boardShows(i) {
			// A board's column names and its cards' lines, and the places
			// a page may start in it.
			bl, o := e.board(i), e.boardOrigin(i)
			for _, cb := range bl.cols {
				y := o.Y + cb.r.Y - e.px(boardColGap)/2
				spans = append(spans, pageSpan{o.Y + cb.head.Y, o.Y + cb.head.Bottom(), false}, pageSpan{y, y, true})
			}
			for k := range bl.cards {
				for _, l := range e.cardLines(&bl.cards[k]) {
					spans = append(spans, pageSpan{o.Y + l.Y, o.Y + l.Bottom(), true})
				}
				y := o.Y + bl.cards[k].r.Y - e.px(boardCardGap)/2
				spans = append(spans, pageSpan{y, y, true})
			}
			continue
		}
		l, o := e.layout(i), e.textOrigin(i)
		for k := range l.lines() {
			_, _, top, h := l.text.LineBounds(k)
			spans = append(spans, pageSpan{o.Y + top, o.Y + top + h, k > 0})
		}
	}
	return spans
}

// holds is where what page p holds starts: below the header row of a table
// it draws again at its top, or at its top.
func holds(e *Editor, p Page) float32 {
	if _, head, ok := e.headOf(p); ok {
		return p.From + head
	}
	return p.From
}

// checkPages fails the test when pages cut a line of text or of a table's
// cell that is not itself taller than a page, when a page is taller than
// height, or when a page starts anywhere but at a row's top, a line's top or
// a grid row's top.
func checkPages(t *testing.T, e *Editor, pages []Page, height float32) {
	t.Helper()
	const near = 0.01
	if len(pages) == 0 || pages[0].From != 0 || pages[len(pages)-1].To != e.total() {
		t.Fatalf("at %g the pages %v do not run from 0 to %g", height, pages, e.total())
	}
	spans := pageSpans(e)
	for n, p := range pages {
		at := holds(e, p)
		if p.To-p.From > height+near || p.To <= at {
			t.Errorf("at %g page %d runs from %g to %g, holding from %g", height, n+1, p.From, p.To, at)
		}
		if n == 0 {
			continue
		}
		if prev := pages[n-1]; at < holds(e, prev) || at > prev.To+e.heights[0]+e.px(40) {
			t.Errorf("at %g page %d holds from %g after page %d's %v", height, n+1, at, n, prev)
		}
		ok := false
		for i := range e.tops {
			ok = ok || abs32(at-e.tops[i]) < near
		}
		for _, s := range spans {
			ok = ok || (s.starts && abs32(at-s.top) < near)
		}
		if !ok {
			// A page may start inside a span only when that span is taller
			// than a page, where the page above it ended.
			for _, s := range spans {
				ok = ok || (s.bottom-s.top > height && at > s.top && at < s.bottom &&
					abs32(at-pages[n-1].To) < near)
			}
		}
		if !ok {
			t.Errorf("at %g page %d holds from %g, no row's, line's or grid row's top", height, n+1, at)
		}
	}
	for _, s := range spans {
		if s.bottom-s.top > height {
			continue
		}
		whole := false
		for _, p := range pages {
			whole = whole || (holds(e, p) <= s.top+near && s.bottom <= p.To+near)
		}
		if !whole {
			t.Errorf("at %g the line from %g to %g is cut by the pages %v", height, s.top, s.bottom, pages)
			return
		}
	}
}

// A printed note is cut between the rows of a table's grid and between the
// lines of a code block and a paragraph, never through a line, at a letter
// page's text area as Kvit Works prints it and at many other heights. A
// page cut inside the code or the paragraph keeps two lines or more of it
// on either side, and one inside the table more than its header row.
func TestPagesCutBetweenLinesAndRows(t *testing.T) {
	s, e := openEditor(t, printNote())
	s.Sync()
	s.Do(func() {
		defer func() { e.Printing = false }()
		pages := e.Paginate(666.7, 906.7)
		checkPages(t, e, pages, 906.7)
		if len(pages) < 5 {
			t.Fatalf("the note takes %d pages, want 5 or more", len(pages))
		}
		inside := map[Kind]int{}
		for _, p := range pages[1:] {
			at := holds(e, p)
			i := e.blockAt(at)
			b := &e.Doc.Blocks[i]
			if abs32(at-e.tops[i]) < 0.01 {
				continue
			}
			inside[b.Kind]++
			if g, ok := e.tableShowsGrid(i); ok {
				if at-e.gridOrigin(i).Y < g.rowsH[0]+0.01 {
					t.Errorf("a page holds from %g, leaving the table's header with no row under it", at)
				}
				continue
			}
			l, o := e.layout(i), e.textOrigin(i)
			k := l.text.IndexAt(0, at-o.Y+1)
			line := l.lineOf(k)
			if line < 2 || l.lines()-line < 2 {
				t.Errorf("a page starts at line %d of the %d of block %d (%v)", line, l.lines(), i, b.Kind)
			}
		}
		for _, k := range []Kind{Table, Code, Paragraph} {
			if inside[k] == 0 {
				t.Errorf("no page starts inside the %v block: %v", k, pages)
			}
		}
		// Kvit Works measures a note as one page of a height nothing reaches.
		if whole := e.Paginate(666.7, 1<<20); len(whole) != 1 || whole[0] != (Page{0, e.total()}) {
			t.Errorf("one page of 2^20 is %v, want [{0 %g}]", whole, e.total())
		}
		for h := float32(120); h < 1400; h += 37 {
			checkPages(t, e, e.Paginate(666.7, h), h)
		}
	})
}

// A cut inside a table's grid draws the rule between the two rows on both
// pages: the page above ends below it by the rule's width.
func TestTableCutDrawsTheRuleOnBothPages(t *testing.T) {
	s, e := openEditor(t, printNote())
	s.Sync()
	s.Do(func() {
		defer func() { e.Printing = false }()
		pages := e.Paginate(666.7, 906.7)
		for n, p := range pages[1:] {
			at := holds(e, p)
			i := e.blockAt(at)
			if _, ok := e.tableShowsGrid(i); !ok || abs32(at-e.tops[i]) < 0.01 {
				continue
			}
			if want := at + e.px(gridLineSize); abs32(pages[n].To-want) > 0.01 {
				t.Errorf("the page above a cut at %g in the table ends at %g, want %g", at, pages[n].To, want)
			}
			return
		}
		t.Fatalf("no page starts inside the table: %v", pages)
	})
}

// A heading that would be the last row on a page starts the next page with
// the paragraph it introduces.
func TestHeadingStartsThePageOfWhatFollows(t *testing.T) {
	note := "First paragraph.\n\nSecond paragraph.\n\nThird paragraph.\n\n## A heading\n\nThe paragraph under it.\n"
	s, e := openEditor(t, note)
	s.Sync()
	s.Do(func() {
		defer func() { e.Printing = false }()
		e.Paginate(500, 1<<20)
		const h = 3
		height := e.tops[h] + e.heights[h] + 1
		if e.tops[h+1]+e.heights[h+1] <= height {
			t.Fatalf("the paragraph under the heading fits on the page: %v", e.tops)
		}
		pages := e.Paginate(500, height)
		if len(pages) != 2 || pages[1].From != e.tops[h] || pages[0].To > e.tops[h] {
			t.Errorf("pages %v, want the second to start at the heading's top %g", pages, e.tops[h])
		}
		checkPages(t, e, pages, height)
	})
}

// A heading at the top of a page stays there, alone, when what follows does
// not fit under it, rather than leaving the page empty.
func TestHeadingAtAPageTopStays(t *testing.T) {
	s, e := openEditor(t, "## A heading\n\nThe paragraph under it.\n")
	s.Sync()
	s.Do(func() {
		defer func() { e.Printing = false }()
		e.Paginate(500, 1<<20)
		height := e.tops[1] + e.heights[1] - 1
		if e.heights[1] > height {
			t.Fatalf("the paragraph is taller than a page of %g", height)
		}
		pages := e.Paginate(500, height)
		if len(pages) != 2 || pages[1].From != e.tops[1] {
			t.Errorf("pages %v, want two, the second from the paragraph's top %g", pages, e.tops[1])
		}
		checkPages(t, e, pages, height)
	})
}

// tallRows is a table whose five data rows are each about half a page tall
// at a printed page's width, under a heading, and a paragraph after it.
func tallRows() string {
	var b strings.Builder
	b.WriteString("## The pieces\n\n| Piece | What it does |\n|---|---|\n")
	for r, n := range []string{"Piece", "Cutting a page", "Headings", "Pictures", "Fonts"} {
		fmt.Fprintf(&b, "| %s | %s |\n", n, strings.Repeat(fmt.Sprintf("Row %d explains what the piece does, at length, so that the row is tall. ", r), 16))
	}
	b.WriteString("\nA paragraph after the table.\n")
	return b.String()
}

// A table row taller than the room left on a page is cut between two lines
// of its cells, so the pages fill, and the grid's rule is drawn at the cut
// on both pages.
func TestTallTableRowsAreCutBetweenLines(t *testing.T) {
	s, e := openEditor(t, tallRows())
	s.Sync()
	s.Do(func() {
		defer func() { e.Printing = false }()
		const width, height = 666.7, 906.7
		pages := e.Paginate(width, height)
		checkPages(t, e, pages, height)
		g, ok := e.tableShowsGrid(1)
		if !ok {
			t.Fatal("the table is not drawn as its grid")
		}
		inside := 0
		for n, p := range pages[:len(pages)-1] {
			if fill := p.To - p.From; fill < height-4*e.layout(0).pitch {
				t.Errorf("page %d of %d holds %g of %g: %v", n+1, len(pages), fill, height, pages)
			}
			next := holds(e, pages[n+1])
			top := e.gridOrigin(1).Y
			for _, h := range g.rowsH {
				if next > top+0.01 && next < top+h-0.01 {
					inside++
					// The rule is drawn at the foot of this page and the head
					// of the next, across the grid.
					x := int(e.gridOrigin(1).X + g.width()/2)
					if c := pagePixel(t, e, p, x, p.To-p.From-0.5); !isBorder(e, c) {
						t.Errorf("page %d ends with %v at its foot, not the grid's rule", n+1, c)
					}
					if c := pagePixel(t, e, pages[n+1], x, next-pages[n+1].From+0.5); !isBorder(e, c) {
						t.Errorf("page %d has %v under the header row, not the grid's rule", n+2, c)
					}
				}
				top += h
			}
		}
		if inside == 0 {
			t.Errorf("no page starts inside a row of the table: %v", pages)
		}
	})
}

// pagePixel is the colour page p is drawn with at a point, over white. It is
// read from a picture with several pixels to a point: rows are not a whole
// number of points high with every desktop's fonts, and a line lying between
// two pixels of a smaller picture has its own colour in neither.
func pagePixel(t *testing.T, e *Editor, p Page, x int, y float32) color.NRGBA {
	t.Helper()
	const scale = 4
	return pageImageAt(t, e, p, scale).NRGBAAt(x*scale+scale/2, int(y*scale))
}

// pageImage is page p as drawn, over white.
func pageImage(t *testing.T, e *Editor, p Page) *image.NRGBA {
	t.Helper()
	return pageImageAt(t, e, p, 1)
}

// pageImageAt is page p drawn with scale pixels to a point.
func pageImageAt(t *testing.T, e *Editor, p Page, scale int) *image.NRGBA {
	t.Helper()
	img, err := unison.NewImageFromDrawing(int(e.width())+1, int(p.To-p.From)+1, 72*scale, func(gc *unison.Canvas) {
		gc.DrawRect(geom.NewRect(0, 0, e.width()+1, p.To-p.From+1), unison.White.Paint(gc, geom.Rect{}, paintstyle.Fill))
		e.DrawPage(gc, p)
	})
	if err != nil {
		t.Fatal(err)
	}
	px, err := img.ToNRGBA()
	if err != nil {
		t.Fatal(err)
	}
	return px
}

// isBorder reports whether a colour is the theme's border colour, which
// the grid's rules are drawn in.
func isBorder(e *Editor, c color.NRGBA) bool { return sameColour(c, colour(e.tok().Border)) }

// Each page that starts inside a table draws the table's header row again
// at its top, in the header's colour, with the rows it holds under it,
// while the page the table starts on draws the header once, where it is.
// A header row taller than a quarter of the page is not drawn again.
func TestTableHeaderRepeatsOnEachPage(t *testing.T) {
	s, e := openEditor(t, printNote())
	s.Sync()
	s.Do(func() {
		defer func() { e.Printing = false }()
		e.Paginate(666.7, 1<<20)
		i := slices.IndexFunc(e.Doc.Blocks, func(b Block) bool { return b.Kind == Table })
		g, _ := e.tableShowsGrid(i)
		o := e.gridOrigin(i)
		for _, height := range []float32{906.7, 500} {
			pages := e.Paginate(666.7, height)
			headed := 0
			for n, p := range pages {
				at := holds(e, p)
				inside := at > o.Y+0.01 && at < o.Y+g.height
				if _, _, ok := e.headOf(p); ok != inside {
					t.Errorf("at %g page %d holds from %g, inside the table %v, has a header %v", height, n+1, at, inside, ok)
					continue
				}
				if !inside {
					continue
				}
				headed++
				if want := g.rowsH[0]; abs32(at-p.From-want) > 0.01 {
					t.Errorf("at %g page %d holds from %g below its top, want the header row's %g", height, n+1, at-p.From, want)
				}
				// The header's cell padding, left of its first word, is in
				// the header's colour; the line under the header is the
				// grid's rule.
				if c := pagePixel(t, e, p, int(o.X+3), 3); !sameColour(c, colour(e.tok().ChipBackground)) {
					t.Errorf("at %g page %d has %v at its top left, not the header's colour", height, n+1, c)
				}
				if c := pagePixel(t, e, p, int(o.X+g.width()/2), at-p.From+0.5); !isBorder(e, c) {
					t.Errorf("at %g page %d has %v under the header row, not the grid's rule", height, n+1, c)
				}
			}
			if want := map[float32]int{906.7: 1, 500: 3}[height]; headed < want {
				t.Errorf("at %g %d pages draw the header again, want %d or more: %v", height, headed, want, pages)
			}
		}
		// Pages hardly taller than four header rows draw none again.
		small := 4*g.rowsH[0] - 1
		for _, p := range e.Paginate(666.7, small) {
			if _, _, ok := e.headOf(p); ok {
				t.Errorf("a page of %g draws a header row of %g again: %v", small, g.rowsH[0], p)
			}
		}
		checkPages(t, e, e.Paginate(666.7, small), small)
	})
}

// sameColour reports whether a drawn colour is a theme's, but for rounding.
func sameColour(c color.NRGBA, want text.Color) bool {
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 3 }
	return near(c.R, want.R) && near(c.G, want.G) && near(c.B, want.B)
}
