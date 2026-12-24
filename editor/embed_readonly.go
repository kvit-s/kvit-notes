package editor

// A Markdown document drawn by the editor where nothing can change it: a file
// on Kvit Works' stage, a conversation's transcript, the review's merged
// document, an agent's report. It is the editor, so a table is a table, a
// diagram is a drawing and an equation is set, with every edit refused, no
// gutter, no caret and no hover tint. The reader can sweep a selection across
// it and copy it out as Markdown.
//
// It is one of two sizes. By default it is as tall as its document, for a
// pane of the caller's that scrolls it along with other things; a wheel
// turned over it scrolls that pane. With Scrolls it is as tall as the caller
// makes it and scrolls the document itself, and it can say which block the
// reader is at and put them back there.
//
// Made Editable, or switched with SetEditable, the same document is edited
// as a note is: the caret, the gutter with the block menu and the drag
// handles, and every edit, with OnChange told of each. It keeps the sizes,
// the view position, the pictures' folders and the decorations of the
// read-only document, so a host that shows a file read-only and then lets the
// person edit it has the same place and the same pictures in both. The
// document does not save anything: the host reads the blocks from Editor.Doc
// and writes them.

import (
	"time"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// DocumentOptions say how a Document is made.
type DocumentOptions struct {
	// Editable makes a document the person edits as a note is edited: its
	// Doc is not read-only, the caret and the bar beside its block are
	// drawn, and the gutter left of each row holds the block menu's button
	// and the drag handle. The editor's OnChange runs after each change, as
	// for a note, and its Doc's Dirty is set by the first edit. An empty
	// document has one empty paragraph to type in.
	Editable bool
	// Scrolls makes the document scroll itself inside the height the caller
	// gives it, rather than be as tall as its document.
	Scrolls bool
	// Margin is the space between the document's edges and its text, in
	// design pixels. Kvit Works' surfaces use 0, since each is inside a pane
	// with margins of its own.
	Margin float32
	// BlockSpacing is the space between blocks in design pixels; 0 keeps the
	// reader's paragraph spacing.
	BlockSpacing int
	// TightRows makes each row as tall as its text, without the room the
	// note keeps for the gutter's buttons; ListSpacing is then the space
	// between two items of a list, in design pixels (Embedding.TightRows).
	TightRows   bool
	ListSpacing int
	// FitTables, TextWidth and ScrollTables are the embedding's options of
	// the same names: columns sized as a browser sizes them, text kept to a
	// width in design pixels while tables and code blocks use the document's
	// whole width, and a table too wide for its room scrolled sideways.
	FitTables    bool
	TextWidth    float32
	ScrollTables bool
	// Pictures are the folders the document's pictures are looked up in.
	Pictures PictureFolders
	// OpenPicture, when set, is asked to show a picture a press landed on, in
	// place of the editor's own full-size view.
	OpenPicture func(path, alt string)
}

// ViewPosition is where the reader of a document that scrolls itself is:
// the block at the top of the view and how far its top is above the view's
// top. A block is the same block however the rows above it were measured,
// which a distance from the top of the document is not.
type ViewPosition struct {
	Block  int
	Offset float32
}

// Document is a document drawn by the editor, read-only unless it was made
// Editable.
type Document struct {
	unison.Panel
	// Editor draws the document. Its Doc is read-only unless the document is
	// Editable; a host may set its OnChange, FollowLink, CopyRich and the
	// other callbacks a note sets.
	Editor *Editor
	// OnViewMoved runs after the reader scrolls a document that scrolls
	// itself, for a host that remembers where they were.
	OnViewMoved func()

	region   *kvitui.Region
	markdown string
	editable bool
	// placeholder is what an empty paragraph says while the document is
	// editable; a read-only one says nothing.
	placeholder string
	lastY       float32
	pending     *ViewPosition
}

// NewDocument makes an empty document, read-only unless o makes it
// Editable.
func NewDocument(ui *kvitui.UI, o DocumentOptions) *Document {
	d := &Document{editable: o.Editable}
	d.Self = d
	e := New(ui, d.newDoc(""))
	d.placeholder = e.Placeholder
	if !o.Editable {
		e.Placeholder = ""
	}
	e.Accessibility.Name = "Document"
	e.LoadImage = o.Pictures.Loader()
	e.Embed(Embedding{NoGutter: !o.Editable, Margin: o.Margin, BlockSpacing: o.BlockSpacing, TightRows: o.TightRows,
		ListSpacing: o.ListSpacing, ReadOnlyLook: !o.Editable, CopyFragments: true, OpenPicture: o.OpenPicture,
		FitTables: o.FitTables, TextWidth: o.TextWidth, ScrollTables: o.ScrollTables})
	d.Editor = e
	if o.Scrolls {
		d.region = kvitui.NewRegion(ui, e)
		d.region.Padding = kvitui.Px(0)
		d.AddChild(d.region)
	} else {
		d.AddChild(e)
	}
	d.SetLayout(documentLayout{d})
	d.DrawCallback = d.watch
	return d
}

// newDoc is the Doc the document holds for md: a read-only one, or a note's
// for an editable document. Its blocks are those ParseMarkdown and
// ParseMarkdownSpans give for md, in the same order, but for the empty
// paragraph an editable document is given when md has no blocks.
func (d *Document) newDoc(md string) *Doc {
	if d.editable {
		return NewDoc(ParseMarkdown(md))
	}
	return &Doc{Blocks: ParseMarkdown(md), Now: time.Now, ReadOnly: true}
}

// SetMarkdown replaces the document, dropping any selection and, in an
// editable document, the edits to undo.
func (d *Document) SetMarkdown(md string) {
	d.markdown = md
	d.Editor.SetDoc(d.newDoc(md))
}

// Markdown is the document as it was last set. What the person has made of
// an editable document since is its Editor's Doc.
func (d *Document) Markdown() string { return d.markdown }

// Editable reports whether the person can edit the document.
func (d *Document) Editable() bool { return d.editable }

// SetEditable lets the person edit the document, or makes it read-only
// again, in place. The blocks stay, with any edits made to them and their
// IDs, and so do the reader's place in a document that scrolls itself, the
// pictures and the decorations; the rows are laid out again in the width
// the gutter leaves. An editable document with no blocks is given an empty
// paragraph to type in.
//
// Either way a drag, a menu or a live table cell the person was in ends, the
// cell keeping what was typed in it. Made editable, the document keeps a
// selection the reader made; made read-only, it takes the caret and the
// selection away. Its edits can be undone once it is editable again, and
// Doc.Dirty is left as it was, for the host to clear when it has saved.
func (d *Document) SetEditable(on bool) {
	if on == d.editable {
		return
	}
	at := d.ViewPosition()
	d.editable = on
	e := d.Editor
	e.commitTableField()
	e.endGestures()
	e.hideMenu()
	doc := e.Doc
	if on {
		doc.ReadOnly = false
		if len(doc.Blocks) == 0 {
			doc.Blocks = []Block{NewBlock(Paragraph, "")}
		}
		e.Placeholder = d.placeholder
	} else {
		doc.ReadOnly = true
		doc.Focused = false
		doc.Anchor = doc.Caret
		d.placeholder = e.Placeholder
		e.Placeholder = ""
	}
	emb, _ := e.Embedded()
	emb.NoGutter, emb.ReadOnlyLook = !on, !on
	e.Embed(emb)
	e.changed()
	d.RestoreViewPosition(at)
}

// Scrolls reports whether the document scrolls itself.
func (d *Document) Scrolls() bool { return d.region != nil }

// Region is the region a document that scrolls itself scrolls in, nil for
// one as tall as its document.
func (d *Document) Region() *kvitui.Region { return d.region }

// BlockCount is how many blocks the document has.
func (d *Document) BlockCount() int { return len(d.Editor.Doc.Blocks) }

// BlockMarkdown is one block written as Markdown, "" for an index the
// document does not hold.
func (d *Document) BlockMarkdown(i int) string {
	blocks := d.Editor.Doc.Blocks
	if i < 0 || i >= len(blocks) {
		return ""
	}
	return BlockMarkdown(blocks[i], ListNumber(blocks, i))
}

// Decorations is the document's own decorations: washes over the words a
// comment is on, marks beside blocks.
func (d *Document) Decorations() *Decorations { return d.Editor.Decorations() }

// The selection. The reader makes it by sweeping the pointer, by double or
// triple clicking, or by Ctrl+A, which selects a block's text and then every
// block. In a table, the same gestures inside one cell select that cell's
// characters, as offsets in the table block's Markdown; a sweep on into
// another cell selects a rectangle of cells instead, which is not a text
// selection and which the Editor's HasTableSelection and TableSelection
// report.

// HasSelection reports whether anything is selected.
func (d *Document) HasSelection() bool { return d.Editor.HasSelection() }

// SelectedRange is the selection as block indexes and Markdown offsets,
// NoRange when nothing is selected.
func (d *Document) SelectedRange() TextRange { return d.Editor.SelectionRange() }

// SelectedMarkdown is the selection as Markdown that stands on its own
// (Doc.RangeMarkdown), "" when nothing is selected.
func (d *Document) SelectedMarkdown() string { return d.Editor.SelectionMarkdown() }

// SelectAll selects the whole document as text, and reports false when
// there is nothing to select.
func (d *Document) SelectAll() bool {
	e := d.Editor
	blocks := e.Doc.Blocks
	if len(blocks) == 0 {
		return false
	}
	e.clearBlockSel()
	last := blocks[len(blocks)-1]
	e.Doc.Anchor = Pos{blocks[0].ID, 0}
	e.Doc.Caret = Pos{last.ID, len(runes(last.Text))}
	e.Doc.Focused = true
	e.changed()
	return d.HasSelection()
}

// ClearSelection drops the selection.
func (d *Document) ClearSelection() { d.Editor.ClearSelection() }

// CopiedText is what CopySelection puts on the clipboard, and whether that
// is Markdown: across blocks the selection as SelectedMarkdown gives it, and
// inside one block the characters drawn, in plain text, as Doc.CopiedText
// describes. "" when nothing is selected.
func (d *Document) CopiedText() (text string, markdown bool) { return d.Editor.CopiedText() }

// CopySelection puts the selection on the clipboard as CopiedText gives it:
// Markdown with HTML beside it when the editor's CopyRich is set, or plain
// text alone. It reports false when nothing was selected.
func (d *Document) CopySelection() bool {
	text, markdown := d.CopiedText()
	if text == "" {
		return false
	}
	d.Editor.copyText(text, markdown)
	return true
}

// Geometry, in the document's own coordinates: what a host laying bands,
// marks, torn edges or buttons over the document places them by. Every row
// is measured, so a block scrolled out of view still has its place.

// BlockRect is where block i is drawn, with the containers after it; empty
// for an index the document does not hold.
func (d *Document) BlockRect(i int) geom.Rect {
	r := d.Editor.BlockRect(i)
	if r.Empty() {
		return r
	}
	return d.fromEditor(r)
}

// CharRect is where a caret before Markdown offset off of block i would be
// drawn: beside the character, one line tall.
func (d *Document) CharRect(i, off int) geom.Rect {
	r := d.Editor.CharRect(i, off)
	if r.Height == 0 {
		return r
	}
	return d.fromEditor(r)
}

// SpanRects is where a span of the document's decorations is painted, one
// rectangle for each line it crosses.
func (d *Document) SpanRects(id string) []geom.Rect {
	var out []geom.Rect
	for _, r := range d.Decorations().SpanRects(id) {
		out = append(out, d.fromEditor(r))
	}
	return out
}

// PictureSpots are the document's pictures and where they are drawn, for a
// host that lays a button over each.
func (d *Document) PictureSpots() []PictureSpot {
	spots := d.Editor.PictureSpots()
	for k := range spots {
		spots[k].Rect = d.fromEditor(spots[k].Rect)
	}
	return spots
}

// fromEditor turns a rectangle in the editor's coordinates into the
// document's.
func (d *Document) fromEditor(r geom.Rect) geom.Rect {
	for p := d.Editor.AsPanel(); p != nil && p != d.AsPanel(); p = p.Parent() {
		r.Point = r.Point.Add(p.FrameRect().Point)
	}
	return r
}

// Where the reader is, in a document that scrolls itself.

// ViewPosition is the block at the top of the view and how far into it the
// view starts; Block is -1 for a document that does not scroll itself or
// has no blocks.
func (d *Document) ViewPosition() ViewPosition {
	if d.region == nil {
		return ViewPosition{Block: -1}
	}
	_, y := d.region.Position()
	b, off := d.Editor.BlockAtY(y)
	return ViewPosition{Block: b, Offset: off}
}

// RestoreViewPosition puts the view back where ViewPosition found it. The
// offset is kept within the block's height, in case the block is shorter
// than it was. It does nothing for a document that does not scroll itself
// or a block it does not hold.
func (d *Document) RestoreViewPosition(p ViewPosition) {
	if d.region == nil || p.Block < 0 || p.Block >= d.BlockCount() {
		return
	}
	d.pending = &p
	d.applyView(p)
}

func (d *Document) applyView(p ViewPosition) {
	if d.region == nil || p.Block < 0 || p.Block >= d.BlockCount() {
		return
	}
	d.ValidateLayout()
	e := d.Editor
	y := e.BlockTop(p.Block) + min(max(0, p.Offset), e.heights[p.Block])
	d.region.ScrollTo(y)
	_, d.lastY = d.region.Position()
}

// RevealSpan brings a span of the document's decorations into view, margin
// pixels below the top of the view, and reports false for a document that
// does not scroll itself or a span it does not have.
func (d *Document) RevealSpan(id string, margin float32) bool {
	deco := d.Decorations()
	s := find(deco.spans, id)
	if d.region == nil || s == nil {
		return false
	}
	top := d.Editor.BlockTop(s.block)
	if rects := deco.SpanRects(id); len(rects) > 0 {
		top = rects[0].Y
	}
	d.ValidateLayout()
	d.region.ScrollTo(top - margin)
	return true
}

// watch applies a view position restored before the document had a size,
// and tells the host when the reader has scrolled.
func (d *Document) watch(*unison.Canvas, geom.Rect) {
	if d.region == nil {
		return
	}
	if p := d.pending; p != nil {
		// Once more, now that the document has the size it is drawn at.
		d.pending = nil
		unison.InvokeTask(func() { d.applyView(*p) })
	}
	if _, y := d.region.Position(); y != d.lastY {
		d.lastY = y
		if d.OnViewMoved != nil {
			unison.InvokeTask(d.OnViewMoved)
		}
	}
}

// documentLayout gives the editor, or the region holding it, the whole
// document. A document that scrolls itself asks for no height of its own:
// its host gives it one.
//
// Nor does a document ask for any width of its own, so whatever holds it has
// to give it one. The editor, asked for its size with no width given, answers
// with the width it was last measured at. unison's flex layout asks that
// first, and asks again at the width it has to give only when that is another
// width. If it is the same one, it keeps the first answer's height, in which
// wrapping words beside the document are one line tall, and the document is
// cut off at the bottom. (kvit-ui's Column always asks at the width it gives.)
// A fixed width, as Compact answers, would have every block laid out at that
// width and then again at the real one on each layout.
type documentLayout struct{ d *Document }

func (l documentLayout) LayoutSizes(_ *unison.Panel, hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	child := l.d.Children()[0]
	_, pref, _ := child.Sizes(hint)
	if hint.Width <= 0 {
		pref.Width = 0
	}
	if l.d.region != nil {
		return geom.Size{}, geom.NewSize(pref.Width, 0), geom.NewSize(unison.DefaultMaxSize, unison.DefaultMaxSize)
	}
	return geom.NewSize(0, pref.Height), pref, geom.NewSize(unison.DefaultMaxSize, pref.Height)
}

func (l documentLayout) PerformLayout(target *unison.Panel) {
	target.Children()[0].SetFrameRect(target.ContentRect(false))
}
