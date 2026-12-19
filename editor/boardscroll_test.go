package editor

// A task board wider than the note scrolls sideways: by its scrollbar, the
// wheel, and a card or a column dragged to its side.

import (
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// wideBoard has more columns than fit in the test's window, and no filters,
// so its headers are at the top of the block.
const wideBoard = "```kanban\n## one\n- [ ] First card\n## two\n## three\n## four\n## five\n## six\n## seven\n## eight\n## nine\n## ten\n- [ ] Last card\n```\n"

// boardAt is how far a board is scrolled and how far it can be.
func boardAt(s *uitest.Session, e *Editor) (at, most float32) {
	s.Do(func() { at, most = e.codeScrollOf(e.Doc.Blocks[0].ID), e.codeMaxScroll(0) })
	return at, most
}

// inView reports whether a part of the board is wholly inside its view.
func inView(s *uitest.Session, e *Editor, part string, col int) (in bool) {
	s.Do(func() {
		r, v := e.BoardPart(0, part, col, 0), e.boardView(0)
		in = r.Width > 0 && r.X >= v.X && r.Right() <= v.Right()
	})
	return in
}

// The wheel and the scrollbar bring every column into view, and "+ Column"
// after the last.
func TestWideBoardScrolls(t *testing.T) {
	s, e := openEditor(t, wideBoard)
	at, most := boardAt(s, e)
	if at != 0 || most <= 0 {
		t.Fatalf("the board is at %v of %v, want the start of a board that scrolls", at, most)
	}
	if inView(s, e, "name", 9) {
		t.Fatal("the last column should start out of view")
	}

	over := boardPoint(t, s, e, "card", 0, 0)
	s.Screen.Wheel(over, geom.NewPoint(-1000, 0), mod.None)
	s.Sync()
	if at, most = boardAt(s, e); at != most {
		t.Errorf("the wheel left the board at %v of %v", at, most)
	}
	if !inView(s, e, "name", 9) || !inView(s, e, "addcolumn", 0) {
		t.Error("the end of the board should show the last column and + Column")
	}
	s.Screen.Wheel(over, geom.NewPoint(0, 1000), mod.Shift)
	s.Sync()
	if at, _ = boardAt(s, e); at != 0 {
		t.Errorf("the wheel with Shift left the board at %v, want its start", at)
	}

	// The scrollbar is under the columns and part of the row, and stays where
	// it is while the pointer is on a card, which is taller then.
	var bar, column, row geom.Rect
	look := func() {
		s.Do(func() {
			o := e.boardOrigin(0)
			column = e.board(0).cols[0].r
			column.Point = column.Point.Add(o)
			bar, row = e.PartRect(0, "codebar"), e.rowRect(0)
		})
		if bar.Width <= 0 || bar.Y < column.Bottom() || bar.Bottom() > row.Bottom() {
			t.Errorf("the scrollbar is at %v, under %v and in the row %v", bar, column, row)
		}
	}
	s.Screen.MouseMove(boardPoint(t, s, e, "card", 0, 0), mod.None)
	look()
	was, tall := bar, column.Height
	s.Screen.MouseMove(boardPoint(t, s, e, "name", 2, 0), mod.None)
	look()
	if bar != was || column.Height >= tall {
		t.Errorf("leaving a card moved the scrollbar from %v to %v, with the column %v and then %v tall", was, bar, tall, column.Height)
	}
	var from, to geom.Point
	s.Do(func() {
		from = s.Screen.PanelPoint(e, bar.Point.Add(geom.NewPoint(10, bar.Height/2)))
		to = s.Screen.PanelPoint(e, geom.NewPoint(bar.Right()+200, bar.Center().Y))
	})
	dragTo(s, from, to)
	if at, most = boardAt(s, e); at != most {
		t.Errorf("dragging the scrollbar to its end left the board at %v of %v", at, most)
	}
}

// A board that fits has no scrollbar and takes no wheel, and on paper no
// board does.
func TestBoardThatFitsDoesNotScroll(t *testing.T) {
	s, e := openEditor(t, metaBoard+"\n"+wideBoard)
	s.Do(func() {
		if e.boardScrolls(0) || e.codeWheel(0, geom.NewPoint(-5, 0), mod.None) || e.PartRect(0, "codebar").Width != 0 {
			t.Error("a board of two columns should not scroll")
		}
		if !e.boardScrolls(1) {
			t.Error("a board of ten columns should scroll")
		}
		e.Printing = true
		if e.boardScrolls(1) {
			t.Error("a printed board should not scroll")
		}
		e.Printing = false
	})
}

// Presses on a scrolled board act on what is drawn under them, and never on
// a column scrolled out beside the view.
func TestPressesFollowAScrolledBoard(t *testing.T) {
	s, e := openEditor(t, wideBoard)
	s.Do(func() { e.setCodeScroll(e.Doc.Blocks[0].ID, e.codeMaxScroll(0)) })
	s.Screen.Click(boardPoint(t, s, e, "box", 9, 0))
	s.Sync()
	var text string
	s.Do(func() { text = e.Doc.Blocks[0].Text })
	if !strings.Contains(text, "- [x] Last card") {
		t.Errorf("ticking the last card: %q", text)
	}
	s.Do(func() {
		hidden := e.BoardPart(0, "card", 0, 0).Center()
		if _, _, ok := e.boardCardAt(0, hidden); ok || e.boardPress(0, hidden, true) {
			t.Error("the first card, out of view, should take no press")
		}
	})

	// With the caret in it the block shows its Markdown, from its start, and
	// the board is where it was afterwards.
	before, _ := boardAt(s, e)
	s.Do(func() { e.FocusBlock(0, 0) })
	s.Do(func() {
		if e.boardShows(0) || e.codeScrollOf(e.Doc.Blocks[0].ID) != 0 {
			t.Errorf("the Markdown should show unscrolled: %v", e.codeScrollOf(e.Doc.Blocks[0].ID))
		}
		e.Doc.Focused = false
		e.changed()
	})
	if after, _ := boardAt(s, e); after != before {
		t.Errorf("the board came back at %v, it was at %v", after, before)
	}
}

// A card or a column held at the side of the board scrolls it, and can be
// dropped on a column that was out of view.
func TestDraggingScrollsAWideBoard(t *testing.T) {
	for _, what := range []string{"card", "name"} {
		t.Run(what, func(t *testing.T) {
			s, e := openEditor(t, wideBoard)
			from := boardPoint(t, s, e, what, 0, 0)
			if what == "card" {
				s.Do(func() {
					r := e.BoardPart(0, "card", 0, 0)
					from = s.Screen.PanelPoint(e, geom.NewPoint(r.Center().X, r.Y+10))
				})
			}
			var side geom.Point
			s.Do(func() { side = s.Screen.PanelPoint(e, geom.NewPoint(e.boardView(0).Right()-4, 0)) })
			side.Y = from.Y
			s.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
			s.Screen.MouseMove(from.Add(geom.NewPoint(30, 0)), mod.None)
			s.Screen.MouseMove(side, mod.None)
			// The pointer stays where it is while the board goes by.
			at, most := boardAt(s, e)
			for end := time.Now().Add(20 * time.Second); at < most && time.Now().Before(end); at, most = boardAt(s, e) {
				time.Sleep(5 * time.Millisecond)
			}
			if at != most {
				t.Fatalf("held at the side, the board scrolled to %v of %v", at, most)
			}
			last := boardPoint(t, s, e, "addcard", 9, 0)
			s.Screen.MouseMove(last, mod.None)
			s.Screen.MouseUp(last, unison.ButtonLeft, mod.None)
			s.Sync()
			var board string
			s.Do(func() { board = e.BoardText(0) })
			lines := strings.Split(strings.TrimSpace(board), "\n")
			if what == "card" && !strings.Contains(lines[9], "First card") {
				t.Errorf("the card dropped on the last column: %q", board)
			}
			if what == "name" && strings.HasPrefix(lines[0], "one:") {
				t.Errorf("the column dropped at the end: %q", board)
			}
		})
	}
}

// A drag that goes past the side of the board is over the column at the
// side, not over one out of view.
func TestDragPastTheSideOfAWideBoard(t *testing.T) {
	s, e := openEditor(t, wideBoard)
	s.Do(func() {
		v := e.boardView(0)
		from := e.BoardPart(0, "card", 0, 0).Center()
		e.boardPress(0, from, false)
		e.dragCard(from.Add(geom.NewPoint(30, 0)))
		e.dragCard(geom.NewPoint(v.Right()+400, from.Y))
		if e.cardDrag == nil || e.cardDrag.toCol < 0 {
			t.Errorf("the drag is over no column: %+v", e.cardDrag)
		} else if r := e.BoardPart(0, "name", e.cardDrag.toCol, 0); r.X >= v.Right() {
			t.Errorf("the drag is over column %d at %v, out of the view %v", e.cardDrag.toCol, r, v)
		}
		e.cardDrag = nil
	})
}

// A column moved out of view by its › button brings the board along, so the
// button can be pressed again.
func TestMovingAColumnKeepsItInView(t *testing.T) {
	s, e := openEditor(t, wideBoard)
	last := 0
	for inView(s, e, "addcard", last+1) {
		last++
	}
	s.Screen.MouseMove(boardPoint(t, s, e, "name", last, 0), mod.None)
	s.Screen.Click(boardPoint(t, s, e, "right", last, 0))
	s.Sync()
	var name string
	s.Do(func() { name = e.board(0).board.Columns[last+1].Name })
	if want := strings.Fields(wideBoard)[2+2*last]; last == 0 || name == "" || !inView(s, e, "addcard", last+1) {
		t.Errorf("column %d, %s, moved right as %q and is out of view", last, want, name)
	}
}

// What opens over a column opens where the column is in view, and the board
// moving ends it, keeping what was typed.
func TestFieldsOnAWideBoard(t *testing.T) {
	s, e := openEditor(t, wideBoard)
	s.Do(func() { e.editCard(0, 9, 0) })
	s.Sync()
	if !inView(s, e, "card", 9) {
		t.Error("editing the last card should bring it into view")
	}
	s.Screen.Type("Renamed")
	s.Do(func() { e.setCodeScroll(e.Doc.Blocks[0].ID, 0) })
	s.Sync()
	var text string
	var open int
	s.Do(func() { text, open = e.Doc.Blocks[0].Text, len(e.ui.WindowOf(e).Popups()) })
	if open != 0 || !strings.Contains(text, "Renamed") {
		t.Errorf("after the board scrolled, %d fields are open and the board is %q", open, text)
	}
	for name, begin := range map[string]func(){
		"the label field": func() { e.BeginTagEdit(0, 9, 0) },
		"the due date":    func() { e.OpenDuePicker(0, 9, 0) },
	} {
		s.Do(func() { e.setCodeScroll(e.Doc.Blocks[0].ID, 0) })
		s.Do(begin)
		s.Sync()
		s.Do(func() { open = len(e.ui.WindowOf(e).Popups()) })
		if open != 1 || !inView(s, e, "card", 9) {
			t.Errorf("%s: %d are open, and the card in view is %v", name, open, inView(s, e, "card", 9))
		}
	}
	// "+ Column" brings the new column into view.
	s.Do(func() { e.setCodeScroll(e.Doc.Blocks[0].ID, e.codeMaxScroll(0)) })
	s.Screen.Click(boardPoint(t, s, e, "addcolumn", 0, 0))
	s.Sync()
	if !inView(s, e, "name", 10) {
		t.Error("the new column should be in view")
	}
	// Its name is typed in a field wider than the column, inside the window.
	s.Do(func() {
		w := e.ui.WindowOf(e)
		bounds := w.Content().ContentRect(false)
		popups := w.Popups()
		if len(popups) != 1 {
			t.Errorf("%d fields are open for the new column's name, want 1", len(popups))
			return
		}
		if r := popups[0].Panel.AsPanel().FrameRect(); r.X < bounds.X || r.Right() > bounds.Right() {
			t.Errorf("the name's field is at %v, outside the window's %v", r, bounds)
		}
	})
}

// A code block's Copy and language buttons, which a board does not draw, take
// no press on its first row of headers.
func TestABoardHasNoCodeButtons(t *testing.T) {
	s, e := openEditor(t, wideBoard)
	s.Do(func() {
		for name, r := range map[string]geom.Rect{"language": e.languageButton(0), "Copy": e.copyButton(0)} {
			if _, part := e.partAt(r.Center()); part != partNone {
				t.Errorf("the %s button is on the board: part %v", name, part)
			}
		}
	})
}
