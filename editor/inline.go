package editor

// Inline Markdown: the formatted spans in a block's source text, and projecting
// that source onto what is drawn.
//
// The block's Markdown source is the only text there is. The caret and the
// selection are offsets into it. What is drawn is the source with the markers
// of every span removed, except the spans the caret or selection touches,
// whose markers are drawn in a muted colour. Because a span touched by the
// caret always shows its markers, the caret never sits next to a hidden
// marker, so every caret offset has one place on screen.

import (
	"strings"
	"unicode"

	"github.com/kvit-s/kvit-notes/inline"
	"github.com/kvit-s/kvit-ui/kvitui/palette"
	"github.com/kvit-s/kvit-ui/kvitui/text"
)

// The spans are read by the inline package, which an export reads a note with
// too.

type spanKind = inline.Kind

const (
	sBold       = inline.Bold
	sItalic     = inline.Italic
	sBoldItalic = inline.BoldItalic
	sStrike     = inline.Strike
	sHighlight  = inline.Highlight
	sUnderline  = inline.Underline
	sCode       = inline.Code
	sLink       = inline.Link
	sWiki       = inline.Wiki
	sSup        = inline.Sup
	sSub        = inline.Sub
	sMath       = inline.Math // typeset away from the caret (mathinline.go)
	sColor      = inline.Color
	sEscape     = inline.Escape
)

// span is one formatted span in source rune offsets. [Start, CStart) and
// [CEnd, End) are its markers; [CStart, CEnd) is its content.
type span = inline.Span

// parseInline returns every span in src, outer spans before the spans nested
// in them.
func parseInline(src []rune) []span { return inline.Parse(src) }

// SetWikiLinks says whether [[note]] in a note's text is a link to a note,
// drawn without its brackets. It is one until a program turns it off, as one
// whose documents are not a vault's does: "[[0, 1]]" and "[[ -f x ]]" then
// stay as they are written. It holds for every editor in the program, for
// PlainText, Spans and the other functions that read a block's text without
// an editor, and for the export package, so set it once, before the first
// text is read. A block already drawn keeps how it was read until it changes.
func SetWikiLinks(on bool) { inline.SetWikiLinks(on) }

func isSpace(r rune) bool { return r == 0 || unicode.IsSpace(r) }
func isWord(r rune) bool  { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// runeFlags are the styles a drawn character can carry.
type runeFlags uint32

const (
	fBold runeFlags = 1 << iota
	fItalic
	fStrike
	fHighlight
	fUnderline
	fCode
	fLink
	fMarker
	fSelected
	fSup
	fSub
	fMath
	fBlank // drawn in no colour: a drop cap's letter in the text
	// A code block's syntax colours (the highlight package's classes).
	fCodeKeyword
	fCodeType
	fCodeString
	fCodeComment
	fCodeNumber
	fMatch        // a find bar match
	fMatchCurrent // the find bar's current match
	fMathBox      // a typeset $…$ span, laid out as its formula's box (mathinline.go)

	// fCodeSyntax is every syntax colour.
	fCodeSyntax = fCodeKeyword | fCodeType | fCodeString | fCodeComment | fCodeNumber
)

// spanFlags are the styles a kind of span is drawn with.
func spanFlags(k spanKind) runeFlags {
	switch k {
	case sBold:
		return fBold
	case sItalic:
		return fItalic
	case sBoldItalic:
		return fBold | fItalic
	case sStrike:
		return fStrike
	case sHighlight:
		return fHighlight
	case sUnderline:
		return fUnderline
	case sCode:
		return fCode
	case sLink, sWiki:
		return fLink
	case sSup:
		return fSup
	case sSub:
		return fSub
	case sMath:
		return fMath
	}
	return 0
}

// projection is what gets drawn for one block's source. Its slices are not
// changed once it is made: Disp is Src where all of the source is drawn, and
// D2S then a part of S2D.
type projection struct {
	Src   []rune
	Spans []span
	Disp  []rune
	flags []runeFlags // per drawn rune
	// colors is each drawn rune's text colour from a colour span, "" for
	// none; nil when the block has no colour span.
	colors []string
	D2S    []int // drawn rune -> source offset
	S2D    []int // source offset (0..len) -> drawn offset
	// boxes are the typeset $…$ spans by the drawn offset of the one
	// character each is drawn as, which stands for the whole span.
	boxes map[int]*inlineBox
}

// isSource reports whether the source is drawn as it is, with no marker hidden
// and no formula typeset.
func (p *projection) isSource() bool { return len(p.Disp) == len(p.Src) && len(p.boxes) == 0 }

// revealed reports whether a span shows its markers for this caret and
// selection. Touching an edge counts.
func revealed(sp span, caret, selA, selB int) bool {
	if caret >= sp.Start && caret <= sp.End {
		return true
	}
	return selA != selB && selA < sp.End && selB > sp.Start
}

// project builds the drawn text. reveal is nil for a block without the
// caret, which shows every span rendered.
func project(src []rune, spans []span, reveal func(span) bool) projection {
	if len(spans) == 0 {
		// The source is drawn as it is, each offset in one the same in the
		// other. All of a code block is, which can be long.
		n := len(src)
		same := make([]int, n+1)
		for i := range same {
			same[i] = i
		}
		return projection{Src: src, Spans: spans, Disp: src[:n:n], flags: make([]runeFlags, n), D2S: same[:n:n], S2D: same}
	}
	hidden := make([]bool, len(src))
	fl := make([]runeFlags, len(src))
	var colors []string
	for _, sp := range spans {
		if sp.Kind == sColor {
			if colors == nil {
				colors = make([]string, len(src))
			}
			// Spans come outer first, so a nested colour wins.
			for i := sp.CStart; i < sp.CEnd; i++ {
				colors[i] = sp.Color
			}
		}
		shown := reveal != nil && reveal(sp)
		for i := sp.CStart; i < sp.CEnd; i++ {
			fl[i] |= spanFlags(sp.Kind)
		}
		for _, r := range [][2]int{{sp.Start, sp.CStart}, {sp.CEnd, sp.End}} {
			for i := r[0]; i < r[1]; i++ {
				if shown {
					fl[i] = fMarker
				} else {
					hidden[i] = true
				}
			}
		}
	}
	p := projection{Src: src, Spans: spans, S2D: make([]int, len(src)+1)}
	for i, r := range src {
		p.S2D[i] = len(p.Disp)
		if hidden[i] {
			continue
		}
		p.Disp = append(p.Disp, r)
		p.flags = append(p.flags, fl[i])
		if colors != nil {
			p.colors = append(p.colors, colors[i])
		}
		p.D2S = append(p.D2S, i)
	}
	p.S2D[len(src)] = len(p.Disp)
	return p
}

// afterPrev is the source offset right after the drawn rune before d:
// in front of any hidden markers that follow it.
func (p *projection) afterPrev(d int) int {
	if d <= 0 {
		return 0
	}
	if bx := p.boxes[d-1]; bx != nil {
		return bx.span.End
	}
	return p.D2S[d-1] + 1
}

// beforeNext is the source offset right before the drawn rune at d: past
// any hidden markers in front of it.
func (p *projection) beforeNext(d int) int {
	if d >= len(p.D2S) {
		return len(p.Src)
	}
	return p.D2S[d]
}

// forClick maps a drawn offset the pointer hit to a source offset, putting
// the caret next to the character that was clicked: inside the span on
// that side rather than outside its hidden markers. An escape is no span to
// type into: a click before an escaped character puts the caret before its
// backslash, since text typed between the two would undo the escape.
func (p *projection) forClick(d int) int {
	a, b := p.afterPrev(d), p.beforeNext(d)
	if a == b {
		return a
	}
	for _, sp := range p.Spans {
		if sp.Kind != sEscape && sp.CEnd == a && sp.CEnd > sp.CStart {
			return a
		}
	}
	for _, sp := range p.Spans {
		if sp.Kind == sEscape && sp.CStart == b && sp.Start >= a {
			return sp.Start
		}
	}
	return b
}

// cssColors are the CSS colour names a colour span may use.
var cssColors = map[string]string{
	"black": "#000000", "white": "#ffffff", "gray": "#808080", "grey": "#808080", "silver": "#c0c0c0",
	"red": "#ff0000", "maroon": "#800000", "orange": "#ffa500", "yellow": "#ffff00", "olive": "#808000",
	"lime": "#00ff00", "green": "#008000", "teal": "#008080", "aqua": "#00ffff", "cyan": "#00ffff",
	"blue": "#0000ff", "navy": "#000080", "purple": "#800080", "fuchsia": "#ff00ff", "magenta": "#ff00ff",
	"pink": "#ffc0cb", "brown": "#a52a2a", "gold": "#ffd700", "indigo": "#4b0082", "violet": "#ee82ee",
	"crimson": "#dc143c", "coral": "#ff7f50", "tomato": "#ff6347", "salmon": "#fa8072", "orchid": "#da70d6",
	"darkred": "#8b0000", "darkgreen": "#006400", "darkblue": "#00008b", "darkorange": "#ff8c00",
	"darkgray": "#a9a9a9", "darkgrey": "#a9a9a9", "lightgray": "#d3d3d3", "lightgrey": "#d3d3d3",
	"steelblue": "#4682b4", "royalblue": "#4169e1", "seagreen": "#2e8b57", "forestgreen": "#228b22",
	"firebrick": "#b22222", "chocolate": "#d2691e", "slategray": "#708090", "slategrey": "#708090",
}

// parseColor reads a colour span's value; an unknown name is no colour.
func parseColor(v string) (text.Color, bool) {
	if v == "" {
		return text.Color{}, false
	}
	if v[0] != '#' {
		hex, ok := cssColors[strings.ToLower(v)]
		if !ok {
			return text.Color{}, false
		}
		v = hex
	}
	c, err := palette.ParseHex(v)
	if err != nil {
		return text.Color{}, false
	}
	return colour(c), true
}
