package editor

// Editing long code. A key in a block of code colours again only the lines it
// can have changed and hands the text package parts of the block's own text
// (layout.go), and these tests hold what is drawn to what the whole text gives
// when each of its characters is taken by itself.

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/highlight"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// plainRuns is what runs answers, worked out from the drawn characters one at
// a time.
func plainRuns(e *Editor, proj projection, fl []runeFlags, base text.Style) []text.Span {
	var out []text.Span
	for i, r := range proj.Disp {
		st := e.styleFor(fl[i], base)
		if fl[i]&fMathBox != 0 {
			st = mathBoxStyle(proj, i, st)
		}
		if proj.colors != nil && fl[i]&(fMarker|fSelected|fLink|fBlank) == 0 {
			if c, ok := parseColor(proj.colors[i]); ok {
				st.Color = c
			}
		}
		if i > 0 && fl[i] == fl[i-1] && fl[i]&fMathBox == 0 && (proj.colors == nil || proj.colors[i] == proj.colors[i-1]) {
			out[len(out)-1].Text += string(r)
			continue
		}
		out = append(out, text.Span{Text: string(r), Style: st})
	}
	if out == nil {
		out = []text.Span{{Style: base}}
	}
	return out
}

// codeRuns is what a block of code is drawn as, from the whole of its text.
func codeRuns(e *Editor, b *Block, selA, selB int) []text.Span {
	proj := project([]rune(b.Text), nil, nil)
	fl := make([]runeFlags, len(proj.Disp))
	for _, sp := range highlight.Highlight(b.Lang, b.Text) {
		for k := sp.Start; k < sp.End; k++ {
			fl[k] |= codeClassFlag[sp.Class]
		}
	}
	for _, m := range e.marks[b.ID].marks {
		for k := m.Start; k < min(m.End, len(fl)); k++ {
			if m.Current {
				fl[k] |= fMatchCurrent
			} else {
				fl[k] |= fMatch
			}
		}
	}
	for k := selA; k < selB; k++ {
		fl[k] |= fSelected
	}
	return plainRuns(e, proj, fl, e.blockStyle(b))
}

// TestCodeIsDrawnAsItsWholeTextAfterEachEdit types, deletes, selects and
// undoes at random in code with comments and strings that span lines, with the
// find bar's matches in it, and checks after each step that the block is laid
// out as its whole text is.
func TestCodeIsDrawnAsItsWholeTextAfterEachEdit(t *testing.T) {
	const steps = 300
	for _, c := range []struct{ lang, line string }{
		{"go", "\tx := f(\"a\", 'b', 12) // é /* c */ `d`\n"},
		{"python", "def f(a): return '''b''' # \"\"\" 日本\n"},
		{"css", "a.b { color: #fff; } /* 😀 */\n"},
		{"", "no language /* at all */\n"},
	} {
		t.Run("lang="+c.lang, func(t *testing.T) {
			s, e := openEditor(t, "```"+c.lang+"\n"+strings.Repeat(c.line, 40)+"```\n\nA paragraph.\n")
			s.Sync()
			rnd := rand.New(rand.NewPCG(7, 8))
			done := 0
			s.Do(func() {
				d := e.Doc
				b := &d.Blocks[0]
				id := b.ID
				e.FocusBlock(0, 0)
				put := []string{"/*", "*/", "\"\"\"", "'''", "\n", "\"", "x", "é", "😀", " ", "return", "//"}
				for n := range steps {
					switch rnd.IntN(8) {
					case 0, 1, 2:
						for _, ch := range put[rnd.IntN(len(put))] {
							e.RuneTypedCallback(ch)
						}
					case 3:
						e.KeyDownCallback(unison.KeyBackspace, 0, false)
					case 4:
						e.KeyDownCallback(unison.KeyDelete, 0, false)
					case 5:
						d.SetCaret(id, rnd.IntN(len(runes(d.Blocks[0].Text))+1))
						if rnd.IntN(2) == 0 {
							d.Anchor.Off = rnd.IntN(len(runes(d.Blocks[0].Text)) + 1)
						}
						e.changed()
					case 6:
						d.Undo()
						e.changed()
					case 7:
						var marks []Mark
						for k := range rnd.IntN(4) {
							at := rnd.IntN(len(runes(d.Blocks[0].Text)) + 1)
							marks = append(marks, Mark{Block: id, Start: at, End: at + 3, Current: k == 1})
						}
						e.SetMarks(marks)
						e.Refresh()
					}
					b = &d.Blocks[0]
					selA, selB := 0, 0
					if from, to, ok := d.SelectionIn(0); ok {
						selA, selB = from, to
					}
					l := e.layout(0)
					want := e.ui.Fonts.Layout(codeRuns(e, b, selA, selB), text.Options{Pitch: l.pitch, KeepTrailingSpace: true})
					if !reflect.DeepEqual(l.text, want) {
						t.Errorf("step %d: %q, selected from %d to %d, is not laid out as its whole text is", n, b.Text, selA, selB)
						return
					}
					done++
				}
			})
			if done != steps && !t.Failed() {
				t.Errorf("%d of %d steps ran", done, steps)
			}
		})
	}
}

// TestRunsAreTheDrawnText checks the pieces a text is handed to the text
// package in, for a text drawn as its source and for one with markers hidden,
// in colours of its own, and with characters of every length in UTF-8 and
// bytes that are none.
func TestRunsAreTheDrawnText(t *testing.T) {
	s, e := openEditor(t, "A paragraph.\n")
	s.Sync()
	s.Do(func() {
		base := e.blockStyle(&e.Doc.Blocks[0])
		for _, src := range []string{
			"", "a", "plain", "é", "aé日😀b", "a\xffb\xe6\x97c\xe6", "\xff",
			"**bold** and *italic*, `code` é", `a <span style="color:red">red 日本 *it*</span> b`, `\*no\* 😀 **x**`,
		} {
			for _, parsed := range []bool{true, false} {
				r := []rune(src)
				var spans []span
				if parsed {
					spans = parseInline(r)
				}
				for _, reveal := range []func(span) bool{nil, func(span) bool { return true }} {
					proj := project(r, spans, reveal)
					fl := slices.Clone(proj.flags)
					for k := range fl {
						if k%3 == 0 {
							fl[k] |= fMatch
						}
					}
					for _, flags := range [][]runeFlags{proj.flags, fl} {
						got, want := e.runs(proj, src, flags, base), plainRuns(e, proj, flags, base)
						for i := range got {
							// What the text package reads of a byte that is no character.
							got[i].Text = string([]rune(got[i].Text))
						}
						if !slices.Equal(got, want) {
							t.Errorf("%q, with its spans %v, is drawn as\n%v, want\n%v", src, parsed, got, want)
						}
					}
				}
			}
		}
	})
}

// TestProjectionOfTextWithoutSpans checks that a text with no inline spans,
// which project takes a shorter way with, is projected as any other is.
func TestProjectionOfTextWithoutSpans(t *testing.T) {
	for _, src := range []string{"", "a", "two\nlines", "日本 😀"} {
		r := []rune(src)
		// A span of nothing hides nothing and styles nothing.
		got, want := project(r, nil, nil), project(r, []span{{Kind: sBold}}, nil)
		if !slices.Equal(got.Disp, want.Disp) || !slices.Equal(got.flags, want.flags) || !slices.Equal(got.D2S, want.D2S) || !slices.Equal(got.S2D, want.S2D) {
			t.Errorf("%q: %+v, want %+v", src, got, want)
		}
	}
}

// TestReplacedIsTheSameAsWithRunes checks replaced where characters have
// different lengths, past the text's end, and among bytes that are none.
func TestReplacedIsTheSameAsWithRunes(t *testing.T) {
	for _, s := range []string{"", "abc", "aé日😀b", "a\xffb\xe6\x97c"} {
		r := []rune(s)
		for from := 0; from <= len(r); from++ {
			for to := from; to <= len(r); to++ {
				for _, put := range []string{"", "x", "é"} {
					if got, want := replaced(s, from, to, put), string(r[:from])+put+string(r[to:]); got != want {
						t.Errorf("replaced(%q, %d, %d, %q) = %q, want %q", s, from, to, put, got, want)
					}
				}
			}
		}
	}
}

// TestCaretMovesKeepTheLayoutOfCode checks that a caret moved in a block of
// code does not lay it out again, and that a selection, which is drawn, does.
func TestCaretMovesKeepTheLayoutOfCode(t *testing.T) {
	s, e := openEditor(t, "```go\nfunc main() {\n\tprintln(1) // **one**\n}\n```\n\nwith **bold** in it\n")
	s.Sync()
	s.Do(func() {
		e.FocusBlock(0, 3)
		e.changed()
		l := e.layout(0)
		if l.syntax == nil {
			t.Error("the block of code has no syntax colours")
		}
		for _, k := range []unison.KeyCode{unison.KeyRight, unison.KeyDown, unison.KeyEnd, unison.KeyLeft, unison.KeyUp, unison.KeyHome} {
			at := e.Doc.Caret
			e.KeyDownCallback(k, 0, false)
			if e.Doc.Caret == at {
				t.Errorf("key %v left the caret where it was", k)
			}
			if e.layout(0) != l {
				t.Errorf("key %v laid the block of code out again", k)
			}
		}
		e.FocusBlock(1, 7)
		e.changed()
		if e.layout(0) != l {
			t.Error("the caret leaving the block of code laid it out again")
		}
		if got := string(e.layout(1).proj.Disp); got != "with **bold** in it" {
			t.Errorf("the paragraph with the caret in its bold word is drawn as %q", got)
		}
		e.FocusBlock(0, 3)
		e.KeyDownCallback(unison.KeyRight, mod.Shift, false)
		if e.layout(0) == l {
			t.Error("a selection in the block of code did not lay it out again")
		}
	})
}
