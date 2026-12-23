package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/editor"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
)

// What a typed character costs in the vault window, with everything the
// window does at each key: the word count, the status line, the outline, and the
// find bar's search.
//
//	go test ./app -run '^$' -bench Typing
//
// The editor by itself is timed by the benchmark of the same name in editor.
func BenchmarkTyping(b *testing.B) {
	for _, n := range []struct {
		name    string
		size    int
		outline bool
		find    string // what the find bar is open with
		code    int    // the lines of the one block of code the note then is
	}{
		{name: "10KB", size: 10_000},
		{name: "190KB", size: 190_000},
		{name: "1000KB", size: 1_000_000},
		{name: "1000KB-outline", size: 1_000_000, outline: true},
		{name: "1000KB-find", size: 1_000_000, find: "item"},
		{name: "1000KB-find-few", size: 1_000_000, find: "section 77"},
		{name: "code", code: 6_000},
		{name: "code-find", code: 6_000, find: "return"},
	} {
		b.Run(n.name, func(b *testing.B) {
			var md strings.Builder
			for i := 0; md.Len() < n.size; i++ {
				fmt.Fprintf(&md, "## Section %d\n\nParagraph %d of the note, with `code` and **bold** in it, going on for long "+
					"enough to wrap onto a second line in any window that the note is opened in here.\n\n- an item of section %d\n- another item\n\n", i, i, i)
			}
			kind := editor.Paragraph
			if n.code > 0 {
				kind = editor.Code
				md.WriteString("```go\n")
				for i := range n.code {
					fmt.Fprintf(&md, "if err := store.Open(path%d, false); err != nil { return err } // step %d\n", i, i)
				}
				md.WriteString("```\n")
			}
			root := b.TempDir()
			writeNotes(b, root, notes{"Long.md": md.String()})
			s := openVaultIn(b, root, kvitui.FormWindows)
			const words = "a sentence dictated into the note, every key of it sent at once with no gap between "
			s.do(func() {
				w := s.w
				if w.open == nil {
					w.openNote(w.Vault.Entries[0])
				}
				w.showPane("view.outline", n.outline)
				e := w.Editor
				at := len(e.Doc.Blocks) / 2
				for e.Doc.Blocks[at].Kind != kind {
					at++
				}
				if n.find != "" {
					w.openFind(false)
					w.finder.query.SetText(n.find)
					w.finder.recompute(true)
					defer func() { b.ReportMetric(float64(len(w.finder.matches)), "matches") }()
				}
				e.FocusBlock(at, 0)
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					if i > 0 && i%len(words) == 0 {
						// The sentence is taken out before the next one, so
						// the paragraph stays about as long as it was.
						blk := &e.Doc.Blocks[at]
						blk.Text = blk.Text[len(words):]
						e.Doc.SetCaret(blk.ID, 0)
					}
					if !e.RuneTypedCallback(rune(words[i%len(words)])) {
						b.Error("the editor did not take a key")
						return
					}
				}
				b.StopTimer()
				b.ReportMetric(float64(len(e.Doc.Blocks)), "blocks")
			})
		})
	}
}
