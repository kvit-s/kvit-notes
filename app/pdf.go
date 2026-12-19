package app

// PDF export: the note drawn onto A4 pages by the editor itself, in the light
// theme whatever the window's, through unison's PDF writer. The text keeps
// its fonts and stays selectable in the PDF, except in a font the writer
// draws as shapes: one file holding every weight (a variable font), or one
// with PostScript outlines.

import (
	"errors"
	"runtime"
	"slices"
	"strings"

	"github.com/kvit-s/kvit-notes/editor"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/richardwilkes/canvas/pdf"
	"github.com/richardwilkes/canvas/stream"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// A4 in points, and the margin round the text.
const (
	pdfPageW  = 595
	pdfPageH  = 842
	pdfMargin = 56
)

// pdfPages draws an editor's pages.
type pdfPages struct {
	ed    *editor.Editor
	pages []editor.Page
}

func (p *pdfPages) HasPage(n int) bool  { return n >= 1 && n <= len(p.pages) }
func (p *pdfPages) PageSize() geom.Size { return geom.NewSize(pdfPageW, pdfPageH) }
func (p *pdfPages) DrawPage(gc *unison.Canvas, n int) error {
	gc.Save()
	gc.Translate(geom.NewPoint(pdfMargin, pdfMargin))
	p.ed.DrawPage(gc, p.pages[n-1])
	gc.Restore()
	return nil
}

// pdfCodeFont is the font code has in a PDF: the one chosen in the settings,
// or the system's own. Windows' own is Cascadia Mono, a variable font, whose
// text nobody could search or copy in the PDF, so Consolas, which every
// Windows has, takes its place there.
func pdfCodeFont(chosen string) string {
	if runtime.GOOS == "windows" && (chosen == "" || strings.EqualFold(chosen, text.Monospace)) {
		return "Consolas, Cascadia Mono"
	}
	return chosen
}

// writePDF writes blocks to a PDF file at path. The pages' interface is
// detached, so making it and giving it the window's type leave the
// windows' theme in unison alone, and it draws with the window's fonts
// rather than reading the PC's again.
func (w *Window) writePDF(blocks []editor.Block, title, path string) error {
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true, Detached: true, Fonts: w.ui.Fonts})
	if err != nil {
		return err
	}
	ui.Typography.SetBaseSize(w.ui.Typography.BaseSize())
	ui.Typography.SetFontFamily(w.ui.Typography.FontFamily())
	ui.Typography.SetMonoFamily(pdfCodeFont(w.ui.Typography.MonoFamily()))
	doc := editor.NewDoc(slices.Clone(blocks))
	doc.ReadOnly = true
	ed := editor.New(ui, doc)
	ed.Placeholder = ""
	ed.EquationNumbers = w.Editor.EquationNumbers
	if w.open != nil {
		ed.LoadImage = w.imageLoader(w.open.Path)
	}
	ed.RunQuery = w.runQuery
	// The pages read for their cards on screen, so a printed card shows
	// what the reader saw. Nothing is fetched for the PDF.
	for address, p := range w.Editor.Previews() {
		ed.SetPreview(address, p)
	}
	pages := ed.Paginate(pdfPageW-2*pdfMargin, pdfPageH-2*pdfMargin)
	s, ok := stream.NewFileWStream(path)
	if !ok {
		return errors.New("the file cannot be written")
	}
	defer s.Close()
	// DefaultMetadata compresses the file's streams; a bare Metadata leaves
	// every one of them uncompressed, about twice the size.
	md := pdf.DefaultMetadata()
	md.Title, md.Creator = title, "Kvit Notes"
	return unison.CreatePDF(s, md, &pdfPages{ed, pages})
}
