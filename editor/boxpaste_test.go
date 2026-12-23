package editor

import (
	"strings"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// A message box can keep pasted lines together (KeepPastedLines) and have what
// is typed or pasted replace the blocks selected (ReplaceSelectedBlocks). Each
// test also says what a box, and so a note, without the option does.

// pasteIn puts text on the clipboard and pastes it with the keyboard.
func pasteIn(s *uitest.Session, text string, mods mod.Modifiers) {
	s.Do(func() { unison.ClipboardSetText(text) })
	s.Screen.KeyPress(unison.KeyV, mod.Control|mods)
	s.Sync()
}

func TestPastedLinesStayOneParagraph(t *testing.T) {
	const lines = "go: downloading example.com/a v1.2.0\n+ added\n- removed\n    at line 12"
	for _, tc := range []struct {
		name, before, paste string
		off                 int
		mods                mod.Modifiers
		want                string // the box as Markdown, its option set
		rows                int
		without             int // its rows with the option off
	}{
		{"an empty box", "", lines, 0, 0, lines, 1, 4},
		{"inside a sentence", "see  here", "one\ntwo", 4, 0, "see one\ntwo here", 1, 2},
		{"Windows line ends", "", "one\r\ntwo\r\nthree", 0, 0, "one\ntwo\nthree", 1, 3},
		{"without formatting", "", "**one**\n`two`", 0, mod.Shift, "one\ntwo", 1, 2},
		{"a list item", "- item ", "one\n\t\ntwo\n", 5, 0, "- item one\n  two", 1, 4},
		{"a heading", "# Title", " one\ntwo\nthree", 5, 0, "# Title one\n\ntwo\nthree", 2, 3},
		{"an empty line in it", "", "one\ntwo\n\nthree\nfour", 0, 0, "one\ntwo\n\nthree\nfour", 2, 2},
		{"a fence", "", "```\none\ntwo\n```", 0, 0, "```\none\ntwo\n```", 1, 1},
	} {
		for _, keep := range []bool{true, false} {
			t.Run("", func(t *testing.T) {
				s, c := openCompact(t, CompactOptions{KeepPastedLines: keep, MaximumLines: 30})
				s.Do(func() {
					c.SetMarkdown(tc.before)
					c.Editor.FocusBlock(0, min(tc.off, len(c.Editor.Doc.Blocks[0].Text)))
				})
				pasteIn(s, tc.paste, tc.mods)
				s.Do(func() {
					if !keep {
						if c.RowCount() != tc.without {
							t.Errorf("%s, without the option: %d rows, want %d: %q", tc.name, c.RowCount(), tc.without, c.testText())
						}
						return
					}
					if c.testText() != tc.want || c.RowCount() != tc.rows {
						t.Errorf("%s: %d rows, want %d\n got %q\nwant %q", tc.name, c.RowCount(), tc.rows, c.testText(), tc.want)
					}
					if tc.before == "" {
						return
					}
					// One step takes the paste back.
					c.Editor.Doc.Undo()
					if want := strings.TrimSpace(Serialize(ParseMarkdown(tc.before))); c.testText() != want {
						t.Errorf("%s: undone to %q, want %q", tc.name, c.testText(), want)
					}
				})
			})
		}
	}
}

// The caret is after what was pasted, before the text that followed it.
func TestTypingGoesOnAfterPastedLines(t *testing.T) {
	s, c := openCompact(t, CompactOptions{KeepPastedLines: true})
	s.Do(func() {
		c.SetMarkdown("see here")
		c.Editor.FocusBlock(0, 4)
	})
	pasteIn(s, "one\ntwo", 0)
	s.Screen.Type("!")
	s.Do(func() {
		if got := c.testText(); got != "see one\ntwo!here" {
			t.Errorf("the box holds %q", got)
		}
	})
}

// Ctrl+A pressed until the whole document is selected as blocks.
func selectEverything(s *uitest.Session, c *Compact) {
	s.Do(func() { c.Focus() })
	s.Screen.KeyPress(unison.KeyA, mod.Control)
	s.Screen.KeyPress(unison.KeyA, mod.Control)
	s.Sync()
}

func TestTypingReplacesTheSelectedBlocks(t *testing.T) {
	for _, before := range []string{"only one paragraph", "one\n\n- two\n- three\n\n```\nfour\n```"} {
		t.Run("", func(t *testing.T) {
			s, c := openCompact(t, CompactOptions{ReplaceSelectedBlocks: true, MaximumLines: 30})
			s.Do(func() { c.SetMarkdown(before) })
			selectEverything(s, c)
			s.Do(func() {
				if n := len(c.Editor.SelectedBlocks()); n != c.RowCount() {
					t.Errorf("%q: %d of %d blocks selected", before, n, c.RowCount())
				}
			})
			s.Screen.Type("new")
			s.Do(func() {
				if c.testText() != "new" || c.RowCount() != 1 || len(c.Editor.SelectedBlocks()) != 0 || !c.CaretInside() {
					t.Errorf("%q: the box holds %q in %d rows, caret inside %v", before, c.testText(), c.RowCount(), c.CaretInside())
				}
			})
			steps := 0
			s.Do(func() { steps = c.Editor.Doc.UndoSteps() })
			s.Screen.KeyPress(unison.KeyZ, mod.Control)
			s.Do(func() {
				if steps == 1 && c.testText() != before {
					t.Errorf("one Ctrl+Z brought back %q, want %q", c.testText(), before)
				}
				for c.Editor.Doc.Undo() {
				}
				if c.testText() != before {
					t.Errorf("undone to %q, want %q", c.testText(), before)
				}
			})
		})
	}
}

// What was typed just before the blocks were selected is not undone with
// their replacement.
func TestReplacingTheBlocksIsAStepOfItsOwn(t *testing.T) {
	s, c := openCompact(t, CompactOptions{ReplaceSelectedBlocks: true})
	s.Do(func() { c.Focus() })
	s.Screen.Type("before")
	selectEverything(s, c)
	s.Screen.Type("x")
	s.Do(func() {
		if c.testText() != "x" {
			t.Errorf("the box holds %q", c.testText())
		}
	})
	s.Screen.KeyPress(unison.KeyZ, mod.Control)
	s.Do(func() {
		if c.testText() != "before" {
			t.Errorf("one Ctrl+Z brought back %q", c.testText())
		}
	})
	s.Screen.KeyPress(unison.KeyZ, mod.Control|mod.Shift)
	s.Do(func() {
		if c.testText() != "x" {
			t.Errorf("Ctrl+Shift+Z made it %q", c.testText())
		}
	})
}

func TestAPasteReplacesTheSelectedBlocks(t *testing.T) {
	for _, tc := range []struct {
		name, paste string
		mods        mod.Modifiers
		want        string
	}{
		{"a line", "pasted", 0, "pasted"},
		{"lines", "one\ntwo", 0, "one\ntwo"},
		{"blocks", "# one\n\n- two", 0, "# one\n\n- two"},
		{"without formatting", "**one**\ntwo", mod.Shift, "one\ntwo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, c := openCompact(t, CompactOptions{ReplaceSelectedBlocks: true, KeepPastedLines: true})
			s.Do(func() { c.SetMarkdown("first\n\nsecond\n\nthird") })
			selectEverything(s, c)
			pasteIn(s, tc.paste, tc.mods)
			s.Do(func() {
				if c.testText() != tc.want || len(c.Editor.SelectedBlocks()) != 0 {
					t.Errorf("%s: the box holds %q, want %q", tc.name, c.testText(), tc.want)
				}
				if n := c.Editor.Doc.UndoSteps(); n != 1 {
					t.Errorf("%s: %d undo steps", tc.name, n)
				}
			})
			s.Screen.KeyPress(unison.KeyZ, mod.Control)
			s.Do(func() {
				if c.testText() != "first\n\nsecond\n\nthird" {
					t.Errorf("%s: Ctrl+Z brought back %q", tc.name, c.testText())
				}
			})
		})
	}
}

// Some of the blocks, with others above and below them, and a paste with
// nothing on the clipboard to paste.
func TestAPasteReplacesOneSelectedBlock(t *testing.T) {
	s, c := openCompact(t, CompactOptions{ReplaceSelectedBlocks: true})
	pick := func() {
		c.SetMarkdown("first\n\nsecond\n\nthird")
		c.Editor.FocusBlock(1, 0)
		c.Editor.Doc.Focused = false
		c.Editor.blockSel[c.Editor.Doc.Blocks[1].ID] = true
	}
	s.Do(pick)
	pasteIn(s, "", 0)
	s.Do(func() {
		if c.testText() != "first\n\nsecond\n\nthird" {
			t.Errorf("an empty clipboard left %q", c.testText())
		}
		pick()
	})
	pasteIn(s, "middle", 0)
	s.Do(func() {
		if c.testText() != "first\n\nmiddle\n\nthird" {
			t.Errorf("the box holds %q", c.testText())
		}
	})
}

func TestAPicturePastedOverTheSelectedBlocks(t *testing.T) {
	s, c := openCompact(t, CompactOptions{ReplaceSelectedBlocks: true,
		PasteImage: func() (string, bool) { return "assets/message-shot.png", true }})
	s.Do(func() { c.SetMarkdown("first\n\nsecond\n\nthird") })
	selectEverything(s, c)
	s.Screen.KeyPress(unison.KeyV, mod.Control)
	s.Sync()
	s.Screen.Type("look")
	s.Do(func() {
		if got := c.testText(); got != "![](assets/message-shot.png)\n\nlook" {
			t.Errorf("the box holds %q", got)
		}
	})
}

// Enter with everything selected sends the message; without the option it
// does not.
func TestEnterSendsWithEverythingSelected(t *testing.T) {
	for _, on := range []bool{true, false} {
		for _, md := range []string{"only one", "first\n\nsecond"} {
			for _, mods := range []mod.Modifiers{mod.None, mod.Control} {
				t.Run("", func(t *testing.T) {
					s, c := openCompact(t, CompactOptions{ReplaceSelectedBlocks: on})
					got := sent(c)
					s.Do(func() { c.SetMarkdown(md) })
					selectEverything(s, c)
					s.Screen.KeyPress(unison.KeyReturn, mods)
					s.Do(func() {
						if on && (len(*got) != 1 || (*got)[0] != md) || !on && len(*got) != 0 {
							t.Errorf("option %v: %q sent %q", on, md, *got)
						}
					})
				})
			}
		}
	}
}

// Without the option, typing goes on in a single selected block and nowhere
// with several, and a paste goes in after them.
func TestSelectedBlocksInANoteAreNotReplaced(t *testing.T) {
	s, c := openCompact(t, CompactOptions{})
	s.Do(func() { c.SetMarkdown("only one paragraph") })
	selectEverything(s, c)
	s.Screen.Type("new")
	s.Do(func() {
		if c.testText() != "only one paragraphnew" {
			t.Errorf("typing left %q", c.testText())
		}
		c.SetMarkdown("first\n\nsecond")
	})
	selectEverything(s, c)
	s.Screen.Type("new")
	pasteIn(s, "third", 0)
	s.Do(func() {
		if c.testText() != "first\n\nsecond\n\nthird" || len(c.Editor.SelectedBlocks()) != 1 {
			t.Errorf("a paste left %q", c.testText())
		}
	})
}
