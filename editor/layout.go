package editor

// Laying out one block's text with its inline formatting, and the geometry
// the caret needs: where a drawn offset is, and which drawn offset is at a
// point. The text package shapes and wraps the text; this file decides what
// is drawn (the projection of the source) and in which style.

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kvit-s/kvit-notes/highlight"
	"github.com/kvit-s/kvit-notes/mathtex"

	"github.com/kvit-s/kvit-ui/kvitui/text"
)

// blockLayout is one block's text as drawn: the projection of its source,
// laid out at a width. Offsets into the layout are drawn offsets; the
// projection maps them to and from source offsets.
type blockLayout struct {
	proj  projection
	text  *text.Layout
	style text.Style // the block's base style
	pitch float32
	width float32
	// syntax is a code block's text and its colours, for the block's next
	// layout to go on from; nil for a block without a language. The layouts of
	// a block have one between them, brought up to date by the last.
	syntax *highlight.Block
}

// layoutKey is everything a block's layout depends on, so a layout is kept
// until one of them changes.
type layoutKey struct {
	text       string
	attrs      string
	lang       string // a code block's language, which its colours follow
	kind       Kind
	checked    bool
	quoted     bool // in a quote, whose text has a colour of its own
	width      float32
	caret      int  // -1 when the block does not hold the caret, or looks the same with it
	selA, selB int  // the selection inside the block, in source offsets
	generation int  // bumped when the theme or typography changes
	marks      int  // the find bar's matches in the block (blockMarks.key)
	noWrap     bool // a line for each line of the source (codeNoWrap)

	// fill is the width a table's grid spans when its room is wider
	// (wideblocks.go).
	fill float32
}

// styleFor is the style of a drawn character with the given inline flags.
func (e *Editor) styleFor(f runeFlags, base text.Style) text.Style {
	t := e.tok()
	st := base
	if f&fMarker != 0 {
		st.Color = colour(t.Marker)
		return withSelection(e, st, f)
	}
	if f&fBlank != 0 {
		st.Color.A = 0
		return st
	}
	if f&fBold != 0 {
		st.Weight = text.Bold
	}
	if f&fItalic != 0 {
		st.Italic = true
	}
	if f&fStrike != 0 {
		st.Strike = true
	}
	if f&fUnderline != 0 {
		st.Underline = true
	}
	if f&fHighlight != 0 {
		st.Background = colour(t.HighlightBackground)
	}
	if f&fCode != 0 {
		st.Family = e.monoFamily()
		st.Background = colour(t.InlineCodeBackground)
	}
	if f&fLink != 0 {
		st.Color = colour(t.Link)
		st.Underline = true
	}
	if f&fMath != 0 && !mathtex.Available() {
		// Without the math library a formula's TeX is drawn in italics. With
		// it, the TeX shows only while it is edited, upright; the rest of
		// the time the formula is typeset (mathinline.go).
		st.Italic = true
	}
	switch {
	case f&fMatchCurrent != 0:
		st.Background = colour(t.SearchCurrentBackground)
	case f&fMatch != 0:
		st.Background = colour(t.SearchMatchBackground)
	}
	switch {
	case f&fCodeKeyword != 0:
		st.Color = colour(t.CodeKeyword)
	case f&fCodeType != 0:
		st.Color = colour(t.CodeType)
	case f&fCodeString != 0:
		st.Color = colour(t.CodeString)
	case f&fCodeComment != 0:
		st.Color = colour(t.CodeComment)
	case f&fCodeNumber != 0:
		st.Color = colour(t.CodeNumber)
	}
	// Superscript and subscript at three quarters of the size, raised or
	// lowered from the line's baseline.
	if f&fSup != 0 {
		st.Size, st.Rise = base.Size*0.75, base.Size*0.33
	}
	if f&fSub != 0 {
		st.Size, st.Rise = base.Size*0.75, -base.Size*0.15
	}
	return withSelection(e, st, f)
}

// codeClassFlag is the flag each syntax class is drawn with.
var codeClassFlag = [...]runeFlags{
	highlight.Keyword: fCodeKeyword, highlight.Type: fCodeType, highlight.String: fCodeString,
	highlight.Comment: fCodeComment, highlight.Number: fCodeNumber,
}

// runs are a projection's drawn text split where its style changes: its
// flags, and its colour from a colour span. source is the text proj is of.
func (e *Editor) runs(proj projection, source string, fl []runeFlags, base text.Style) []text.Span {
	colorAt := func(i int) string {
		if proj.colors == nil {
			return ""
		}
		return proj.colors[i]
	}
	// starts reports whether a run starts at i, after another.
	starts := func(i int) bool {
		return fl[i] != fl[i-1] || fl[i]&fMathBox != 0 || proj.colors != nil && proj.colors[i] != proj.colors[i-1]
	}
	if len(fl) == 0 {
		return []text.Span{{Style: base}}
	}
	// How many there are, apart from those only a colour span or a formula
	// starts, so that the list is made long enough at once.
	n := 1
	for i := 1; i < len(fl); i++ {
		if fl[i] != fl[i-1] {
			n++
		}
	}
	// A long block of code has a hundred thousand runs in fewer than ten
	// styles, so a style is worked out once for each set of flags.
	type flagStyle struct {
		flags runeFlags
		style text.Style
	}
	var styles []flagStyle
	styleOf := func(f runeFlags) text.Style {
		for i := range styles {
			if styles[i].flags == f {
				return styles[i].style
			}
		}
		st := e.styleFor(f, base)
		styles = append(styles, flagStyle{f, st})
		return st
	}
	drawn := drawnText{disp: proj.Disp, source: source, whole: proj.isSource()}
	out := make([]text.Span, 0, n)
	for i := 0; i < len(fl); {
		j := i + 1
		for j < len(fl) && !starts(j) {
			j++
		}
		st := styleOf(fl[i])
		if fl[i]&fMathBox != 0 {
			st = mathBoxStyle(proj, i, st)
		}
		if c, ok := parseColor(colorAt(i)); ok && fl[i]&(fMarker|fSelected|fLink|fBlank) == 0 {
			st.Color = c
		}
		out = append(out, text.Span{Text: drawn.next(j), Style: st})
		i = j
	}
	if len(out) == 1 {
		// The text package keeps the layout of a text in one style with the
		// text, which may be a part of a whole file's.
		out[0].Text = strings.Clone(out[0].Text)
	}
	return out
}

// drawnText hands out a projection's drawn text a piece at a time: parts of
// its source where that is what is drawn, which takes no copy.
type drawnText struct {
	disp   []rune
	source string
	whole  bool // the source is drawn as it is
	d      int  // the drawn offset the last piece ended at
	at     int  // the byte of source there, when whole
}

// next is the drawn text from the end of the last piece to drawn offset d.
func (t *drawnText) next(d int) string {
	n, from := d-t.d, t.at
	t.d = d
	switch {
	case !t.whole:
		return string(t.disp[d-n : d])
	case len(t.source) == len(t.disp):
		t.at += n // every character is one byte
	default:
		for range n {
			_, size := utf8.DecodeRuneInString(t.source[t.at:])
			t.at += size
		}
	}
	return t.source[from:t.at]
}

// withSelection draws selected text in the accent's ground and label colour.
func withSelection(e *Editor, st text.Style, f runeFlags) text.Style {
	if f&fSelected != 0 {
		t := e.tok()
		st.Background = colour(t.Accent)
		st.Color = colour(t.OnAccent)
	}
	return st
}

// maxColouredLine is the longest line of code, in characters, drawn in syntax
// colours. Every coloured piece of a line is a run of its own, and laying a
// line out takes time that grows with its runs times its length: a line of
// 240,000 characters of JSON took 11.6 s with its colours and 0.6 s without.
const maxColouredLine = 10_000

// addSyntax adds the syntax colours of a code block's text to its flags, a
// class to a run. A line longer than maxColouredLine gets none.
func addSyntax(fl []runeFlags, code string, src []rune, spans []highlight.Span) {
	for _, sp := range spans {
		f := codeClassFlag[sp.Class]
		for k := sp.Start; k < sp.End; k++ {
			fl[k] |= f
		}
	}
	if !mayHaveLongLine(code) {
		return
	}
	for start := 0; start < len(src); {
		end := start
		for end < len(src) && src[end] != '\n' {
			end++
		}
		if end-start > maxColouredLine {
			for k := start; k < end; k++ {
				fl[k] &^= fCodeSyntax
			}
		}
		start = end + 1
	}
}

// mayHaveLongLine reports whether code has a line of more than
// maxColouredLine bytes, as one of more characters has.
func mayHaveLongLine(code string) bool {
	for len(code) > maxColouredLine {
		end := strings.LastIndexByte(code[:maxColouredLine+1], '\n')
		if end < 0 {
			return true
		}
		code = code[end+1:]
	}
	return false
}

// layOut lays a block's text out at a width for the given caret and
// selection. With noWrap its lines run past the width. caret is -1 when the
// block does not hold the caret, and selA == selB when nothing in it is
// selected.
func (e *Editor) layOut(b *Block, width float32, noWrap bool, caret, selA, selB int) *blockLayout {
	src := []rune(b.Text)
	var spans []span
	if b.Kind.HasInline() {
		spans = parseInline(src)
	}
	var reveal func(span) bool
	if caret >= 0 {
		// A selection reveals the spans it covers only inside one block;
		// across blocks the markers stay hidden.
		a, c := selA, selB
		reveal = func(sp span) bool { return revealed(sp, caret, a, c) }
	}
	proj := e.typesetInline(project(src, spans, reveal), e.blockStyle(b), true)
	fl := slices.Clone(proj.flags)
	var syntax *highlight.Block
	if b.Kind == Code && b.Lang != "" {
		if syntax = e.layouts[b.ID].syntax(); syntax == nil {
			syntax = &highlight.Block{}
		}
		addSyntax(fl, b.Text, src, syntax.Highlight(b.Lang, src))
	}
	proj.colors = e.fenceColours(b, proj.colors)
	if b.Kind == Todo && b.Checked {
		for k := range fl {
			fl[k] |= fStrike
		}
	}
	for _, m := range e.marksIn(b).marks {
		f := fMatch
		if m.Current {
			f = fMatchCurrent
		}
		a, c := max(0, min(m.Start, len(src))), max(0, min(m.End, len(src)))
		for k := proj.S2D[a]; k < proj.S2D[c] && k < len(fl); k++ {
			fl[k] |= f
		}
	}
	if selA != selB {
		for k := proj.S2D[selA]; k < proj.S2D[selB] && k < len(fl); k++ {
			fl[k] |= fSelected
		}
	}
	base := e.blockStyle(b)
	if _, on := e.dropCap(b); on && caret < 0 && len(fl) > 0 {
		// The first letter is left blank in place, the drop cap drawn
		// beside the text standing in for it.
		fl[0] |= fBlank
	}
	runs := e.runs(proj, b.Text, fl, base)
	pitch := e.pitch(base)
	opt := text.Options{MaxWidth: width, Pitch: pitch, KeepTrailingSpace: true}
	if noWrap {
		// Code blocks scroll horizontally until they are wrapped: line breaks
		// in the source still start new lines, but a long line runs past the
		// panel under a clip.
		opt.MaxWidth = 0
	}
	// A block's alignment, from its align attribute.
	switch a, _ := b.Attr("align"); a {
	case "center":
		opt.Align = text.AlignMiddle
	case "right":
		opt.Align = text.AlignEnd
	}
	tl := e.ui.Fonts.Layout(runs, opt)
	return &blockLayout{proj: proj, text: tl, style: base, pitch: pitch, width: width, syntax: syntax}
}

// height is the height of the laid-out text, down to a whole pixel, so rows
// stack at whole pixels however many lines each holds.
func (l *blockLayout) height() float32 {
	_, h := l.text.Size()
	return float32(math.Floor(float64(h) + 1e-3))
}

// lines is the number of visual lines.
func (l *blockLayout) lines() int { return l.text.LineCount() }

// lineOf is the visual line a drawn offset is on. An offset at the end of a
// wrapped line belongs to the line after it, where the caret is drawn.
func (l *blockLayout) lineOf(d int) int {
	n := l.text.LineCount()
	for i := 0; i < n; i++ {
		_, end, _, _ := l.text.LineBounds(i)
		if d < end || (d == end && l.hardEnd(i)) || i == n-1 {
			return i
		}
	}
	return 0
}

// hardEnd reports whether line i ends at a line break or the end of the
// text rather than by wrapping.
func (l *blockLayout) hardEnd(i int) bool {
	_, end, _, _ := l.text.LineBounds(i)
	return end >= len(l.proj.Disp) || l.proj.Disp[end] == '\n'
}

// lineStart is the first drawn offset on line i.
func (l *blockLayout) lineStart(i int) int {
	start, _, _, _ := l.text.LineBounds(i)
	return start
}

// lineEnd is the last caret stop on line i: before the line break or the
// space it wrapped at.
func (l *blockLayout) lineEnd(i int) int {
	start, end, _, _ := l.text.LineBounds(i)
	if !l.hardEnd(i) && end > start {
		return end - 1
	}
	return end
}

// caretAt is where a caret before drawn offset d goes: its x and the top of
// its line, relative to the text's origin.
func (l *blockLayout) caretAt(d int) (x, top float32) {
	x, top, _ = l.text.CaretAt(d)
	return x, top
}

// lineMiddle is the vertical middle of line i, for finding a point on it.
func (l *blockLayout) lineMiddle(i int) float32 {
	_, _, top, h := l.text.LineBounds(i)
	return top + h/2
}

// hitTest is the drawn offset nearest to a point relative to the text's
// origin.
func (l *blockLayout) hitTest(x, y float32) int {
	return min(l.text.IndexAt(x, y), len(l.proj.D2S))
}

// drawn is the drawn offset of a source offset.
func (l *blockLayout) drawn(src int) int {
	return l.proj.S2D[min(max(src, 0), len(l.proj.S2D)-1)]
}
