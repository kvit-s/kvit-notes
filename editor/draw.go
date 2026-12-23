package editor

// Drawing the rows in view: each row's tint, the focus bar, the gutter, the
// kind-specific parts (list markers, the quote bar, the code panel, the
// divider) and the text, then the caret.

import (
	"github.com/kvit-s/kvit-notes/highlight"
	"strconv"
	"strings"
	"time"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/icons"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/pathop"
)

func (e *Editor) fill(gc *unison.Canvas, r geom.Rect, c palette.Color) {
	gc.DrawRect(r, kvitui.Color(c).Paint(gc, r, paintstyle.Fill))
}

func (e *Editor) fillRound(gc *unison.Canvas, r geom.Rect, radius float32, c palette.Color) {
	gc.DrawRoundedRect(r, geom.NewSize(radius, radius), kvitui.Color(c).Paint(gc, r, paintstyle.Fill))
}

// stroke outlines a rounded rectangle whose outer edge is r.
func (e *Editor) stroke(gc *unison.Canvas, r geom.Rect, radius, width float32, c palette.Color) {
	p := kvitui.Color(c).Paint(gc, r, paintstyle.Stroke)
	p.SetStrokeWidth(width)
	inner := max(0, radius-width/2)
	gc.DrawRoundedRect(r.Inset(geom.NewUniformInsets(width/2)), geom.NewSize(inner, inner), p)
}

// label lays out a line of the editor's own chrome.
func (e *Editor) label(s string, st text.Style) *text.Layout {
	return e.ui.Fonts.Layout([]text.Span{{Text: s, Style: st}}, text.Options{})
}

func (e *Editor) draw(gc *unison.Canvas, dirty geom.Rect) {
	if w := e.ContentRect(false).Width; w > 0 {
		e.measureAt(w)
	}
	first, last := e.visibleRows(dirty)
	for i := first; i <= last; i++ {
		if e.drag != nil && e.drag.active && e.Doc.Blocks[i].ID == e.drag.id {
			// The row being dragged is drawn faded, gutter and all, where
			// it has got to.
			gc.SaveWithOpacity(dragOpacity)
			e.drawGutter(gc, i)
			e.drawRow(gc, i)
			gc.Restore()
			continue
		}
		if e.Typewriter != nil && e.Doc.Focused && e.Doc.Blocks[i].ID != e.Doc.Caret.Block {
			// Typewriter mode fades every block but the caret's.
			gc.SaveWithOpacity(typewriterOpacity)
			e.drawRow(gc, i)
			gc.Restore()
			continue
		}
		e.drawRow(gc, i)
	}
	e.drawOver(gc, first, last)
	e.drawGap(gc)
	e.drawLightbox(gc)
	if r, ok := e.caretRect(); ok && e.Focused() && !e.blinkOff && e.caretVisible(r) {
		e.fill(gc, r, e.tok().TextPrimary)
	}
}

// drawGap draws the seam caret: the faint line where a click would arm it,
// the accent line where it is armed, blinking with the text caret, and the
// drop indicator while a multi-block drag is over a seam.
func (e *Editor) drawGap(gc *unison.Canvas) {
	if e.dropIndex >= 0 {
		if y, ok := e.gapRect(e.dropIndex, 3); ok {
			e.fill(gc, y, e.tok().Accent)
		}
		return
	}
	if e.drag != nil && e.drag.active && e.drag.multi && e.drag.gap >= 0 {
		if y, ok := e.gapRect(e.drag.gap, 3); ok {
			e.fill(gc, y, e.tok().Accent)
		}
		return
	}
	if e.Doc.ReadOnly || e.gapSuspended() {
		return
	}
	if e.gapHover >= 0 && e.gapHover != e.gapArmed {
		if y, ok := e.gapRect(e.gapHover, 2); ok {
			gc.SaveWithOpacity(0.35)
			e.fill(gc, y, e.tok().Accent)
			gc.Restore()
		}
	}
	if e.gapArmed >= 0 {
		if y, ok := e.gapRect(e.gapArmed, 3); ok {
			if e.blinkOff {
				gc.SaveWithOpacity(0.4)
				e.fill(gc, y, e.tok().Accent)
				gc.Restore()
			} else {
				e.fill(gc, y, e.tok().Accent)
			}
		}
	}
}

// gapRect is the seam line's rectangle in the editor's coordinates.
func (e *Editor) gapRect(g int, h float32) (geom.Rect, bool) {
	if g < 0 || g > len(e.Doc.Blocks) || len(e.Doc.Blocks) == 0 {
		return geom.Rect{}, false
	}
	y := e.gapLineY(g) - e.px(h)/2
	x := e.side() + e.px(gapLeftInset)
	w := e.bodyRight() - e.side() - e.px(gapLeftInset+gapRightInset)
	if w <= 0 {
		return geom.Rect{}, false
	}
	return geom.NewRect(x, y, w, e.px(h)), true
}

// caretVisible reports whether the caret shows: a code block clips it to
// its viewport, so a caret scrolled away with the scrollbar is not drawn
// over the panel, and a block that stays drawn has no text for one.
func (e *Editor) caretVisible(r geom.Rect) bool {
	if !e.showsCaret() {
		return false
	}
	i := e.Doc.Index(e.Doc.Caret.Block)
	if e.staysDrawn(i) {
		return false
	}
	if i < 0 || !e.codeNoWrap(&e.Doc.Blocks[i]) {
		return true
	}
	view := e.codeViewportRect(i)
	return r.X >= view.X-e.px(1) && r.X <= view.Right()+e.px(1)
}

// dragOpacity is how strongly a row being dragged is drawn, and
// typewriterOpacity a block away from the caret in typewriter mode.
const (
	dragOpacity       = 0.35
	typewriterOpacity = 0.32
)

func (e *Editor) drawRow(gc *unison.Canvas, i int) {
	d := e.Doc
	b := &d.Blocks[i]
	t := e.tok()
	focused := d.Focused && d.Caret.Block == b.ID
	body := e.bodyRect(i)
	radius := e.px(4)
	switch {
	case e.blockSel[b.ID]:
		e.fillRound(gc, body, radius, t.BlockSelectionTint)
		e.stroke(gc, body, radius, e.px(1), t.Accent)
	case e.hover == b.ID && !focused && e.drag == nil && e.msel == nil && !e.seams.readOnlyLook():
		e.fillRound(gc, body, radius, t.BlockHoverTint)
	}
	if focused && !d.CrossBlock() && !e.seams.readOnlyLook() {
		e.fill(gc, geom.NewRect(e.focusBarX(), e.tops[i], e.px(focusBar), e.heights[i]), t.FocusRing)
	}
	if e.hover == b.ID && e.drag == nil && e.msel == nil && !d.ReadOnly && !e.seams.noGutter() {
		e.drawGutter(gc, i)
	}
	if b.Kind == Quote || b.Quoted != 0 {
		e.drawQuoteBar(gc, i)
	}
	switch b.Kind {
	case Divider:
		e.drawDivider(gc, i)
		return
	case Code, Raw, Table:
		if g, ok := e.tableShowsGrid(i); ok {
			e.drawGrid(gc, i, g)
			return
		}
		if e.tocShows(i) {
			e.drawToc(gc, i)
			return
		}
		if e.boardShows(i) {
			e.drawBoard(gc, i)
			return
		}
		if e.queryShows(i) {
			e.drawQuery(gc, i)
			return
		}
		if e.diagramReads(i) {
			e.drawDiagram(gc, i)
			return
		}
		e.drawCodePanel(gc, i)
		e.drawLineNumbers(gc, i)
		e.drawDiagramPreview(gc, i)
	case Math:
		if e.drawMath(gc, i) {
			return
		}
	case Callout:
		e.drawCallout(gc, i)
		if !e.calloutOpen(b) {
			return
		}
	case Bullet, Numbered, Todo:
		e.drawMarker(gc, i)
	}
	e.drawSpansBehind(gc, i)
	l := e.layout(i)
	o := e.textOrigin(i)
	if _, ok, shows := e.pictureBlock(i); ok {
		if !shows {
			e.drawPicture(gc, i, o)
			return
		}
		l.text.Draw(gc, o.X, o.Y)
		drawInlineMath(gc, l.text, l.proj, o.X, o.Y)
		e.drawPicture(gc, i, geom.NewPoint(o.X, o.Y+l.height()+e.px(pictureGap)))
		return
	}
	if b.Text == "" && b.Kind == Paragraph && e.Placeholder != "" {
		st := l.style
		st.Color = colour(t.TextDisabled)
		e.ui.Fonts.Layout([]text.Span{{Text: e.Placeholder, Style: st}}, text.Options{Pitch: l.pitch}).Draw(gc, o.X, o.Y)
	}
	if e.isCodeText(b) {
		e.drawCodeText(gc, i, l, o)
		e.drawCodeScroll(gc, i)
		e.drawCodeHint(gc, i)
		return
	}
	l.text.Draw(gc, o.X, o.Y)
	drawInlineMath(gc, l.text, l.proj, o.X, o.Y)
	e.drawDropCap(gc, i)
}

// drawQuoteBar draws the bar beside row i of a quote, down to the next row
// when that is in the same quote.
func (e *Editor) drawQuoteBar(gc *unison.Canvas, i int) {
	bottom := e.tops[i] + e.heights[i]
	if bs := e.Doc.Blocks; i+1 < len(e.tops) && sameQuote(&bs[i], &bs[i+1]) {
		bottom = e.tops[i+1] + e.px(quoteBarWidth)
	}
	bar := geom.NewRect(e.bodyLeft()+e.px(contentLeft-quoteShift), e.tops[i], e.px(quoteBarWidth), bottom-e.tops[i])
	e.fillRound(gc, bar, e.px(quoteBarWidth)/2, e.tok().QuoteBar)
}

// drawCodeText draws a code block's text clipped to its viewport.
func (e *Editor) drawCodeText(gc *unison.Canvas, i int, l *blockLayout, o geom.Point) {
	view := e.codeViewportRect(i)
	gc.Save()
	defer gc.Restore()
	gc.ClipRect(view, pathop.Intersect, true)
	l.text.Draw(gc, o.X, o.Y)
	drawInlineMath(gc, l.text, l.proj, o.X, o.Y)
}

// drawDivider draws a divider in its style, thickness, colour and width:
// solid unless style says dashed, dotted or double, 2 px unless thickness
// says 1 to 12, the border colour unless color names one, the full width
// unless width gives a share.
func (e *Editor) drawDivider(gc *unison.Canvas, i int) {
	b := &e.Doc.Blocks[i]
	t := e.tok()
	body := e.contentRect(i)
	c := t.Border
	if e.Doc.Focused && e.Doc.Caret.Block == b.ID {
		c = t.Accent
	}
	if v, ok := b.Attr("color"); ok {
		if p, err := palette.ParseHex(v); err == nil {
			c = p
		}
	}
	thick := float32(2)
	if v, ok := b.Attr("thickness"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			thick = float32(min(12, max(1, n)))
		}
	}
	thick = e.px(thick)
	full := body.Width - e.px(listShift+contentRight)
	w := full
	if v, ok := b.Attr("width"); ok && v != "full" {
		if n, err := strconv.Atoi(strings.TrimSuffix(v, "%")); err == nil {
			w = full * float32(min(100, max(10, n))) / 100
		}
	}
	x := body.X + e.px(listShift) + (full-w)/2
	y := e.tops[i] + (e.heights[i]-thick)/2
	style, _ := b.Attr("style")
	switch style {
	case "dashed", "dotted":
		dash, gap := 3*thick, 2*thick
		if style == "dotted" {
			dash, gap = thick, thick
		}
		for px := x; px < x+w; px += dash + gap {
			e.fill(gc, geom.NewRect(px, y, min(dash, x+w-px), thick), c)
		}
	case "double":
		e.fill(gc, geom.NewRect(x, y-thick, w, thick), c)
		e.fill(gc, geom.NewRect(x, y+thick, w, thick), c)
	default:
		e.fill(gc, geom.NewRect(x, y, w, thick), c)
	}
}

// drawMarker draws a list item's bullet, number or check box.
func (e *Editor) drawMarker(gc *unison.Canvas, i int) {
	d := e.Doc
	b := &d.Blocks[i]
	t := e.tok()
	l := e.layout(i)
	x := e.rowLeft(i) + e.markerLeft(b)
	y := e.textOrigin(i).Y
	st := l.style
	st.Color = colour(t.TextSecondary)
	st.Weight, st.Italic, st.Strike = text.Regular, false, false
	switch b.Kind {
	case Bullet:
		glyph := []string{"•", "◦", "▪"}[b.Indent%3]
		e.ui.Fonts.Layout([]text.Span{{Text: glyph, Style: st}}, text.Options{Pitch: l.pitch}).Draw(gc, x+e.px(bulletInset), y)
	case Numbered:
		n := strconv.Itoa(ListNumber(d.Blocks, i)) + "."
		e.ui.Fonts.Layout([]text.Span{{Text: n, Style: st}}, text.Options{Pitch: l.pitch}).Draw(gc, x+e.px(numberInset), y)
	case Todo:
		box := e.checkBox(i)
		r := e.px(checkBoxRadius)
		if b.Checked {
			e.fillRound(gc, box, r, t.Accent)
			if g, ok := icons.Glyph("check"); ok {
				mark := e.ui.Icon(int(e.px(checkGlyph)), t.OnAccent)
				mark.Weight = text.Bold
				gl := e.label(string(g), mark)
				w, h := gl.Size()
				gl.Draw(gc, box.X+(box.Width-w)/2, box.Y+(box.Height-h)/2)
			}
		} else {
			e.stroke(gc, box, r, e.px(checkBoxBorder), t.BorderStrong)
		}
	}
}

// Where a bullet and a number sit in their marker, and the check box's
// border and tick.
const (
	bulletInset    = 3
	numberInset    = 2
	checkBoxInset  = 3
	checkBoxBorder = 1.5
	checkGlyph     = 12
)

// checkBox is a to-do's check box.
func (e *Editor) checkBox(i int) geom.Rect {
	b := &e.Doc.Blocks[i]
	l := e.layout(i)
	s := e.px(checkBoxSize)
	y := e.textOrigin(i).Y + max(0, (l.pitch-s)/2-e.px(1))
	return geom.NewRect(e.rowLeft(i)+e.markerLeft(b)+e.px(checkBoxInset), y, s, s)
}

// codePanel is a code block's panel.
func (e *Editor) codePanel(i int) geom.Rect {
	body := e.contentRect(i)
	top := e.tops[i] + e.px(codeRowTop)
	return geom.NewRect(body.X+e.px(codeInset), top, body.Width-e.px(codeInset+contentRight), e.codePanelHeight(i))
}

// codeStrips are the heights of a code panel's header, which holds the
// language, Wrap and Copy, and of its footer, which holds the hint and the
// scrollbar. A printed panel has none of them, so both are only the room
// that keeps the code as far from the panel's top and bottom as from its
// side.
func (e *Editor) codeStrips() (header, footer float32) {
	if e.Printing {
		return codePadSide - codeTextPad, codePadSide - codeTextPad
	}
	return codeHeader, codeFooter
}

// codePanelHeight is the height of block i's code panel: the header, the
// code with its padding, and the footer.
func (e *Editor) codePanelHeight(i int) float32 {
	header, footer := e.codeStrips()
	return e.px(header+2*codeTextPad+footer) + e.layout(i).height()
}

// copyButton is the code panel's Copy button, in its header. It is as wide
// as "Copied", which it says for a moment after a copy, and its word is
// drawn against its right edge, so neither word moves that edge and a press
// anywhere on either copies.
func (e *Editor) copyButton(i int) geom.Rect {
	p := e.codePanel(i)
	l := e.label("Copied", e.chrome(kvitui.RoleCaption, text.Regular, e.tok().TextSecondary))
	w, h := l.Size()
	pad := e.px(codeCopyPad)
	return geom.NewRect(p.Right()-e.px(codePadSide)-w-2*pad, p.Y+(e.px(codeHeader)-h)/2-pad, w+2*pad, h+2*pad)
}

// codeCopyPad is the room around the Copy button's word that a press hits.
const codeCopyPad = 2

// copiedFor is how long a copy control says "Copied" after it copied.
const copiedFor = 1500 * time.Millisecond

// copyCode puts code block i's text on the clipboard, for a press on its
// Copy button and a screen reader's Press alike.
func (e *Editor) copyCode(i int) {
	b := &e.Doc.Blocks[i]
	e.copyFrom(b.ID, partCopy, b.Text)
	unison.AnnounceForAccessibility("Copied")
}

// copyFrom puts s on the clipboard from control part of block id, which
// then says "Copied" for copiedFor. Another copy before then starts the
// time again, and moves the word to its own control. It tells neither the
// application nor a screen reader: the caller says what was copied.
func (e *Editor) copyFrom(id int64, part gutterPart, s string) {
	unison.ClipboardSetText(s)
	e.copied = partKey{id, part}
	e.copiedGen++
	gen := e.copiedGen
	unison.InvokeTaskAfter(func() {
		if e.copiedGen != gen {
			return
		}
		e.copied = partKey{}
		e.MarkForRedraw()
	}, copiedFor)
	e.MarkForRedraw()
}

// copyWord is what control part of block id says: word, or "Copied" for a
// moment after it copied.
func (e *Editor) copyWord(id int64, part gutterPart, word string) string {
	if e.copied == (partKey{id, part}) {
		return "Copied"
	}
	return word
}

// lineNumberWidth is the room a code block's line numbers take before its
// text, 0 without them: two digits or as many as the last number has, and
// a gap.
func (e *Editor) lineNumberWidth(b *Block) float32 {
	if !e.LineNumbers || b.Kind != Code || isToc(b) {
		return 0
	}
	digits := len(strconv.Itoa(strings.Count(b.Text, "\n") + 1))
	w, _ := e.label("0", e.blockStyle(b)).Size()
	return float32(max(2, digits))*w + e.px(18)
}

// drawLineNumbers numbers each line of a code block where it starts.
func (e *Editor) drawLineNumbers(gc *unison.Canvas, i int) {
	b := &e.Doc.Blocks[i]
	if e.lineNumberWidth(b) == 0 {
		return
	}
	l := e.layout(i)
	o := e.textOrigin(i)
	x := e.codePanel(i).X + e.px(codePadSide)
	st := e.blockStyle(b)
	st.Color = colour(e.tok().TextFaint)
	off := 0
	for n, line := range strings.Split(b.Text, "\n") {
		_, top := l.caretAt(l.drawn(off))
		e.ui.Fonts.Layout([]text.Span{{Text: strconv.Itoa(n + 1), Style: st}}, text.Options{Pitch: l.pitch}).Draw(gc, x, o.Y+top)
		off += len([]rune(line)) + 1
	}
}

// languageLabel is what a code block's header says its language is.
func languageLabel(b *Block) string {
	switch {
	case b.Kind == Raw:
		return "Markdown kept as written"
	case b.Kind == Table:
		return "table"
	case b.Kind == Math:
		return "math"
	case b.Lang == "":
		return "plain text"
	}
	return b.Lang
}

// languageOpens reports whether a press on the language in block i's header
// opens the language menu: a code block's does in a document that can be
// edited. In a read-only one, and over raw Markdown, a table's source and TeX,
// the header only says what the block is, and a block drawn as something other
// than its code, such as a query's results, has no header.
func (e *Editor) languageOpens(i int) bool {
	return e.Doc.Blocks[i].Kind == Code && !e.Doc.ReadOnly && e.codeTextShows(i)
}

// headerWords are the words at the left of block i's header, with an arrow
// after them where they open the language menu.
func (e *Editor) headerWords(i int) string {
	words := languageLabel(&e.Doc.Blocks[i])
	if e.languageOpens(i) {
		words += " ▾"
	}
	return words
}

// languageButton is the header's language label, which a press opens the
// language menu from where languageOpens.
func (e *Editor) languageButton(i int) geom.Rect {
	p := e.codePanel(i)
	l := e.label(e.headerWords(i), e.chrome(kvitui.RoleCaption, text.Regular, e.tok().TextSecondary))
	w, h := l.Size()
	pad := e.px(codeCopyPad)
	return geom.NewRect(p.X+e.px(codePadSide)-pad, p.Y+(e.px(codeHeader)-h)/2-pad, w+2*pad, h+2*pad)
}

// languageItems are the language menu: plain text, plain code, the two
// diagram kinds, then every language Kvit colours. A choice goes through
// Doc.SetCodeLanguage, so choosing "Text diagram" straightens the block's
// drawing, and "Plain code" keeps the block from ever being tagged as a
// diagram.
func (e *Editor) languageItems(id int64) []kvitui.MenuItem {
	b := e.Doc.Block(id)
	if b == nil {
		return nil
	}
	set := func(lang string) func() {
		return func() {
			e.Doc.SetCodeLanguage(id, lang)
			e.changed()
		}
	}
	item := func(name, lang string) kvitui.MenuItem {
		return kvitui.MenuItem{Text: kvitui.PlainMenuText(name), Checked: b.Lang == lang, OnSelect: set(lang)}
	}
	items := []kvitui.MenuItem{item("Plain text", ""), item("Plain code", "plain"), {Separator: true},
		item("Mermaid", "mermaid"), item("Text diagram", "diagram"), {Separator: true}}
	for _, l := range highlight.Languages() {
		items = append(items, item(l.Name, l.ID))
	}
	return items
}

// drawCodePanel draws a code block's panel, and its header's controls
// except on paper, where nobody can press them.
func (e *Editor) drawCodePanel(gc *unison.Canvas, i int) {
	b := &e.Doc.Blocks[i]
	t := e.tok()
	p := e.codePanel(i)
	r := e.px(codePanelRadius)
	e.fillRound(gc, p, r, t.CodePanelBackground)
	e.stroke(gc, p, r, e.px(1), t.Border)
	if e.Printing {
		return
	}
	hc := t.TextSecondary
	if e.languageOpens(i) && e.hover == b.ID && e.part == partLanguage {
		hc = t.TextPrimary
	}
	head := e.label(e.headerWords(i), e.chrome(kvitui.RoleCaption, text.Regular, hc))
	_, h := head.Size()
	y := p.Y + (e.px(codeHeader)-h)/2
	head.Draw(gc, p.X+e.px(codePadSide), y)
	if b.Kind == Code {
		c := t.TextSecondary
		if e.hover == b.ID && e.part == partCopy {
			c = t.TextPrimary
		}
		btn := e.copyButton(i)
		cp := e.label(e.copyWord(b.ID, partCopy, "Copy"), e.chrome(kvitui.RoleCaption, text.Regular, c))
		w, _ := cp.Size()
		cp.Draw(gc, btn.Right()-e.px(codeCopyPad)-w, y)
	}
	e.drawWrapButton(gc, i)
}

// returnHint is what Ctrl+Enter does in a block whose source shows, as the hint
// under the source of code, an equation or a diagram says it: it starts a new
// block, or in the message box sends. It is "" in a read-only document, where
// it does nothing, and where an embedding has it do something else.
func (e *Editor) returnHint() string {
	switch {
	case e.Doc.ReadOnly:
		return ""
	case !e.seams.framed() || e.seams.emb.ReturnPressed == nil:
		return KeyNames("Ctrl+Enter: new block")
	case e.seams.emb.returnSends:
		return KeyNames("Ctrl+Enter: send")
	}
	return ""
}

// drawCodeHint names the key that leaves a code block in its footer, while
// the caret is in it. It draws after the scrollbar, so the hint stays
// readable where the two overlap.
func (e *Editor) drawCodeHint(gc *unison.Canvas, i int) {
	b := &e.Doc.Blocks[i]
	d := e.Doc
	if !d.Focused || d.Caret.Block != b.ID {
		return
	}
	t := e.tok()
	p := e.codePanel(i)
	hintSize := max(9, e.ui.Typography.MonoSize()-4)
	hint := e.ui.Fonts.Layout([]text.Span{{Text: e.returnHint(),
		Style: text.Style{Family: e.ui.Typography.FontFamily(), Size: float32(hintSize), Color: colour(t.TextFaint)}}}, text.Options{})
	hw, hh := hint.Size()
	hint.Draw(gc, p.Right()-e.px(codePadSide)-hw, p.Bottom()-(e.px(codeFooter)+hh)/2)
}

// gutterPart is one of the gutter's controls, or a part of a row that acts
// on a press.
type gutterPart int

const (
	partNone gutterPart = iota
	partHandle
	partMenu
	partCheck
	partCopy
	// A callout's header: its fold arrow, its type, its title and its
	// colour.
	partFold
	partCalloutType
	partCalloutTitle
	partCalloutColor
	partTocEntry // an entry of a table of contents
	// An embed card's title, which opens the page, and its Load preview
	// button.
	partEmbedOpen
	partEmbedLoad
	partPictureLoad // a remote picture's card, approving its origin and loading it
	partTableCell   // a table grid cell, making it live
	partTableGrip   // a table column border, dragging its width
	partTableAddRow // the + Row button under a live table
	partTableAddCol // the + Column button under a live table
	partCodeBar     // a code block's horizontal scrollbar
	partCodeWrap    // a code block's Wrap control
	partLanguage    // a code block's language, which opens the language menu
	partQueryRow    // a query block's row or card
)

// gutterCellRect is one of the gutter's two controls for row i: the
// block-menu button, then the handle nearer the text.
func (e *Editor) gutterCellRect(i int, p gutterPart) geom.Rect {
	left := e.side() + (e.px(gutterWidth)-e.px(gutterButton+gutterColumnGap+gutterNarrow))/2
	x, w := left, e.px(gutterButton)
	if p == partHandle {
		x, w = left+e.px(gutterButton+gutterColumnGap), e.px(gutterNarrow)
	}
	return geom.NewRect(x, e.tops[i]+e.gutterY(i), w, e.px(gutterButton))
}

// gutterY is how far below row i's top the gutter's controls are: centred
// on the text's first line where the row starts with text, and gutterTop
// down a row that starts with a panel, a picture or a rule.
func (e *Editor) gutterY(i int) float32 {
	b := &e.Doc.Blocks[i]
	top, _ := e.rowPad()
	if !e.rowDrawsText(i) || e.textTop(b) != top {
		return e.px(gutterTop)
	}
	return top + (e.natural(e.blockStyle(b)).height-e.px(gutterButton))/2
}

// gutterControls are the gutter's controls with what a screen reader calls
// them.
var gutterControls = []struct {
	part gutterPart
	name string
}{
	{partMenu, "Block menu"},
	{partHandle, "Drag to move, click to select"},
}

func (e *Editor) drawGutter(gc *unison.Canvas, i int) {
	t := e.tok()
	radius := e.px(gutterRadius)
	// The handle: four dots.
	r := e.gutterCellRect(i, partHandle)
	if e.part == partHandle {
		e.fillRound(gc, r, radius, t.HoverTint)
	}
	dot, gap := e.px(handleDot), e.px(handleDotGap)
	x0, y0 := r.X+(r.Width-2*dot-gap)/2, r.Y+(r.Height-2*dot-gap)/2
	faint := kvitui.Color(t.TextFaint).SetAlphaIntensity(handleOpacity)
	for row := range 2 {
		for col := range 2 {
			d := geom.NewRect(x0+float32(col)*(dot+gap), y0+float32(row)*(dot+gap), dot, dot)
			gc.DrawRect(d, faint.Paint(gc, d, paintstyle.Fill))
		}
	}
	// The block-menu button: three bars.
	r = e.gutterCellRect(i, partMenu)
	c := t.TextMuted
	if e.part == partMenu {
		e.fillRound(gc, r, radius, t.HoverTint)
		c = t.TextPrimary
	}
	bw, bh, bg := e.px(menuBarWidth), e.px(menuBarHeight), e.px(menuBarGap)
	x, y := r.X+(r.Width-bw)/2, r.Y+(r.Height-3*bh-2*bg)/2
	for k := range 3 {
		e.fillRound(gc, geom.NewRect(x, y+float32(k)*(bh+bg), bw, bh), bh/2, c)
	}
}
