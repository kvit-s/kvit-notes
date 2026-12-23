package inline

// Finding where each span ends, in one pass from the end of the text to its
// start.
//
// Only a few characters can start or end a span: the marks. For each mark
// the pass fills a cell with where the spans that start there end, and, for
// each kind of closing marker, where the first one at or after it is that is
// not inside a further span. Both follow from the cells already filled: a
// bold span opening at a mark ends at the first closing "**" after it, and
// that closing "**" is at this mark, or past the span starting at this mark,
// or where the next mark's cell says.

import (
	"strings"
	"unicode"

	"github.com/kvit-s/kvit-notes/links"
)

type marker struct {
	m    string
	kind Kind
}

// markers are the pairs of equal markers, longest first, so "***" is tried
// before "**" and "*".
var markers = [...]marker{
	{"***", BoldItalic}, {"**", Bold}, {"___", BoldItalic}, {"__", Bold}, {"~~", Strike},
	{"==", Highlight}, {"++", Underline}, {"*", Italic}, {"_", Italic},
	{"^", Sup}, {"~", Sub},
}

const (
	anyMarker = -1 // no marker's close is being looked for
	none      = -1 // no such place in the text
)

// cell is what is known of one mark, within the range being read.
type cell struct {
	// end is where the span starting at the mark ends, none for no span,
	// for a mark that starts one kind of span only: all but the markers.
	end int32
	// pair is where the content ends of the span each marker opens here.
	pair [len(markers)]int32
	// closes is the first closing marker of each kind at or after the mark.
	closes [len(markers)]int32
	// bracket is the first "]" outside any span at or after the mark.
	bracket int32
	// paren and square are the first ")" and "]" that close one opened
	// before the mark, on its line; line is the first ")" of all on it.
	paren, square, line int32
	// dollar is the first "$" without a backslash at or after the mark, or
	// the end of the line when that is first.
	dollar int32
	// uncolor is the "</span>" that closes a colour span opened before the
	// mark.
	uncolor int32
}

// noCell is a cell past the last mark: nothing opens and nothing closes.
var noCell = func() cell {
	c := cell{end: none, bracket: none, paren: none, square: none, line: none, dollar: none, uncolor: none}
	for m := range markers {
		c.pair[m], c.closes[m] = none, none
	}
	return c
}()

type parser struct {
	s    []rune
	wiki bool
	out  []Span
	// marks are the offsets of the characters that can start or end a span,
	// and at[i] is the index in marks of the first at or after offset i.
	marks []int32
	at    []int32
	// words are the cells of the marks in each word holding "^" or "~", read
	// with the word as the whole range, since a superscript or a subscript
	// cannot hold a space.
	words []cell
	// urlStop is where a web address running through each offset has to
	// stop, made when the text holds one.
	urlStop []int32
	// trimmed is where an address that stops at trimmedFrom ends, without
	// the punctuation after it.
	trimmedFrom, trimmed int
}

// cells are the cells of the marks in one range of the text.
type cells struct {
	at    []int32
	first int32
	list  []cell
}

// from is the cell of the first mark at or after an offset.
func (c cells) from(off int) *cell {
	if off < len(c.at) {
		if k := int(c.at[off] - c.first); k < len(c.list) {
			return &c.list[k]
		}
	}
	return &noCell
}

func (p *parser) has(i int, m string) bool {
	if i < 0 || i+len(m) > len(p.s) {
		return false
	}
	for k := 0; k < len(m); k++ {
		if p.s[i+k] != rune(m[k]) {
			return false
		}
	}
	return true
}

func (p *parser) char(i int) rune {
	if i < 0 || i >= len(p.s) {
		return 0
	}
	return p.s[i]
}

// findMarks notes the text's marks, and reports whether any can open a span.
func (p *parser) findMarks() bool {
	opens := false
	lineEnds := 0 // the end of the last run of signs that is a line of them
	for i, r := range p.s {
		switch r {
		case '\\', '`', '[', '$', '<', '*', '^':
			opens = true
		case '_', '~', '=', '+':
			if i >= lineEnds && p.char(i-1) != r {
				if n := runLength(p.s[i:], r); n > longestMarker(r) {
					lineEnds = i + n
				}
			}
			if i < lineEnds || (r == '=' || r == '+') && p.char(i+1) != r {
				continue
			}
			opens = true
		case 'h':
			if !p.startsURL(i) {
				continue
			}
			opens = true
		case ']', '(', ')', '\n':
		default:
			continue
		}
		p.marks = append(p.marks, int32(i))
	}
	if !opens {
		return false
	}
	p.at = make([]int32, len(p.s)+1)
	k := len(p.marks)
	for i := len(p.s); i >= 0; i-- {
		if k > 0 && int(p.marks[k-1]) == i {
			k--
		}
		p.at[i] = int32(k)
	}
	return true
}

// isMark reports whether offset i is one of the marks.
func (p *parser) isMark(i int) bool {
	k := int(p.at[i])
	return k < len(p.marks) && int(p.marks[k]) == i
}

// longestMarker is how many of a sign make its longest marker. More of them in
// a row are a line, as in "Name: ____", or an operator, as in "a===b", and
// neither open a span nor close one. Stars are left out of this, since
// "****" can close two spans.
func longestMarker(r rune) int {
	if r == '_' {
		return 3
	}
	return 2
}

func runLength(s []rune, r rune) int {
	n := 0
	for n < len(s) && s[n] == r {
		n++
	}
	return n
}

// read fills the cells of the marks in s[lo:hi].
func (p *parser) read(lo, hi int) cells {
	first, last := p.at[lo], p.at[hi]
	c := cells{at: p.at, first: first, list: make([]cell, last-first)}
	p.readWords(first, last, lo, hi)
	p.fill(c, lo, hi, false)
	return c
}

// readWords fills words for each word of s[lo:hi] that holds a "^" or a "~".
func (p *parser) readWords(first, last int32, lo, hi int) {
	for k := first; k < last; k++ {
		i := int(p.marks[k])
		if r := p.s[i]; r != '^' && r != '~' {
			continue
		}
		from, to := i, i
		for from > lo && !unicode.IsSpace(p.s[from-1]) {
			from--
		}
		for to < hi && !unicode.IsSpace(p.s[to]) {
			to++
		}
		if p.words == nil {
			p.words = make([]cell, len(p.marks))
		}
		a, b := p.at[from], p.at[to]
		p.fill(cells{at: p.at, first: a, list: p.words[a:b]}, from, to, true)
		k = b - 1
	}
}

// fill works out the cells of the marks in s[lo:hi], from the last to the
// first. inWord says the range is one word, read for its superscripts and
// subscripts.
func (p *parser) fill(c cells, lo, hi int, inWord bool) {
	// The code spans' closing backticks: for each length of run, where the
	// first run of it after the mark being read starts.
	var ticks map[int]int
	run := 0
	for k := len(c.list) - 1; k >= 0; k-- {
		i := int(p.marks[int(c.first)+k])
		this, next := &c.list[k], &noCell
		if k+1 < len(c.list) {
			next = &c.list[k+1]
		}
		*this = *next
		this.end, this.pair = none, noCell.pair
		r := p.s[i]
		switch r {
		case '\\':
			if i+1 < hi && isASCIIPunct(p.s[i+1]) {
				this.end = int32(i + 2)
			}
			this.dollar = c.from(i + 2).dollar
		case '`':
			if run++; i+1 >= hi || p.s[i+1] != '`' {
				run = 1
			}
			if at, ok := ticks[run]; ok {
				this.end = int32(at + run)
			}
			if i == lo || p.s[i-1] != '`' {
				if ticks == nil {
					ticks = map[int]int{}
				}
				ticks[run] = i
			}
		case '$':
			this.dollar = int32(i)
			this.end = int32(p.mathEnd(c, i))
		case '\n':
			this.dollar, this.paren, this.square, this.line = int32(i), none, none, none
		case '(':
			this.paren = c.after(next.paren).paren
		case ')':
			this.paren, this.line = int32(i), int32(i)
		case ']':
			this.square = int32(i)
		case '[':
			this.square = c.after(next.square).square
			this.end = int32(p.bracketEnd(c, i, hi))
		case '<':
			if n, _ := p.colorOpen(i, hi); n > 0 {
				inner := c.from(i + n).uncolor
				if inner > int32(i+n) {
					this.end = inner + int32(len(colorClose))
				}
				this.uncolor = none
				if inner >= 0 {
					this.uncolor = c.from(int(inner) + len(colorClose)).uncolor
				}
			} else if p.has(i, colorClose) && i+len(colorClose) <= hi {
				this.uncolor = int32(i)
			}
		case 'h':
			this.end = int32(p.urlEnd(i, hi, next))
		default:
			for m := range markers {
				if (markers[m].kind == Sup || markers[m].kind == Sub) && !inWord {
					if r == '^' || r == '~' {
						this.pair[m] = p.words[int(c.first)+k].pair[m]
					}
					continue
				}
				this.pair[m] = int32(p.pairEnd(c, m, i, hi))
			}
		}
		if r == ']' {
			this.bracket = int32(i)
		} else if end := this.endFor(anyMarker); end >= 0 {
			this.bracket = c.from(end).bracket
		}
		for m := range markers {
			switch {
			case p.closesAt(m, i, hi):
				this.closes[m] = int32(i)
			case r == 'h' && this.end >= 0:
				if at := p.urlCloses(m, i, hi, next); at >= 0 {
					this.closes[m] = int32(at)
				} else {
					this.closes[m] = c.from(int(this.end)).closes[m]
				}
			default:
				if end := this.endFor(m); end >= 0 {
					this.closes[m] = c.from(end).closes[m]
				}
			}
		}
	}
}

// after is the cell of the first mark past the one at an offset, or one
// where nothing closes when there is no such offset.
func (c cells) after(off int32) *cell {
	if off < 0 {
		return &noCell
	}
	return c.from(int(off) + 1)
}

// endFor is where the span starting at a mark ends while the close of a
// marker is looked for, since a span of that same marker cannot open inside
// it.
func (c *cell) endFor(closing int) int {
	if c.end >= 0 {
		return int(c.end)
	}
	for m := range markers {
		if m != closing && c.pair[m] >= 0 {
			return int(c.pair[m]) + len(markers[m].m)
		}
	}
	return none
}

// spanAt is the span starting at the mark at offset i, in a range ending at
// hi.
func (p *parser) spanAt(c cells, i, hi int) (Span, bool) {
	this := c.from(i)
	if this.end < 0 {
		for m, d := range markers {
			if at := int(this.pair[m]); at >= 0 {
				return Span{Kind: d.kind, Start: i, CStart: i + len(d.m), CEnd: at, End: at + len(d.m)}, true
			}
		}
		return Span{}, false
	}
	end := int(this.end)
	switch p.s[i] {
	case '\\':
		return Span{Kind: Escape, Start: i, End: end, CStart: i + 1, CEnd: end}, true
	case '`':
		n := runLength(p.s[i:end], '`')
		return Span{Kind: Code, Start: i, End: end, CStart: i + n, CEnd: end - n}, true
	case '$':
		return Span{Kind: Math, Start: i, End: end, CStart: i + 1, CEnd: end - 1}, true
	case '<':
		n, value := p.colorOpen(i, hi)
		return Span{Kind: Color, Start: i, End: end, CStart: i + n, CEnd: end - len(colorClose), Color: value}, true
	case '[':
		if p.wikiHere(i) {
			// With an alias the opening marker takes in "target|", so only
			// the alias shows.
			start := i + 2
			if l, ok := links.MatchAt(p.s, i); ok && l.AliasStart >= 0 {
				start += l.TargetLength + 1
			}
			return Span{Kind: Wiki, Start: i, End: end, CStart: start, CEnd: end - 2}, true
		}
		return Span{Kind: Link, Start: i, End: end, CStart: i + 1, CEnd: int(c.from(i + 1).bracket)}, true
	}
	return Span{Kind: Link, Start: i, End: end, CStart: i, CEnd: end}, true
}

// closesAt reports whether the marker m at offset i can close a span.
func (p *parser) closesAt(m, i, hi int) bool {
	d := markers[m]
	n := len(d.m)
	if i+n > hi || !p.has(i, d.m) || isSpace(p.char(i-1)) {
		return false
	}
	next := p.char(i + n)
	switch {
	case n == 1 && i+1 < hi && next == p.s[i]:
		return false // "*" does not close on the first star of "**"
	case d.m[0] == '_':
		return !isWord(next)
	case d.shy():
		return !links.Joined(next)
	}
	return true
}

// pairEnd is where the content ends of the span the marker m opens at offset
// i, or none.
func (p *parser) pairEnd(c cells, m, i, hi int) int {
	d := markers[m]
	n := len(d.m)
	if i+n > hi || !p.has(i, d.m) {
		return none
	}
	next, before := p.char(i+n), p.char(i-1)
	if unicode.IsSpace(next) { // "** x" does not open
		return none
	}
	if n == 1 && next == p.s[i] {
		return none
	}
	if d.m[0] == '_' && isWord(before) { // snake_case_name
		return none
	}
	if d.shy() {
		if at := p.wordPair(d, i, hi); at >= 0 {
			return at
		}
		if n == 2 && links.Joined(before) || d.kind == Sub && next == '/' {
			return none
		}
	}
	if at := int(c.from(i + n).closes[m]); at > i+n {
		return at
	}
	return none
}

// shy reports whether a marker is a sign that also stands in ordinary words,
// as in "C++, a==b, ~5ms and HEAD^2". Such a marker opens nothing straight
// after a letter or a digit, save "^" and "~", which belong there (x^(n+1)^),
// and closes nothing straight before one. Between them stands the span of
// letters and digits alone, which may be part of a word: H~2~O and
// un==believ==able.
func (d marker) shy() bool {
	switch d.kind {
	case Highlight, Underline, Sup, Sub:
		return true
	}
	return false
}

// wordPair is where the content ends of a span of letters and digits alone,
// or none. A subscript inside a word has a letter or a digit before it, so
// "~5~10" is two numbers.
func (p *parser) wordPair(d marker, i, hi int) int {
	n := len(d.m)
	at := i + n
	for at < hi && isWord(p.s[at]) {
		at++
	}
	if at == i+n || at+n > hi || !p.has(at, d.m) || n == 1 && at+1 < hi && p.s[at+1] == p.s[at] {
		return none
	}
	if d.kind == Sub && links.Joined(p.char(at+n)) && !links.Joined(p.char(i-1)) {
		return none
	}
	return at
}

// mathEnd is the end of the $…$ opening at offset i, by Pandoc's rule: the
// opening $ is followed by a character other than a space or another $, the
// content is one line, and the first $ after it without a backslash closes it
// when links.ClosesMath lets it, so "$5 and $6" stays prose.
func (p *parser) mathEnd(c cells, i int) int {
	if next := p.char(i + 1); isSpace(next) || next == '$' || p.char(i-1) == '$' {
		return none
	}
	at := int(c.from(i + 1).dollar)
	if at < 0 || p.s[at] == '\n' || !links.ClosesMath(p.s, at) {
		return none
	}
	return at + 1
}

// wikiHere reports whether "[[" at offset i can only be a wiki link's.
func (p *parser) wikiHere(i int) bool { return p.wiki && p.has(i, "[[") }

// bracketEnd is the end of the wiki link, by the grammar of links.MatchAt, or
// of the [text](address) opening at offset i. The text may hold spans of its
// own and is not empty. The address runs to the ")" that closes the "(" it
// follows, so it may hold pairs of its own, or to the first ")" when none
// does.
func (p *parser) bracketEnd(c cells, i, hi int) int {
	if p.wikiHere(i) {
		if l, ok := links.MatchAt(p.s, i); ok && i+l.Length <= hi {
			return i + l.Length
		}
		return none
	}
	text := int(c.from(i + 1).bracket)
	if text <= i+1 || text+2 > hi || p.s[text+1] != '(' {
		return none
	}
	address := c.from(text + 2)
	if address.paren >= 0 {
		return int(address.paren) + 1
	}
	if address.line >= 0 {
		return int(address.line) + 1
	}
	return none
}

func (p *parser) startsURL(i int) bool {
	return (p.has(i, "https://") || p.has(i, "http://")) && !isWord(p.char(i-1))
}

// urlLimit is where the bare address starting at offset i has to stop: at
// white space, a double quotation mark, an angle bracket, a backtick or "**",
// or at a ")" or "]" that closes a bracket opened before the address, whose
// first is in next, the cell after its own. The punctuation that follows an
// address in a sentence is still in it.
func (p *parser) urlLimit(i, hi int, next *cell) int {
	if p.urlStop == nil {
		p.urlStop = make([]int32, len(p.s)+1)
		p.urlStop[len(p.s)] = int32(len(p.s))
		for j := len(p.s) - 1; j >= 0; j-- {
			p.urlStop[j] = p.urlStop[j+1]
			switch r := p.s[j]; {
			case unicode.IsSpace(r), r == '"', r == '“', r == '”', r == '<', r == '>', r == '`', p.has(j, "**"):
				p.urlStop[j] = int32(j)
			}
		}
	}
	end := min(hi, int(p.urlStop[i]))
	for _, at := range []int32{next.paren, next.square} {
		if at >= 0 {
			end = min(end, int(at))
		}
	}
	return end
}

// afterURL is the punctuation taken for the sentence's when it follows a bare
// address.
const afterURL = ".,;:!?'"

// urlEnd is the end of the bare address starting at offset i, or none when
// nothing follows its "http://". A star at its end is a closing marker.
func (p *parser) urlEnd(i, hi int, next *cell) int {
	limit := p.urlLimit(i, hi, next)
	if limit != p.trimmedFrom || p.trimmed == 0 {
		end := limit
		for end > i && strings.ContainsRune(afterURL+"*", p.s[end-1]) {
			end--
		}
		p.trimmedFrom, p.trimmed = limit, end
	}
	start := i
	for p.s[start] != '/' {
		start++
	}
	if p.trimmed <= start+2 {
		return none
	}
	return p.trimmed
}

// urlCloses is where the marker m closes a span at the end of the bare
// address starting at offset i, or none: _https://example.com/page_.
func (p *parser) urlCloses(m, i, hi int, next *cell) int {
	const marks = "*_~=+^"
	end := p.urlLimit(i, hi, next)
	for end > i && strings.ContainsRune(afterURL, p.s[end-1]) {
		end--
	}
	from := end
	for from > i && end-from < 8 && strings.ContainsRune(marks, p.s[from-1]) {
		from--
	}
	for ; from < end; from++ {
		if p.isMark(from) && p.closesAt(m, from, hi) {
			return from
		}
	}
	return none
}

const colorClose = "</span>"

// colorOpen is the length of a colour span's opening tag at i and its value:
// <span style="color:VALUE"> with either quote, VALUE #rgb, #rrggbb or a run
// of ASCII letters, spaces allowed round it. The length is none for anything
// else.
func (p *parser) colorOpen(i, to int) (int, string) {
	const prefix, property = "<span style=", "color:"
	if !p.has(i, prefix) {
		return none, ""
	}
	k := i + len(prefix)
	q := p.char(k)
	if q != '"' && q != '\'' {
		return none, ""
	}
	k++
	if !p.has(k, property) {
		return none, ""
	}
	k += len(property)
	spaces := func() {
		for k < to && (p.s[k] == ' ' || p.s[k] == '\t') {
			k++
		}
	}
	spaces()
	start := k
	if p.char(k) == '#' {
		k++
		digits := 0
		for k < to && isHexDigit(p.s[k]) {
			k++
			digits++
		}
		if digits != 3 && digits != 6 {
			return none, ""
		}
	} else {
		for k < to && (p.s[k] >= 'a' && p.s[k] <= 'z' || p.s[k] >= 'A' && p.s[k] <= 'Z') {
			k++
		}
		if k == start {
			return none, ""
		}
	}
	value := string(p.s[start:k])
	spaces()
	if p.char(k) != q || p.char(k+1) != '>' || k+2 > to {
		return none, ""
	}
	return k + 2 - i, value
}

func isHexDigit(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F'
}
