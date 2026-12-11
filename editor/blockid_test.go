package editor

import (
	"slices"
	"testing"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// The promise on Block.ID: a block keeps its ID while it is edited, and a
// block that is made has an ID no other block has. Kvit Works tells the
// blocks a person changed by it.

func blockIDs(d *Doc) []int64 {
	out := make([]int64, len(d.Blocks))
	for i, b := range d.Blocks {
		out[i] = b.ID
	}
	return out
}

// checkIDs fails when two blocks share an ID, or a block made since the
// document was loaded has one of the loaded blocks' IDs. It answers the
// blocks made since.
func checkIDs(t *testing.T, what string, d *Doc, loaded []int64) []int64 {
	t.Helper()
	seen := map[int64]bool{}
	var made []int64
	for _, b := range d.Blocks {
		if seen[b.ID] {
			t.Errorf("%s: two blocks have the ID %d: %s", what, b.ID, texts(d))
		}
		seen[b.ID] = true
		if !slices.Contains(loaded, b.ID) {
			made = append(made, b.ID)
		}
	}
	return made
}

// sameBlocks fails unless the document has exactly these blocks, IDs and
// fields alike.
func sameBlocks(t *testing.T, what string, d *Doc, want []Block) {
	t.Helper()
	if !slices.Equal(d.Blocks, want) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, d.Blocks, want)
	}
}

func TestABlockKeepsItsIDWhileItIsEdited(t *testing.T) {
	d := NewDoc(ParseMarkdown("one two\n\n- an item\n\nthree\nfour\n\n```go\nx := 1\n```\n"))
	loaded := blockIDs(d)
	at := func(i, off int) { d.SetCaret(loaded[i], off) }
	steps := []struct {
		what string
		do   func()
	}{
		{"typing", func() { at(0, 3); d.InsertText("!") }},
		{"Backspace", func() { d.Backspace() }},
		{"Delete", func() { at(0, 0); d.DeleteForward() }},
		{"Ctrl+Backspace", func() { at(0, 6); d.DeleteWordBack() }},
		{"Ctrl+Delete", func() { at(0, 0); d.DeleteWordForward() }},
		{"a selection typed over", func() { at(2, 0); d.Anchor.Off = 2; d.InsertText("Th") }},
		{"bold", func() { at(2, 0); d.Anchor.Off = 5; d.ToggleFormat("**") }},
		{"a colour", func() { at(2, 2); d.Anchor.Off = 7; d.SetColor("red") }},
		{"a typed heading", func() { at(0, 0); d.InsertText("# "); d.ApplyTypedConversion() }},
		{"to a quote", func() { d.Convert(loaded[0], Quote) }},
		{"to a callout", func() { d.Convert(loaded[0], Callout) }},
		{"to a to-do", func() { d.Convert(loaded[0], Todo) }},
		{"checked", func() { d.ToggleTodo(loaded[0]) }},
		{"indented", func() { d.Indent([]int64{loaded[0], loaded[1]}, 1) }},
		{"centred", func() { d.SetAttr([]int64{loaded[2]}, "align", "center") }},
		{"line breaks removed", func() { d.JoinLines([]int64{loaded[2]}) }},
		{"a bullet to numbered", func() { d.Convert(loaded[1], Numbered) }},
		{"code typed", func() { at(3, 6); d.InsertText("0") }},
		{"a code block's language", func() { d.SetCodeLanguage(loaded[3], "python") }},
		{"a new line in code", func() { at(3, 0); d.Enter() }},
	}
	for _, s := range steps {
		before := Serialize(d.Blocks)
		s.do()
		if Serialize(d.Blocks) == before {
			t.Fatalf("%s changed nothing", s.what)
		}
		if got := blockIDs(d); !slices.Equal(got, loaded) {
			t.Fatalf("%s: IDs %v, loaded %v: %s", s.what, got, loaded, texts(d))
		}
		d.Seal()
	}
	// Undo goes back through every step to the blocks as loaded, and redo
	// forward again, with the IDs they had.
	edited := slices.Clone(d.Blocks)
	for d.Undo() {
		if !slices.Equal(blockIDs(d), loaded) {
			t.Fatalf("undone to %s: IDs %v", texts(d), blockIDs(d))
		}
	}
	if got := Serialize(d.Blocks); got != "one two\n\n- an item\n\nthree\nfour\n\n```go\nx := 1\n```\n" || !slices.Equal(blockIDs(d), loaded) {
		t.Errorf("after undoing everything, IDs %v:\n%s", blockIDs(d), got)
	}
	for d.Redo() {
		if !slices.Equal(blockIDs(d), loaded) {
			t.Fatalf("redone to %s: IDs %v", texts(d), blockIDs(d))
		}
	}
	sameBlocks(t, "everything redone", d, edited)
}

func TestSplittingAndJoiningKeepTheFirstBlocksID(t *testing.T) {
	const note = "alpha beta\n\ngamma\n\n- an item\n"
	d := NewDoc(ParseMarkdown(note))
	loaded := blockIDs(d)
	start := slices.Clone(d.Blocks)

	// Enter in the middle: the part before keeps the ID.
	d.SetCaret(loaded[0], 5)
	d.Enter()
	if got := texts(d); got != "Paragraph:alpha | Paragraph: beta | Paragraph:gamma | Bulleted list:an item" {
		t.Fatalf("after a split: %s", got)
	}
	made := checkIDs(t, "a split", d, loaded)
	if d.Blocks[0].ID != loaded[0] || len(made) != 1 || d.Blocks[1].ID != made[0] {
		t.Errorf("a split: IDs %v, loaded %v", blockIDs(d), loaded)
	}
	// At the end: the block keeps its ID and the new one is under it.
	d.SetCaret(loaded[2], len("an item"))
	d.Enter()
	if b := d.Blocks[4]; d.Blocks[3].ID != loaded[2] || b.Kind != Bullet || b.Text != "" || slices.Contains(loaded, b.ID) {
		t.Errorf("Enter at the end of an item: %s, IDs %v", texts(d), blockIDs(d))
	}
	// At the start of a block with text: the new block is the empty one
	// above, and the text keeps its ID.
	d.SetCaret(loaded[1], 0)
	d.Enter()
	if d.Blocks[2].Text != "" || slices.Contains(loaded, d.Blocks[2].ID) || d.Blocks[3].ID != loaded[1] || d.Blocks[3].Text != "gamma" {
		t.Errorf("Enter at the start: %s, IDs %v", texts(d), blockIDs(d))
	}
	checkIDs(t, "three splits", d, loaded)

	// Backspace at the start of " beta" joins it to "alpha", which keeps
	// its ID; Delete at the end of "alpha beta" pulls the empty block in.
	d.SetCaret(d.Blocks[1].ID, 0)
	d.Backspace()
	if got := texts(d); got != "Paragraph:alpha beta | Paragraph: | Paragraph:gamma | Bulleted list:an item | Bulleted list:" || d.Blocks[0].ID != loaded[0] {
		t.Fatalf("after Backspace joined two blocks: %s, IDs %v", got, blockIDs(d))
	}
	d.SetCaret(loaded[0], len("alpha beta"))
	d.DeleteForward()
	if d.Blocks[0].ID != loaded[0] || d.Blocks[1].ID != loaded[1] {
		t.Errorf("after Delete joined two blocks: %s, IDs %v", texts(d), blockIDs(d))
	}
	// A selection across blocks deleted joins the first and the last.
	d.SetCaret(loaded[2], 2)
	d.Anchor = Pos{loaded[0], 5}
	d.DeleteSelection()
	if got := texts(d); got != "Paragraph:alpha item | Bulleted list:" || d.Blocks[0].ID != loaded[0] {
		t.Errorf("after a selection across blocks was deleted: %s, IDs %v", got, blockIDs(d))
	}
	for d.Undo() {
	}
	sameBlocks(t, "everything undone", d, start)
}

func TestBlocksThatAreMadeHaveIDsOfTheirOwn(t *testing.T) {
	d := NewDoc(ParseMarkdown("one\n\ntwo\n\nthree\n"))
	loaded := blockIDs(d)
	made := 0
	expect := func(what string, more int) {
		t.Helper()
		got := checkIDs(t, what, d, loaded)
		if len(got) != made+more {
			t.Errorf("%s: %d blocks made, want %d: %s", what, len(got), made+more, texts(d))
		}
		made = len(got)
	}
	d.Duplicate([]int64{loaded[0], loaded[1]})
	expect("a duplicate of two blocks", 2)
	d.Duplicate([]int64{loaded[0]})
	expect("a second duplicate", 1)
	// The same Markdown pasted twice makes blocks with IDs of their own
	// each time.
	for range 2 {
		d.SetCaret(loaded[2], len("three"))
		d.Paste("\n\n# pasted\n\n- an item", false)
		expect("blocks pasted", 2)
	}
	d.SetCaret(loaded[2], 0)
	d.Paste("line one\nline two", false)
	expect("lines pasted", 1)
	d.InsertMarkdownAt(0, "a\n\nb")
	expect("Markdown inserted", 2)
	d.InsertPlainTextAt(0, "c\nd")
	expect("plain text inserted", 2)
	d.SetCaret(loaded[1], len("two"))
	d.Enter()
	expect("Enter", 1)
	d.LeaveBlock()
	expect("a paragraph after a block", 1)
	d.InsertText("***")
	d.ApplyTypedConversion()
	expect("a divider typed", 1)
	last := d.Blocks[len(d.Blocks)-1].ID
	d.Convert(last, Divider)
	expect("the last block made a divider", 1)
	d.DeleteBlocks(blockIDs(d))
	if len(d.Blocks) != 1 || slices.Contains(loaded, d.Blocks[0].ID) {
		t.Errorf("every block deleted: %s, IDs %v", texts(d), blockIDs(d))
	}
	// Undone, every block comes back with its ID, and none is shared.
	for d.Undo() {
	}
	if !slices.Equal(blockIDs(d), loaded) {
		t.Errorf("everything undone: IDs %v, loaded %v", blockIDs(d), loaded)
	}
	for d.Redo() {
	}
	checkIDs(t, "everything redone", d, loaded)
}

func TestMovingBlocksKeepsTheirIDs(t *testing.T) {
	d := NewDoc(ParseMarkdown("one\n\ntwo\n\nthree\n\nfour\n"))
	start := slices.Clone(d.Blocks)
	loaded := blockIDs(d)
	byID := map[int64]Block{}
	for _, b := range start {
		byID[b.ID] = b
	}
	check := func(what, order string) {
		t.Helper()
		if got := texts(d); got != order {
			t.Errorf("%s: %s", what, got)
		}
		for _, b := range d.Blocks {
			if byID[b.ID] != b {
				t.Errorf("%s: block %d is %+v, loaded as %+v", what, b.ID, b, byID[b.ID])
			}
		}
	}
	d.Move([]int64{loaded[2]}, -1)
	check("moved up", "Paragraph:one | Paragraph:three | Paragraph:two | Paragraph:four")
	d.Move([]int64{loaded[0], loaded[2]}, 1)
	check("two moved down", "Paragraph:two | Paragraph:one | Paragraph:three | Paragraph:four")
	d.MoveBlocksTo([]int{0, 1}, 4)
	check("two moved to the end", "Paragraph:three | Paragraph:four | Paragraph:two | Paragraph:one")
	before := d.Begin()
	d.MoveTo(loaded[0], 0)
	d.Commit("move", before)
	check("one moved to the top", "Paragraph:one | Paragraph:three | Paragraph:four | Paragraph:two")
	for d.Undo() {
	}
	sameBlocks(t, "every move undone", d, start)
}

// The same through the editor: the keys that move, duplicate and type, and
// the drag handle, one block and a selection of two.
func TestBlocksMovedByKeysAndDraggedKeepTheirIDs(t *testing.T) {
	s, e := openEditor(t, "one\n\ntwo\n\nthree\n\nfour\n")
	var loaded []int64
	byID := map[int64]string{}
	s.Do(func() {
		loaded = blockIDs(e.Doc)
		for _, b := range e.Doc.Blocks {
			byID[b.ID] = b.Text
		}
	})
	check := func(what, order string) {
		t.Helper()
		s.Do(func() {
			if got := texts(e.Doc); got != order {
				t.Errorf("%s: %s", what, got)
			}
			for _, b := range e.Doc.Blocks {
				if text, ok := byID[b.ID]; !ok || text != b.Text {
					t.Errorf("%s: block %d holds %q, loaded with %q", what, b.ID, b.Text, text)
				}
			}
			checkIDs(t, what, e.Doc, loaded)
		})
	}
	s.Do(func() { e.FocusBlock(2, 0) })
	s.Sync()
	s.Screen.KeyPress(unison.KeyUp, mod.Option)
	check("Alt+Up", "Paragraph:one | Paragraph:three | Paragraph:two | Paragraph:four")
	s.Screen.KeyPress(unison.KeyDown, mod.Option)
	s.Screen.KeyPress(unison.KeyDown, mod.Option)
	check("Alt+Down twice", "Paragraph:one | Paragraph:two | Paragraph:four | Paragraph:three")

	// A block dragged by its handle past the middle of the row under it, and
	// of the one under that.
	dragHandle := func(row int, below int) {
		var from, to geom.Point
		s.Do(func() {
			r := e.PartRect(row, "handle")
			from = s.Screen.PanelPoint(e, r.Center())
			target := e.RowRect(below)
			to = s.Screen.PanelPoint(e, geom.NewPoint(r.Center().X, target.Y+target.Height*3/4))
		})
		s.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
		for k := 1; k <= 8; k++ {
			s.Screen.MouseMove(from.Add(to.Sub(from).Mul(float32(k)/8)), mod.None)
		}
		s.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
	}
	dragHandle(0, 2)
	check("one dragged down two rows", "Paragraph:two | Paragraph:four | Paragraph:one | Paragraph:three")

	// Two selected blocks dragged to the end.
	var from, to geom.Point
	s.Do(func() {
		r := e.PartRect(0, "handle")
		from = s.Screen.PanelPoint(e, r.Center())
		last := e.RowRect(3)
		to = s.Screen.PanelPoint(e, geom.NewPoint(r.Center().X, last.Y+last.Height+e.px(4)))
		e.SetBlockSelection([]int64{e.Doc.Blocks[0].ID, e.Doc.Blocks[1].ID})
		e.RequestFocus()
	})
	s.Sync()
	s.Screen.MouseDown(from, unison.ButtonLeft, mod.None)
	for k := 1; k <= 6; k++ {
		s.Screen.MouseMove(from.Add(to.Sub(from).Mul(float32(k)/6)), mod.None)
	}
	s.Screen.MouseUp(to, unison.ButtonLeft, mod.None)
	check("two dragged to the end", "Paragraph:one | Paragraph:three | Paragraph:two | Paragraph:four")

	// Typed, split by Enter and duplicated by Ctrl+D through the keys.
	s.Do(func() { e.FocusBlock(1, len("three")) })
	s.Sync()
	s.Screen.Type("!")
	s.Screen.KeyPress(unison.KeyReturn, mod.None)
	s.Screen.Type("new")
	s.Screen.KeyPress(unison.KeyD, mod.Control)
	s.Do(func() {
		if got := texts(e.Doc); got != "Paragraph:one | Paragraph:three! | Paragraph:new | Paragraph:new | Paragraph:two | Paragraph:four" {
			t.Errorf("after typing, Enter and Ctrl+D: %s", got)
		}
		if e.Doc.Blocks[1].ID != loaded[2] {
			t.Errorf("the block typed in has ID %d, loaded as %d", e.Doc.Blocks[1].ID, loaded[2])
		}
		if made := checkIDs(t, "Enter and Ctrl+D", e.Doc, loaded); len(made) != 2 {
			t.Errorf("blocks made: %v", made)
		}
	})
	// Ctrl+Z all the way back: the loaded blocks, in their loaded order.
	for range 12 {
		s.Screen.KeyPress(unison.KeyZ, mod.Control)
	}
	s.Do(func() {
		if got := blockIDs(e.Doc); !slices.Equal(got, loaded) || texts(e.Doc) != "Paragraph:one | Paragraph:two | Paragraph:three | Paragraph:four" {
			t.Errorf("everything undone: %s, IDs %v, loaded %v", texts(e.Doc), got, loaded)
		}
	})
}
