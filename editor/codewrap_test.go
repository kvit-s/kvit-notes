package editor

// Wrap and Unwrap on a code block: pressed with the pointer and by a screen
// reader, in a note and in a read-only document, and set by a program.

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/query"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
)

// wrapSentence is one line of prose, longer than any panel the tests open.
var wrapSentence = strings.TrimSpace(strings.Repeat("The keeper wrote every evening about the weather and the ships. ", 6))

// wrapNote is a paragraph, a "text" block of one long line, a block whose
// lines all fit, a second block with a long line, and a paragraph.
var wrapNote = "Before.\n\n```text\n" + wrapSentence + "\n```\n\n```go\nshort()\n```\n\n```go\nfirst()\n" + codeLongLine + "\nlast()\n```\n\nAfter.\n"

// openWrap opens a document 640 pixels wide, read-only unless editable, with
// room past a TextWidth when textWidth is not 0.
func openWrap(t *testing.T, md string, editable bool, textWidth float32) (*uitest.Session, *Document) {
	t.Helper()
	var d *Document
	s := uitest.Open(t, uitest.Options{Width: 900, Height: 900}, func(ui *kvitui.UI) unison.Paneler {
		d = NewDocument(ui, DocumentOptions{Editable: editable, TextWidth: textWidth})
		d.SetMarkdown(md)
		return kvitui.Width(ui, kvitui.Px(640), d)
	})
	s.Sync()
	return s, d
}

// wrapPoint is the middle of block i's Wrap control on the screen, and fails
// the test when the block has none.
func wrapPoint(t *testing.T, s *uitest.Session, e *Editor, i int) geom.Point {
	t.Helper()
	var p geom.Point
	s.Do(func() {
		r := e.PartRect(i, "wrap")
		if r.Empty() {
			t.Errorf("block %d has no Wrap control", i)
		}
		p = s.Screen.PanelPoint(e, r.Center())
	})
	return p
}

// wrapWordOf is what block i's control says, "" when it has none.
func wrapWordOf(e *Editor, i int) string {
	if !e.wrapShows(i) {
		return ""
	}
	word, _ := e.wrapWord(i)
	return word
}

// A press on Wrap wraps that block's lines inside its panel and takes its
// scrollbar away, and a second press at the same point undoes it, in a note and
// in a read-only document. Nothing about the note changes.
func TestWrapIsPressedAndPressedAgain(t *testing.T) {
	for _, form := range []struct {
		name     string
		editable bool
	}{{"read-only", false}, {"editable", true}} {
		t.Run(form.name, func(t *testing.T) {
			s, d := openWrap(t, wrapNote, form.editable, 0)
			e := d.Editor
			var before string
			var row, other, document float32
			var btn, copyBtn, panel geom.Rect
			s.Do(func() {
				before = Serialize(e.Doc.Blocks)
				row, other, document = e.heights[1], e.heights[3], d.FrameRect().Height
				btn, copyBtn, panel = e.PartRect(1, "wrap"), e.PartRect(1, "copy"), e.codePanel(1)
				if btn.Right() > copyBtn.X || btn.Y != copyBtn.Y || btn.X < panel.X {
					t.Errorf("Wrap is at %v, Copy at %v, in %v", btn, copyBtn, panel)
				}
				if e.PartRect(1, "codebar").Empty() || e.layout(1).lines() != 1 || wrapWordOf(e, 1) != "Wrap" {
					t.Errorf("the block opens with %d lines and %q", e.layout(1).lines(), wrapWordOf(e, 1))
				}
			})
			at := wrapPoint(t, s, e, 1)
			s.Screen.Click(at)
			s.Sync()
			s.Do(func() {
				l := e.layout(1)
				w, _ := l.text.Size()
				if l.lines() < 3 || w > e.codeViewport(1)+e.px(8) {
					t.Errorf("the line wraps onto %d lines, %v wide in %v", l.lines(), w, e.codeViewport(1))
				}
				if e.heights[1] <= row || e.heights[1] != e.rowHeight(1) || e.codePanel(1).Bottom() > e.tops[2] {
					t.Errorf("the row is %v tall, from %v", e.heights[1], row)
				}
				if got := d.FrameRect().Height - document; got != e.heights[1]-row {
					t.Errorf("the document grew by %v and its row by %v", got, e.heights[1]-row)
				}
				if !e.PartRect(1, "codebar").Empty() {
					t.Error("a wrapped block has a scrollbar")
				}
				if e.PartRect(1, "wrap") != btn || e.PartRect(1, "copy") != copyBtn || e.codePanel(1).Width != panel.Width {
					t.Errorf("the control moved from %v to %v, the panel from %v to %v", btn, e.PartRect(1, "wrap"), panel, e.codePanel(1))
				}
				if wrapWordOf(e, 1) != "Unwrap" || wrapWordOf(e, 3) != "Wrap" || e.heights[3] != other {
					t.Errorf("the controls say %q and %q", wrapWordOf(e, 1), wrapWordOf(e, 3))
				}
			})
			s.Screen.Click(at)
			s.Sync()
			s.Do(func() {
				if e.heights[1] != row || e.layout(1).lines() != 1 || e.PartRect(1, "codebar").Empty() || d.FrameRect().Height != document {
					t.Errorf("a second press leaves the row %v tall, from %v", e.heights[1], row)
				}
				if got := Serialize(e.Doc.Blocks); got != before {
					t.Errorf("the note became:\n%s", got)
				}
				if e.Doc.Dirty || e.Doc.UndoSteps() != 0 {
					t.Errorf("the note is changed: %v, with %d steps to undo", e.Doc.Dirty, e.Doc.UndoSteps())
				}
			})
		})
	}
}

// frontMatter is a file's settings, one of them a line longer than any panel
// the tests open.
var frontMatter = "---\nname: weather-log\ndescription: " + wrapSentence + "\n---"

// A file's front matter is raw Markdown in a panel like a code block's, without
// Copy. Its Wrap is at the header's right edge and does the same, for the
// pointer, a screen reader and a program.
func TestFrontMatterWraps(t *testing.T) {
	for _, editable := range []bool{false, true} {
		t.Run(fmt.Sprintf("editable %v", editable), func(t *testing.T) {
			s, d := openWrap(t, frontMatter+"\n\n"+wrapNote, editable, 400)
			e := d.Editor
			var told []bool
			var btn, panel geom.Rect
			var row float32
			var before string
			s.Do(func() {
				e.OnCodeWrap = func(id int64, wrapped bool) {
					if id != e.Doc.Blocks[0].ID {
						t.Errorf("the host was told of block %d", id)
					}
					told = append(told, wrapped)
				}
				before = Serialize(e.Doc.Blocks)
				btn, panel, row = e.PartRect(0, "wrap"), e.codePanel(0), e.heights[0]
				if e.Doc.Blocks[0].Kind != Raw || btn.Empty() || btn.Right() != panel.Right()-e.px(codePadSide) {
					t.Errorf("%v has Wrap at %v in %v", e.Doc.Blocks[0].Kind, btn, panel)
				}
				if e.PartRect(0, "codebar").Empty() || e.languageButton(0).Right() > btn.X {
					t.Errorf("the header's label ends at %v, Wrap starts at %v", e.languageButton(0).Right(), btn.X)
				}
			})
			at := wrapPoint(t, s, e, 0)
			s.Screen.Click(at)
			s.Sync()
			s.Do(func() {
				w, _ := e.layout(0).text.Size()
				if !e.CodeWrapped(e.Doc.Blocks[0].ID) || e.layout(0).lines() <= 4 || w > e.codeViewport(0)+e.px(8) || e.heights[0] <= row {
					t.Errorf("wrapped: %v, on %d lines %v wide in %v", e.CodeWrapped(e.Doc.Blocks[0].ID), e.layout(0).lines(), w, e.codeViewport(0))
				}
				if e.PartRect(0, "wrap") != btn || e.codePanel(0).Width != panel.Width || !e.PartRect(0, "codebar").Empty() || wrapWordOf(e, 0) != "Unwrap" {
					t.Errorf("the control is at %v, from %v, and says %q", e.PartRect(0, "wrap"), btn, wrapWordOf(e, 0))
				}
				if wrapWordOf(e, 2) != "Wrap" {
					t.Error("another block was wrapped")
				}
				checkRows(t, e, "wrapping the front matter")
			})
			n := s.Named("Unwrap long lines")
			if n == nil || !s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press}) {
				t.Fatal("a screen reader cannot press Unwrap")
			}
			s.Sync()
			s.Do(func() {
				if e.CodeWrapped(e.Doc.Blocks[0].ID) || e.heights[0] != row || !slices.Equal(told, []bool{true, false}) {
					t.Errorf("unwrapped, the row is %v tall, from %v, and the host was told %v", e.heights[0], row, told)
				}
				e.SetCodeWrapped(e.Doc.Blocks[0].ID, true)
				if !e.CodeWrapped(e.Doc.Blocks[0].ID) || len(told) != 2 {
					t.Error("a program could not wrap it, or the host was told of that")
				}
				if got := Serialize(e.Doc.Blocks); got != before || e.Doc.Dirty || e.Doc.UndoSteps() != 0 {
					t.Errorf("the note changed:\n%s", got)
				}
			})
		})
	}
}

// Front matter whose lines all fit has no control.
func TestShortFrontMatterHasNoWrap(t *testing.T) {
	s, d := openWrap(t, "---\ntitle: Short\n---\n\nText.\n", false, 0)
	s.Do(func() {
		if r := d.Editor.PartRect(0, "wrap"); !r.Empty() {
			t.Errorf("Wrap is at %v", r)
		}
	})
}

// The control is there only for a block drawn as code whose longest line is
// wider than its panel, or that is wrapped.
func TestWrapShowsWhereItWouldDoSomething(t *testing.T) {
	long := strings.Repeat("words in a line ", 20)
	s, d := openWrap(t, wrapNote+"\n```toc\n```\n\n```mermaid\nflowchart TD\n  a["+long+"] --> b\n```\n\n```kanban\n## "+long+"\n\n- [ ] "+long+
		"\n```\n\n```query\nview: table\n# "+long+"\n```\n\n"+long+"\n", false, 0)
	e := d.Editor
	s.Do(func() {
		e.RunQuery = func(string) query.Answer {
			return query.Answer{OK: true, View: query.ViewTable, Rows: []query.Row{{Path: "a.md", Cells: []string{long}}}}
		}
		e.Refresh()
		for i, b := range e.Doc.Blocks {
			want := ""
			if i == 1 || i == 3 {
				want = "Wrap"
			}
			if got := wrapWordOf(e, i); got != want {
				t.Errorf("block %d (%v %q) offers %q, want %q", i, b.Kind, b.Lang, got, want)
			}
			// Wrapped by a program, a block that is drawn as something else
			// still has no control.
			e.SetCodeWrapped(b.ID, true)
			if want != "" || i == 2 {
				want = "Unwrap"
			}
			if got := wrapWordOf(e, i); got != want {
				t.Errorf("block %d (%v %q), wrapped, offers %q, want %q", i, b.Kind, b.Lang, got, want)
			}
		}
		e.Printing = true
		if got := wrapWordOf(e, 1); got != "" {
			t.Errorf("on paper the block offers %q", got)
		}
		e.Printing = false
	})
}

// A word longer than the panel breaks, and a line indented with tabs wraps at
// the width the tabs are drawn at, on the screen and on paper.
func TestAWrappedLineStaysInsideItsPanel(t *testing.T) {
	path := "/srv/" + strings.Repeat("a-folder-with-a-long-name/", 12) + "file.txt"
	lines := []string{path, "see https://example.com/" + strings.Repeat("x", 300) + " there",
		"\t\t\t\t// " + wrapSentence, "\tcol\tcol\t" + wrapSentence, strings.Repeat("cell\t", 60)}
	s, d := openWrap(t, "```text\n"+strings.Join(lines, "\n")+"\n```\n", false, 0)
	e := d.Editor
	s.Do(func() {
		e.SetCodeWrapped(e.Doc.Blocks[0].ID, true)
		for _, printing := range []bool{false, true} {
			e.Printing = printing
			l, room := e.layout(0), e.codeViewport(0)
			if l.lines() < 2*len(lines) {
				t.Errorf("printing %v: %d lines", printing, l.lines())
			}
			for li := range l.lines() {
				start, end, _, _ := l.text.LineBounds(li)
				drawn := strings.TrimRight(string(l.proj.Disp[start:end]), " \t")
				if right := l.text.LineStops(li)[len([]rune(drawn))]; right > room {
					t.Errorf("printing %v: line %d is %v wide in %v: %q", printing, li, right, room, drawn)
				}
			}
		}
		e.Printing = false
	})
}

// Under a TextWidth a code panel reaches past the text to its longest line. It
// keeps that width wrapped, and wraps at it, and the control stays in its
// place.
func TestAWrappedPanelKeepsItsWidthPastTheText(t *testing.T) {
	s, d := openWrap(t, wrapNote+"\n```text\n"+strings.Repeat("sixty wide ", 6)+"\n```\n", true, 400)
	e := d.Editor
	var panel geom.Rect
	s.Do(func() {
		panel = e.codePanel(1)
		if panel.Right() <= e.bodyRight() || panel.Right() > e.width() {
			t.Errorf("the panel ends at %v, the text at %v", panel.Right(), e.bodyRight())
		}
	})
	at := wrapPoint(t, s, e, 1)
	s.Screen.Click(at)
	s.Sync()
	s.Do(func() {
		if p := e.codePanel(1); p.Width != panel.Width || p.X != panel.X {
			t.Errorf("wrapped, the panel is %v, from %v", p, panel)
		}
		w, _ := e.layout(1).text.Size()
		if text := e.textWidth(&e.Doc.Blocks[1]); w <= text || w > e.codeViewport(1)+e.px(8) {
			t.Errorf("the lines wrap %v wide, the text at %v, the panel at %v", w, text, e.codeViewport(1))
		}
		// Typed shorter than the room, the panel follows the longest line as
		// an unwrapped one does.
		e.FocusBlock(1, 0)
		e.Doc.Blocks[1].Text = "short"
		e.Refresh()
		if e.codeViewport(1) != e.textWidth(&e.Doc.Blocks[1]) || wrapWordOf(e, 1) != "Unwrap" {
			t.Errorf("a short line's panel shows %v and offers %q", e.codeViewport(1), wrapWordOf(e, 1))
		}
		e.Doc.Blocks[1].Text = wrapSentence
		e.Refresh()
	})
	s.Screen.Click(at)
	s.Sync()
	s.Do(func() {
		if e.CodeWrapped(e.Doc.Blocks[1].ID) || e.codePanel(1) != panel {
			t.Errorf("a second press leaves the panel %v, from %v", e.codePanel(1), panel)
		}
		// A block that fits in the room past the text is the same wrapped.
		last := len(e.Doc.Blocks) - 1
		before := e.codePanel(last)
		if before.Right() <= e.bodyRight() || wrapWordOf(e, last) != "" {
			t.Errorf("the last panel ends at %v and offers %q", before.Right(), wrapWordOf(e, last))
		}
		e.SetCodeWrapped(e.Doc.Blocks[last].ID, true)
		if e.codePanel(last) != before || e.layout(last).lines() != 1 {
			t.Errorf("wrapped, it is %v on %d lines, from %v", e.codePanel(last), e.layout(last).lines(), before)
		}
	})
}

// A block scrolled sideways starts at its left edge when it is wrapped and
// when it is unwrapped again, and no wheel or selection scrolls it between.
func TestWrappingDropsTheSidewaysScroll(t *testing.T) {
	s, d := openWrap(t, wrapNote, false, 0)
	e := d.Editor
	s.Do(func() {
		id := e.Doc.Blocks[1].ID
		if !e.codeWheel(1, geom.NewPoint(-3, 0), mod.None) || e.codeScrollOf(id) <= 0 {
			t.Error("the unwrapped block does not scroll")
		}
		e.SetCodeWrapped(id, true)
		e.SetCodeWrapped(id, false)
		if e.codeScrollOf(id) != 0 {
			t.Errorf("wrapped and unwrapped, the block is scrolled by %v", e.codeScrollOf(id))
		}
		e.codeWheel(1, geom.NewPoint(-3, 0), mod.None)
		e.SetCodeWrapped(id, true)
		if e.codeWheel(1, geom.NewPoint(-3, 0), mod.None) || e.codeWheel(1, geom.NewPoint(0, -3), mod.Shift) {
			t.Error("the wheel scrolls a wrapped block sideways")
		}
		e.setCodeScroll(id, 50)
		e.ensureCodePointVisible(1, e.codePanel(1).Right()+100)
		if x := e.bodyLeft() + e.textLeft(&e.Doc.Blocks[1]); e.textOrigin(1).X != x {
			t.Errorf("the wrapped text starts at %v, want %v", e.textOrigin(1).X, x)
		}
		e.SetCodeWrapped(id, false)
		if e.codeScrollOf(id) != 0 {
			t.Errorf("unwrapped, the block is scrolled by %v", e.codeScrollOf(id))
		}
	})
}

// The caret, a comment's wash and the find bar's matches follow the wrapped
// lines, and each line's number is beside its first drawn line.
func TestTheCaretAndTheWashesFollowWrappedLines(t *testing.T) {
	s, d := openWrap(t, wrapNote, true, 0)
	e := d.Editor
	s.Do(func() {
		e.LineNumbers = true
		e.Refresh()
		e.SetCodeWrapped(e.Doc.Blocks[3].ID, true)
		e.FocusBlock(3, len("first()\n"))
	})
	s.Screen.KeyPress(unison.KeyDown, mod.None)
	s.Screen.KeyPress(unison.KeyEnd, mod.None)
	s.Sync()
	s.Do(func() {
		l, panel := e.layout(3), e.codePanel(3)
		r, ok := e.CaretRect()
		if li := l.lineOf(l.drawn(e.Doc.Caret.Off)); li != 2 || l.hardEnd(li) {
			t.Errorf("Down and End leave the caret on drawn line %d", li)
		}
		if !ok || !e.caretVisible(r) || r.X < panel.X || r.X > panel.Right() || r.Y < panel.Y || r.Bottom() > panel.Bottom() {
			t.Errorf("the caret is at %v in %v", r, panel)
		}
		// The wash over the long line is on each line it is drawn on.
		start := len("first()\n")
		id := e.Decorations().AddSpan("test", 3, start, len(codeLongLine), SpanWash, unison.Yellow)
		rects := e.Decorations().SpanRects(id)
		if len(rects) != l.lines()-2 {
			t.Errorf("the wash is on %d lines of %d", len(rects), l.lines()-2)
		}
		for _, w := range rects {
			if w.X < panel.X || w.Right() > panel.Right() || w.Y < panel.Y || w.Bottom() > panel.Bottom() {
				t.Errorf("a wash at %v is outside %v", w, panel)
			}
		}
		// The last line's number is beside it, below every line of the one
		// before.
		_, top := l.caretAt(l.drawn(start + len(codeLongLine) + 1))
		if _, _, want, _ := l.text.LineBounds(l.lines() - 1); top != want {
			t.Errorf("the third line's number is at %v, its line at %v", top, want)
		}
		e.SetMarks([]Mark{{Block: e.Doc.Blocks[3].ID, Start: start + len(codeLongLine) - 6, End: start + len(codeLongLine), Current: true}})
		e.Refresh()
		if n := e.layout(3).lines(); n != l.lines() {
			t.Errorf("a match changes the lines from %d to %d", l.lines(), n)
		}
		p := e.TextPoint(3, start+len(codeLongLine)-1)
		if pos, _ := e.posAtPoint(p); pos.Off != start+len(codeLongLine)-1 {
			t.Errorf("a press on the last character lands at %d", pos.Off)
		}
	})
	s.Screen.Type("typed ")
	s.Do(func() {
		if !e.CodeWrapped(e.Doc.Blocks[3].ID) {
			t.Error("typing in the block unwrapped it")
		}
		checkRows(t, e, "typing in a wrapped block")
	})
}

// A program asks whether a block is wrapped and sets it by the block's id.
// The host's Laid runs after the rows have moved, and OnCodeWrap only for the
// person's press.
func TestAProgramWrapsABlock(t *testing.T) {
	s, d := openWrap(t, wrapNote, false, 0)
	e := d.Editor
	type press struct {
		id      int64
		wrapped bool
		top     float32 // the row below, when OnCodeWrap ran
	}
	var presses []press
	var laid []float32 // the row below, each time Laid ran
	var id int64
	var tall float32
	s.Do(func() {
		id = e.Doc.Blocks[1].ID
		emb, _ := e.Embedded()
		emb.Laid = func() { laid = append(laid, e.tops[2]) }
		e.Embed(emb)
		e.OnCodeWrap = func(id int64, wrapped bool) { presses = append(presses, press{id, wrapped, e.tops[2]}) }

		laid, tall = nil, d.FrameRect().Height
		d.ValidateLayout()
		below := e.tops[2]
		e.SetCodeWrapped(id, true)
		if !e.CodeWrapped(id) || e.CodeWrapped(e.Doc.Blocks[3].ID) {
			t.Error("the block set is not the one wrapped")
		}
		if len(laid) == 0 || laid[len(laid)-1] != e.tops[2] || e.tops[2] <= below {
			t.Errorf("Laid saw the row below at %v; it is at %v, from %v", laid, e.tops[2], below)
		}
		if !d.NeedsLayout || !d.Parent().NeedsLayout {
			t.Error("the document and its parent were not asked for a new layout")
		}
		// Asked again, or of a block that is not code or not there, nothing
		// happens.
		laid = nil
		e.SetCodeWrapped(id, true)
		e.SetCodeWrapped(e.Doc.Blocks[0].ID, true)
		e.SetCodeWrapped(-1, true)
		if len(laid) != 0 || e.CodeWrapped(e.Doc.Blocks[0].ID) || e.CodeWrapped(-1) {
			t.Error("a block that cannot be wrapped was")
		}
		if len(presses) != 0 {
			t.Errorf("setting it from a program told the host %v", presses)
		}
	})
	s.Sync()
	s.Do(func() {
		if d.FrameRect().Height <= tall {
			t.Errorf("the document is %v tall, from %v", d.FrameRect().Height, tall)
		}
	})
	at := wrapPoint(t, s, e, 1)
	s.Screen.Click(at)
	s.Screen.Click(at)
	s.Do(func() {
		if len(presses) != 2 || presses[0].id != id || presses[0].wrapped || presses[1].id != id || !presses[1].wrapped {
			t.Errorf("two presses told the host %v", presses)
			return
		}
		if presses[1].top != e.tops[2] || presses[0].top >= presses[1].top {
			t.Errorf("the host was told before the rows moved: %v, now %v", presses, e.tops[2])
		}
		// Another document has new blocks, and none is wrapped until the
		// host wraps it again.
		d.SetMarkdown(wrapNote)
		b := e.Doc.Blocks[1].ID
		if b == id || len(e.codeWrap) != 0 || e.CodeWrapped(b) || e.layout(1).lines() != 1 {
			t.Error("the block set again is wrapped")
		}
		e.SetCodeWrapped(b, true)
		if e.layout(1).lines() < 3 {
			t.Error("the block set again does not wrap")
		}
	})
}

// A deleted block that undo brings back is as it was shown.
func TestUndoBringsAWrappedBlockBackWrapped(t *testing.T) {
	s, e := openEditor(t, wrapNote)
	s.Do(func() {
		id := e.Doc.Blocks[3].ID
		e.SetCodeWrapped(id, true)
		tall := e.heights[3]
		e.Doc.DeleteBlocks([]int64{id})
		e.Refresh()
		if e.CodeWrapped(id) {
			t.Error("a block that is gone is wrapped")
		}
		e.Doc.Undo()
		e.Refresh()
		if !e.CodeWrapped(id) || e.heights[3] != tall {
			t.Errorf("undo brought the block back %v tall, from %v", e.heights[3], tall)
		}
	})
}

// A screen reader is given the control as a button named for what it does, and
// its Press does what the pointer's does.
func TestAScreenReaderWrapsABlock(t *testing.T) {
	s, d := openWrap(t, wrapNote, false, 0)
	e := d.Editor
	var told []bool
	s.Do(func() { e.OnCodeWrap = func(_ int64, wrapped bool) { told = append(told, wrapped) } })
	buttons := func(name string) (out []*accessibility.Node) {
		for _, n := range s.Tree().Nodes {
			if n.Name == name {
				out = append(out, n)
			}
		}
		slices.SortFunc(out, func(a, b *accessibility.Node) int { return int(a.Bounds.Y - b.Bounds.Y) })
		return out
	}
	if w, u, c := len(buttons("Wrap long lines")), len(buttons("Unwrap long lines")), len(buttons("Copy code")); w != 2 || u != 0 || c != 3 {
		t.Fatalf("%d Wrap, %d Unwrap and %d Copy buttons, want 2, 0 and 3", w, u, c)
	}
	press := func(n *accessibility.Node) {
		t.Helper()
		if !s.Screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press}) {
			t.Fatalf("%q refused a Press", n.Name)
		}
		s.Sync()
	}
	press(buttons("Wrap long lines")[0])
	s.Do(func() {
		if !e.CodeWrapped(e.Doc.Blocks[1].ID) {
			t.Error("a Press did not wrap the block")
		}
	})
	unwrap := buttons("Unwrap long lines")
	if len(unwrap) != 1 || len(buttons("Wrap long lines")) != 1 {
		t.Fatalf("%d Unwrap buttons after a Press, want 1", len(unwrap))
	}
	press(unwrap[0])
	if !slices.Equal(told, []bool{true, false}) {
		t.Errorf("the host was told %v", told)
	}
}
