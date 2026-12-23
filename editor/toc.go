package editor

// The table of contents: a code fence of language "toc". It is drawn as a
// "Contents" card listing the note's headings, indented by level, each a link
// that scrolls the note to its heading. Its body, which is what the file
// holds, is kept as a Markdown list of links to the headings' anchors,
// rewritten whenever the headings change, so the note reads as a table of
// contents in any other Markdown program too.

import (
	"strings"

	"github.com/kvit-s/kvit-notes/links"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/paintstyle"
)

// isToc reports whether a block is a table of contents.
func isToc(b *Block) bool { return b.Kind == Code && b.Lang == "toc" }

// tocEntry is one heading a table of contents lists.
type tocEntry struct {
	level int
	text  string
	block int
	slug  string
}

// headingLevel is 1 to 4 for the four headings, and 0 for another block.
func headingLevel(k Kind) int {
	switch k {
	case Heading1:
		return 1
	case Heading2:
		return 2
	case Heading3:
		return 3
	case Heading4:
		return 4
	}
	return 0
}

// tocHeading is a heading the entries were worked out from: its block's
// index, kind and Markdown, and its text with the markers taken out.
type tocHeading struct {
	block  int
	kind   Kind
	source string
	text   string
}

// tocKept is the note's headings as last read, what was made of them, and
// whether the Markdown has been made.
type tocKept struct {
	headings []tocHeading
	entries  []tocEntry
	markdown string
	written  bool
}

// tocEntries are the note's headings, with the anchors links reach them by,
// in a list the caller must not change. They are worked out again only when a
// heading has changed, since each key asks for them in a note that has a
// table of contents.
func (e *Editor) tocEntries() []tocEntry {
	c := &e.toc
	n, same := 0, true
	for i := range e.Doc.Blocks {
		b := &e.Doc.Blocks[i]
		if headingLevel(b.Kind) == 0 {
			continue
		}
		if n == len(c.headings) || c.headings[n].block != i || c.headings[n].kind != b.Kind || c.headings[n].source != b.Text {
			same = false
			break
		}
		n++
	}
	if same && n == len(c.headings) {
		return c.entries
	}
	was := c.headings
	*c = tocKept{}
	var hs []links.Heading
	for i := range e.Doc.Blocks {
		b := &e.Doc.Blocks[i]
		level := headingLevel(b.Kind)
		if level == 0 {
			continue
		}
		h := tocHeading{block: i, kind: b.Kind, source: b.Text}
		if k := len(c.headings); k < len(was) && was[k].source == b.Text {
			h.text = was[k].text
		} else {
			h.text = PlainText(b.Text)
		}
		c.headings = append(c.headings, h)
		c.entries = append(c.entries, tocEntry{level: level, text: h.text, block: i})
		hs = append(hs, links.Heading{Block: i, Text: h.text})
	}
	for i, a := range links.Anchors(hs) {
		c.entries[i].slug = a
	}
	return c.entries
}

// tocBody is what a table of contents holds for the note's headings.
func (e *Editor) tocBody() string {
	entries := e.tocEntries()
	if !e.toc.written {
		e.toc.markdown, e.toc.written = tocMarkdown(entries), true
	}
	return e.toc.markdown
}

// tocMarkdown is a table of contents' body: a list of links to the
// headings, indented two spaces a level below the highest.
func tocMarkdown(entries []tocEntry) string {
	if len(entries) == 0 {
		return ""
	}
	top := 4
	for _, en := range entries {
		top = min(top, en.level)
	}
	var lines []string
	escape := strings.NewReplacer("[", `\[`, "]", `\]`)
	for _, en := range entries {
		label := escape.Replace(en.text)
		if label == "" {
			label = "(untitled)"
		}
		lines = append(lines, strings.Repeat("  ", en.level-top)+"- ["+label+"](#"+en.slug+")")
	}
	return strings.Join(lines, "\n")
}

// syncTocs rewrites each table of contents that is out of date, outside the
// undo history, leaving alone one the caret is in.
func (e *Editor) syncTocs() {
	d := e.Doc
	if d.ReadOnly {
		return
	}
	for i := range d.Blocks {
		b := &d.Blocks[i]
		if !isToc(b) || (d.Focused && d.Caret.Block == b.ID) {
			continue
		}
		if md := e.tocBody(); b.Text != md {
			b.Text = md
			d.Dirty = true
		}
	}
}

// The card in design pixels: its inset, padding and corner, the space its
// "Contents" label takes, each entry's height and a level's indent.
const (
	tocInset  = 8
	tocPad    = 8
	tocRadius = 6
	tocLabel  = 18
	tocEntryH = 22
	tocIndent = 16
)

// tocShows reports whether a table of contents is drawn as its card: while
// the caret is elsewhere, and in a read-only document wherever it is.
func (e *Editor) tocShows(i int) bool {
	b := &e.Doc.Blocks[i]
	return isToc(b) && !e.sourceOpens(b)
}

// tocHeight is the card's row height.
func (e *Editor) tocHeight() float32 {
	n := max(1, len(e.tocEntries()))
	return e.px(codeRowTop+2*tocPad+tocLabel+codeRowBottom) + float32(n)*e.px(tocEntryH)
}

// tocCard is the card of the table of contents in row i.
func (e *Editor) tocCard(i int) geom.Rect {
	body := e.contentRect(i)
	return geom.NewRect(body.X+e.px(tocInset), e.tops[i]+e.px(codeRowTop), body.Width-2*e.px(tocInset),
		e.heights[i]-e.px(codeRowTop+codeRowBottom))
}

// tocEntryAt is the entry of the card in row i under a point, or -1.
func (e *Editor) tocEntryAt(i int, where geom.Point) int {
	c := e.tocCard(i)
	if !where.In(c) {
		return -1
	}
	k := int((where.Y - c.Y - e.px(tocPad+tocLabel)) / e.px(tocEntryH))
	if where.Y < c.Y+e.px(tocPad+tocLabel) || k >= len(e.tocEntries()) {
		return -1
	}
	return k
}

func (e *Editor) drawToc(gc *unison.Canvas, i int) {
	t := e.tok()
	c := e.tocCard(i)
	r := e.px(tocRadius)
	ground := t.PanelBackground
	if e.blockSel[e.Doc.Blocks[i].ID] {
		ground = t.BlockSelectionTint
	}
	gc.DrawRoundedRect(c, geom.NewSize(r, r), kvitui.Color(ground).Paint(gc, c, paintstyle.Fill))
	e.stroke(gc, c, r, e.px(1), t.Border)
	x, y := c.X+e.px(tocPad), c.Y+e.px(tocPad)
	e.label("Contents", e.chrome(kvitui.RoleSmall, text.Bold, t.TextMuted)).Draw(gc, x, y)
	y += e.px(tocLabel)
	entries := e.tocEntries()
	if len(entries) == 0 {
		e.label("No headings yet.", e.chrome(kvitui.RoleBody, text.Regular, t.TextFaint)).Draw(gc, x, y)
		return
	}
	top := 4
	for _, en := range entries {
		top = min(top, en.level)
	}
	if from, to, ok := e.drawnLineRange(e.Doc.Blocks[i].ID); ok {
		for k := from; k <= to && k < len(entries); k++ {
			ry := y + float32(k)*e.px(tocEntryH)
			e.fill(gc, geom.NewRect(x, ry, c.Right()-e.px(tocPad)-x, e.px(tocEntryH)), t.SelectionTint)
		}
	}
	for k, en := range entries {
		st := e.chrome(kvitui.RoleStrong, text.Regular, t.Link)
		if e.tocHover == k && e.hover == e.Doc.Blocks[i].ID {
			st.Color, st.Underline = colour(t.Accent), true
		}
		words := en.text
		if words == "" {
			words = "(untitled)"
		}
		ex := x + float32(en.level-top)*e.px(tocIndent)
		l := e.ui.Fonts.Layout([]text.Span{{Text: words, Style: st}}, text.Options{MaxWidth: max(1, c.Right()-e.px(tocPad)-ex), Elide: true})
		l.Draw(gc, ex, y+float32(k)*e.px(tocEntryH))
	}
}

// goToHeading puts the caret at the start of a heading, scrolled into view.
func (e *Editor) goToHeading(block int) {
	if block < 0 || block >= len(e.Doc.Blocks) {
		return
	}
	e.FocusBlock(block, 0)
	r := e.rowRect(block)
	e.ScrollRectIntoView(geom.NewRect(r.X, r.Y, r.Width, max(r.Height, e.px(200))))
}
