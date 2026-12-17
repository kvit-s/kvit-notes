package editor

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// A Document made Editable: the same document as the read-only one, which
// the person edits as a note is edited.

func TestAnEditableDocumentIsEditedAsANoteIs(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{Editable: true}, accessNote, 0)
	e := d.Editor
	changes := 0
	var menu geom.Point
	s.Do(func() {
		e.OnChange = func() { changes++ }
		if !d.Editable() || e.Doc.ReadOnly || !e.showsCaret() || e.seams.noGutter() {
			t.Errorf("editable %v, read-only %v, caret shown %v, no gutter %v", d.Editable(), e.Doc.ReadOnly, e.showsCaret(), e.seams.noGutter())
		}
		menu = e.gutterCellRect(1, partMenu).Center()
	})
	// The gutter's controls are there for the row under the pointer.
	s.Screen.MouseMove(s.Screen.PanelPoint(e, menu), mod.None)
	s.Do(func() {
		if _, part := e.partAt(menu); part != partMenu {
			t.Errorf("the block menu's button did not answer: %v", part)
		}
		if e.PartRect(1, "handle").Empty() {
			t.Error("no drag handle")
		}
		e.FocusBlock(1, 0)
	})
	s.Sync()
	s.Do(func() { changes = 0 })
	s.Screen.Type("Typed. ")
	s.Screen.KeyPress(unison.KeyReturn, mod.None)
	s.Do(func() {
		if got := e.Doc.Blocks[1].Text; got != "Typed. " || e.Doc.Blocks[2].Text != "The quick **brown** fox has *seven* cubs." {
			t.Errorf("after typing and Enter: %s", texts(e.Doc))
		}
		if !e.Doc.Dirty || changes == 0 {
			t.Errorf("dirty %v, OnChange told %d times", e.Doc.Dirty, changes)
		}
		if d.Markdown() != accessNote {
			t.Error("the Markdown set changed")
		}
	})
	for range 8 {
		s.Screen.KeyPress(unison.KeyZ, mod.Control)
	}
	s.Do(func() {
		if got := Serialize(e.Doc.Blocks); got != Serialize(ParseMarkdown(accessNote)) {
			t.Errorf("after undoing it all:\n%s", got)
		}
	})
}

// The blocks of an editable document are those ParseMarkdownSpans gives for
// the same Markdown, in the same order, so a host can pair each with its
// place in the file; an empty file gives one empty paragraph to type in.
func TestAnEditableDocumentsBlocksAreTheFilesBlocks(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{Editable: true}, "", 0)
	s.Do(func() {
		if got := texts(d.Editor.Doc); got != "Paragraph:" {
			t.Errorf("an empty file: %s", got)
		}
		src := spanNote("\n")
		d.SetMarkdown(src)
		blocks, _ := ParseMarkdownSpans(src)
		got := d.Editor.Doc.Blocks
		if len(got) != len(blocks) {
			t.Fatalf("%d blocks, %d with spans", len(got), len(blocks))
		}
		for k := range got {
			b := blocks[k]
			b.ID = got[k].ID
			if b != got[k] {
				t.Errorf("block %d is %+v, with its span %+v", k, got[k], blocks[k])
			}
		}
		if d.Editor.Doc.CanUndo() {
			t.Error("SetMarkdown left edits to undo")
		}
	})
}

// A host that shows a file read-only and then edits it keeps the reader's
// place: the view position of one document is the other's, though the
// gutter makes the editable one's text narrower. The pictures and the
// decorations are there in both.
func TestEditingKeepsTheReadersPlaceAndPictures(t *testing.T) {
	root := t.TempDir()
	writePicture(t, filepath.Join(root, "pictures", "a.png"))
	var md strings.Builder
	for i := range 60 {
		md.WriteString("Paragraph " + strconv.Itoa(i) + " of a long file.\n\n")
		if i == 40 {
			md.WriteString("![a picture](pictures/a.png)\n\n")
		}
	}
	var shown, edited *Document
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		o := DocumentOptions{Scrolls: true, Pictures: PictureFolders{Base: root}}
		shown = NewDocument(ui, o)
		o.Editable = true
		edited = NewDocument(ui, o)
		shown.SetMarkdown(md.String())
		edited.SetMarkdown(md.String())
		return kvitui.Column(ui, kvitui.SizeSpace, holdAt(300, shown), holdAt(300, edited))
	})
	s.Do(func() { shown.Region().ScrollTo(shown.Editor.tops[20] + 7) })
	s.Sync()
	var at ViewPosition
	s.Do(func() {
		at = shown.ViewPosition()
		edited.RestoreViewPosition(at)
	})
	s.Sync()
	s.Do(func() {
		if got := edited.ViewPosition(); at.Block != 20 || got != at {
			t.Errorf("the read-only document is at %+v and the editable one at %+v", at, got)
		}
		for _, d := range []*Document{shown, edited} {
			spots := d.PictureSpots()
			if len(spots) != 1 || spots[0].Block != 41 || spots[0].Path != "pictures/a.png" {
				t.Errorf("editable %v: picture spots %+v", d.Editable(), spots)
			}
			id := d.Decorations().AddSpan("works-annotations", 30, 0, 9, SpanWash, unison.Black)
			if !d.RevealSpan(id, 0) || len(d.SpanRects(id)) != 1 {
				t.Errorf("editable %v: the span is at %v", d.Editable(), d.SpanRects(id))
			}
		}
		if shown.Editor.bodyLeft() >= edited.Editor.bodyLeft() {
			t.Errorf("the editable document's text starts at %v, the read-only one's at %v", edited.Editor.bodyLeft(), shown.Editor.bodyLeft())
		}
	})
}

// SetEditable switches one document between reading and editing in place:
// the reader's place, the blocks with their IDs, the pictures and the
// decorations stay, edits made while editable stay when it is read-only
// again and can be undone once it is editable again, and a table cell being
// typed in keeps what was typed.
func TestSetEditableSwitchesADocumentInPlace(t *testing.T) {
	root := t.TempDir()
	writePicture(t, filepath.Join(root, "pictures", "a.png"))
	var md strings.Builder
	for i := range 60 {
		md.WriteString("Paragraph " + strconv.Itoa(i) + " of a long file.\n\n")
		if i == 40 {
			md.WriteString("![a picture](pictures/a.png)\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n")
		}
	}
	src := md.String()
	var d *Document
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 700}, func(ui *kvitui.UI) unison.Paneler {
		d = NewDocument(ui, DocumentOptions{Scrolls: true, Pictures: PictureFolders{Base: root}})
		d.SetMarkdown(src)
		return holdAt(300, d)
	})
	e := d.Editor
	changes := 0
	var loaded []int64
	var span string
	s.Do(func() {
		e.OnChange = func() { changes++ }
		loaded = blockIDs(e.Doc)
		span = d.Decorations().AddSpan("works-annotations", 30, 0, 9, SpanWash, unison.Black)
		d.Region().ScrollTo(e.tops[20] + 7)
	})
	s.Sync()
	var at ViewPosition
	s.Do(func() {
		at = d.ViewPosition()
		changes = 0
		d.SetEditable(true)
	})
	s.Sync()
	s.Do(func() {
		if got := d.ViewPosition(); at.Block != 20 || got != at {
			t.Errorf("made editable at %+v, the view is at %+v", at, got)
		}
		if !d.Editable() || e.Doc.ReadOnly || !e.showsCaret() || e.seams.noGutter() || e.Placeholder == "" || changes == 0 {
			t.Errorf("editable %v, read-only %v, caret %v, no gutter %v, placeholder %q, OnChange told %d times",
				d.Editable(), e.Doc.ReadOnly, e.showsCaret(), e.seams.noGutter(), e.Placeholder, changes)
		}
		if !slices.Equal(blockIDs(e.Doc), loaded) {
			t.Error("the blocks changed their IDs")
		}
		if spots := d.PictureSpots(); len(spots) != 1 || spots[0].Block != 41 {
			t.Errorf("picture spots %+v", spots)
		}
		if len(d.SpanRects(span)) != 1 {
			t.Errorf("the span is at %v", d.SpanRects(span))
		}
		e.FocusBlock(20, len("Paragraph 20"))
	})
	s.Sync()
	s.Screen.Type(", edited")
	// A table cell made live and typed in, then the document made
	// read-only with the cell still open.
	s.Do(func() { e.activateTableCell(42, 0, 1, false) })
	s.Sync()
	s.Screen.Type("3")
	s.Do(func() {
		if e.tableField == nil {
			t.Fatal("the table cell did not open")
		}
		at = d.ViewPosition()
		d.SetEditable(false)
	})
	s.Sync()
	s.Do(func() {
		if got := d.ViewPosition(); got != at {
			t.Errorf("made read-only at %+v, the view is at %+v", at, got)
		}
		if d.Editable() || !e.Doc.ReadOnly || e.showsCaret() || !e.seams.noGutter() || e.Placeholder != "" || e.Doc.Focused || e.tableField != nil {
			t.Errorf("editable %v, read-only %v, caret %v, no gutter %v, placeholder %q, focused %v, cell open %v",
				d.Editable(), e.Doc.ReadOnly, e.showsCaret(), e.seams.noGutter(), e.Placeholder, e.Doc.Focused, e.tableField != nil)
		}
		if got := e.Doc.Blocks[20].Text; got != "Paragraph 20, edited of a long file." {
			t.Errorf("the edit made while editable: %q", got)
		}
		if got := TableCellValue(e.Doc.Blocks[42].Text, 0, 1); got != "23" {
			t.Errorf("the cell typed in holds %q:\n%s", got, e.Doc.Blocks[42].Text)
		}
		if !e.Doc.Dirty || e.Doc.CanUndo() || !slices.Equal(blockIDs(e.Doc), loaded) {
			t.Errorf("dirty %v, can undo while read-only %v, IDs kept %v", e.Doc.Dirty, e.Doc.CanUndo(), slices.Equal(blockIDs(e.Doc), loaded))
		}
	})
	s.Screen.Type("refused")
	s.Do(func() {
		if strings.Contains(Serialize(e.Doc.Blocks), "refused") {
			t.Error("a read-only document took typing")
		}
		d.SetEditable(true)
		for e.Doc.Undo() {
		}
		if got := Serialize(e.Doc.Blocks); got != Serialize(ParseMarkdown(src)) {
			t.Errorf("undone once editable again:\n%s", got)
		}
	})
}

func TestSetEditableGivesAnEmptyDocumentAParagraph(t *testing.T) {
	s, d := openDocument(t, DocumentOptions{}, "", 0)
	s.Do(func() {
		if len(d.Editor.Doc.Blocks) != 0 {
			t.Fatalf("an empty read-only document: %s", texts(d.Editor.Doc))
		}
		d.SetEditable(true)
		if got := texts(d.Editor.Doc); got != "Paragraph:" {
			t.Errorf("made editable: %s", got)
		}
		d.SetMarkdown("")
		if got := texts(d.Editor.Doc); got != "Paragraph:" {
			t.Errorf("set again while editable: %s", got)
		}
	})
}
