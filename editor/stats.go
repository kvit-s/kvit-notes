package editor

// Document statistics: words, characters with and without spaces, paragraphs,
// blocks and reading time, for the whole note or the selected text. They are
// counted in the text as the reader sees it: a formatted span's markers are
// left out, a code block's text is taken as written, and a divider has none.
// A window shows the counts of the whole note after every key, so the counts
// of each block are kept, and only a block that changed is counted again.

import (
	"math"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/kvit-s/kvit-notes/internal/realign"
)

// Stats are counts of a note or a selection.
type Stats struct {
	Words, Chars, CharsNoSpaces, Paragraphs, Blocks, ReadingMinutes int
}

// countChars counts code points, leaving out zero-width joiners and
// variation selectors, which are invisible glue, and spaces when asked to.
func countChars(s string, withSpaces bool) int {
	n := 0
	for _, r := range s {
		if r == 0x200D || r >= 0xFE00 && r <= 0xFE0F {
			continue
		}
		if !withSpaces && unicode.IsSpace(r) {
			continue
		}
		n++
	}
	return n
}

// readingMinutes is the time to read a number of words at 200 a minute,
// rounded, and never rounding a real read to nothing.
func readingMinutes(words int) int {
	if words <= 0 {
		return 0
	}
	return max(1, int(math.Round(float64(words)/200)))
}

// statisticsText is a block's text as it is counted.
func statisticsText(b *Block) string {
	switch {
	case b.Kind == Divider:
		return ""
	case b.Kind.HasInline():
		return PlainText(b.Text)
	}
	return b.Text
}

// blockCount is what is counted in one block. It depends on the block's kind
// and its text alone.
type blockCount struct {
	words, chars, charsNoSpaces int
}

// countedBlock is a block as it was counted. The zero value is right too: an
// empty block has nothing to count.
type countedBlock struct {
	kind  Kind
	text  string
	count blockCount
}

// noteCounts keeps the counts of a note's blocks from one time they are asked
// for to the next. A caller takes what is kept while it works, so a note can be
// counted from several goroutines at once: one that finds nothing kept counts
// every block.
type noteCounts struct {
	kept atomic.Pointer[[]countedBlock]
}

// each calls add with the count of every block, in order, and calls count for
// those that are not as they were the last time.
func (c *noteCounts) each(blocks []Block, count func(*Block) blockCount, add func(blockCount)) {
	var kept []countedBlock
	if p := c.kept.Swap(nil); p != nil {
		kept = *p
	}
	kept = realign.Fit(kept, len(blocks), func(i, j int) bool {
		return kept[i].kind == blocks[j].Kind && kept[i].text == blocks[j].Text
	})
	for i := range blocks {
		b, k := &blocks[i], &kept[i]
		if k.kind != b.Kind || k.text != b.Text {
			*k = countedBlock{kind: b.Kind, text: b.Text, count: count(b)}
		}
		add(k.count)
	}
	c.kept.Store(&kept)
}

// Stats counts the whole note: a paragraph is a block with a word in it.
func (d *Doc) Stats() Stats {
	s := Stats{Blocks: len(d.Blocks)}
	d.asSeen.each(d.Blocks, func(b *Block) blockCount {
		t := statisticsText(b)
		return blockCount{words: len(strings.Fields(t)), chars: countChars(t, true), charsNoSpaces: countChars(t, false)}
	}, func(n blockCount) {
		s.Words += n.words
		s.Chars += n.chars
		s.CharsNoSpaces += n.charsNoSpaces
		if n.words > 0 {
			s.Paragraphs++
		}
	})
	s.ReadingMinutes = readingMinutes(s.Words)
	return s
}

// Words counts the words and the characters of the note's Markdown, with the
// markers of formatted spans in it.
func (d *Doc) Words() (words, chars int) {
	d.asWritten.each(d.Blocks, func(b *Block) blockCount {
		return blockCount{words: len(strings.Fields(b.Text)), chars: len(runes(b.Text))}
	}, func(n blockCount) {
		words += n.words
		chars += n.chars
	})
	return words, chars
}

// StatsOfText counts text as the reader sees it: a paragraph, and a block,
// is a line with something on it.
func StatsOfText(text string) Stats {
	s := Stats{Words: len(strings.Fields(text)), Chars: countChars(text, true), CharsNoSpaces: countChars(text, false)}
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			s.Paragraphs++
		}
	}
	s.Blocks = s.Paragraphs
	s.ReadingMinutes = readingMinutes(s.Words)
	return s
}

// SelectionStats counts the selected text, and reports false when nothing
// is selected.
func (d *Doc) SelectionStats() (Stats, bool) {
	if !d.HasSelection() {
		return Stats{}, false
	}
	from, to := d.SelRange()
	var parts []string
	for i := d.Index(from.Block); i >= 0 && i <= d.Index(to.Block) && i < len(d.Blocks); i++ {
		b := &d.Blocks[i]
		r := []rune(b.Text)
		a, c := 0, len(r)
		if b.ID == from.Block {
			a = from.Off
		}
		if b.ID == to.Block {
			c = to.Off
		}
		part := &Block{Kind: b.Kind, Text: string(r[min(a, len(r)):min(c, len(r))])}
		parts = append(parts, statisticsText(part))
	}
	return StatsOfText(strings.Join(parts, "\n")), true
}
