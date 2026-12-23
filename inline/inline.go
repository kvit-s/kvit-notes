// Package inline reads the inline Markdown of one block: bold, italics,
// links, code, formulas and the other spans inside a paragraph's text. The
// editor draws a note from these spans and an export writes them as HTML and
// plain text, so a note reads the same in both.
//
// Parse takes a time that grows with the length of the text and no faster,
// whatever the text holds. A mark that opens a span needs the mark that
// closes it, and what lies between can hold marks of its own, so searching
// for each mark's end by itself reads the rest of the text again for every
// mark inside it, and twenty stars that are never closed take seconds. Parse
// instead goes through the text once from its end to its start (scan.go) and
// notes at each mark where the spans starting there end, which it works out
// from what it noted further on.
package inline

import (
	"strings"
	"sync/atomic"
	"unicode"
)

// Kind is what a span is.
type Kind int

// The kinds of span.
const (
	Bold Kind = iota
	Italic
	BoldItalic
	Strike
	Highlight
	Underline
	Code
	Link // [text](address), or a bare web address, which has no markers
	Wiki // [[note]] or [[note|alias]]
	Sup  // ^sup^, content without spaces (Pandoc's rule)
	Sub  // ~sub~, likewise
	Math // $x^2$
	// Color is <span style="color:VALUE">…</span>.
	Color
	// Escape is a backslash before ASCII punctuation, CommonMark's escape:
	// "\$" is a "$" that opens nothing. The backslash is its opening marker,
	// the character its content, and it has no closing marker.
	Escape
)

// Span is one formatted span, in rune offsets of the text it was read from.
// [Start, CStart) and [CEnd, End) are its markers; [CStart, CEnd) is its
// content. For a link the closing marker is "](address)".
type Span struct {
	Kind       Kind
	Start, End int
	CStart     int
	CEnd       int
	// Color is a colour span's value: #rgb, #rrggbb or a CSS colour name.
	Color string
}

// Bare reports whether a link is a bare web address in the text.
func (s Span) Bare() bool { return s.Kind == Link && s.Start == s.CStart }

// noWiki is set while [[wiki links]] are off.
var noWiki atomic.Bool

// SetWikiLinks says whether [[note]] is a link to a note, which it is until a
// program turns it off. It holds for the whole program, since a block's text
// is read in places that have no editor to ask.
func SetWikiLinks(on bool) { noWiki.Store(!on) }

// WikiLinks reports whether [[note]] is a link to a note.
func WikiLinks() bool { return !noWiki.Load() }

// maxDepth is how many spans deep the spans inside a span are read; the text
// of one deeper is left as it is written.
const maxDepth = 24

// Parse returns every span in src, outer spans before the spans nested in
// them.
func Parse(src []rune) []Span {
	p := parser{s: src, wiki: WikiLinks()}
	if !p.findMarks() {
		return nil
	}
	p.parse(0, len(src), 0)
	return p.out
}

// parse appends the spans in s[lo:hi], outer spans before the spans nested in
// them.
func (p *parser) parse(lo, hi, depth int) {
	k, last := p.at[lo], p.at[hi]
	if k == last {
		return
	}
	c := p.read(lo, hi)
	for k < last {
		sp, ok := p.spanAt(c, int(p.marks[k]), hi)
		if !ok {
			k++
			continue
		}
		p.out = append(p.out, sp)
		if nests(sp) && depth < maxDepth {
			p.parse(sp.CStart, sp.CEnd, depth+1)
		}
		k = p.at[sp.End]
	}
}

// nests reports whether a span's content is read for spans of its own.
func nests(sp Span) bool {
	switch sp.Kind {
	case Code, Math, Wiki, Escape:
		return false
	}
	return !sp.Bare()
}

func isSpace(r rune) bool { return r == 0 || unicode.IsSpace(r) }
func isWord(r rune) bool  { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// isASCIIPunct reports whether a backslash before r escapes it: one of
// CommonMark's ASCII punctuation characters.
func isASCIIPunct(r rune) bool {
	return r < 0x80 && strings.ContainsRune("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", r)
}

// Address is the address a link names: the text of a bare web address, or
// what is between "](" and ")", without the title [text](address "title")
// has and without the angle brackets of [text](<address>). It is "" for any
// other span.
func (s Span) Address(src []rune) string {
	if s.Kind != Link {
		return ""
	}
	if s.Bare() {
		return string(src[s.Start:s.End])
	}
	raw := strings.TrimSpace(string(src[s.CEnd+2 : s.End-1]))
	if strings.HasPrefix(raw, "<") {
		if end := strings.IndexByte(raw, '>'); end > 0 {
			return raw[1:end]
		}
	}
	if n := len(raw); n > 1 && (raw[n-1] == '"' || raw[n-1] == '\'') {
		if open := strings.IndexByte(raw, raw[n-1]); open > 0 && open < n-1 && (raw[open-1] == ' ' || raw[open-1] == '\t') {
			return strings.TrimSpace(raw[:open])
		}
	}
	return raw
}
