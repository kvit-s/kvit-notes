package highlight

import (
	"slices"
	"sort"

	"github.com/kvit-s/kvit-notes/internal/realign"
)

// Block colours the text of one code block again after each change to it. It
// keeps where each line of the text starts, the state that line starts in and
// its spans, so a change is coloured from the line it starts in, up to the
// first line after it that has moved whole and starts in the same state as
// before: one line for most keys, and every line after a /* that has just been
// opened. The zero Block is ready to use.
type Block struct {
	rules *rules
	text  []rune
	lines []keptLine // always one or more once there are rules
	spans []Span
}

// keptLine is a line of a Block's text.
type keptLine struct {
	start int   // its first rune
	span  int   // the first of its spans, or of those after it when it has none
	state state // what the line before it left open
}

// Highlight answers what the package's Highlight does for the text in lang,
// whatever the text and the language were at the call before. The Block keeps
// text, which is not to be changed afterwards, and the spans, which stand until
// the next call.
func (b *Block) Highlight(lang string, text []rune) []Span {
	r := table[Canonical(lang)]
	if r != b.rules {
		// An empty text: a line with nothing in it.
		*b = Block{rules: r, lines: []keptLine{{}}}
	}
	if r == nil {
		return nil
	}
	was, old := b.text, b.lines
	b.text = text
	front, back := realign.Ends(len(was), len(text), func(i, j int) bool { return was[i] == text[j] })
	if front == len(was) && front == len(text) {
		return b.spans
	}
	moved := len(text) - len(was)

	// The lines before the one the change starts in stay as they are.
	first := sort.Search(len(old), func(i int) bool { return old[i].start > front }) - 1
	var sc scan
	var lines []keptLine
	rest := first // the first of the old lines that stay as they are after it
	for start, st := old[first].start, old[first].state; ; {
		end := start
		for end < len(text) && text[end] != '\n' {
			end++
		}
		lines = append(lines, keptLine{start, old[first].span + len(sc.out), st})
		sc.s, sc.base = text[start:end], start
		st = sc.line(r, st)
		if end == len(text) {
			rest = len(old)
			break
		}
		start = end + 1
		from := start - moved
		if from < len(was)-back {
			continue
		}
		// The text from here on is the old text from there on.
		for rest < len(old) && old[rest].start < from {
			rest++
		}
		if rest < len(old) && old[rest].start == from && old[rest].state == st {
			break
		}
	}

	spanFrom, spanTo := old[first].span, len(b.spans)
	if rest < len(old) {
		spanTo = old[rest].span
	}
	for i := spanTo; i < len(b.spans); i++ {
		b.spans[i].Start += moved
		b.spans[i].End += moved
	}
	for i := rest; i < len(old); i++ {
		old[i].start += moved
		old[i].span += len(sc.out) - (spanTo - spanFrom)
	}
	b.spans = slices.Replace(b.spans, spanFrom, spanTo, sc.out...)
	b.lines = slices.Replace(old, first, rest, lines...)
	return b.spans
}
