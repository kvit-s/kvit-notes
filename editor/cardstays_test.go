package editor

// The blocks drawn from their source, a table of contents, a query's results, a
// task board, a diagram and an equation, in a read-only document, where they
// stay drawn wherever the caret is.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/mathtex"
	"github.com/kvit-s/kvit-notes/query"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

const (
	querySource = "```query\nview: table\nsort: title\n```"
	tocSource   = "```toc\n- [One](#one)\n- [Two](#two)\n```"
)

// cardKind is one of the blocks. A press on a board or a diagram acts on what
// is drawn there, and puts no caret in it.
type cardKind struct {
	name, source string
	takesCaret   bool
}

// cardKinds are the blocks, each tried in a note between two paragraphs: block
// 2, with "Before." above it and "After." below.
func cardKinds() []cardKind {
	kinds := []cardKind{
		{"query", querySource, true},
		{"table of contents", tocSource, true},
		{"board", "```kanban\n## Doing\n\n- [ ] a card\n- [ ] another\n```", false},
		{"diagram", "```mermaid\nflowchart LR\n  A --> B\n```", false},
	}
	if mathtex.Available() {
		kinds = append(kinds, cardKind{"equation", "$$\nx^2 +\ny^2\n$$", true})
	}
	return kinds
}

func cardNote(source string) string {
	return "# One\n\nBefore.\n\n" + source + "\n\nAfter.\n\n## Two\n\nLast.\n"
}

// openCards opens a note with one of the cards in it and a vault to ask.
func openCards(t *testing.T, o DocumentOptions, md string, height float32) (*uitest.Session, *Document) {
	t.Helper()
	s, d := openDocument(t, o, md, height)
	s.Do(func() {
		d.Editor.RunQuery = func(string) query.Answer {
			return query.Answer{OK: true, View: query.ViewTable, Rows: []query.Row{
				{Path: "a.md", Cells: []string{"First note"}}, {Path: "b.md", Cells: []string{"Second note"}}}}
		}
		d.Editor.Refresh()
	})
	s.Sync()
	if i := diagramIndex(d.Editor); i >= 0 {
		rendered(s, d.Editor, i)
		s.Sync()
	}
	return s, d
}

// cardEdges are two points of block i's card that are on no entry, on the
// screen: near its top, and near its bottom.
func cardEdges(s *uitest.Session, e *Editor, i int) (top, bottom geom.Point) {
	s.Do(func() {
		c := e.codePanel(i)
		top = s.Screen.PanelPoint(e, geom.NewPoint(c.CenterX(), e.tops[i]+e.px(codeRowTop)+4))
		bottom = s.Screen.PanelPoint(e, geom.NewPoint(c.CenterX(), e.tops[i]+e.heights[i]-e.px(codeRowBottom)-3))
	})
	return top, bottom
}

// checkCardDrawn checks that block i is drawn as its card, as tall as it was,
// with no caret on it.
func checkCardDrawn(t *testing.T, s *uitest.Session, e *Editor, i int, height float32, after string) {
	t.Helper()
	s.Sync()
	s.Do(func() {
		if e.codeTextShows(i) || e.rowDrawsText(i) || e.heights[i] != height {
			t.Errorf("after %s the card is its source: %v, and %v tall, from %v", after, e.codeTextShows(i), e.heights[i], height)
		}
		if r, ok := e.caretRect(); ok && e.Doc.Caret.Block == e.Doc.Blocks[i].ID && e.caretVisible(r) {
			t.Errorf("after %s a caret is drawn on the card at %v", after, r)
		}
	})
}

// Pressing a card beside its entries leaves it drawn, with nothing of its
// source selected, in a document drawn read-only and in a note that only
// refuses changes, whose caret shows. In a note that can be edited the press
// opens the source.
func TestAReadOnlyCardStaysWhenPressed(t *testing.T) {
	for _, k := range cardKinds() {
		for _, look := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, read-only look %v", k.name, look), func(t *testing.T) {
				s, d := openCards(t, DocumentOptions{Editable: !look}, cardNote(k.source), 0)
				e := d.Editor
				var height float32
				s.Do(func() {
					e.Doc.ReadOnly = true
					// Its source wrapped, as a program can, changes nothing either.
					e.SetCodeWrapped(e.Doc.Blocks[2].ID, true)
					height = e.heights[2]
				})
				top, bottom := cardEdges(s, e, 2)
				for name, at := range map[string]geom.Point{"top": top, "bottom": bottom} {
					for clicks := 1; clicks <= 3; clicks++ {
						s.Do(func() {
							in := e.PointFromRoot(s.Window.Content().PointToRoot(at))
							for n := 1; n <= clicks; n++ {
								e.mouseDown(in, unison.ButtonLeft, n, mod.None)
								e.mouseUp(in, unison.ButtonLeft, mod.None)
							}
						})
						checkCardDrawn(t, s, e, 2, height, fmt.Sprintf("%d presses at its %s", clicks, name))
						s.Do(func() {
							if e.Doc.HasSelection() || k.takesCaret != (e.Doc.Caret.Block == e.Doc.Blocks[2].ID) {
								t.Errorf("%d presses at the %s left %v to %v selected", clicks, name, e.Doc.Anchor, e.Doc.Caret)
							}
						})
					}
				}
				// Once it can be edited, the caret in it opens the source.
				s.Do(func() { e.FocusBlock(2, 0) })
				checkCardDrawn(t, s, e, 2, height, "the caret was put in it")
				s.Do(func() { e.Doc.ReadOnly = false; e.Refresh() })
				s.Sync()
				s.Do(func() {
					if !e.rowDrawsText(2) {
						t.Error("the note can be edited, and the caret does not show the source")
					}
					e.Doc.Focused = false
					e.Refresh()
				})
				s.Sync()
				if k.name == "board" {
					return // its press acts on its cards, and never opens the source
				}
				s.Screen.Click(top)
				s.Sync()
				s.Do(func() {
					if !e.rowDrawsText(2) || e.Doc.Caret.Block != e.Doc.Blocks[2].ID {
						t.Error("a press in a note that can be edited does not open the source")
					}
				})
			})
		}
	}
}

// The entries of a read-only card answer a press as before.
func TestAReadOnlyCardsEntriesOpen(t *testing.T) {
	s, d := openCards(t, DocumentOptions{}, cardNote(querySource)+"\n"+tocSource+"\n", 0)
	e := d.Editor
	var opened string
	var row, entry geom.Point
	toc := 6
	s.Do(func() {
		e.OpenNote = func(path string) { opened = path }
		row = s.Screen.PanelPoint(e, e.queryResult(2).rows[1].Center().Add(e.queryCard(2).Point))
		c := e.tocCard(toc)
		entry = s.Screen.PanelPoint(e, geom.NewPoint(c.X+30, c.Y+e.px(tocPad+tocLabel+tocEntryH+tocEntryH/2)))
	})
	s.Screen.Click(row)
	s.Screen.Click(entry)
	s.Sync()
	s.Do(func() {
		if opened != "b.md" {
			t.Errorf("a press on the second result opened %q", opened)
		}
		if b := e.Doc.CaretBlock(); b == nil || b.Text != "Two" {
			t.Errorf("a press on the second heading's entry went to %v", b)
		}
		if e.codeTextShows(2) || e.codeTextShows(toc) {
			t.Error("a card became its source")
		}
	})
}

// A selection dragged or extended by the keys over a read-only card takes the
// whole of it or nothing, since none of its source is on the screen.
func TestASelectionTakesAReadOnlyCardWhole(t *testing.T) {
	for _, k := range cardKinds() {
		t.Run(k.name, func(t *testing.T) {
			s, d := openCards(t, DocumentOptions{}, cardNote(k.source), 0)
			e := d.Editor
			var before, after geom.Point
			var height float32
			s.Do(func() {
				height = e.heights[2]
				before = s.Screen.PanelPoint(e, e.TextPoint(1, 0).Sub(geom.NewPoint(1, 0)))
				after = s.Screen.PanelPoint(e, e.TextPoint(3, 5))
			})
			top, bottom := cardEdges(s, e, 2)
			copied := func() (text string) {
				s.Do(func() { text, _ = e.copiedSelection() })
				return text
			}
			for _, c := range []struct {
				name     string
				from, to geom.Point
				has      bool // the card's source
				words    string
			}{
				{"down to its top", before, top, false, "Before."},
				{"down to its bottom", before, bottom, true, "Before."},
				{"up to its bottom", after, bottom, false, "After"},
				{"up to its top", after, top, true, "After"},
				{"from its top down", top, after, true, "After"},
				{"across it", before, after, true, "After"},
			} {
				if c.from == top && !k.takesCaret {
					continue
				}
				s.Screen.Drag(c.from, c.to, 6)
				checkCardDrawn(t, s, e, 2, height, "a drag "+c.name)
				got := copied()
				if strings.Contains(got, k.source) != c.has || !strings.Contains(got, c.words) {
					t.Errorf("a drag %s copies %q", c.name, got)
				}
				if !c.has && strings.Contains(got, strings.Split(k.source, "\n")[1]) {
					t.Errorf("a drag %s copies part of the source: %q", c.name, got)
				}
			}
			part := strings.Fields(strings.Split(k.source, "\n")[1])[0]
			// By whole words, after a double-click.
			s.Do(func() {
				from, to := e.TextPoint(1, 2), e.PointFromRoot(s.Window.Content().PointToRoot(top))
				e.mouseDown(from, unison.ButtonLeft, 1, mod.None)
				e.mouseUp(from, unison.ButtonLeft, mod.None)
				e.mouseDown(from, unison.ButtonLeft, 2, mod.None)
				e.mouseDrag(to, unison.ButtonLeft, mod.None)
				e.mouseUp(to, unison.ButtonLeft, mod.None)
			})
			checkCardDrawn(t, s, e, 2, height, "a drag by words")
			if got := copied(); !strings.Contains(got, "Before") || strings.Contains(got, part) {
				t.Errorf("a drag by words down to its top copies %q", got)
			}
			// The keys: from the paragraph above over the card to the one below,
			// and from within a line, whose place across the page they keep to.
			s.Do(func() { e.FocusBlock(1, 5) })
			for n, want := range []bool{false, true} {
				s.Screen.KeyPress(unison.KeyDown, mod.Shift)
				checkCardDrawn(t, s, e, 2, height, "Shift+Down")
				if got := copied(); strings.Contains(got, k.source) != want || strings.Contains(got, part) != want {
					t.Errorf("Shift+Down %d times copies %q", n+1, got)
				}
			}
		})
	}
}

// The arrow keys step over a read-only card at once, however many lines its
// source has, both ways.
func TestTheArrowKeysStepOverAReadOnlyCard(t *testing.T) {
	for _, k := range cardKinds() {
		t.Run(k.name, func(t *testing.T) {
			s, d := openCards(t, DocumentOptions{}, cardNote(k.source), 0)
			e := d.Editor
			var height float32
			s.Do(func() { height = e.heights[2] })
			for _, c := range []struct {
				key       unison.KeyCode
				from, off int
				to        int
			}{
				{unison.KeyDown, 1, 0, 3},
				{unison.KeyUp, 3, 0, 1},
				{unison.KeyRight, 1, len("Before."), 3},
				{unison.KeyLeft, 3, 0, 1},
			} {
				s.Do(func() { e.FocusBlock(c.from, c.off) })
				for _, want := range []int{2, c.to} {
					s.Screen.KeyPress(c.key, mod.None)
					checkCardDrawn(t, s, e, 2, height, "an arrow key")
					s.Do(func() {
						if at := e.Doc.Index(e.Doc.Caret.Block); at != want {
							t.Errorf("from block %d, key %v went to block %d, want %d", c.from, c.key, at, want)
						}
						if want != 2 {
							return
						}
						// What is scrolled into view is the end of the card the
						// caret came in at.
						r, _ := e.caretRect()
						down := c.key == unison.KeyDown || c.key == unison.KeyRight
						if row := e.rowRect(2); down && r.Y != row.Y || !down && r.Bottom() != row.Bottom() {
							t.Errorf("key %v put the caret at %v in the card's %v", c.key, r, row)
						}
					})
				}
			}
			// Home and End have no line of it to go along.
			s.Do(func() { e.FocusBlock(2, 0) })
			s.Screen.KeyPress(unison.KeyEnd, mod.Shift)
			s.Do(func() {
				if e.Doc.HasSelection() {
					t.Error("Shift+End selected part of the source")
				}
			})
		})
	}
}

// A press on a card taller than the view leaves the view where it is.
func TestAPressOnATallReadOnlyCardDoesNotScroll(t *testing.T) {
	var md strings.Builder
	md.WriteString("Start.\n\n```toc\n```\n\nBetween.\n\n")
	for i := range 60 {
		fmt.Fprintf(&md, "## Part %d\n\n", i)
	}
	var d *Document
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		d = NewDocument(ui, DocumentOptions{Scrolls: true})
		d.SetMarkdown(md.String())
		return holdAt(300, d)
	})
	e := d.Editor
	s.Sync()
	for _, share := range []float32{0.3, 0.7} {
		var at geom.Point
		s.Do(func() {
			e.Doc.Focused = false
			d.Region().ScrollTo(e.tops[1] + e.heights[1]*share)
		})
		s.Sync()
		var was ViewPosition
		s.Do(func() {
			was = d.ViewPosition()
			// The card's left edge, where it has no entry to go to.
			at = s.Screen.PanelPoint(e, geom.NewPoint(e.tocCard(1).X-2, e.tops[1]+e.heights[1]*share+100))
		})
		s.Screen.Click(at)
		s.Sync()
		s.Do(func() {
			if e.Doc.Index(e.Doc.Caret.Block) != 1 || !e.tocShows(1) {
				t.Fatalf("the press put the caret in block %d", e.Doc.Index(e.Doc.Caret.Block))
			}
			if got := d.ViewPosition(); got != was {
				t.Errorf("a press on the card moved the view from %+v to %+v", was, got)
			}
		})
	}
}
