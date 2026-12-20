package editor

import (
	"slices"
	"strings"
	"sync"
	"testing"
)

// checkCounts compares a note's counts, which are kept from one time to the
// next, with the sum of its blocks counted here.
func checkCounts(t *testing.T, d *Doc, after string) bool {
	t.Helper()
	want := Stats{Blocks: len(d.Blocks)}
	words, chars := 0, 0
	for i := range d.Blocks {
		b := &d.Blocks[i]
		seen := statisticsText(b)
		n := len(strings.Fields(seen))
		want.Words += n
		want.Chars += countChars(seen, true)
		want.CharsNoSpaces += countChars(seen, false)
		if n > 0 {
			want.Paragraphs++
		}
		words += len(strings.Fields(b.Text))
		chars += len([]rune(b.Text))
	}
	want.ReadingMinutes = readingMinutes(want.Words)
	ok := true
	if got := d.Stats(); got != want {
		t.Errorf("after %s the statistics are %+v, want %+v", after, got, want)
		ok = false
	}
	if w, c := d.Words(); w != words || c != chars {
		t.Errorf("after %s there are %d words and %d characters of Markdown, want %d and %d", after, w, c, words, chars)
		ok = false
	}
	return ok
}

// Only the blocks that changed are counted again, wherever blocks were put in
// or taken out.
func TestOnlyChangedBlocksAreCountedAgain(t *testing.T) {
	d := NewDoc(ParseMarkdown("# One **bold** word\n\ntwo words\n\n- an item\n\n---\n\n```\ncode here\n```\n\nthe last\n"))
	var c noteCounts
	counted := func() (n int) {
		c.each(d.Blocks, func(*Block) blockCount { n++; return blockCount{words: 1} }, func(blockCount) {})
		return n
	}
	if n := counted(); n != len(d.Blocks) {
		t.Fatalf("%d of %d blocks counted the first time", n, len(d.Blocks))
	}
	for _, step := range []struct {
		name string
		do   func()
		want int
	}{
		{"nothing", func() {}, 0},
		{"a word typed", func() { d.Blocks[1].Text += " more" }, 1},
		{"a kind changed", func() { d.Blocks[1].Kind = Quote }, 1},
		{"a block put in", func() { d.Blocks = slices.Insert(d.Blocks, 2, NewBlock(Paragraph, "put in")) }, 1},
		{"a block taken out", func() { d.Blocks = slices.Delete(d.Blocks, 1, 2) }, 0},
		{"a block put in and one changed above it", func() {
			d.Blocks = slices.Insert(d.Blocks, 3, NewBlock(Bullet, "another"))
			d.Blocks[2].Text += "!"
		}, 2},
		{"the note copied, as undo does", func() { d.restore(d.snapshot()) }, 0},
	} {
		step.do()
		if n := counted(); n != step.want {
			t.Errorf("after %s %d blocks were counted, want %d", step.name, n, step.want)
		}
		checkCounts(t, d, step.name)
	}
}

// A note can be counted from several goroutines at once.
func TestANoteIsCountedFromSeveralGoroutines(t *testing.T) {
	d := NewDoc(ParseMarkdown(longProse(20_000)))
	want := NewDoc(slices.Clone(d.Blocks)).Stats()
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() {
			for range 20 {
				if got := d.Stats(); got != want {
					t.Errorf("counted %+v, want %+v", got, want)
					return
				}
			}
		})
	}
	all.Wait()
}
