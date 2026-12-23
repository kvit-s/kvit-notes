package export

// Inline Markdown as the exporter writes it: the HTML of each span, and the
// text with every marker removed. The inline package reads the spans, for the
// editor as well, so an export shows the characters the editor draws.

import (
	"strings"
	"unicode"

	"github.com/kvit-s/kvit-notes/inline"
)

// fspan is one span and the spans inside its content, in rune offsets of the
// text it was read from.
type fspan struct {
	inline.Span
	children []fspan
}

func isLetterOrNumber(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// isSpace reports whether r is white space as Unicode defines it, the
// no-break space included.
func isSpace(r rune) bool { return unicode.IsSpace(r) }

// indexRunes is where marker first occurs in md at or after from, or -1.
func indexRunes(md []rune, marker []rune, from int) int {
	if from < 0 {
		from = 0
	}
outer:
	for i := from; i+len(marker) <= len(md); i++ {
		for k, r := range marker {
			if md[i+k] != r {
				continue outer
			}
		}
		return i
	}
	return -1
}

func indexRune(md []rune, r rune, from int) int {
	for i := max(from, 0); i < len(md); i++ {
		if md[i] == r {
			return i
		}
	}
	return -1
}

func hasPrefixAt(md []rune, pos int, prefix string) bool {
	i := pos
	for _, r := range prefix {
		if i >= len(md) || md[i] != r {
			return false
		}
		i++
	}
	return true
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isASCIILetter(c rune) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// trimSpace trims white space, as isSpace has it, from both ends of s.
func trimSpace(s string) string { return strings.TrimFunc(s, isSpace) }

// parseSpans returns the spans of an inline Markdown text.
func parseSpans(md []rune) []fspan {
	flat := inline.Parse(md)
	var nest func(end int) []fspan
	nest = func(end int) []fspan {
		var out []fspan
		for len(flat) > 0 && flat[0].Start < end {
			sp := fspan{Span: flat[0]}
			flat = flat[1:]
			sp.children = nest(sp.CEnd)
			out = append(out, sp)
		}
		return out
	}
	return nest(len(md))
}

// displayText is the text with the markers of every span, at every depth,
// removed. It is what a plain-text export writes for prose and what heading
// anchors are made from.
func displayText(markdown string) string {
	md := []rune(markdown)
	var out []rune
	pos := 0
	var walk func(spans []fspan)
	walk = func(spans []fspan) {
		for _, sp := range spans {
			out = append(out, md[pos:sp.Start]...)
			pos = sp.CStart
			walk(sp.children)
			out = append(out, md[pos:sp.CEnd]...)
			pos = sp.End
		}
	}
	walk(parseSpans(md))
	out = append(out, md[pos:]...)
	return string(out)
}

// esc escapes &, <, > and " for HTML, and nothing else: an apostrophe is left
// alone.
func esc(text string) string {
	if !strings.ContainsAny(text, `&<>"`) {
		return text
	}
	var sb strings.Builder
	for _, r := range text {
		switch r {
		case '&':
			sb.WriteString("&amp;")
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		case '"':
			sb.WriteString("&quot;")
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// escFlowing is Esc with each newline written as <br>, for prose, where a
// bare newline would collapse to a space.
func escFlowing(text string) string {
	return strings.ReplaceAll(esc(text), "\n", "<br>")
}

// safeHref is the link target an exported document may put in an href, or
// "" when it may not. Only schemes that navigate are allowed through: http,
// https, mailto, ftp, ftps, file, tel and sms. A relative reference, which
// has no scheme, is kept.
func safeHref(url string) string {
	var probe []rune
	for _, c := range url {
		if c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		probe = append(probe, c)
	}
	for len(probe) > 0 && probe[0] <= 0x20 {
		probe = probe[1:]
	}
	colon := -1
	for i, c := range probe {
		if c == ':' {
			colon = i
			break
		}
		letter := isASCIILetter(c)
		rest := letter || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.'
		if (i == 0 && !letter) || (i > 0 && !rest) {
			return url
		}
	}
	if colon < 0 {
		return url
	}
	switch strings.ToLower(string(probe[:colon])) {
	case "http", "https", "mailto", "ftp", "ftps", "file", "tel", "sms":
		return url
	}
	return ""
}

// inlineHTML renders a block's inline Markdown as HTML, walking the span tree
// so nesting survives. Inline maths becomes a MathJax \( … \) and sets
// *sawMath.
func inlineHTML(markdown string, sawMath *bool) string {
	md := []rune(markdown)
	inLink := false
	var list func(spans []fspan, lo, hi int) string
	one := func(sp fspan) string {
		var inner string
		switch sp.Kind {
		case inline.Math, inline.Code, inline.Escape:
			inner = esc(string(md[sp.CStart:sp.CEnd]))
		case inline.Link:
			// HTML has no link inside a link.
			href := safeHref(sp.Address(md))
			if inLink || href == "" {
				return list(sp.children, sp.CStart, sp.CEnd)
			}
			inLink = true
			inner = list(sp.children, sp.CStart, sp.CEnd)
			inLink = false
			return `<a href="` + esc(href) + `">` + inner + "</a>"
		default:
			inner = list(sp.children, sp.CStart, sp.CEnd)
		}
		switch sp.Kind {
		case inline.Math:
			if sawMath != nil {
				*sawMath = true
			}
			return `\(` + inner + `\)`
		case inline.Bold:
			return "<strong>" + inner + "</strong>"
		case inline.Italic:
			return "<em>" + inner + "</em>"
		case inline.BoldItalic:
			return "<strong><em>" + inner + "</em></strong>"
		case inline.Strike:
			return "<s>" + inner + "</s>"
		case inline.Underline:
			return "<u>" + inner + "</u>"
		case inline.Highlight:
			return "<mark>" + inner + "</mark>"
		case inline.Code:
			return "<code>" + inner + "</code>"
		case inline.Sup:
			return "<sup>" + inner + "</sup>"
		case inline.Sub:
			return "<sub>" + inner + "</sub>"
		case inline.Color:
			return `<span style="color:` + esc(sp.Color) + `">` + inner + "</span>"
		}
		return inner
	}
	list = func(spans []fspan, lo, hi int) string {
		var sb strings.Builder
		pos := lo
		for _, sp := range spans {
			sb.WriteString(escFlowing(string(md[pos:sp.Start])))
			sb.WriteString(one(sp))
			pos = sp.End
		}
		sb.WriteString(escFlowing(string(md[pos:hi])))
		return sb.String()
	}
	return list(parseSpans(md), 0, len(md))
}
