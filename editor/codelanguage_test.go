package editor

// The language in a code block's header: a button that opens the language menu
// where the note can be edited, and only words where it cannot, or where the
// block has no language to choose.

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kvit-s/kvit-notes/query"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// languageNote is front matter, a "text" block, a code block with no language
// and a table.
const languageNote = "---\ntitle: Weather log\n---\n\n```text\nREADME.md\nmain.go\n```\n\n```\nplain\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"

// linesDrawn are the lines of text the window draws, with where each is in the
// screen's pixels.
func linesDrawn(s *uitest.Session, e *Editor) []text.DrawnLine {
	var mu sync.Mutex
	var lines []text.DrawnLine
	text.RecordLines(func(l text.DrawnLine) {
		mu.Lock()
		defer mu.Unlock()
		lines = append(lines, l)
	})
	s.Do(func() { e.MarkForRedraw() })
	s.Sync()
	text.RecordLines(nil)
	mu.Lock()
	defer mu.Unlock()
	return lines
}

// drawnHeader is the words the window draws at the left of block i's header,
// and where they start on the screen.
func drawnHeader(t *testing.T, s *uitest.Session, e *Editor, i int) (words string, at geom.Point) {
	t.Helper()
	lines := linesDrawn(s, e)
	var left geom.Rect
	s.Do(func() {
		p := e.codePanel(i)
		o := s.Screen.PanelPoint(e, p.Point)
		left = geom.NewRect(o.X, o.Y, p.Width/2, e.px(codeHeader))
	})
	sc := s.Screen.Scale()
	for _, l := range lines {
		if r := l.Where; geom.NewPoint(r.CenterX()/sc, r.CenterY()/sc).In(left) {
			return l.Words, geom.NewPoint(r.X/sc, r.Y/sc)
		}
	}
	t.Errorf("block %d's header says nothing", i)
	return "", geom.Point{}
}

// headerPicture is the pixels of the left half of block i's header.
func headerPicture(s *uitest.Session, e *Editor, i int) []uint32 {
	var r image.Rectangle
	s.Do(func() {
		p := e.codePanel(i)
		o := s.Screen.PanelPoint(e, p.Point)
		sc := s.Screen.Scale()
		r = image.Rect(int(o.X*sc), int(o.Y*sc), int((o.X+p.Width/2)*sc), int((o.Y+e.px(codeHeader))*sc))
	})
	img := s.Capture()
	var out []uint32
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			out = append(out, cr, cg, cb)
		}
	}
	return out
}

// languagePoint is the middle of the language in block i's header, in the
// editor's coordinates and on the screen.
func languagePoint(s *uitest.Session, e *Editor, i int) (in, on geom.Point) {
	s.Do(func() {
		in = e.languageButton(i).Center()
		on = s.Screen.PanelPoint(e, in)
	})
	return in, on
}

// openMenus is how many menus and other popups the window shows.
func openMenus(s *uitest.Session, e *Editor) (n int) {
	s.Do(func() { n = len(e.ui.WindowOf(e).Popups()) })
	return n
}

// checkLanguageIsAButton checks that the pointer lights the language in block
// i's header, which has an arrow after it, and that a press there opens the
// language menu.
func checkLanguageIsAButton(t *testing.T, s *uitest.Session, e *Editor, i int) {
	t.Helper()
	if words, _ := drawnHeader(t, s, e, i); !strings.HasSuffix(words, " ▾") {
		t.Errorf("the header says %q, without an arrow", words)
	}
	in, on := languagePoint(s, e, i)
	s.Screen.MouseMove(geom.NewPoint(1, 1), mod.None)
	s.Sync()
	away := headerPicture(s, e, i)
	s.Screen.MouseMove(on, mod.None)
	s.Sync()
	if slices.Equal(away, headerPicture(s, e, i)) {
		t.Error("the language does not light up under the pointer")
	}
	s.Do(func() {
		if _, part := e.partAt(in); part != partLanguage || e.cursor(in) != unison.ArrowCursor() {
			t.Errorf("the language is part %v", part)
		}
	})
	s.Screen.Click(on)
	s.Sync()
	if openMenus(s, e) != 1 || s.Named("Code language") == nil {
		t.Errorf("a press on the language opened %d menus", openMenus(s, e))
	}
	s.Screen.KeyPress(unison.KeyEscape, mod.None)
	s.Sync()
	if n := openMenus(s, e); n != 0 {
		t.Errorf("Escape left %d menus open", n)
	}
}

// checkLanguageIsWords checks that the words in block i's header have no arrow
// after them, do not light up, leave the pointer as it is over the rest of the
// header, and are pressed as the rest of the header is.
func checkLanguageIsWords(t *testing.T, s *uitest.Session, e *Editor, i int, want string) {
	t.Helper()
	if words, _ := drawnHeader(t, s, e, i); words != want {
		t.Errorf("the header says %q, want %q", words, want)
	}
	in, on := languagePoint(s, e, i)
	s.Screen.MouseMove(geom.NewPoint(1, 1), mod.None)
	s.Sync()
	// The block under the pointer is tinted while a note can be edited, so
	// what the words are compared with is the pointer elsewhere on the header.
	var rest, restOn geom.Point
	s.Do(func() {
		rest = geom.NewPoint(e.codePanel(i).CenterX(), in.Y)
		restOn = s.Screen.PanelPoint(e, rest)
	})
	s.Screen.MouseMove(restOn, mod.None)
	s.Sync()
	elsewhere := headerPicture(s, e, i)
	s.Screen.MouseMove(on, mod.None)
	s.Sync()
	if !slices.Equal(elsewhere, headerPicture(s, e, i)) {
		t.Error("the words light up under the pointer")
	}
	s.Do(func() {
		if _, part := e.partAt(in); part != partNone || e.cursor(in) != e.cursor(rest) {
			t.Errorf("the words are part %v, and the pointer changes over them: %v", part, e.cursor(in) != e.cursor(rest))
		}
	})
	for _, p := range []struct {
		name   string
		in, on geom.Point
	}{{"the words", in, on}, {"the rest of the header", rest, restOn}} {
		s.Do(func() { e.Doc.Focused = false })
		s.Screen.Click(p.on)
		s.Sync()
		s.Do(func() {
			pos, _ := e.posAtPoint(p.in)
			if !e.Doc.Focused || e.Doc.Caret != pos || pos.Block != e.Doc.Blocks[i].ID {
				t.Errorf("a press on %s left the caret at %v, focused %v, want %v", p.name, e.Doc.Caret, e.Doc.Focused, pos)
			}
		})
		if n := openMenus(s, e); n != 0 {
			t.Errorf("a press on %s opened %d menus", p.name, n)
		}
	}
}

func TestAReadOnlyDocumentSaysOnlyTheLanguage(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{}, languageNote, 0)
	for i, want := range []string{"Markdown kept as written", "text", "plain text"} {
		checkLanguageIsWords(t, s, d.Editor, i, want)
	}
}

func TestTheLanguageOpensItsMenuWhereItCanBeChosen(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{Editable: true}, languageNote, 0)
	e := d.Editor
	for i, want := range map[int]string{1: "text ▾", 2: "plain text ▾"} {
		if words, _ := drawnHeader(t, s, e, i); words != want {
			t.Errorf("block %d's header says %q, want %q", i, words, want)
		}
		checkLanguageIsAButton(t, s, e, i)
	}
	// Front matter has no language to choose, and neither has a table, whose
	// source shows with the caret in it.
	checkLanguageIsWords(t, s, e, 0, "Markdown kept as written")
	s.Do(func() { e.FocusBlock(3, 0) })
	s.Sync()
	if words, _ := drawnHeader(t, s, e, 3); words != "table" {
		t.Errorf("the table's header says %q", words)
	}
}

// SetEditable shows the other of the two at once, the words starting at the
// same place, with the pointer resting on them all the while.
func TestSetEditableTurnsTheLanguageIntoAButtonAndBack(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{}, languageNote, 0)
	e := d.Editor
	atRest := headerPicture(s, e, 1)
	checkLanguageIsWords(t, s, e, 1, "text")
	_, start := drawnHeader(t, s, e, 1)
	s.Do(func() { d.SetEditable(true) })
	s.Sync()
	checkLanguageIsAButton(t, s, e, 1)
	// The gutter moves the panel, so the words are compared with its edge.
	s.Do(func() {
		if d := e.languageButton(1).X - e.codePanel(1).X; d != e.px(codePadSide-codeCopyPad) {
			t.Errorf("the language starts %v into the panel", d)
		}
	})
	_, on := languagePoint(s, e, 1)
	s.Screen.MouseMove(on, mod.None)
	s.Do(func() { d.SetEditable(false) })
	s.Sync()
	if words, at := drawnHeader(t, s, e, 1); words != "text" || at != start {
		t.Errorf("read-only again, the header says %q at %v, want it at %v", words, at, start)
	}
	if !slices.Equal(atRest, headerPicture(s, e, 1)) {
		t.Error("read-only again, the language is still lit")
	}
	checkLanguageIsWords(t, s, e, 1, "text")
}

// A block drawn as something other than its code has no language to press: a
// press where the button would be does what a press on the rest of the card
// does.
func TestQueryResultsHaveNoLanguageButton(t *testing.T) {
	s, e := openEditor(t, "Text.\n\n```query\nview: table\n```\n")
	s.Do(func() {
		e.RunQuery = func(string) query.Answer {
			return query.Answer{OK: true, View: query.ViewTable, Rows: []query.Row{{Path: "a.md", Cells: []string{"a"}}}}
		}
		e.Refresh()
	})
	s.Sync()
	in, on := languagePoint(s, e, 1)
	s.Do(func() {
		if _, part := e.partAt(in); !e.queryShows(1) || part != partNone {
			t.Errorf("results shown %v, with part %v at their top left", e.queryShows(1), part)
		}
	})
	s.Screen.Click(on)
	s.Sync()
	if n := openMenus(s, e); n != 0 {
		t.Errorf("a press on the results opened %d menus", n)
	}
	// The press put the caret in the query, whose source has the button.
	s.Do(func() {
		if e.queryShows(1) || e.Doc.Caret.Block != e.Doc.Blocks[1].ID {
			t.Error("the press did not open the query's source")
		}
	})
	checkLanguageIsAButton(t, s, e, 1)
}

// SetEditable closes a menu the person has open, whichever way it goes: the
// menu's lines are for the document as it was.
func TestSetEditableClosesAnOpenMenu(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{Editable: true}, languageNote, 0)
	e := d.Editor
	_, on := languagePoint(s, e, 1)
	for _, m := range []struct {
		name     string
		editable bool
		open     func()
	}{
		{"Code language", false, func() { s.Screen.Click(on) }},
		{"Text", true, func() { s.Do(func() { e.openTextMenu(geom.NewRect(40, 40, 0, 0)) }) }},
		{"Block", false, func() { s.Do(func() { e.openBlockMenu(e.Doc.Blocks[1].ID, e.gutterCellRect(1, partMenu)) }) }},
	} {
		m.open()
		s.Sync()
		if openMenus(s, e) != 1 || s.Named(m.name) == nil {
			t.Fatalf("the %q menu did not open", m.name)
		}
		s.Do(func() { d.SetEditable(m.editable) })
		s.Sync()
		if n := openMenus(s, e); n != 0 {
			t.Errorf("SetEditable(%v) left %d menus open, the %q menu with them", m.editable, n, m.name)
		}
	}
	// With none open there is nothing to close.
	s.Do(func() { d.SetEditable(true) })
	checkLanguageIsAButton(t, s, e, 1)
}

// A query's results and a table of contents draw no Copy, so a press where a
// code block has it leaves the clipboard alone and does what a press on the
// rest of the card's top does, in a note and in a read-only document.
func TestCardsHaveNoCopyButton(t *testing.T) {
	const note = "# One\n\n```query\nview: table\n```\n\n```toc\n```\n\n```text\ncode\n```\n"
	for _, editable := range []bool{false, true} {
		for i, name := range map[int]string{1: "query", 2: "table of contents"} {
			t.Run(fmt.Sprintf("%s, editable %v", name, editable), func(t *testing.T) {
				s, d := openDocument(t, DocumentOptions{Editable: editable}, note, 0)
				e := d.Editor
				var in, copyAt, rest, codeAt geom.Point
				s.Do(func() {
					e.RunQuery = func(string) query.Answer {
						return query.Answer{OK: true, View: query.ViewTable, Rows: []query.Row{{Path: "a.md", Cells: []string{"a"}}}}
					}
					e.Refresh()
					e.measure()
					unison.ClipboardSetText("before")
					in = e.copyButton(i).Center()
					copyAt = s.Screen.PanelPoint(e, in)
					rest = s.Screen.PanelPoint(e, geom.NewPoint(e.codePanel(i).CenterX(), in.Y))
					if _, part := e.partAt(in); e.codeTextShows(i) || part != partNone {
						t.Errorf("drawn as code %v, with part %v at its top right", e.codeTextShows(i), part)
					}
				})
				// press is what a press at a point leaves: the caret's block and
				// whether the card is still shown, and the clipboard.
				type left struct {
					block   int
					focused bool
					code    bool
					clip    string
				}
				press := func(at geom.Point) (l left) {
					s.Do(func() { e.Doc.Focused = false; e.Refresh() })
					s.Sync()
					s.Screen.Click(at)
					s.Sync()
					s.Do(func() {
						l = left{e.Doc.Index(e.Doc.Caret.Block), e.Doc.Focused, e.codeTextShows(i), unison.ClipboardGetText()}
					})
					return l
				}
				got, want := press(copyAt), press(rest)
				if got.clip != "before" || got != want {
					t.Errorf("a press at the top right left %+v, and one on the rest of the top %+v", got, want)
				}
				// The code block after them has the button still.
				s.Do(func() {
					e.Doc.Focused = false
					e.Refresh()
					e.measure()
					codeAt = s.Screen.PanelPoint(e, e.copyButton(3).Center())
				})
				if l := press(codeAt); l.clip != "code" {
					t.Errorf("Copy on a code block left %q on the clipboard", l.clip)
				}
			})
		}
	}
}
