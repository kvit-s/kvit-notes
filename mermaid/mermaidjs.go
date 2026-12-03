package mermaid

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The checks in this file make the reader refuse what mermaid.js 11.16.0
// refuses and Kvit could otherwise read. A note's diagram is also drawn by
// mermaid.js (on a phone, on GitHub), so a diagram that reads here and fails
// there would look fine on the desktop and broken everywhere else. Each check
// follows flow.jison or classDiagram.jison of that version, and the source
// mermaid.js reads: before parsing, it turns the double quotes around an HTML
// tag's attribute values into single quotes and each `#name;` entity into
// other characters (mermaidAPI's preprocessing and encodeEntities).

// labelKind is what a checked label belongs to, for the messages.
type labelKind int

const (
	nodeLabel labelKind = iota
	edgeLabel
	subgraphTitle
)

// noun is the label kind with its article, as a message says it.
func (k labelKind) noun() string {
	switch k {
	case edgeLabel:
		return "an edge label"
	case subgraphTitle:
		return "a subgraph title"
	}
	return "a node label"
}

// short is the label kind as the fix names it.
func (k labelKind) short() string {
	if k == subgraphTitle {
		return "title"
	}
	return "label"
}

// textMode is the state flow.jison's lexer reads a label's text in, which
// decides the characters that end the text.
type textMode int

const (
	// textState reads the text of `[…]`, `(…)`, `{…}` and the other
	// brackets, and of an edge's `|…|`: any of `[ ] ( ) { } |` ends it.
	textState textMode = iota
	// trapState reads `[/…/]` and the other slanted shapes: `|` is text.
	trapState
	// ellipseState reads `(-…-)`.
	ellipseState
	// edgeTextState reads `-- text -->`, where only quotes matter.
	edgeTextState
)

// ends reports whether r, unquoted, ends the text in mode m.
func (m textMode) ends(r rune) bool {
	switch m {
	case textState:
		return strings.ContainsRune("[](){}|", r)
	case trapState, ellipseState:
		return strings.ContainsRune("[](){}", r)
	}
	return false
}

// textModeFor is the lexer state that reads the label of shape.
func textModeFor(shape NodeShape) textMode {
	switch shape {
	case ShapeParallelogram, ShapeParallelogramAlt, ShapeTrapezoid, ShapeTrapezoidAlt:
		return trapState
	case ShapeEllipse:
		return ellipseState
	}
	return textState
}

type faultKind int

const (
	faultUnquoted         faultKind = iota // a bracket or `|` in unquoted text
	faultQuote                             // a `"` after the text's first token
	faultSpaceBeforeQuote                  // `[ "text"]`: the space is a token before the string
	faultUnclosedQuote                     // a `"` with no closing one
	faultEmpty                             // no text at all: `[]`, `[""]`, `||`
	faultStray                             // `A[x]]`: the closer is read together with what follows
)

// labelFault is where mermaid.js stops reading a label, and why.
type labelFault struct {
	offset int // in runes, where the token starts in the lexed text
	kind   faultKind
	char   rune // the character, for faultUnquoted and faultStray
}

// message is what an agent or the person is told, the fix within its first
// twelve words.
func (f *labelFault) message(k labelKind) string {
	switch f.kind {
	case faultUnquoted:
		return fmt.Sprintf("Unquoted `%c` in %s; put the %s in double quotes.", f.char, k.noun(), k.short())
	case faultQuote:
		return fmt.Sprintf("Double quote inside %s; write it as #quot; instead.", k.noun())
	case faultSpaceBeforeQuote:
		return fmt.Sprintf("Space before the opening quote of %s; remove the space.", k.noun())
	case faultUnclosedQuote:
		return fmt.Sprintf("Unclosed double quote in %s; close it, or write #quot; for a quote.", k.noun())
	case faultEmpty:
		return fmt.Sprintf("Empty %s; write some text in it, or remove it.", strings.TrimPrefix(strings.TrimPrefix(k.noun(), "an "), "a "))
	case faultStray:
		return fmt.Sprintf("Stray `%c` after the closing bracket of %s; remove it.", f.char, k.noun())
	}
	return "Mermaid cannot read " + k.noun()
}

// quoteSet holds the offsets of the double quotes mermaid.js does not read as
// quotes: those around an attribute value inside an HTML tag, which it turns
// into single quotes before parsing, so `A[<span style="x">y</span>]` reads.
type quoteSet map[int]bool

// isQuote reports whether src[i] is a double quote mermaid.js reads as one.
func (q quoteSet) isQuote(src []rune, i int) bool {
	return src[i] == '"' && !q[i]
}

var (
	htmlTagPattern    = regexp.MustCompile(`<(\w+)([^>]*)>`)
	htmlQuotedPattern = regexp.MustCompile(`="([^"]*)"`)
)

// attributeQuotes finds the quotes mermaid.js's preprocessing turns into
// single quotes: `="…"` inside a `<tag …>`.
func attributeQuotes(src []rune) quoteSet {
	s := string(src)
	if !strings.Contains(s, `="`) {
		return nil
	}
	set := quoteSet{}
	for _, m := range htmlTagPattern.FindAllStringSubmatchIndex(s, -1) {
		attrs := s[m[4]:m[5]]
		for _, a := range htmlQuotedPattern.FindAllStringIndex(attrs, -1) {
			open := m[4] + a[0] + 1 // the byte after `=`
			close := m[4] + a[1] - 1
			set[utf8.RuneCountInString(s[:open])] = true
			set[utf8.RuneCountInString(s[:close])] = true
		}
	}
	return set
}

// checkLabelText reads src[start:end], a label's text between its brackets
// or pipes, as flow.jison does. Its lexer reads unquoted text up to any
// bracket, pipe or quote, and a `"…"` string as one token; its grammar takes
// a label as one string or text token followed by text tokens. So a quote is
// allowed only where the label starts, and a bracket or pipe never outside
// quotes. The result is nil when mermaid.js reads the label.
func checkLabelText(src []rune, start, end int, mode textMode, quotes quoteSet) *labelFault {
	i := start
	tokens := 0
	if i < end && quotes.isQuote(src, i) {
		if i+1 < end && src[i+1] == '`' {
			// A Markdown string "`…`" runs to the first "`\"".
			j := i + 2
			for j+1 < end && (src[j] != '`' || !quotes.isQuote(src, j+1)) {
				j++
			}
			if j+1 >= end {
				return &labelFault{offset: i, kind: faultUnclosedQuote}
			}
			if j > i+2 {
				tokens++
			}
			i = j + 2
		} else {
			j := i + 1
			for j < end && !quotes.isQuote(src, j) {
				j++
			}
			if j >= end {
				return &labelFault{offset: i, kind: faultUnclosedQuote}
			}
			if j > i+1 {
				tokens++ // `""` makes no token at all
			}
			i = j + 1
		}
	}
	textStart := i
	for ; i < end; i++ {
		c := src[i]
		if quotes.isQuote(src, i) {
			if strings.TrimSpace(string(src[start:i])) == "" {
				return &labelFault{offset: i, kind: faultSpaceBeforeQuote}
			}
			return &labelFault{offset: i, kind: faultQuote}
		}
		if mode.ends(c) {
			return &labelFault{offset: i, kind: faultUnquoted, char: c}
		}
	}
	if i > textStart {
		tokens++
	}
	if tokens == 0 {
		return &labelFault{offset: start, kind: faultEmpty}
	}
	return nil
}

// checkShapeLabel checks a node's bracketed label: its text, and the
// characters after its closing bracket, which flow.jison reads together with
// the bracket when they make a longer closer (`]]`, `])`, `)]`, `)))`).
// contentStart and contentEnd bound the text, and closeEnd is just past the
// closing bracket.
func checkShapeLabel(src []rune, contentStart, contentEnd, closeEnd int, shape NodeShape, quotes quoteSet) *labelFault {
	textFrom := contentStart
	// `A[|prop:value|text]`: flow.jison reads `[|` as the start of a vertex
	// with a property, whose text follows the second `|`.
	if shape == ShapeRect && contentStart < contentEnd && src[contentStart] == '|' {
		second := indexRuneFrom(src[:contentEnd], '|', contentStart+1)
		colon := indexRuneFrom(src[:contentEnd], ':', contentStart+1)
		if second > 0 && colon > 0 && colon < second {
			textFrom = second + 1
		}
	}
	if f := checkLabelText(src, textFrom, contentEnd, textModeFor(shape), quotes); f != nil {
		return f
	}
	at := func(i int) rune {
		if i < len(src) {
			return src[i]
		}
		return 0
	}
	next := at(closeEnd)
	switch shape {
	case ShapeRect, ShapeOdd:
		// `]]` and `])` are the closers of other shapes.
		if next == ']' || next == ')' {
			return &labelFault{offset: closeEnd, kind: faultStray, char: next}
		}
	case ShapeRoundRect:
		// `)]` and `)))` are the closers of other shapes.
		if next == ']' || (next == ')' && at(closeEnd+1) == ')') {
			return &labelFault{offset: closeEnd, kind: faultStray, char: next}
		}
	case ShapeCircle:
		if next == ')' || next == ']' {
			return &labelFault{offset: closeEnd, kind: faultStray, char: next}
		}
	}
	return nil
}

// isJSWordRune is a character of JavaScript's `\w`, which decides where
// flow.jison's keywords end.
func isJSWordRune(r rune) bool {
	return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// flowKeywords are the words flow.jison's lexer reads as keywords before it
// tries a node id, in its order. Its generator ends each with `\b`, so `end`
// is a keyword in `end`, `end-x` and `end.x` and not in `ending` or `end_x`.
// `default` and `v` are keywords too, but the grammar takes them as ids.
var flowKeywords = []string{
	"style", "linkStyle", "interpolate", "classDef", "class",
	"flowchart-elk", "swimlane-beta", "graph", "flowchart", "subgraph", "end",
	"_self", "_blank", "_parent", "_top",
}

// flowSpaceKeywords are keywords only when white space follows them.
var flowSpaceKeywords = []string{"click", "call", "href"}

// reservedNodeWord is the keyword flow.jison reads where a node id written
// as word is, if any. next is the character after the word in the source, 0
// at the end.
func reservedNodeWord(word string, next rune) (string, bool) {
	for _, kw := range flowKeywords {
		if rest, ok := strings.CutPrefix(word, kw); ok {
			r, _ := utf8.DecodeRuneInString(rest)
			if rest == "" || !isJSWordRune(r) {
				return kw, true
			}
		}
	}
	for _, kw := range flowSpaceKeywords {
		if word == kw && (next == 0 || unicode.IsSpace(next)) {
			return kw, true
		}
	}
	return "", false
}

// reservedNodeMessage is the error for a node id that is a keyword.
func reservedNodeMessage(word, kw string) string {
	if word != kw {
		return fmt.Sprintf("Node id `%s` begins with the Mermaid keyword `%s`; rename the node.", word, kw)
	}
	example := "n1[" + kw + "]"
	if kw == "end" {
		example = "finish[end]"
	}
	return fmt.Sprintf("Node id `%s` is a Mermaid keyword; rename the node, e.g. `%s`.", kw, example)
}

// trailingCommentMessage is the error for a `%%` comment after a statement:
// flow.jison has no comments, and mermaid.js removes only lines that start
// with `%%`, so the rest of the line is read as diagram text.
const trailingCommentMessage = "`%%` comment after a statement; put the comment on its own line."

var (
	classStyleTrim    = regexp.MustCompile(`style.*:\S*#.*;`)
	classClassDefTrim = regexp.MustCompile(`classDef.*:\S*#.*;`)
	classEntity       = regexp.MustCompile(`#\w+;`)
	classDirection    = regexp.MustCompile(`direction\s+(TB|BT|RL|LR)`)
)

// classSemicolonMessage is the error for a `;` in a class diagram.
const classSemicolonMessage = "Class diagrams do not allow `;`; remove it, or write #59; in text."

// classLineHasSemicolon reports whether line, a class diagram's line outside
// any class body with its `%%` comment cut off, has a `;` classDiagram.jison
// cannot read. Its lexer has no token for `;`, so one is an error anywhere but
// in a string, a name in backquotes, a generic `~…~`, a class body, an
// accessibility title or description, a direction line, or the `#name;` of an
// entity. mermaid.js also drops the last `;` of a `style` or `classDef` line
// that has a `#` colour.
func classLineHasSemicolon(line string) bool {
	if !strings.Contains(line, ";") {
		return false
	}
	t := trimSpace(line)
	if strings.HasPrefix(t, "accTitle") || strings.HasPrefix(t, "accDescr") || classDirection.MatchString(line) {
		return false
	}
	dropLast := func(s string) string { return s[:len(s)-1] }
	line = classStyleTrim.ReplaceAllStringFunc(line, dropLast)
	line = classClassDefTrim.ReplaceAllStringFunc(line, dropLast)
	line = classEntity.ReplaceAllString(line, "")
	// A `{` opens a class's or a namespace's body, whose members may hold
	// any text.
	body := strings.HasPrefix(t, "class") || strings.HasPrefix(t, "namespace")
	inQuote, inBq, inGeneric := false, false, false
	for _, c := range line {
		switch {
		case inQuote:
			inQuote = c != '"'
		case inBq:
			inBq = c != '`'
		case inGeneric:
			inGeneric = c != '~'
		case c == '"':
			inQuote = true
		case c == '`':
			inBq = true
		case c == '~':
			inGeneric = true
		case c == '{' && body:
			return false
		case c == ';':
			return true
		}
	}
	return false
}
