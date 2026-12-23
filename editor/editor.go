// Package editor is Kvit's block editor as a unison widget: a Markdown note
// shown as a column of blocks (paragraphs, headings, list items, to-dos,
// quotes, code, dividers), edited in place with the inline formatting drawn
// and its Markdown markers shown only around the caret.
//
// The note is a flat list of blocks (Doc), each holding its Markdown source.
// The caret and the selection are positions in that source. The Editor panel
// lays every block out with kvit-ui's text package, draws the rows in view,
// turns keys and pointer input into operations on the Doc, and describes
// each block to screen readers as an editable text.
package editor

import (
	"github.com/kvit-s/kvit-notes/highlight"
	"github.com/kvit-s/kvit-notes/query"
	"math"
	"sync/atomic"
	"time"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// RemotePolicy gates remote pictures and pages: nothing remote loads until
// its origin is approved. The app implements it over its egress policy.
type RemotePolicy interface {
	IsAllowed(url string) bool
	Allow(url string)
	CanRequest(url string) bool
	Refusal(url string) string
	Origin(url string) string
}

// Editor is the block editor. Put it in a kvitui.Region to scroll it; it
// takes the width it is given and is as tall as its note.
type Editor struct {
	unison.Panel
	ui *kvitui.UI
	// Doc is the note being edited.
	Doc *Doc
	// OnChange runs after anything a status line would show has changed:
	// the note, the caret, the selection or the block selection.
	OnChange func()
	// Placeholder is shown in an empty paragraph.
	Placeholder string
	// PickImage, when set, is asked for a picture for a new image block:
	// the application shows a file dialog and writes the block's line.
	PickImage func(block int64)
	// LoadImage loads the picture an image block names, by the path as
	// written; nil draws every picture as a card naming it.
	LoadImage func(path string) (unison.Drawable, error)
	// RunQuery, when set, answers a query block's spec, and OpenNote opens a
	// note one of its rows names.
	RunQuery   func(body string) query.Answer
	OpenNote   func(path string)
	queryCache map[int64]*queryLayout
	queryFresh map[int64]bool // which query blocks were worked out since the last change
	queryHover int
	// boardViews are each task board's folded columns and filter, and
	// boards its layout.
	boardViews map[int64]*boardView
	boards     map[int64]cachedBoard
	cardDrag   *cardDrag     // a card pressed on a board, until let go
	colDrag    *colDragState // a column header pressed for dragging, until let go
	// boardHover is the card under the pointer, for its add-tag and due
	// affordances, or the column whose header is under it, for its buttons,
	// with boardHoverIdx -1; both -1 when none. The layout shows them there
	// only. boardHeadDrawn is whether the header's buttons have been drawn
	// since the pointer came to it.
	boardHoverID   int64
	boardHoverCol  int
	boardHoverIdx  int
	boardHeadDrawn bool
	// boardScroll is each wide board's scroll offset by block id.
	// boardScrolling is whether a step of a board scrolling under a drag is
	// due, and boardField closes the field open over a board, keeping what
	// was typed (boardscroll.go).
	boardScroll    map[int64]float32
	boardScrolling bool
	boardField     func()
	tagEdit        *tagEditState // a card's chip row taking a label
	duePick        *duePickState // a card's date picker, open or nil
	// marks are the find bar's matches by block, drawn behind the text.
	marks map[int64]blockMarks
	// markList are the matches as SetMarks was last given them.
	markList []Mark
	// marksSet counts the calls of SetMarks, marksKey numbers what blocks have
	// as their matches, and marksMoved are the blocks whose matches have moved
	// with their text since the last call (marksIn).
	marksSet   int
	marksKey   int
	marksMoved map[int64]bool
	// Printing lays the note out for pages: no gutter, no side margins, and
	// none of the controls a reader presses on screen.
	Printing bool
	// pageHeads are the pages Paginate gave that start inside a table's grid
	// or a task board's columns, whose header row or names DrawPage draws
	// again at the page's top; headsWidth is the width they were laid out at.
	pageHeads  map[Page]pageHead
	headsWidth float32
	// LineNumbers numbers the lines of code blocks (View, Code line numbers).
	LineNumbers bool
	// FormatBar shows the formatting bar over a text selection.
	FormatBar bool
	// CompleteLink, when set, is what typing after "[[" offers: the notes,
	// or after a "#", a note's headings, for what is typed.
	CompleteLink func(query string) []Completion
	wiki         *wikiMenu
	math         mathEntry // what the math typing aids remember (mathassist.go)
	// CopyRich, when set, puts Markdown on the clipboard with its HTML, and
	// PasteRich reads HTML off the clipboard as Markdown, reporting false
	// when there is none worth reading.
	CopyRich  func(markdown string)
	PasteRich func() (string, bool)
	// PasteImage, when set, saves a clipboard picture into the vault and
	// reports the stored path. Nil keeps image data from being pasted,
	// leaving the text path to run instead.
	PasteImage func() (string, bool)
	// SaveDroppedImage, when set, copies an image file dropped from another
	// application into the vault's picture folder and reports the stored
	// path. Nil keeps the file path as written.
	SaveDroppedImage func(sourcePath string) (stored string, ok bool)
	// BlocksHTML, when set, writes blocks as HTML for the block menu's
	// Copy as, HTML.
	BlocksHTML func(blocks []Block, indexes []int) string
	// FollowLink, when set, follows a link a press landed on.
	FollowLink func(LinkRef)
	// OnLink, when set, opens the link dialog, as Ctrl+K does.
	OnLink func()
	// OnEditEmbed, when set, edits an embed block's address, as the block
	// menu's Edit URL… does.
	OnEditEmbed func(id int64, current string)
	// OnExport, when set, exports blocks, as the block menu's Export does.
	OnExport     func(ids []int64)
	closeShown   func()        // closes the menu showMenu opened last
	formatBar    func()        // hides the formatting bar while it is shown
	formatBarRow *unison.Panel // the bar's buttons
	// LoadPreview, when set, is asked to read a web page for its embed card,
	// and answers through SetPreview; OpenURL opens an address.
	LoadPreview func(address string)
	OpenURL     func(address string)
	previews    map[string]*Preview
	// RemotePolicy, when set, gates remote pictures and pages: nothing remote
	// loads until its origin is approved (opening a note is not consent).
	// Nil draws every remote picture as not loaded.
	RemotePolicy RemotePolicy
	// Centered keeps the text to a column in the middle, as focus mode does,
	// when the reader has set no width of their own.
	Centered bool
	// Typewriter, when set to the region the editor scrolls in, keeps the
	// caret's line in the middle of the view and fades the other blocks
	// (typewriter mode).
	Typewriter *kvitui.Region
	// tableActive is the one live cell: the grid cell being edited in
	// place, or nil. Row -1 is the header row, 0.. the data rows.
	tableActive *tableCellPos
	tableSweep  *tableSweep
	// cellPick is a press selecting a cell's characters in a read-only
	// table, until it is let go (tabletext.go).
	cellPick *cellPick
	// tableHold keeps a table showing its grid while its caret is in it.
	// The grid is for the pointer: keyboard entry (FocusBlock) shows the
	// Markdown source instead and clears the hold.
	tableHold      map[int64]bool
	tableSort      map[int64]tableSortState
	tableResize    *tableResizeState
	tableField     *kvitui.Field
	hideTableField func()
	picker         *tablePicker
	pictures       map[string]picture
	// play is the moving picture playing, or being decoded to play, nil for
	// none; playAsks counts the times one was asked to play or stop, so one
	// decoded for an earlier ask is dropped, and is read off the interface's
	// thread by a decode waiting its turn (movingplay.go). pointerRoot is
	// where the pointer last moved over the editor, in the window, and
	// gifMark the "GIF" chip drawn on a moving picture while it is still.
	play        *moving
	playAsks    atomic.Int64
	pointerRoot geom.Point
	gifMark     *kvitui.Chip
	grids       map[int64]cachedGrid
	// codeScroll is each code block's horizontal scroll offset by block id:
	// long lines do not wrap unless the person wraps them, so the text scrolls
	// under its panel past the viewport. codeDrag is a press on a code
	// scrollbar, until let go.
	codeScroll map[int64]float32
	codeDrag   *codeDragState
	// codeWrap are the code blocks whose long lines are wrapped, by block id.
	// OnCodeWrap, when set, is told when the person presses a block's Wrap or
	// Unwrap, after the editor is laid out again; SetCodeWrapped does not run
	// it (codewrap.go).
	codeWrap   map[int64]*wrappedCode
	OnCodeWrap func(id int64, wrapped bool)
	// DiagramMath, when set, typesets the $$…$$ labels of Mermaid diagrams
	// (diagram.go); without it they are drawn as their source.
	DiagramMath DiagramMath
	// EquationNumbers numbers the display equations at their right (View,
	// Equation numbers).
	EquationNumbers bool
	// SaveDiagramPNG, when set, is given a diagram's PNG by its PNG
	// control; without it a file dialog asks where to write it.
	SaveDiagramPNG func(png []byte)
	// OnStatus, when set, shows a short message about what was just done,
	// such as where a diagram was saved.
	OnStatus func(message string)
	diagrams map[int64]*diagramView // each Mermaid block's drawing and zoom
	diagPan  *diagramPan            // a press on a diagram, until let go

	layouts    map[int64]cachedLayout
	tops       []float32    // the top of each block's row, in the editor's coordinates
	heights    []float32    // the height of each block's row
	rows       measuredRows // what the tops and heights were worked out from (rows.go)
	laidWidth  float32      // the width the rows were measured at
	generation int          // bumped when the theme or typography changes

	goalX   float32 // the x Up and Down keep to
	hasGoal bool

	blockSel    map[int64]bool // the blocks selected as whole blocks
	blockAnchor int64          // where Shift extends a block selection from
	selectAllN  int            // Ctrl+A presses in a row
	gapArmed    int            // the armed seam above block gapArmed, count is below last, -1 off
	gapHover    int            // the seam under the pointer, -1 for none
	dropIndex   int            // the row an external drag would insert before, -1 for none
	drawn       *drawnSel      // a drawn block's own selection, nil for none
	drawnDrag   *drawnAnchor   // a drawn selection being made by dragging
	light       *lightbox      // a picture opened full-size, nil for none

	menu  *slashMenu
	drag  *dragState
	msel  *mouseSel
	hover int64      // the block under the pointer, 0 for none
	part  gutterPart // the gutter control under the pointer
	// tocHover is the table of contents entry under the pointer, -1 for
	// none.
	tocHover int
	toc      tocKept  // the headings, for tables of contents (toc.go)
	recent   []string // the / menu's recently used entries, newest first
	// copied is the copy control that says "Copied", just after it put
	// text on the clipboard, or nothing; copiedGen counts the copies, so the
	// timer of a copy made again since does nothing (copyFrom).
	copied    partKey
	copiedGen int

	blinkOff  bool      // the caret is in the off half of its blink
	blinkFrom time.Time // when the caret last moved, which restarts the blink
	blinking  bool      // the blink's task is running
	// now is the clock the blink is timed by, time.Now unless a test sets
	// its own (blinkClock).
	now func() time.Time

	seams *seams // an embedding and decorations (seams.go), nil for a note
}

type cachedLayout struct {
	key    layoutKey
	layout *blockLayout
}

// syntax is what the layout has of the block's syntax colours, nil for none.
func (c cachedLayout) syntax() *highlight.Block {
	if c.layout == nil {
		return nil
	}
	return c.layout.syntax
}

// New returns an editor showing doc.
func New(ui *kvitui.UI, doc *Doc) *Editor {
	e := &Editor{ui: ui, Doc: doc, Placeholder: "Type something…", layouts: map[int64]cachedLayout{},
		blockSel: map[int64]bool{}, pictures: map[string]picture{}, grids: map[int64]cachedGrid{}, tableHold: map[int64]bool{}, tocHover: -1, queryHover: -1,
		codeScroll: map[int64]float32{}, codeWrap: map[int64]*wrappedCode{}, boardScroll: map[int64]float32{}, gapArmed: -1, gapHover: -1, dropIndex: -1, boardHoverCol: -1, boardHoverIdx: -1}
	e.Self = e
	// Ctrl+E is inline code here. kvit-ui sends that key to a window's
	// search field unless the control with the keyboard keeps it.
	kvitui.KeepsFindKey(e, kvitui.Keys(unison.KeyE, kvitui.ModPrimary))
	e.SetFocusable(true)
	e.SetSizer(e.sizes)
	e.DrawCallback = e.draw
	e.KeyDownCallback = e.keyDown
	e.installEditCommands()
	e.RuneTypedCallback = e.runeTyped
	e.MouseDownCallback = e.mouseDown
	e.MouseDragCallback = e.mouseDrag
	e.MouseUpCallback = e.mouseUp
	e.MouseEnterCallback = e.mouseMove
	e.MouseMoveCallback = e.mouseMove
	e.MouseExitCallback = e.mouseExit
	e.MouseWheelCallback = e.wheel
	e.UpdateCursorCallback = e.cursor
	e.GainedFocusCallback = func() { e.touched(); e.MarkForRedraw(); e.syncFormatBar() }
	e.LostFocusCallback = func() { e.MarkForRedraw(); e.syncFormatBar() }
	e.FrameChangeCallback = func() {
		if w := e.ContentRect(false).Width; w > 0 {
			e.measureAt(w)
		}
	}
	e.Accessibility.Name = "Note"
	e.useMath()
	e.enableExternalDrops()
	e.followUIChanges(ui)
	return e
}

// SetDoc replaces the note being edited.
func (e *Editor) SetDoc(doc *Doc) {
	e.endGestures()
	e.Doc = doc
	e.StillPicture()
	e.rows = measuredRows{}
	clear(e.layouts)
	clear(e.pictures)
	clear(e.grids)
	clear(e.diagrams)
	clear(e.codeScroll)
	clear(e.codeWrap)
	clear(e.boardScroll)
	e.changed()
}

// endGestures ends whatever the pointer and the keyboard were in the middle
// of and closes the editor's own popups: a live table cell's field, without
// writing what was typed in it (commitTableField writes it), a drag or a
// sweep, the block selection, the / menu, the table size picker, a card's
// tag and date fields, and a picture opened full-size.
func (e *Editor) endGestures() {
	if e.hideTableField != nil {
		hide := e.hideTableField
		e.hideTableField = nil
		e.tableField = nil
		hide()
	}
	e.tableActive = nil
	e.tableSweep = nil
	e.cellPick = nil
	e.tableResize = nil
	clear(e.tableHold)
	e.closeTablePicker()
	clear(e.blockSel)
	e.codeDrag = nil
	e.closeMenu()
	e.drag, e.msel = nil, nil
	e.gapArmed, e.gapHover = -1, -1
	e.dropIndex = -1
	e.drawn, e.drawnDrag = nil, nil
	e.light = nil
	e.cardDrag, e.colDrag = nil, nil
	e.boardHoverID, e.boardHoverCol, e.boardHoverIdx = 0, -1, -1
	e.closeTagEdit()
	e.closeDuePicker()
}

// UI is the interface the editor draws with.
func (e *Editor) UI() *kvitui.UI { return e.ui }

// FocusBlock puts the caret in block i at a source offset and gives the
// editor the keyboard focus. Focusing a table shows its Markdown: the grid
// is for the pointer, which makes a cell live.
func (e *Editor) FocusBlock(i, off int) {
	e.dismissGap()
	e.clearBlockSel()
	if e.hideTableField != nil {
		hide := e.hideTableField
		e.hideTableField = nil
		e.tableField = nil
		hide()
	}
	e.tableActive = nil
	e.tableSweep = nil
	delete(e.tableHold, e.Doc.Blocks[i].ID)
	e.Doc.SetCaret(e.Doc.Blocks[i].ID, off)
	e.RequestFocus()
	e.touched()
	e.changed()
}

// Refresh redraws the editor after its Doc was changed from outside, and
// brings the caret into view.
func (e *Editor) Refresh() {
	e.touched()
	e.changed()
}

// ClearFocus takes the caret out of every block, as a press outside the
// note does.
func (e *Editor) ClearFocus() {
	e.Doc.Focused = false
	e.Doc.Anchor = e.Doc.Caret
	e.clearBlockSel()
	e.changed()
}

// SelectedBlocks are the ids of the blocks selected as whole blocks, in
// document order.
func (e *Editor) SelectedBlocks() []int64 {
	var ids []int64
	for _, b := range e.Doc.Blocks {
		if e.blockSel[b.ID] {
			ids = append(ids, b.ID)
		}
	}
	return ids
}

// SetBlockSelection selects whole blocks by id, as a handle click does, for
// callers (such as the find bar's tests) that do not go through the pointer.
func (e *Editor) SetBlockSelection(ids []int64) {
	e.dismissGap()
	clear(e.blockSel)
	for _, id := range ids {
		if e.Doc.Block(id) != nil {
			e.blockSel[id] = true
		}
	}
	e.selectAllN = 0
	e.changed()
}

func (e *Editor) clearBlockSel() {
	clear(e.blockSel)
	e.selectAllN = 0
}

// changed brings the rows up to date after the note, the caret or the
// selection changed (measure, in rows.go), asks for a new layout when the
// note's height changed, and redraws.
func (e *Editor) changed() {
	e.syncTocs()
	clear(e.queryFresh)
	before := e.total()
	e.measure()
	if e.total() != before {
		for p := e.AsPanel(); p != nil; p = p.Parent() {
			p.NeedsLayout = true
		}
	}
	e.MarkForRedraw()
	if e.menu != nil {
		e.menu.relayout()
	}
	e.syncFormatBar()
	e.syncWikiMenu()
	e.syncMath()
	if e.OnChange != nil {
		e.OnChange()
	}
}

// touched restarts the caret's blink and brings the caret into view.
func (e *Editor) touched() {
	e.blinkFrom = e.blinkClock()
	e.blinkOff = false
	e.startBlink()
	e.revealCaret()
}

// Geometry. Everything is in the editor's own coordinates.

// width is the width the rows were measured at: the editor's own width
// once it has one.
func (e *Editor) width() float32 {
	if e.laidWidth > 0 {
		return e.laidWidth
	}
	if w := e.ContentRect(false).Width; w > 0 {
		return w
	}
	return e.px(defaultWidth)
}

// defaultWidth is the width an editor is measured at before it is given one.
const defaultWidth = 800

// bodyLeft and bodyRight are the left and right edges of a row's body: the
// part after the gutter and the focus bar, which is tinted on hover. Under an
// embedding's TextWidth, bodyRight is the text's right edge, and a wide table
// or code panel reaches past it (wideblocks.go).
func (e *Editor) bodyLeft() float32 {
	if e.Printing {
		return 0
	}
	if e.seams.noGutter() {
		return e.side() + e.px(focusBar)
	}
	return e.side() + e.px(gutterWidth+focusBar)
}

func (e *Editor) bodyRight() float32 { return e.pageWidth() - e.side() }

// focusColumn is the width focus mode keeps the text to when the reader has
// set no limit of their own.
const focusColumn = 760

// side is the space left and right of the rows: the page margin, and, when
// the reader limits the width of the text (Settings, Typography) or focus
// mode is on, half of the width left over, which centres the column.
func (e *Editor) side() float32 {
	if e.Printing {
		return 0
	}
	s := e.margin()
	limit := float32(e.ui.Typography.MaxContentWidth())
	if limit <= 0 && e.Centered {
		limit = focusColumn
	}
	if limit <= 0 {
		return s
	}
	return s + max(0, float32(math.Floor(float64(e.pageWidth()-2*s-e.px(limit))/2)))
}

// gap is the space between rows: the reader's block spacing.
func (e *Editor) gap() float32 {
	if g, ok := e.embeddedGap(); ok {
		return g
	}
	return e.px(float32(e.ui.Typography.ParagraphSpacing()))
}

// gapAfter is the space between row i and the row after it: gap, or an
// embedding's space between two items of a list.
func (e *Editor) gapAfter(i int) float32 {
	if g, ok := e.embeddedListGap(i); ok {
		return g
	}
	return e.gap()
}

// textLeft is how far a block's text starts from the body's left edge.
func (e *Editor) textLeft(b *Block) float32 {
	return e.quoteInset(b) + e.textLeftInside(b)
}

// textLeftInside is textLeft without the inset of a quote's block.
func (e *Editor) textLeftInside(b *Block) float32 {
	if x, ok := e.mathTextLeft(b); ok {
		return x
	}
	switch {
	case b.Kind.IsList():
		return e.markerLeft(b) + e.px(markerWidth(b.Kind))
	case b.Kind == Quote:
		return e.markerLeft(b) + e.px(quoteMarker)
	case b.Kind.isSource():
		return e.px(codeInset+codePadSide+codeTextInset) + e.lineNumberWidth(b)
	case b.Kind == Callout:
		return e.px(codeInset + calloutText)
	}
	return e.itemTextLeft(b) + e.dropCapWidth(b)
}

// itemTextLeft is where a paragraph's text starts: under the text of the list
// item it belongs to, or as far in as a paragraph outside a list.
func (e *Editor) itemTextLeft(b *Block) float32 {
	if b.Kind == Paragraph && b.Indent > 0 {
		bs := e.Doc.Blocks
		if i := e.Doc.Index(b.ID); i >= 0 {
			if j := itemOf(bs, i); j >= 0 {
				return e.markerLeft(&bs[j]) + e.px(markerWidth(bs[j].Kind))
			}
		}
	}
	return e.px(contentLeft)
}

// markerLeft is where a list item's marker, or a quote's bar, starts from
// the body's left edge: a little left of a paragraph's text, and one step
// further in for each level of a list.
func (e *Editor) markerLeft(b *Block) float32 {
	switch {
	case b.Kind.IsList():
		return e.px(contentLeft-listShift) + float32(b.Indent)*e.px(indentStep)
	case b.Kind == Quote:
		return e.px(contentLeft - quoteShift)
	}
	return 0
}

// How far a list's markers and a quote's bar sit left of a paragraph's text.
const (
	listShift  = 8
	quoteShift = 10
)

func markerWidth(k Kind) float32 {
	switch k {
	case Bullet:
		return bulletMarker
	case Numbered:
		return numberMarker
	case Todo:
		return todoMarker
	case Quote:
		return quoteMarker
	}
	return 0
}

// textWidth is the width a block's text wraps at.
func (e *Editor) textWidth(b *Block) float32 {
	right := e.px(contentRight)
	switch b.Kind {
	case Code, Raw, Table, Math:
		right += e.px(codePadSide)
	case Callout:
		right += e.px(calloutBottom)
	}
	return max(e.bodyRight()-e.bodyLeft()-e.textLeft(b)-right, e.px(40))
}

// textTop is how far a block's text starts below its row's top.
func (e *Editor) textTop(b *Block) float32 {
	if y, ok := e.mathTextTop(b); ok {
		return y
	}
	if b.Kind.isSource() {
		header, _ := e.codeStrips()
		return e.px(codeRowTop + header + codeTextPad)
	}
	if b.Kind == Callout {
		return e.px(codeRowTop + calloutHeader)
	}
	top, _ := e.rowPad()
	return top
}

// textOrigin is the top-left corner of block i's text: shifted left by a
// code block's horizontal scroll, so the caret, hit tests and drawing all
// follow it.
func (e *Editor) textOrigin(i int) geom.Point {
	b := &e.Doc.Blocks[i]
	return geom.NewPoint(e.bodyLeft()+e.textLeft(b)-e.codeScrollDX(i), e.tops[i]+e.textTop(b))
}

// rowRect is block i's whole row, the gutter included: as far right as the
// text reaches, or as its own table or code panel does past that.
func (e *Editor) rowRect(i int) geom.Rect {
	return geom.NewRect(e.side(), e.tops[i], e.rowRight(i)-e.side(), e.heights[i])
}

// bodyRect is block i's row after the gutter and the focus bar, reaching
// past the text's right edge as far as a wide table or code panel does.
func (e *Editor) bodyRect(i int) geom.Rect {
	return geom.NewRect(e.bodyLeft(), e.tops[i], e.rowRight(i)-e.bodyLeft(), e.heights[i])
}

// contentRect is block i's row as its content is placed in it: bodyRect, or
// inside a quote without the room its bar takes.
func (e *Editor) contentRect(i int) geom.Rect {
	r := e.bodyRect(i)
	in := e.quoteInset(&e.Doc.Blocks[i])
	r.X += in
	r.Width -= in
	return r
}

// layout is block i's text laid out for the current caret and selection,
// from the cache when nothing it depends on has changed.
func (e *Editor) layout(i int) *blockLayout {
	d := e.Doc
	b := &d.Blocks[i]
	key := layoutKey{text: b.Text, attrs: b.Attrs, lang: b.Lang, kind: b.Kind, checked: b.Checked, quoted: b.Quoted != 0, width: e.textWidth(b), caret: -1,
		generation: e.generation, marks: e.marksIn(b).key, noWrap: e.codeNoWrap(b)}
	if e.wrapsCode(b) {
		// A wrapped code block fills its panel, which can be wider than the
		// text column.
		key.width = e.wideCodeViewport(i)
	}
	// The markers around a caret are there to be edited. A document drawn
	// read-only keeps them hidden: the first press of a sweep would otherwise
	// show them and move the words along the line under the pointer.
	// A block without inline spans has none to show, so its layout stands
	// wherever the caret goes in it.
	if d.Focused && d.Caret.Block == b.ID && b.Kind.HasInline() && !e.seams.readOnlyLook() {
		key.caret = min(d.Caret.Off, len([]rune(b.Text)))
	}
	if from, to, ok := d.SelectionIn(i); ok {
		key.selA, key.selB = from, to
		if d.CrossBlock() {
			// Across blocks the caret's block reveals nothing for the
			// selection, only for the caret.
			key.caret = -1
		}
	}
	if c, ok := e.layouts[b.ID]; ok && c.key == key {
		return c.layout
	}
	caret := key.caret
	l := e.layOut(b, key.width, key.noWrap, caret, key.selA, key.selB)
	e.layouts[b.ID] = cachedLayout{key, l}
	return l
}

// rowHeight is the height of block i's row.
func (e *Editor) rowHeight(i int) float32 {
	b := &e.Doc.Blocks[i]
	if b.Kind == Divider {
		return e.px(dividerRow)
	}
	if g, ok := e.tableShowsGrid(i); ok {
		h := e.px(codeRowTop+codeRowBottom) + g.height + e.tableBarRoom(i)
		if e.tableCellIn(e.Doc.Blocks[i].ID) {
			h += e.px(20 + tableAddH + tableAddGap)
		}
		return h
	}
	if e.tocShows(i) {
		return e.tocHeight()
	}
	if e.boardShows(i) {
		return e.boardHeight(i)
	}
	if e.queryShows(i) {
		return e.px(codeRowTop+codeRowBottom) + e.queryResult(i).height
	}
	if h, ok := e.diagramHeight(i); ok {
		return h
	}
	if h, ok := e.mathHeight(i); ok {
		return h
	}
	if b.Kind.isSource() {
		return e.px(codeRowTop+codeRowBottom) + e.codePanelHeight(i)
	}
	if b.Kind == Callout {
		h := e.px(codeRowTop + calloutHeader + codeRowBottom)
		if e.calloutOpen(b) {
			h += e.layout(i).height() + e.px(calloutBottom)
		}
		return h
	}
	top, bottom := e.rowPad()
	if _, ok, shows := e.pictureBlock(i); ok {
		h := top + bottom + e.pictureHeight(i, shows)
		if shows {
			h += e.layout(i).height()
		}
		return h
	}
	return top + bottom + e.layout(i).height()
}

// total is the height of every row, with the space above the first.
func (e *Editor) total() float32 {
	if len(e.tops) == 0 {
		return 0
	}
	n := len(e.tops) - 1
	return e.tops[n] + e.heights[n] + e.decorationSpace(n)
}

// tail is the space below the last block, a third of the window, so the
// last lines of a note can be read in the middle of the screen, and a press
// there puts the caret at the end.
func (e *Editor) tail() float32 {
	if t, ok := e.embeddedTail(); ok {
		return t
	}
	h := float32(600)
	if w := e.Window(); w != nil {
		h = w.ContentRect().Height
	}
	return max(h/3, e.px(40))
}

func (e *Editor) sizes(hint geom.Size) (minSize, prefSize, maxSize geom.Size) {
	w := hint.Width
	if w <= 0 {
		w = e.fullWidth()
	}
	e.measureAt(w)
	h := e.total() + e.tail()
	return geom.NewSize(e.px(minWidth), h), geom.NewSize(w, h), geom.NewSize(unison.DefaultMaxSize, h)
}

// minWidth is the narrowest the editor lays out at.
const minWidth = 200

// measureAt measures the rows at a width, unless they already were.
func (e *Editor) measureAt(w float32) {
	w -= e.marginColumn()
	if w != e.laidWidth || len(e.tops) != len(e.Doc.Blocks) {
		e.laidWidth = w
		e.measure()
	}
}

// blockAt is the index of the row whose vertical extent holds y, the
// nearest row when y is between rows or past either end, or -1 for an
// empty note.
func (e *Editor) blockAt(y float32) int {
	best, bestD := -1, float32(1e9)
	for i := range e.tops {
		top, bottom := e.tops[i], e.tops[i]+e.heights[i]
		var dist float32
		switch {
		case y < top:
			dist = top - y
		case y > bottom:
			dist = y - bottom
		}
		if dist < bestD {
			best, bestD = i, dist
		}
		if top > y {
			break
		}
	}
	return best
}

// visibleRows is the range of rows that intersect r.
func (e *Editor) visibleRows(r geom.Rect) (first, last int) {
	first, last = len(e.tops), -1
	for i := range e.tops {
		bottom := e.tops[i] + e.heights[i]
		if bs := e.Doc.Blocks; i+1 < min(len(e.tops), len(bs)) && sameQuote(&bs[i], &bs[i+1]) {
			// The quote's bar goes on to the next row.
			bottom = e.tops[i+1]
		}
		if bottom < r.Y {
			continue
		}
		if e.tops[i] > r.Bottom() {
			break
		}
		first = min(first, i)
		last = i
	}
	return first, last
}

// caretRect is the caret's rectangle, when a block holds it.
func (e *Editor) caretRect() (geom.Rect, bool) {
	d := e.Doc
	i := d.Index(d.Caret.Block)
	if !d.Focused || i < 0 || i >= len(e.tops) {
		return geom.Rect{}, false
	}
	if r, ok := e.cellCaretRect(i, d.Caret.Off); ok {
		// A caret in a cell's text of a table drawn as its grid.
		r.Width = e.px(caretWidth)
		return r, true
	}
	if e.staysDrawn(i) {
		// At the block's top, or at its bottom for the end of its source.
		h := e.natural(e.blockStyle(&d.Blocks[i])).height
		y := e.tops[i]
		if d.Caret.Off > 0 {
			y += e.heights[i] - h
		}
		return geom.NewRect(e.rowLeft(i), y, e.px(caretWidth), h), true
	}
	l := e.layout(i)
	dr := l.drawn(d.Caret.Off)
	x, top, h := l.text.CaretAt(dr)
	// As tall as the text, not the line: the font's own line height, set on
	// the line's baseline. A line is the pitch tall, or more where a formula
	// has grown it (mathinline.go), and what the line height adds is all
	// under the text, where a caret as tall as the line would hang into it.
	n := e.natural(l.style)
	bottom := top + h
	top = max(top, l.text.LineBaseline(l.lineOf(dr))-n.ascent)
	h = min(n.height, bottom-top)
	o := e.textOrigin(i)
	return geom.NewRect(o.X+x, o.Y+top, e.px(caretWidth), h), true
}

// revealCaret scrolls the caret into view, with a little room around it: a
// code block first scrolls horizontally so a caret on a long line shows,
// then the region scrolls vertically as before. A block that stays drawn is in
// view when the pointer puts the caret in it, and its ends may not be.
func (e *Editor) revealCaret() {
	if i := e.Doc.Index(e.Doc.Caret.Block); i >= 0 {
		if e.msel != nil && e.staysDrawn(i) {
			return
		}
		e.ensureCodeCaretVisible(i)
	}
	r, ok := e.caretRect()
	if !ok {
		return
	}
	if e.Typewriter != nil {
		e.Typewriter.ScrollTo(r.Y + r.Height/2 - e.Typewriter.ViewHeight()/2)
		return
	}
	room := e.px(8)
	e.ScrollRectIntoView(geom.NewRect(r.X, r.Y-room, r.Width, r.Height+2*room))
}

// blinkPeriod is how long the caret stays on, and then off.
const blinkPeriod = 530 * time.Millisecond

// blinkFor is how long the caret blinks after it last moved or text was
// typed. It then stays on and nothing is redrawn for it until the next
// touched, since each blink redraws the whole window. Ten seconds is GTK's
// gtk-cursor-blink-timeout.
const blinkFor = 10 * time.Second

// blinkClock is the time on the clock the blink is timed by.
func (e *Editor) blinkClock() time.Time {
	if e.now != nil {
		return e.now()
	}
	return time.Now()
}

// startBlink makes the caret blink while the editor has the keyboard, for
// blinkFor after touched. It stays on with motion reduced, which is also how
// tests and screenshots see it.
func (e *Editor) startBlink() {
	if e.blinking || e.ui.Theme.MotionScale() == 0 {
		return
	}
	e.blinking = true
	var tick func()
	tick = func() {
		if !e.Focused() || !e.Doc.Focused || e.Window() == nil || e.ui.Theme.MotionScale() == 0 {
			e.blinking, e.blinkOff = false, false
			e.MarkForRedraw()
			return
		}
		since := e.blinkClock().Sub(e.blinkFrom)
		if since >= blinkFor {
			// The caret stays on, and the task ends until touched starts it.
			e.blinking = false
			if e.blinkOff {
				e.blinkOff = false
				e.MarkForRedraw()
			}
			return
		}
		off := int(since/blinkPeriod)%2 == 1
		if off != e.blinkOff {
			e.blinkOff = off
			e.MarkForRedraw()
		}
		unison.InvokeTaskAfter(tick, blinkPeriod/4)
	}
	unison.InvokeTaskAfter(tick, blinkPeriod/4)
}
