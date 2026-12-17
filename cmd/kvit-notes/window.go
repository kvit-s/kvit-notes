package main

// The note window: a strip of formatting buttons, the editor in a scrolling
// region, and a status line saying what the caret is in and whether the note
// is saved. It shows a note file opened on its own, and the scenarios run in
// it.
//
// A note with a file is saved as a vault's notes are: the time Settings,
// General, Auto-save after names (2 seconds unless changed) after it first
// changes, on Ctrl+S, and before its window closes, whether the window is
// closed or the app quits. When that last save fails, the window stays open
// with the reason in its status line, so nothing typed is lost unseen. A
// note without a file, as in the scenarios, is not saved.
//
// Before each save the window reads the file again. When another program
// has changed it, or moved or deleted it, since the window last read or
// wrote it, nothing is written: a notice over the note says so and offers
// the other version, or keeping this one, which is then saved over it.
// Until then the note stays unsaved, and its window does not close.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kvit-s/kvit-notes/app"
	"github.com/kvit-s/kvit-notes/editor"
	"github.com/kvit-s/kvit-notes/vault"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/align"
	"github.com/richardwilkes/unison/enums/mod"
)

// noteWindow is one window editing one note.
type noteWindow struct {
	ui      *kvitui.UI
	win     *kvitui.Window
	ed      *editor.Editor
	region  *kvitui.Region
	strip   *app.Toolbar
	status  *kvitui.StatusBar
	path    string
	message string // what the last save said
	// page is the file's front matter, kept as it was read and written back
	// on save; nil for a note that had none.
	page *vault.Page
	// saveAt is when the pending save is due; zero for none.
	saveAt time.Time
	// disk is what the file held when the window last read or wrote it.
	disk diskState
	// theirs holds the notice shown while another program's change to the
	// file waits for a choice; notice is that notice, or nil.
	theirs *unison.Panel
	notice *kvitui.Notice
	// noticeExists is whether the file was there when the notice was made.
	noticeExists bool
}

// diskState is what a note's file holds: its bytes, or that there is no
// file.
type diskState struct {
	data   []byte
	exists bool
}

// same reports whether two states are the same file contents.
func (s diskState) same(o diskState) bool {
	return s.exists == o.exists && bytes.Equal(s.data, o.data)
}

// readDisk is what a file holds now. An error other than the file's absence
// is returned.
func readDisk(path string) (diskState, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return diskState{}, nil
	}
	if err != nil {
		return diskState{}, err
	}
	return diskState{data: data, exists: true}, nil
}

// newNoteWindow opens a window editing doc, which is saved to path.
func newNoteWindow(ui *kvitui.UI, doc *editor.Doc, path string) (*noteWindow, error) {
	w, err := kvitui.NewWindow(ui, title(path))
	if err != nil {
		return nil, err
	}
	n := &noteWindow{ui: ui, win: w, path: path}
	n.ed = editor.New(ui, doc)
	n.ed.OnChange = n.edited
	n.ed.SetMathCommands(app.MathCommands(ui))
	n.region = kvitui.NewRegion(ui, n.ed)
	n.region.Padding = kvitui.Px(0)
	n.status = kvitui.NewStatusBar(ui)

	body := unison.NewPanel()
	body.SetLayout(&unison.FlexLayout{Columns: 1, HAlign: align.Fill, VAlign: align.Fill})
	n.strip = app.NewToolbar(ui, n.ed, app.ToolbarHooks{File: n.fileMenu})
	strip := n.strip.Panel
	strip.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	n.region.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, VAlign: align.Fill, HGrab: true, VGrab: true})
	n.theirs = kvitui.Column(ui, kvitui.SizeSpaceSnug)
	n.theirs.SetBorder(kvitui.Insets(ui, kvitui.Px(0), kvitui.Px(24), kvitui.Px(0), kvitui.Px(24)))
	n.theirs.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	body.AddChild(strip)
	body.AddChild(n.theirs)
	body.AddChild(n.region)
	w.SetBody(body)
	w.SetStatusBar(n.status)
	w.SidebarVisible = false
	w.OnKeyDown = func(key unison.KeyCode, mods mod.Modifiers, _ bool) bool {
		if key == unison.KeyS && mods.OSMenuCommandDown() {
			n.save()
			return true
		}
		return false
	}
	app.ClosesToTray(ui, w, n.saveToFile)
	closeOrHide := w.AllowCloseCallback
	w.AllowCloseCallback = func() bool {
		if !n.savedForClose() {
			return false
		}
		return closeOrHide == nil || closeOrHide()
	}
	app.InstallMenuBar(ui, w, n.openSettings, n.menuBarFile, nil)
	app.AcceptDroppedNotes(w, func(p string) { openFileWindow(ui, p) })
	n.update()
	return n, nil
}

// edited follows every change the editor reports: a changed note with a
// file is saved when the auto-save time has passed since its first unsaved
// change.
func (n *noteWindow) edited() {
	if n.path != "" && n.ed.Doc.Dirty && n.saveAt.IsZero() {
		wait := app.SaveInterval(n.ui)
		n.saveAt = time.Now().Add(wait)
		unison.InvokeTaskAfter(n.saveDue, wait)
	}
	n.update()
}

// saveDue saves the note when its pending save has come due.
func (n *noteWindow) saveDue() {
	if n.saveAt.IsZero() || !n.win.IsValid() {
		return
	}
	if wait := time.Until(n.saveAt); wait > 0 {
		unison.InvokeTaskAfter(n.saveDue, wait)
		return
	}
	n.saveToFile()
}

// savedForClose saves the note before its window closes, and reports
// whether the window may close: not while a note with a file has changes
// that could not be saved, in which case the window comes forward with the
// reason in its status line.
func (n *noteWindow) savedForClose() bool {
	n.saveToFile()
	if n.path != "" && n.ed.Doc.Dirty {
		n.win.ToFront()
		return false
	}
	return true
}

func title(path string) string {
	if path == "" {
		return "Kvit Notes"
	}
	return filepath.Base(path) + " — Kvit Notes"
}

// update shows the caret's block and the note's counts.
func (n *noteWindow) update() {
	d := n.ed.Doc
	st := "Saved"
	if d.Dirty {
		st = "Unsaved"
	}
	if n.message != "" {
		st = n.message
	}
	n.status.Activity = st
	var facts []string
	if b := d.CaretBlock(); b != nil && d.Focused {
		i := d.Index(b.ID)
		ln, col := 1, 1
		r := []rune(b.Text)
		for _, c := range r[:min(d.Caret.Off, len(r))] {
			if c == '\n' {
				ln, col = ln+1, 1
			} else {
				col++
			}
		}
		facts = append(facts, fmt.Sprintf("Block %d · Ln %d, Col %d", i+1, ln, col))
	} else if ids := n.ed.SelectedBlocks(); len(ids) > 0 {
		facts = append(facts, fmt.Sprintf("%d blocks selected", len(ids)))
	}
	if n.path != "" {
		facts = append(facts, filepath.Base(n.path))
	} else {
		facts = append(facts, "Not saved to disk")
	}
	words, chars := d.Words()
	facts = append(facts, fmt.Sprintf("%d blocks", len(d.Blocks)), fmt.Sprintf("%d words", words), fmt.Sprintf("%d chars", chars))
	n.status.Facts = facts
	n.strip.Update()
	n.status.MarkForLayoutAndRedraw()
}

// save writes the note to its file, asking for one when it has none.
func (n *noteWindow) save() {
	n.saveAt = time.Time{}
	if n.path == "" {
		n.saveAs()
		return
	}
	if now, err := readDisk(n.path); err == nil && !now.same(n.disk) {
		n.offerTheirs(now)
		n.update()
		return
	}
	d := n.ed.Doc
	text := editor.Serialize(d.Blocks)
	if n.page != nil {
		n.page.Body = text
		text = n.page.Text()
	}
	if err := os.WriteFile(n.path, []byte(text), 0o644); err != nil {
		n.message = "Save failed: " + err.Error()
	} else {
		d.Dirty = false
		n.message = ""
		n.disk = diskState{data: []byte(text), exists: true}
		n.clearTheirs()
	}
	n.update()
}

// offerTheirs writes nothing over a file another program changed, moved or
// deleted since the window last read or wrote it, and shows a notice over
// the note asking what to do: load the other version, or keep this one.
func (n *noteWindow) offerTheirs(now diskState) {
	if now.exists {
		n.message = "Not saved: the file was changed by another program"
	} else {
		n.message = "Not saved: the file was moved or deleted by another program"
	}
	if n.notice != nil && n.noticeExists == now.exists {
		return
	}
	n.theirs.RemoveAllChildren()
	var notice *kvitui.Notice
	if now.exists {
		notice = kvitui.NewNotice(n.ui, "This file was changed by another program.")
		notice.Detail = "Your changes are not saved. Load the other version and lose yours, or close this notice to keep yours, which are then saved over the other version."
		notice.Action = "Load the other version"
		notice.OnAction = n.loadTheirs
		notice.Dismissible = true
		notice.OnDismiss = n.keepMine
	} else {
		notice = kvitui.NewNotice(n.ui, "This file was moved or deleted by another program.")
		notice.Detail = "Your text is here and not saved. Save it again where it was, or use File, Save As to put it somewhere else."
		notice.Action = "Save it again"
		notice.OnAction = n.keepMine
	}
	notice.Tone = kvitui.ToneWarning
	notice.SetLayoutData(&unison.FlexLayoutData{HAlign: align.Fill, HGrab: true})
	n.notice, n.noticeExists = notice, now.exists
	n.theirs.AddChild(notice)
	n.relayout()
}

// keepMine saves the note over whatever its file holds now, or makes the
// file again.
func (n *noteWindow) keepMine() {
	if now, err := readDisk(n.path); err == nil {
		n.disk = now
	}
	n.save()
}

// loadTheirs replaces the note with what its file holds now, dropping the
// window's unsaved changes.
func (n *noteWindow) loadTheirs() {
	doc, page, disk, err := loadFile(n.path)
	if err != nil {
		n.message = "Could not read the other version: " + err.Error()
		n.update()
		return
	}
	n.saveAt = time.Time{}
	n.page, n.disk = page, disk
	n.ed.SetDoc(doc)
	n.clearTheirs()
	n.message = "Loaded the version the other program saved"
	n.update()
}

// clearTheirs takes the notice away.
func (n *noteWindow) clearTheirs() {
	if n.notice == nil {
		return
	}
	n.theirs.RemoveAllChildren()
	n.notice = nil
	n.relayout()
}

// relayout lays the window out again after the notice came or went.
func (n *noteWindow) relayout() {
	n.win.Content().MarkForLayoutRecursively()
	n.win.MarkForRedraw()
}

// saveToFile saves a note that has a file and changes, without asking for
// a file: what auto-save, closing the window and hiding it in the tray do.
func (n *noteWindow) saveToFile() {
	if n.path != "" && n.ed.Doc.Dirty {
		n.save()
	}
}

// saveAs asks for a file and saves the note to it.
func (n *noteWindow) saveAs() {
	d := unison.NewSaveDialog()
	d.SetAllowedExtensions("md")
	name := "Untitled.md"
	if n.path != "" {
		name = filepath.Base(n.path)
	}
	d.SetInitialFileName(name)
	if !d.RunModal() || d.Path() == "" {
		return
	}
	n.path = d.Path()
	if filepath.Ext(n.path) == "" {
		n.path += ".md"
	}
	// The dialog asked before replacing a file there, so what it holds is
	// what this note is saved over.
	n.disk, _ = readDisk(n.path)
	n.win.SetTitle(title(n.path))
	n.save()
}

// fileMenu is the File menu on the toolbar of a window editing one file.
func (n *noteWindow) fileMenu() []kvitui.MenuItem { return n.fileLines(true) }

// menuBarFile is its File menu in the menu bar, where Settings… is in the
// app menu.
func (n *noteWindow) menuBarFile() []kvitui.MenuItem { return n.fileLines(false) }

// fileLines are the File menu's lines, with Settings… or without it.
func (n *noteWindow) fileLines(settings bool) []kvitui.MenuItem {
	lines := []kvitui.MenuItem{
		{Text: "Open File", Asks: true, OnSelect: func() {
			d := unison.NewOpenDialog()
			d.SetAllowedExtensions("md", "markdown", "txt")
			if d.RunModal() && len(d.Paths()) > 0 {
				openFileWindow(n.ui, d.Paths()[0])
			}
		}},
		{Text: "Open Folder", Asks: true, OnSelect: func() {
			d := unison.NewOpenDialog()
			d.SetCanChooseFiles(false)
			d.SetCanChooseDirectories(true)
			if !d.RunModal() || len(d.Paths()) == 0 {
				return
			}
			if w, err := app.OpenVault(n.ui, d.Paths()[0]); err != nil {
				n.message = "Could not open the folder: " + err.Error()
				n.update()
			} else {
				w.Win.ToFront()
			}
		}},
		{Separator: true},
		{Text: "Save", Key: unison.KeyBinding{KeyCode: unison.KeyS, Modifiers: mod.OSMenuCommand()}, OnSelect: n.save},
		{Text: "Save As", Asks: true, OnSelect: n.saveAs},
		{Separator: true},
	}
	if settings {
		lines = append(lines, kvitui.MenuItem{Text: "Settings", Asks: true, OnSelect: n.openSettings})
	}
	return append(lines, kvitui.MenuItem{Text: "Keyboard shortcuts", Asks: true, OnSelect: func() { app.OpenShortcuts(n.ui, n.win) }})
}

// openSettings shows the settings over this window.
func (n *noteWindow) openSettings() { app.OpenSettings(n.ui, n.win, nil) }

// openFileWindow opens a Markdown file on its own in a new window.
func openFileWindow(ui *kvitui.UI, path string) { _, _ = openNoteFile(ui, path) }

// openNoteFile opens a Markdown file on its own in a new window, in front
// with the caret at the start of the note, and returns the window.
func openNoteFile(ui *kvitui.UI, path string) (*noteWindow, error) {
	doc, page, disk, err := loadFile(path)
	if err != nil {
		return nil, err
	}
	n, err := newNoteWindow(ui, doc, path)
	if err != nil {
		return nil, err
	}
	n.page, n.disk = page, disk
	n.win.ToFront()
	n.ed.FocusBlock(0, 0)
	return n, nil
}

// loadFile reads a note file, its front matter apart from its body; a
// file that does not exist yet is an empty note.
func loadFile(path string) (*editor.Doc, *vault.Page, diskState, error) {
	disk, err := readDisk(path)
	if err != nil {
		return nil, nil, disk, err
	}
	if !disk.exists {
		return editor.NewDoc(nil), nil, disk, nil
	}
	p := vault.ParseText(string(disk.data))
	return editor.NewDoc(editor.ParseMarkdown(p.Body)), p, disk, nil
}

// loadDoc reads a note, or returns the sample note for an empty path.
func loadDoc(path string) (*editor.Doc, error) {
	if path == "" {
		return editor.NewDoc(editor.ParseMarkdown(app.WelcomeNote)), nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return editor.NewDoc(nil), nil
	}
	if err != nil {
		return nil, err
	}
	return editor.NewDoc(editor.ParseMarkdown(string(data))), nil
}
