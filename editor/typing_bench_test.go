package editor

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// What a typed character costs in a short note and in a long one:
//
//	go test ./editor -run '^$' -bench Typing
//
// Each key goes to the editor as the window gives it one, with none of them
// drawn between, as a dictation tool's keys arrive. A key is timed in a note
// of 10, 190 and 1,000 KB, with the caret in the first paragraph, in the middle
// and in the last, and in a long note that has code, tables, quotes and
// callouts in it as well, and one that starts with a table of contents.
//
// A key is also timed in one long block of code (BenchmarkTypingInCode).

// longProse is Markdown of at least size bytes: a heading, a paragraph of
// about 150 characters and two list items, over and over.
func longProse(size int) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, "## Section %d\n\nParagraph %d of the note, with `code` and **bold** in it, going on for long "+
			"enough to wrap onto a second line in any window that the note is opened in here.\n\n- an item of section %d\n- another item\n\n", i, i, i)
	}
	return b.String()
}

// longMixed is longProse with a code block, a table, a quote and a callout
// in every section.
func longMixed(size int) string {
	var b strings.Builder
	for i := 0; b.Len() < size; i++ {
		fmt.Fprintf(&b, "## Section %d\n\nParagraph %d of the note, with `code` and **bold** in it.\n\n- an item\n- another item\n\n"+
			"```go\nfunc section%d() int {\n\treturn %d\n}\n```\n\n| Name | Value |\n| --- | --- |\n| row %d | %d |\n\n> a quote\n\n"+
			"> [!note] Remember\n> section %d\n\n", i, i, i, i, i, i, i)
	}
	return b.String()
}

func BenchmarkTyping(b *testing.B) {
	for _, n := range []struct {
		name string
		md   string
	}{
		{"10KB", longProse(10_000)},
		{"190KB", longProse(190_000)},
		{"1000KB", longProse(1_000_000)},
		{"1000KB-mixed", longMixed(1_000_000)},
		{"1000KB-contents", "```toc\n```\n\n" + longProse(1_000_000)},
	} {
		blocks := len(ParseMarkdown(n.md))
		for _, at := range []struct {
			name  string
			block int
		}{{"first", 0}, {"middle", blocks / 2}, {"last", blocks - 1}} {
			b.Run(n.name+"/"+at.name, func(b *testing.B) { benchTyping(b, n.md, at.block) })
		}
	}
}

func benchTyping(b *testing.B, md string, at int) {
	var e *Editor
	s := uitest.Open(b, uitest.Options{Width: 900, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		e = New(ui, NewDoc(ParseMarkdown(md)))
		return kvitui.NewRegion(ui, e)
	})
	const words = "a sentence dictated into the note, every key of it sent at once with no gap between "
	s.Do(func() {
		step := 1
		if at == len(e.Doc.Blocks)-1 {
			step = -1
		}
		for e.Doc.Blocks[at].Kind != Paragraph {
			at += step
		}
		e.FocusBlock(at, 0)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			k := i % len(words)
			if k == 0 && i > 0 {
				// A new sentence in an empty line, so the line being typed
				// stays as long as a sentence.
				b.StopTimer()
				blk := &e.Doc.Blocks[at]
				blk.Text = blk.Text[len(words):]
				e.Doc.SetCaret(blk.ID, 0)
				e.changed()
				b.StartTimer()
			}
			if !e.RuneTypedCallback(rune(words[k])) {
				b.Error("the editor did not take a key")
				return
			}
		}
		b.StopTimer()
		b.ReportMetric(float64(len(e.Doc.Blocks)), "blocks")
	})
}

// longCode is a Go code block of the given number of lines.
func longCode(lines int) string {
	var b strings.Builder
	b.WriteString("```go\n")
	for i := range lines {
		fmt.Fprintf(&b, "if err := store.Open(path%d, false); err != nil { return err } // step %d\n", i, i)
	}
	b.WriteString("```\n")
	return b.String()
}

// BenchmarkTypingInCode times keys in one long block of code, with the caret
// in its middle: a typed character, the caret moved by one, and the selection
// grown by one. Each ends with the block laid out again where it has to be.
func BenchmarkTypingInCode(b *testing.B) {
	for _, lines := range []int{300, 1_000, 6_000} {
		for _, key := range []string{"type", "caret", "select"} {
			b.Run(fmt.Sprintf("%d/%s", lines, key), func(b *testing.B) { benchCode(b, lines, key) })
		}
	}
}

func benchCode(b *testing.B, lines int, key string) {
	var e *Editor
	s := uitest.Open(b, uitest.Options{Width: 900, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		e = New(ui, NewDoc(ParseMarkdown(longCode(lines))))
		return kvitui.NewRegion(ui, e)
	})
	s.Do(func() {
		blk := &e.Doc.Blocks[0]
		middle := strings.Index(blk.Text, fmt.Sprintf("path%d,", lines/2))
		e.FocusBlock(0, middle)
		// Keys go there and back, so that the block stays as long as it was
		// and the caret stays in the middle.
		const there = 40
		press := func(i int) bool {
			back := i%(2*there) >= there
			switch {
			case key == "type" && back:
				return e.KeyDownCallback(unison.KeyBackspace, 0, false)
			case key == "type":
				return e.RuneTypedCallback('x')
			case back:
				return e.KeyDownCallback(unison.KeyLeft, selecting(key), false)
			}
			return e.KeyDownCallback(unison.KeyRight, selecting(key), false)
		}
		fastest := time.Duration(math.MaxInt64)
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			start := time.Now()
			if !press(i) {
				b.Error("the editor did not take a key")
				return
			}
			e.layout(0)
			fastest = min(fastest, time.Since(start))
		}
		b.StopTimer()
		b.ReportMetric(float64(fastest.Nanoseconds())/1e6, "fastest-ms")
	})
}

// selecting is the modifier a key is pressed with to grow the selection.
func selecting(key string) mod.Modifiers {
	if key == "select" {
		return mod.Shift
	}
	return 0
}
