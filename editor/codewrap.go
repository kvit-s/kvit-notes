package editor

// Wrapping a code block's long lines. A code block is drawn one line for each
// line of its source, and a line longer than the panel scrolls sideways
// (codescroll.go). The Wrap control in the header, left of Copy, wraps that
// block's lines inside the panel instead; it then reads Unwrap, and a press on
// it goes back. Raw Markdown, which is a file's front matter, is drawn in the
// same panel and has the control too, at the header's right edge, since it has
// no Copy. What is said of code blocks here goes for it as well.
//
// It is how the block is shown and no part of the note, so it is kept here by
// block id, as the scroll offset is, and is gone once another note is set. It
// outlasts the block's being deleted, so undo brings the block back as it was
// shown.
//
// The panel is as wide wrapped as unwrapped. Under an embedding's TextWidth
// that width follows the longest line (wideblocks.go), so the width of a
// wrapped block's longest line, laid out without wrapping, is kept with it.

import (
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// codeWrapGap is the space between the Wrap control and Copy.
const codeWrapGap = 4

// wrappedCode is what is kept for a wrapped code block: the width of its
// longest line unwrapped, and the text and style that was measured for.
type wrappedCode struct {
	key   layoutKey
	width float32
}

// CodeWrapped reports whether block id is a code block, or raw Markdown, whose
// long lines are wrapped.
func (e *Editor) CodeWrapped(id int64) bool {
	b := e.Doc.Block(id)
	return b != nil && e.wrapsCode(b)
}

// SetCodeWrapped wraps the long lines of block id, a code block or raw
// Markdown, inside its panel, or draws them one line for each line of its
// source again, and lays the editor out. The note does not change, and
// OnCodeWrap does not run. It does nothing for a block of another kind or one
// that is not in the note.
//
// SetDoc and Document.SetMarkdown make new blocks, none of them wrapped, so a
// program that sets a document again wraps its blocks again after that.
func (e *Editor) SetCodeWrapped(id int64, wrapped bool) {
	b := e.Doc.Block(id)
	if b == nil || !wrapsLines(b) || wrapped == e.wrapsCode(b) {
		return
	}
	if wrapped {
		e.codeWrap[id] = &wrappedCode{}
		// Unwrapped again, it starts at its left edge.
		delete(e.codeScroll, id)
	} else {
		delete(e.codeWrap, id)
	}
	e.rows.remeasure(id)
	e.relayout()
}

// toggleCodeWrap is a press on code block i's Wrap or Unwrap, with the pointer
// or by a screen reader.
func (e *Editor) toggleCodeWrap(i int) {
	if !e.wrapShows(i) {
		return
	}
	id := e.Doc.Blocks[i].ID
	wrapped := !e.CodeWrapped(id)
	e.SetCodeWrapped(id, wrapped)
	if e.OnCodeWrap != nil {
		e.OnCodeWrap(id, wrapped)
	}
}

// wrapsLines reports whether b is of a kind whose long lines can be wrapped.
func wrapsLines(b *Block) bool { return b.Kind == Code || b.Kind == Raw }

// wrapsCode reports whether b is a code block whose long lines are wrapped.
func (e *Editor) wrapsCode(b *Block) bool {
	return wrapsLines(b) && e.codeWrap[b.ID] != nil
}

// unwrappedWidth is the width of code block i's longest line without wrapping,
// whether or not the block is wrapped.
func (e *Editor) unwrappedWidth(i int) float32 {
	b := &e.Doc.Blocks[i]
	if !e.wrapsCode(b) {
		w, _ := e.layout(i).text.Size()
		return w
	}
	kept := e.codeWrap[b.ID]
	key := layoutKey{text: b.Text, attrs: b.Attrs, lang: b.Lang, kind: b.Kind, noWrap: true, caret: -1, generation: e.generation}
	if kept.key != key {
		w, _ := e.layOut(b, 0, true, -1, 0, 0).text.Size()
		*kept = wrappedCode{key, w}
	}
	return kept.width
}

// wrapShows reports whether code block i's header has the Wrap control: while
// the block is wrapped, and while its longest line is wider than its panel. A
// block drawn as something other than its code has none.
func (e *Editor) wrapShows(i int) bool {
	return e.codeTextShows(i) && (e.wrapsCode(&e.Doc.Blocks[i]) || e.codeMaxScroll(i) > 0)
}

// wrapButton is the Wrap control in code block i's header, and false when the
// header has none: left of Copy, or where Copy would end in a header without
// it. It is as wide as "Unwrap" with its word drawn against its right edge, as
// Copy's is, so neither word moves it.
func (e *Editor) wrapButton(i int) (geom.Rect, bool) {
	if !e.wrapShows(i) {
		return geom.Rect{}, false
	}
	r := e.copyButton(i)
	right := r.Right()
	if e.Doc.Blocks[i].Kind == Code {
		right = r.X - e.px(codeWrapGap)
	}
	w, _ := e.label("Unwrap", e.chrome(kvitui.RoleCaption, text.Regular, e.tok().TextSecondary)).Size()
	w += 2 * e.px(codeCopyPad)
	return geom.NewRect(right-w, r.Y, w, r.Height), true
}

// wrapButtonAt reports whether where is on code block i's Wrap control.
func (e *Editor) wrapButtonAt(i int, where geom.Point) bool {
	r, ok := e.wrapButton(i)
	return ok && where.In(r)
}

// wrapWord is what code block i's Wrap control says, and what a screen reader
// calls it.
func (e *Editor) wrapWord(i int) (word, name string) {
	if e.wrapsCode(&e.Doc.Blocks[i]) {
		return "Unwrap", "Unwrap long lines"
	}
	return "Wrap", "Wrap long lines"
}

// drawWrapButton draws code block i's Wrap control, when it has one.
func (e *Editor) drawWrapButton(gc *unison.Canvas, i int) {
	r, ok := e.wrapButton(i)
	if !ok {
		return
	}
	c := e.tok().TextSecondary
	if e.hover == e.Doc.Blocks[i].ID && e.part == partCodeWrap {
		c = e.tok().TextPrimary
	}
	word, _ := e.wrapWord(i)
	l := e.label(word, e.chrome(kvitui.RoleCaption, text.Regular, c))
	w, _ := l.Size()
	pad := e.px(codeCopyPad)
	l.Draw(gc, r.Right()-pad-w, r.Y+pad)
}
