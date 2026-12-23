package editor

// The rows' tops and heights. Measuring keeps what it found for the rows a
// change left alone (rows.go), and these tests hold the result to what a
// measure of every row gives: after each kind of edit, after each thing that
// changes a height without an edit, and after a long run of edits chosen at
// random.

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-notes/query"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// rowsNote has a block of every kind.
const rowsNote = "# A note of every kind\n\n" +
	"```toc\n```\n\n" +
	"A paragraph with **bold**, `code` and a formula $\\frac{a}{b}$ in it, long enough to wrap onto a second line in the window the test opens, and then onto a third.\n\n" +
	"- an item\n- another, with *words* in it\n  - and one further in\n\n" +
	"1. first\n2. second\n\n   more of the second item, in words enough to wrap onto a second line of the window that the test opens for the note\n\n" +
	"- [ ] to do\n- [x] done\n\n" +
	"> a quote\n\n---\n\n" +
	"## Drawn blocks\n\n" +
	"```go\nfunc main() {\n\tprintln(\"a line of code\")\n}\n```\n\n" +
	"| Name | Value |\n| --- | --- |\n| one | 1 |\n| two | a cell with more words in it than the others have |\n\n" +
	"![a picture](a.png)\n\n" +
	"![[broken\n\n" +
	"```mermaid\nflowchart TD\n  a --> b\n```\n\n" +
	"```kanban\n## To do\n\n- [ ] a card\n\n## Done\n\n- [x] another\n- [x] and a third\n```\n\n" +
	"```query\nview: table\n```\n\n" +
	"$$\nx^2 + y^2\n$$\n\n" +
	"> [!note] Remember\n> what is in a callout\n\n" +
	"> [!tip]- Folded\n> what is in a folded callout\n\n" +
	"### The end\n\n" +
	"A last paragraph.\n"

// everyRow is where a measure of the whole note puts each row, worked out
// here, apart from the code the tests check.
func everyRow(e *Editor) (tops, heights []float32) {
	y := e.margin()
	for i := range e.Doc.Blocks {
		h := e.rowHeight(i)
		tops, heights = append(tops, y), append(heights, h)
		var between float32
		if e.seams != nil && e.seams.deco != nil {
			for _, c := range e.seams.deco.containers {
				if c.block == i {
					_, pref, _ := c.panel.Sizes(geom.NewSize(e.containerWidth(), 0))
					between += pref.Height
				}
			}
		}
		y += h + between + e.gapAfter(i)
	}
	return tops, heights
}

// checkRows reports the first row that is not where a measure of the whole
// note puts it. It is called on the interface's thread.
func checkRows(t *testing.T, e *Editor, after string) bool {
	t.Helper()
	tops, heights := everyRow(e)
	if len(e.tops) != len(tops) || len(e.heights) != len(heights) {
		t.Errorf("after %s: %d tops and %d heights for %d blocks", after, len(e.tops), len(e.heights), len(tops))
		return false
	}
	for i := range tops {
		if e.tops[i] != tops[i] || e.heights[i] != heights[i] {
			t.Errorf("after %s: row %d (%v) is at %v, %v tall; a measure of the whole note puts it at %v, %v tall",
				after, i, e.Doc.Blocks[i].Kind, e.tops[i], e.heights[i], tops[i], heights[i])
			return false
		}
	}
	return true
}

// rowsEditor is an editor on rowsNote with a picture and a query to answer,
// both of which a test can change.
type rowsEditor struct {
	s       *uitest.Session
	ui      *kvitui.UI
	e       *Editor
	picture geom.Size // the size of every picture, none when empty
	found   int       // the notes every query finds
}

// rowsPicture is a picture as tall as its editor says when it is asked.
type rowsPicture struct{ r *rowsEditor }

func (p rowsPicture) LogicalSize() geom.Size { return p.r.picture }
func (p rowsPicture) DrawInRect(*unison.Canvas, geom.Rect, *unison.SamplingOptions, *unison.Paint) {
}

func openRows(t *testing.T) *rowsEditor {
	t.Helper()
	r := &rowsEditor{picture: geom.NewSize(120, 90), found: 2}
	r.s = uitest.Open(t, uitest.Options{Width: 700, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		r.ui = ui
		r.e = New(ui, NewDoc(ParseMarkdown(rowsNote)))
		r.e.LoadImage = func(string) (unison.Drawable, error) {
			if r.picture.Width == 0 {
				return nil, errors.New("not there yet")
			}
			return rowsPicture{r}, nil
		}
		r.e.RunQuery = func(string) query.Answer {
			a := query.Answer{OK: true, View: query.ViewTable}
			for k := range r.found {
				a.Rows = append(a.Rows, query.Row{Path: fmt.Sprintf("%d.md", k), Cells: []string{"a note"}})
			}
			return a
		}
		return kvitui.NewRegion(ui, r.e)
	})
	r.s.Sync()
	return r
}

// first is the index of the first block of a kind, in a language when lang
// is not empty.
func (r *rowsEditor) first(k Kind, lang string) int {
	return slices.IndexFunc(r.e.Doc.Blocks, func(b Block) bool { return b.Kind == k && (lang == "" || b.Lang == lang) })
}

// key is a key press as the window gives the editor one.
func (r *rowsEditor) key(k unison.KeyCode, m mod.Modifiers) { r.e.KeyDownCallback(k, m, false) }

func (r *rowsEditor) typed(s string) {
	for _, ch := range s {
		r.e.RuneTypedCallback(ch)
	}
}

// rowsStep is one thing done to the note, after which the rows are checked.
type rowsStep struct {
	name string
	do   func(r *rowsEditor)
}

func runRowsSteps(t *testing.T, r *rowsEditor, steps []rowsStep) {
	t.Helper()
	for _, st := range steps {
		// A panic on the interface's thread is caught there, and would
		// leave a step half done with nothing said.
		whole := false
		r.s.Do(func() {
			st.do(r)
			checkRows(t, r.e, st.name)
			whole = true
		})
		if !whole {
			t.Errorf("%s did not run to its end", st.name)
		}
		// Drawing the window can measure again, and lets a diagram or a
		// container that has grown ask for it.
		r.s.Sync()
		r.s.Do(func() { checkRows(t, r.e, st.name+", drawn") })
	}
}

func TestRowsAfterEachEditAreWhereAFullMeasurePutsThem(t *testing.T) {
	r := openRows(t)
	para := func(r *rowsEditor) int { return r.first(Paragraph, "") }
	sel := func(r *rowsEditor, from, to int) {
		d := r.e.Doc
		d.Anchor, d.Caret, d.Focused = Pos{d.Blocks[from].ID, 1}, Pos{d.Blocks[to].ID, 2}, true
		r.e.Refresh()
	}
	ids := func(r *rowsEditor, at ...int) (out []int64) {
		for _, i := range at {
			out = append(out, r.e.Doc.Blocks[i].ID)
		}
		return out
	}
	steps := []rowsStep{
		{"putting the caret in a paragraph", func(r *rowsEditor) { r.e.FocusBlock(para(r), 5) }},
		{"typing", func(r *rowsEditor) { r.typed("typed ") }},
		{"typing until the line wraps", func(r *rowsEditor) { r.typed("words enough to need another line of the paragraph, and more of them ") }},
		{"Backspace", func(r *rowsEditor) { r.key(unison.KeyBackspace, mod.None) }},
		{"Enter in the middle", func(r *rowsEditor) { r.key(unison.KeyReturn, mod.None) }},
		{"typing after Enter", func(r *rowsEditor) { r.typed("more") }},
		{"Enter at the end", func(r *rowsEditor) { r.key(unison.KeyEnd, mod.None); r.key(unison.KeyReturn, mod.None) }},
		{"a typed heading", func(r *rowsEditor) { r.typed("## A heading typed") }},
		{"Enter after the heading", func(r *rowsEditor) { r.key(unison.KeyReturn, mod.None) }},
		{"a typed list item", func(r *rowsEditor) { r.typed("- item") }},
		{"indenting", func(r *rowsEditor) { r.key(unison.KeyTab, mod.None) }},
		{"outdenting", func(r *rowsEditor) { r.key(unison.KeyTab, mod.Shift) }},
		{"a typed divider", func(r *rowsEditor) {
			r.key(unison.KeyReturn, mod.None)
			r.key(unison.KeyReturn, mod.None)
			r.typed("---")
		}},
		{"Backspace across blocks", func(r *rowsEditor) {
			r.e.FocusBlock(para(r)+1, 0)
			r.key(unison.KeyBackspace, mod.None)
		}},
		{"Delete across blocks", func(r *rowsEditor) { r.key(unison.KeyEnd, mod.None); r.key(unison.KeyDelete, mod.None) }},
		{"pasting blocks", func(r *rowsEditor) {
			r.e.paste("pasted\n\n# A pasted heading\n\n- one\n- two\n\n```go\nx := 1\n```\n\nand the rest")
			r.e.changed()
		}},
		{"pasting lines", func(r *rowsEditor) { r.e.paste("one line\nanother\nand a third"); r.e.changed() }},
		{"selecting across blocks", func(r *rowsEditor) { sel(r, 2, 9) }},
		{"selecting all of it", func(r *rowsEditor) { sel(r, 0, len(r.e.Doc.Blocks)-1) }},
		{"selecting less of it", func(r *rowsEditor) { sel(r, 4, 6) }},
		{"typing over a selection", func(r *rowsEditor) { r.typed("over") }},
		{"undo", func(r *rowsEditor) { r.key(unison.KeyZ, mod.Control) }},
		{"undo twice more", func(r *rowsEditor) { r.key(unison.KeyZ, mod.Control); r.key(unison.KeyZ, mod.Control) }},
		{"redo", func(r *rowsEditor) { r.key(unison.KeyY, mod.Control) }},
		{"undoing everything", func(r *rowsEditor) {
			for r.e.Doc.Undo() {
			}
			r.e.Refresh()
		}},
		{"redoing everything", func(r *rowsEditor) {
			for r.e.Doc.Redo() {
			}
			r.e.Refresh()
		}},
		{"moving a block up", func(r *rowsEditor) { r.e.Doc.Move(ids(r, 5), -1); r.e.Refresh() }},
		{"moving two blocks down", func(r *rowsEditor) { r.e.Doc.Move(ids(r, 3, 4), 1); r.e.Refresh() }},
		{"moving blocks to the end", func(r *rowsEditor) { r.e.Doc.MoveBlocksTo([]int{1, 2}, len(r.e.Doc.Blocks)); r.e.Refresh() }},
		{"dragging a block", func(r *rowsEditor) { r.e.Doc.MoveTo(r.e.Doc.Blocks[6].ID, 2); r.e.measure() }},
		{"duplicating blocks", func(r *rowsEditor) { r.e.Doc.Duplicate(ids(r, 2, 4)); r.e.Refresh() }},
		{"deleting blocks", func(r *rowsEditor) { r.e.Doc.DeleteBlocks(ids(r, 1, 7)); r.e.Refresh() }},
		{"removing line breaks", func(r *rowsEditor) { r.e.Doc.JoinLines(ids(r, 2, 3)); r.e.Refresh() }},
		{"aligning a block", func(r *rowsEditor) { r.e.Doc.SetAttr(ids(r, para(r)), "align", "center"); r.e.Refresh() }},
		{"a drop cap", func(r *rowsEditor) { r.e.Doc.SetAttr(ids(r, para(r)), "dropcap", "3"); r.e.Refresh() }},
		{"typing in a gap", func(r *rowsEditor) { r.e.placeGap(4); r.typed("in the gap") }},
		{"blocks written by a program", func(r *rowsEditor) {
			d := r.e.Doc
			d.Blocks[3].Text += " and words a program wrote, with no edit, long enough to wrap the line that they are added to"
			d.Blocks = append(d.Blocks, NewBlock(Heading2, "Added by a program"))
			r.e.Refresh()
		}},
		{"another note", func(r *rowsEditor) { r.e.SetDoc(NewDoc(ParseMarkdown("# Another\n\nnote\n"))) }},
		{"an empty note", func(r *rowsEditor) { r.e.SetDoc(NewDoc(nil)) }},
		{"the first note again", func(r *rowsEditor) { r.e.SetDoc(NewDoc(ParseMarkdown(rowsNote))) }},
	}
	// The paragraph of a list item is drawn under the item's text, so what is
	// done to the item can wrap it elsewhere.
	item := func(r *rowsEditor) int {
		return slices.IndexFunc(r.e.Doc.Blocks, func(b Block) bool { return b.Kind == Paragraph && b.Indent > 0 }) - 1
	}
	steps = append(steps,
		rowsStep{"an item with a paragraph made a to-do", func(r *rowsEditor) { r.e.Doc.Convert(ids(r, item(r))[0], Todo); r.e.Refresh() }},
		rowsStep{"the item indented", func(r *rowsEditor) { r.e.Doc.Indent(ids(r, item(r)), 1); r.e.Refresh() }},
		rowsStep{"the item outdented", func(r *rowsEditor) { r.e.Doc.Indent(ids(r, item(r)), -1); r.e.Refresh() }},
		rowsStep{"the item deleted", func(r *rowsEditor) { r.e.Doc.DeleteBlocks(ids(r, item(r))); r.e.Refresh() }},
		rowsStep{"the note as it was", func(r *rowsEditor) { r.e.SetDoc(NewDoc(ParseMarkdown(rowsNote))) }},
	)
	for _, k := range []Kind{Heading1, Heading3, Bullet, Numbered, Todo, Quote, Code, Callout, Divider, Paragraph} {
		steps = append(steps, rowsStep{"turning a block into " + k.String(), func(r *rowsEditor) {
			r.e.Doc.Convert(r.e.Doc.Blocks[2].ID, k)
			r.e.Refresh()
		}})
	}
	runRowsSteps(t, r, steps)
}

// A quote read as blocks leaves each of them less room than a block outside it.
func TestRowsOfAQuoteOfBlocksAreWhereAFullMeasurePutsThem(t *testing.T) {
	withQuotedBlocks(t)
	r := openRows(t)
	const words = " with words enough in it to wrap onto a second line of the window that the test opens for the note, and then some more"
	set := func(md string) func(r *rowsEditor) {
		return func(r *rowsEditor) { r.e.SetDoc(NewDoc(ParseMarkdown(md))) }
	}
	runRowsSteps(t, r, []rowsStep{
		{"a quote of blocks", set("> said" + words + "\n>\n> - a" + words + "\n>\n>   more" + words + "\n>\n> | x | y |\n> | --- | --- |\n> | 1 | 2 |\n>\n> ```go\n> x\n> ```\n>\n> $$\n> x^2\n> $$\n>\n> ![a picture](a.png)\n\nafter" + words + "\n")},
		{"typing in its list", func(r *rowsEditor) { r.e.FocusBlock(1, 1); r.typed("typed") }},
		{"Enter in its list", func(r *rowsEditor) { r.key(unison.KeyReturn, mod.None) }},
		{"its text leaving it", func(r *rowsEditor) { r.e.FocusBlock(0, 0); r.key(unison.KeyBackspace, mod.None) }},
		{"undo", func(r *rowsEditor) { r.key(unison.KeyZ, mod.Control) }},
		{"the caret going into its table", func(r *rowsEditor) { r.e.FocusBlock(r.first(Table, ""), 0) }},
		{"the caret going into its equation", func(r *rowsEditor) { r.e.FocusBlock(r.first(Math, ""), 0) }},
		{"its item made a heading", func(r *rowsEditor) { r.e.Doc.Convert(r.e.Doc.Blocks[1].ID, Heading2); r.e.Refresh() }},
		{"the same blocks outside a quote", func(r *rowsEditor) {
			for i := range r.e.Doc.Blocks {
				r.e.Doc.Blocks[i].Quoted = 0
			}
			r.e.Refresh()
		}},
	})
}

// What changes a row's height without an edit to its block.
func TestRowsAfterEachChangeAroundTheBlocksAreWhereAFullMeasurePutsThem(t *testing.T) {
	r := openRows(t)
	var steps []rowsStep
	add := func(name string, do func(r *rowsEditor)) { steps = append(steps, rowsStep{name, do}) }
	// The caret into each block of the note and out of it again, by the keys:
	// a block that is drawn shows its source with the caret in it.
	for i := range ParseMarkdown(rowsNote) {
		add(fmt.Sprintf("the caret going into block %d", i), func(r *rowsEditor) { r.e.FocusBlock(i, 0) })
		add(fmt.Sprintf("typing in block %d", i), func(r *rowsEditor) { r.typed("x") })
	}
	add("the caret leaving the note", func(r *rowsEditor) { r.e.ClearFocus() })
	add("the note as it was", func(r *rowsEditor) { r.e.SetDoc(NewDoc(ParseMarkdown(rowsNote))) })
	table := func(r *rowsEditor) int { return r.first(Table, "") }
	add("a live table cell", func(r *rowsEditor) {
		r.e.tableActive = &tableCellPos{blockID: r.e.Doc.Blocks[table(r)].ID, row: 0, col: 0}
		r.e.changed()
	})
	add("a column dragged", func(r *rowsEditor) {
		r.e.tableResize = &tableResizeState{blockID: r.e.Doc.Blocks[table(r)].ID, col: 1, width: 60}
		r.e.changed()
	})
	add("the column and the cell let go", func(r *rowsEditor) { r.e.tableActive, r.e.tableResize = nil, nil; r.e.changed() })
	add("the caret going to another block", func(r *rowsEditor) { r.e.FocusBlock(2, 0) })
	add("a picture of another size, in place", func(r *rowsEditor) { r.picture.Height = 200; r.e.Refresh() })
	add("a picture that is gone", func(r *rowsEditor) { r.picture = geom.Size{}; r.e.ClearPictures() })
	add("a picture that has loaded", func(r *rowsEditor) { r.picture = geom.NewSize(90, 160); r.e.ForgetPicture("a.png") })
	add("a query that finds more", func(r *rowsEditor) { r.found = 7; r.e.RefreshQueries() })
	add("a board's filter", func(r *rowsEditor) {
		r.e.viewOf(r.e.Doc.Blocks[r.first(Code, "kanban")].ID).hideDone = true
		r.e.Refresh()
	})
	add("a heading under a table of contents", func(r *rowsEditor) {
		r.e.Doc.Blocks = append(r.e.Doc.Blocks, NewBlock(Heading2, "One more"))
		r.e.Refresh()
	})
	add("a heading more in a note that is read-only", func(r *rowsEditor) {
		// The table of contents lists it, though its Markdown stays.
		r.e.Doc.ReadOnly = true
		r.e.Doc.Blocks = append(r.e.Doc.Blocks, NewBlock(Heading2, "Another"))
		r.e.Refresh()
		r.e.Doc.ReadOnly = false
	})
	add("a callout folded", func(r *rowsEditor) {
		b := &r.e.Doc.Blocks[r.first(Callout, "note")]
		b.Checked = !b.Checked
		r.e.Refresh()
	})
	add("matches", func(r *rowsEditor) {
		d := r.e.Doc
		r.e.SetMarks([]Mark{{Block: d.Blocks[2].ID, Start: 2, End: 9}, {Block: d.Blocks[3].ID, Start: 0, End: 2, Current: true}})
		r.e.Refresh()
	})
	add("other matches", func(r *rowsEditor) {
		r.e.SetMarks([]Mark{{Block: r.e.Doc.Blocks[4].ID, Start: 1, End: 4}})
		r.e.Refresh()
	})
	add("no matches", func(r *rowsEditor) { r.e.SetMarks(nil); r.e.Refresh() })
	add("a code block with a long line", func(r *rowsEditor) {
		r.e.Doc.Blocks[r.first(Code, "go")].Text += "\n// " + wrapSentence
		r.e.Refresh()
	})
	wrapped := func(r *rowsEditor, on bool) { r.e.SetCodeWrapped(r.e.Doc.Blocks[r.first(Code, "go")].ID, on) }
	add("a code block wrapped", func(r *rowsEditor) { wrapped(r, true) })
	add("a longer line in a wrapped code block", func(r *rowsEditor) {
		r.e.Doc.Blocks[r.first(Code, "go")].Text += " " + wrapSentence
		r.e.Refresh()
	})
	add("a code block unwrapped", func(r *rowsEditor) { wrapped(r, false) })
	add("a code block wrapped again", func(r *rowsEditor) { wrapped(r, true) })
	add("code line numbers", func(r *rowsEditor) { r.e.LineNumbers = true; r.e.Refresh() })
	add("equation numbers", func(r *rowsEditor) { r.e.EquationNumbers = true; r.e.Refresh() })
	add("a centred column", func(r *rowsEditor) { r.e.Centered = true; r.e.Refresh() })
	add("a narrower editor", func(r *rowsEditor) { r.e.measureAt(420) })
	add("a wider editor", func(r *rowsEditor) { r.e.measureAt(690) })
	add("a larger text", func(r *rowsEditor) { r.ui.Typography.SetBaseSize(19) })
	add("another line height", func(r *rowsEditor) { r.ui.Typography.SetLineHeight(1.8) })
	add("another paragraph spacing", func(r *rowsEditor) { r.ui.Typography.SetParagraphSpacing(17) })
	add("a limit to the width", func(r *rowsEditor) { r.ui.Typography.SetMaxContentWidth(380) })
	add("a larger interface", func(r *rowsEditor) { r.ui.Interface.SetFontSize(r.ui.Interface.FontSize() + 4) })
	add("another theme", func(r *rowsEditor) { r.ui.Theme.SetThemeID(tokens.Dark) })

	panel, second := newSizedPanel(50), newSizedPanel(11)
	var id string
	add("a container", func(r *rowsEditor) { id = r.e.Decorations().AddContainer("test", 2, panel) })
	add("a second container", func(r *rowsEditor) { r.e.Decorations().AddContainer("test", 2, second) })
	add("typing above the containers", func(r *rowsEditor) { r.e.FocusBlock(2, 0); r.typed("typed ") })
	add("typing below the containers", func(r *rowsEditor) { r.e.FocusBlock(4, 0); r.typed("typed ") })
	add("a container that grew", func(r *rowsEditor) { panel.h = 83; r.e.Decorations().Relayout() })
	add("a container that grew while a key was typed", func(r *rowsEditor) { panel.h = 97; r.typed("y") })
	add("a container moved", func(r *rowsEditor) { r.e.Decorations().SetContainerBlock(id, 5) })
	add("a container after a block the note does not have", func(r *rowsEditor) { r.e.Decorations().SetContainerBlock(id, 500) })
	add("the margin column", func(r *rowsEditor) { r.e.Decorations().SetMarginColumnReserved(true) })
	add("the containers taken away", func(r *rowsEditor) { r.e.Decorations().RemoveAll("test") })
	add("typing without the containers", func(r *rowsEditor) { r.typed("z") })

	add("an embedding", func(r *rowsEditor) { r.e.Embed(Embedding{NoGutter: true, Margin: 9, BlockSpacing: 13}) })
	add("an embedding with tight rows", func(r *rowsEditor) {
		r.e.Embed(Embedding{Margin: 4, BlockSpacing: 12, TightRows: true, ListSpacing: 3, LineHeight: 1.1, FitTables: true})
	})
	add("the same embedding with rows that are not tight", func(r *rowsEditor) {
		r.e.Embed(Embedding{Margin: 4, BlockSpacing: 12, ListSpacing: 3, LineHeight: 1.1, FitTables: true})
	})
	add("the same embedding with tight rows again", func(r *rowsEditor) {
		r.e.Embed(Embedding{Margin: 4, BlockSpacing: 12, TightRows: true, ListSpacing: 3, LineHeight: 1.1, FitTables: true})
	})
	add("a list's last item turned into a paragraph, in tight rows", func(r *rowsEditor) {
		d := r.e.Doc
		i := r.first(Bullet, "")
		d.Convert(d.Blocks[i+1].ID, Paragraph)
		r.e.Refresh()
	})
	add("Enter in a list, in tight rows", func(r *rowsEditor) {
		r.e.FocusBlock(r.first(Bullet, ""), 3)
		r.key(unison.KeyReturn, mod.None)
	})
	add("a block between two items, in tight rows", func(r *rowsEditor) {
		r.e.Doc.InsertMarkdownAt(r.first(Bullet, "")+1, "between")
		r.e.Refresh()
	})
	add("a text width", func(r *rowsEditor) { r.e.Embed(Embedding{TextWidth: 300, ScrollTables: true}) })
	add("a code block unwrapped, in a text width", func(r *rowsEditor) { wrapped(r, false) })
	add("a code block wrapped, in a text width", func(r *rowsEditor) { wrapped(r, true) })
	add("a read-only look", func(r *rowsEditor) {
		r.e.Embed(Embedding{ReadOnlyLook: true, HideImageLine: true})
		r.e.Doc.ReadOnly = true
		r.e.Refresh()
	})
	runRowsSteps(t, r, steps)
}

// A diagram is drawn on another goroutine, and its row takes the drawing's
// height when it is done, between one key and the next.
func TestRowsFollowADiagramThatFinishesWhileTyping(t *testing.T) {
	r := openRows(t)
	i := r.first(Code, "mermaid")
	waitRendered(r.s, r.e, i)
	var before float32
	r.s.Do(func() {
		before = r.e.heights[i]
		r.e.FocusBlock(2, 0)
		r.e.Doc.Blocks[i].Text = "flowchart TD\n  a --> b\n  b --> c\n  c --> d\n  d --> e"
		r.typed("typed")
		checkRows(t, r.e, "typing while a diagram is drawn")
	})
	waitRendered(r.s, r.e, i)
	r.s.Do(func() {
		checkRows(t, r.e, "the diagram being done")
		if r.e.heights[i] <= before {
			t.Errorf("a taller diagram left its row %v tall, from %v", r.e.heights[i], before)
		}
	})
}

func TestRowsAfterRandomEditsAreWhereAFullMeasurePutsThem(t *testing.T) {
	r := openRows(t)
	rnd := rand.New(rand.NewPCG(1, 2))
	pieces := []string{"word ", "a run of words long enough that it will wrap the line it is typed into ", "`code`", "**", "# ", "- ", "/", "$x$", "\t"}
	kinds := []Kind{Paragraph, Heading2, Bullet, Numbered, Todo, Quote, Code, Callout}
	keys := []unison.KeyCode{unison.KeyReturn, unison.KeyBackspace, unison.KeyDelete, unison.KeyUp, unison.KeyDown, unison.KeyTab, unison.KeyEscape}
	steps := 400
	if testing.Short() {
		steps = 60
	}
	done := 0
	for n := range steps {
		ok := true
		r.s.Do(func() {
			e, d := r.e, r.e.Doc
			at := rnd.IntN(len(d.Blocks))
			what := ""
			switch k := rnd.IntN(13); k {
			case 0, 1, 2:
				what = "typing"
				r.typed(pieces[rnd.IntN(len(pieces))])
			case 3, 4:
				key := keys[rnd.IntN(len(keys))]
				what = fmt.Sprintf("key %v", key)
				r.key(key, mod.None)
			case 5:
				what = "moving the caret"
				e.FocusBlock(at, rnd.IntN(len(runes(d.Blocks[at].Text))+1))
			case 6:
				what = "a selection"
				to := min(len(d.Blocks)-1, at+rnd.IntN(4))
				d.Anchor, d.Caret, d.Focused = Pos{d.Blocks[at].ID, 0}, Pos{d.Blocks[to].ID, len(runes(d.Blocks[to].Text))}, true
				e.Refresh()
			case 7:
				what = "changing a kind"
				d.Convert(d.Blocks[at].ID, kinds[rnd.IntN(len(kinds))])
				e.Refresh()
			case 8:
				what = "moving a block"
				d.Move([]int64{d.Blocks[at].ID}, 1-2*rnd.IntN(2))
				e.Refresh()
			case 9:
				what = "undo"
				r.key(unison.KeyZ, mod.Control)
			case 10:
				what = "redo"
				r.key(unison.KeyY, mod.Control)
			case 11:
				what = "inserting blocks"
				d.InsertMarkdownAt(at, "inserted\n\n## A heading\n\n- an item")
				e.Refresh()
			case 12:
				what = "the find bar's matches"
				var marks []Mark
				for i := at; i < len(d.Blocks); i += 1 + rnd.IntN(3) {
					marks = append(marks, Mark{Block: d.Blocks[i].ID, Start: rnd.IntN(3), End: 4, Current: i == at})
				}
				e.SetMarks(marks)
				e.Refresh()
			}
			ok = checkRows(t, e, fmt.Sprintf("step %d, %s", n, what))
			if n%3 == 0 {
				ok = checkCounts(t, d, fmt.Sprintf("step %d, %s", n, what)) && ok
			}
			done++
		})
		if !ok {
			break
		}
	}
	if done != steps && !t.Failed() {
		t.Errorf("%d of %d steps ran to their end", done, steps)
	}
}

// A picture that fails as it is loaded stops a measure partway, and the next
// one puts every row right.
func TestAMeasureThatStoppedPartwayIsMadeGood(t *testing.T) {
	r := openRows(t)
	i := r.first(Image, "")
	r.s.Do(func() { r.e.FocusBlock(2, 0) })
	stopped := true
	r.s.Do(func() {
		load := r.e.LoadImage
		r.e.LoadImage = func(string) (unison.Drawable, error) {
			r.e.LoadImage = load
			panic("a picture that fails")
		}
		clear(r.e.pictures)
		r.e.Doc.Blocks[2].Text += " and enough more words in the paragraph that its row is taller than it was before"
		r.e.Refresh()
		stopped = false
	})
	ran := false
	r.s.Do(func() {
		if !stopped || len(r.e.tops) > i {
			t.Errorf("the measure went on past the picture: %v, %d rows", stopped, len(r.e.tops))
		}
		r.e.Refresh()
		ran = checkRows(t, r.e, "a measure that stopped partway")
	})
	if !ran {
		t.Error("the next measure did not put the rows right")
	}
}

// The headings are kept from one key to the next, and a table of contents
// still follows each change made to them.
func TestATableOfContentsFollowsItsHeadings(t *testing.T) {
	s, e := openEditor(t, "```toc\n```\n\n# One\n\ntext\n\n## Two *words*\n\n## Two words\n\n### Three\n")
	expect := func(after, want string) {
		t.Helper()
		ran := false
		s.Do(func() {
			e.Refresh()
			if got := e.Doc.Blocks[0].Text; got != want {
				t.Errorf("after %s the table of contents is\n%s\nwant\n%s", after, got, want)
			}
			ran = true
		})
		if !ran {
			t.Errorf("%s did not run to its end", after)
		}
	}
	expect("opening", "- [One](#one)\n  - [Two words](#two-words)\n  - [Two words](#two-words-1)\n    - [Three](#three)")
	s.Do(func() { e.Doc.Blocks[3].Text = "Second" })
	expect("renaming a heading", "- [One](#one)\n  - [Second](#second)\n  - [Two words](#two-words)\n    - [Three](#three)")
	s.Do(func() { e.Doc.DeleteBlocks([]int64{e.Doc.Blocks[5].ID}) })
	expect("deleting the last heading", "- [One](#one)\n  - [Second](#second)\n  - [Two words](#two-words)")
	s.Do(func() { e.Doc.Convert(e.Doc.Blocks[4].ID, Heading3) })
	expect("changing a heading's level", "- [One](#one)\n  - [Second](#second)\n    - [Two words](#two-words)")
	s.Do(func() { e.Doc.Move([]int64{e.Doc.Blocks[4].ID}, -1) })
	expect("moving a heading", "- [One](#one)\n    - [Two words](#two-words)\n  - [Second](#second)")
	s.Do(func() {
		e.Doc.Undo()
		e.Doc.Undo()
		e.Doc.Undo()
	})
	expect("undo", "- [One](#one)\n  - [Second](#second)\n  - [Two words](#two-words)\n    - [Three](#three)")
	s.Do(func() {
		for i := range e.Doc.Blocks[1:] {
			e.Doc.Blocks[i+1].Kind = Paragraph
		}
	})
	expect("taking every heading away", "")
}

// A typed key works out the height of the row it is typed in and leaves
// what is known of the others, and tells the host as it always did: OnChange
// once and the embedding's Laid once.
func TestAKeyMeasuresItsOwnRow(t *testing.T) {
	s, e := openEditor(t, longProse(20_000))
	s.Do(func() {
		changes, laid := 0, 0
		e.Embed(Embedding{Laid: func() { laid++ }})
		e.OnChange = func() { changes++ }
		e.FocusBlock(1, 0)
		// A height no measure gives, which a row measured again would lose.
		const planted = 12345
		far := len(e.Doc.Blocks) - 3
		e.heights[far] = planted
		changes, laid = 0, 0
		e.RuneTypedCallback('x')
		if changes != 1 || laid != 1 {
			t.Errorf("one key told OnChange %d times and Laid %d times", changes, laid)
		}
		if e.heights[far] != planted {
			t.Error("a key measured a row far from the one it was typed in")
		}
		e.rows.known = false
		e.changed()
		if e.heights[far] == planted {
			t.Error("a measure of the whole note left a row out")
		}
		checkRows(t, e, "a measure of the whole note")
	})
}

// Typing merged into one undo step copies the note into the copy the step
// had. The steps before it, and one taken back and done again, keep their
// own.
func TestMergedTypingKeepsEachUndoStepsOwnNote(t *testing.T) {
	d := NewDoc([]Block{NewBlock(Paragraph, ""), NewBlock(Paragraph, "second")})
	d.SetCaret(d.Blocks[0].ID, 0)
	text := func() string { return d.Blocks[0].Text + "|" + d.Blocks[1].Text }
	expect := func(after, want string) {
		t.Helper()
		if got := text(); got != want {
			t.Errorf("after %s: %q, want %q", after, got, want)
		}
	}
	for _, ch := range "one" {
		d.InsertText(string(ch))
	}
	d.Seal()
	for _, ch := range " two" {
		d.InsertText(string(ch))
	}
	if len(d.history.undo) != 2 {
		t.Fatalf("%d undo steps, want 2", len(d.history.undo))
	}
	d.Undo()
	expect("undo", "one|second")
	d.Redo()
	expect("redo", "one two|second")
	d.InsertText("!")
	expect("typing after redo", "one two!|second")
	d.Undo()
	d.Undo()
	expect("undoing both", "|second")
	d.Redo()
	expect("the first redo", "one|second")
	d.Redo()
	expect("the second redo", "one two!|second")
	if d.Caret.Off != len("one two!") {
		t.Errorf("the caret came back at %d", d.Caret.Off)
	}
}
