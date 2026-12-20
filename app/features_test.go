package app

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/kvit-s/kvit-notes/editor"
	"github.com/kvit-s/kvit-notes/export"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/tokens"
	"github.com/richardwilkes/canvas/font"
	"github.com/richardwilkes/canvas/fontmgr"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/toolbox/v2/uti"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/drag"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/paintstyle"
	"github.com/richardwilkes/unison/enums/thememode"
)

// File, New from template makes a note named after the template, with its
// text filled in and its tags.
func TestANoteFromATemplate(t *testing.T) {
	s := openVault(t, demo)
	s.press("File")
	s.press("New from template")
	s.press("Meeting Notes")
	if s.openTitle() != "Meeting Notes" {
		t.Fatalf("the new note should be open, open is %q", s.openTitle())
	}
	got := s.file("Meeting Notes.md")
	today := time.Now().Format("2006-01-02")
	if !strings.HasPrefix(got, "---\ntags: [meeting]\n---\n# Meeting Notes\n\n**Date:** "+today+"  \n**Time:** ") {
		t.Errorf("the note from the template: %q", got)
	}
	if !s.exists(".kvit/templates/Daily Journal.md") {
		t.Errorf("the built-in templates should be written when a vault with none opens")
	}
	// A second note from the same template takes the next free name.
	s.press("File")
	s.press("New from template")
	s.press("Meeting Notes")
	if s.openTitle() != "Meeting Notes 2" {
		t.Errorf("the second note is %q", s.openTitle())
	}
}

const outlined = "# Plan\n\nIntro\n\n## Goals\n\nText\n\n### Detail\n\n## Risks\n\nMore\n"

// The outline lists the headings, follows the caret and goes to a heading.
func TestTheOutline(t *testing.T) {
	s := openVault(t, notes{"Plan.md": outlined})
	s.press("View")
	s.press("Outline")
	var rows []string
	s.do(func() { rows = s.w.outline.Rows() })
	if !slices.Equal(rows, []string{"Plan", "  Goals", "    Detail", "  Risks"}) {
		t.Fatalf("outline rows: %q", rows)
	}
	s.do(func() { s.w.Editor.FocusBlock(3, 0) }) // "Text", under Goals
	var current int
	s.do(func() { current = s.w.outline.Current() })
	if current != 1 {
		t.Errorf("the current section should be Goals, is row %d", current)
	}
	s.do(func() { s.w.outline.Go(3) })
	var caret int
	s.do(func() { caret = s.w.Editor.Doc.Index(s.w.Editor.Doc.Caret.Block) })
	if caret != 5 {
		t.Errorf("going to Risks should put the caret in block 5, it is in %d", caret)
	}
	s.shot("features_01_outline.png")
	// Only level 2 and 1 headings, from the H… menu.
	s.do(func() {
		s.w.outline.Levels = 0b0011
		s.w.outline.Refresh()
		rows = s.w.outline.Rows()
	})
	if !slices.Equal(rows, []string{"Plan", "  Goals", "  Risks"}) {
		t.Errorf("levels 1 and 2: %q", rows)
	}
	// The setting is kept.
	s.do(func() { s.w.showPane("view.outline", false) })
	if s.w.prefs.bool("view.outline", true) {
		t.Errorf("hiding the outline should be remembered")
	}
}

// The outline keeps the headings from one key to the next, and still follows
// each change made to them.
func TestTheOutlineFollowsItsHeadings(t *testing.T) {
	s := openVault(t, notes{"Plan.md": "# Plan\n\nIntro\n\n## Two *words*\n\n## Two words\n\n### Last\n"})
	s.do(func() { s.w.showPane("view.outline", true) })
	for _, step := range []struct {
		name string
		do   func(d *editor.Doc)
		want []string
	}{
		{"opening the note", func(*editor.Doc) {}, []string{"Plan", "  Two words", "  Two words", "    Last"}},
		{"typing in a heading", func(d *editor.Doc) { d.Blocks[2].Text += " **and more**" }, []string{"Plan", "  Two words and more", "  Two words", "    Last"}},
		{"typing in a paragraph", func(d *editor.Doc) { d.Blocks[1].Text += " text" }, []string{"Plan", "  Two words and more", "  Two words", "    Last"}},
		{"putting a heading in", func(d *editor.Doc) {
			d.Blocks = slices.Insert(d.Blocks, 1, editor.NewBlock(editor.Heading2, "`New`"))
		}, []string{"Plan", "  New", "  Two words and more", "  Two words", "    Last"}},
		{"moving a heading", func(d *editor.Doc) { d.Blocks[3], d.Blocks[5] = d.Blocks[5], d.Blocks[3] }, []string{"Plan", "  New", "    Last", "  Two words", "  Two words and more"}},
		{"taking a heading out", func(d *editor.Doc) { d.Blocks = slices.Delete(d.Blocks, 1, 2) }, []string{"Plan", "  Last", "  Two words", "  Two words and more"}},
		{"changing a level", func(d *editor.Doc) { d.Blocks[2].Kind = editor.Heading1 }, []string{"Plan", "Last", "  Two words", "  Two words and more"}},
		{"emptying a heading", func(d *editor.Doc) { d.Blocks[2].Text = "" }, []string{"Plan", "", "  Two words", "  Two words and more"}},
	} {
		var rows []string
		s.do(func() {
			step.do(s.w.Editor.Doc)
			s.w.edited()
			rows = s.w.outline.Rows()
		})
		if !slices.Equal(rows, step.want) {
			t.Errorf("after %s the outline is %q, want %q", step.name, rows, step.want)
		}
	}
}

// Focus mode leaves the editor alone, and Escape ends it.
func TestFocusMode(t *testing.T) {
	s := openVault(t, demo)
	s.screen.KeyPress(unison.KeyF11, mod.None)
	var toolbar, list bool
	s.do(func() { toolbar, list = s.w.toolbar.Window() != nil, s.w.list.Window() != nil })
	if !s.w.FocusMode() || toolbar || list {
		t.Fatalf("focus mode: on %v, toolbar shown %v, list shown %v", s.w.FocusMode(), toolbar, list)
	}
	s.shot("features_02_focus_mode.png")
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	s.do(func() { toolbar, list = s.w.toolbar.Window() != nil, s.w.list.Window() != nil })
	if s.w.FocusMode() || !toolbar || !list {
		t.Errorf("Escape should end focus mode: on %v, toolbar %v, list %v", s.w.FocusMode(), toolbar, list)
	}
}

// View, Sidebar hides the sidebar alone; the note list stays.
func TestPanesHideOneAtATime(t *testing.T) {
	s := openVault(t, demo)
	s.press("View")
	s.press("Sidebar")
	var side, list bool
	s.do(func() { side, list = s.w.scopes.Window() != nil, s.w.list.Window() != nil })
	if side || !list {
		t.Fatalf("after hiding the sidebar: sidebar %v, list %v", side, list)
	}
	s.press("Hide the note list")
	s.do(func() { side, list = s.w.scopes.Window() != nil, s.w.list.Window() != nil })
	if side || list {
		t.Fatalf("after hiding the list too: sidebar %v, list %v", side, list)
	}
	s.press("View")
	s.press("Sidebar")
	s.do(func() { side = s.w.scopes.Window() != nil })
	if !side {
		t.Errorf("the sidebar should be back")
	}
}

// The toolbar's block type list and Insert menu.
func TestTheToolbarChangesAndInsertsBlocks(t *testing.T) {
	s := openVault(t, notes{"A.md": "one\n\ntwo\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	s.do(func() { s.w.toolbar.kind.Choose("Heading 2") })
	var kind editor.Kind
	s.do(func() { kind = s.w.Editor.Doc.Blocks[0].Kind })
	if kind != editor.Heading2 {
		t.Errorf("the block should be a heading 2, it is %v", kind)
	}
	var shown string
	s.do(func() { shown = s.w.toolbar.BlockKind() })
	if shown != "Heading 2" {
		t.Errorf("the list should show the caret's kind: %q", shown)
	}
	s.press("Insert")
	s.press("Table")
	// Inserting a table opens the grid-size picker, as Kvit's picker does;
	// Enter takes its 3x3 default.
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	var blocks []editor.Block
	s.do(func() { blocks = s.w.Editor.Doc.Blocks })
	if len(blocks) != 3 || blocks[1].Kind != editor.Table {
		t.Fatalf("a table should follow the first block: %v", blocks)
	}
	s.do(func() {
		tb := editor.ParseTable(blocks[1].Text)
		if !tb.Valid || tb.ColumnCount() != 3 || tb.RowCount() != 3 {
			t.Fatalf("the picked 3x3 grid: %+v %q", tb, blocks[1].Text)
		}
	})
	s.press("Align center")
	s.do(func() { blocks = s.w.Editor.Doc.Blocks })
	if a, _ := blocks[1].Attr("align"); a != "center" {
		t.Errorf("align center: %q", blocks[1].Attrs)
	}
}

// The settings dialog changes the shared typography, which the editor
// follows.
func TestSettingsChangeTheEditor(t *testing.T) {
	s := openVault(t, demo)
	s.press("File")
	s.press("Settings…")
	s.press("Typography")
	s.shot("features_03_settings.png")
	var before, after float32
	s.do(func() {
		before = s.w.Editor.RowRect(1).Y
		s.w.ui.Typography.SetParagraphSpacing(20)
	})
	s.do(func() { s.w.Editor.Refresh(); after = s.w.Editor.RowRect(1).Y })
	if after-before < 15 {
		t.Errorf("block spacing 20 should move the second block down by 16: %v to %v", before, after)
	}
}

// The word count opens the statistics, and the goal dialog writes the note's
// goal.
func TestStatisticsAndTheWritingGoal(t *testing.T) {
	s := openVault(t, notes{"A.md": "one two three\n"})
	s.press("3 words")
	var shown bool
	s.do(func() { shown = s.w.stats != nil && s.w.stats.Opened() })
	if !shown {
		t.Fatalf("the statistics should be open")
	}
	s.shot("features_04_statistics.png")
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	s.press("goal")
	s.screen.Type("500")
	s.press("Set goal")
	if got := s.file("A.md"); got != "---\ngoal: 500\n---\none two three\n" {
		t.Errorf("the goal in the front matter: %q", got)
	}
	var facts []string
	s.do(func() {
		s.w.update()
		for _, f := range s.w.status.Groups[0].Facts {
			facts = append(facts, f.Text)
		}
	})
	if !slices.Equal(facts, []string{"3 words", "1%"}) {
		t.Errorf("status facts: %q", facts)
	}
}

// A web page's card reads the page only when Load preview is pressed.
func TestAnEmbedCardLoadsItsPreviewOnRequest(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		fmt.Fprint(w, `<html><head><title>Plain</title><meta property="og:title" content="A &amp; B article"><meta name="description" content="What it says"></head></html>`)
	}))
	defer srv.Close()
	page := srv.URL + "/great-article"
	s := openVault(t, notes{"Reading.md": "# Reading list\n\n![](" + page + ")\n"})
	var p geom.Point
	s.do(func() {
		s.w.Editor.ClearFocus()
		p = s.screen.PanelPoint(s.w.Editor, s.w.Editor.PartRect(1, "load").Center())
	})
	if hits != 0 {
		t.Fatalf("the page must not be read before Load preview")
	}
	s.shot("features_05_embed.png")
	s.screen.Click(p)
	s.waitFor("the preview", func() bool {
		var title string
		s.do(func() { title = s.w.Editor.PreviewTitle(page) })
		return title == "A & B article"
	})
	if hits != 1 {
		t.Errorf("the page should be read once, it was read %d times", hits)
	}
}

// Menu access keys: Alt+V opens View, and O chooses Outline in it.
func TestMenuAccessKeys(t *testing.T) {
	s := openVault(t, notes{"Plan.md": outlined})
	s.screen.KeyPress(unison.KeyV, mod.Option)
	s.screen.KeyPress(unison.KeyO, mod.None)
	var shown bool
	s.do(func() { shown = s.w.outline.Window() != nil })
	if !shown {
		t.Errorf("Alt+V, O should show the outline")
	}
}

// Ctrl+Alt+N opens quick capture, and Ctrl+Enter makes a note of what was
// typed, named from its first line.
func TestQuickCapture(t *testing.T) {
	s := openVault(t, demo)
	s.screen.KeyPress(unison.KeyN, mod.Control|mod.Option)
	var open bool
	s.do(func() { open = s.w.capture != nil && s.w.capture.IsValid() })
	if !open {
		t.Fatalf("quick capture should be open")
	}
	s.screen.Type("Groceries\nmilk")
	s.screen.KeyPress(unison.KeyReturn, mod.Control)
	if got := s.file("Groceries.md"); got != "Groceries\nmilk\n" {
		t.Errorf("the captured note: %q", got)
	}
	s.do(func() { open = s.w.capture.IsValid() })
	if open {
		t.Errorf("the window should close after saving")
	}
	if !slices.Contains(s.listed(), "Groceries") {
		t.Errorf("the note list should show the new note: %q", s.listed())
	}
}

// Selecting text in a block shows the formatting bar, whose buttons act on
// the selection.
func TestTheFormattingBar(t *testing.T) {
	s := openVault(t, notes{"A.md": "Select a few of these words\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 7) })
	s.screen.KeyPress(unison.KeyRight, mod.Shift)
	s.screen.KeyPress(unison.KeyRight, mod.Shift|mod.Control)
	var popups int
	s.do(func() { popups = len(s.w.Win.Popups()) })
	if popups != 1 {
		t.Fatalf("a selection should show the formatting bar, popups: %d", popups)
	}
	s.shot("features_06_formatting_bar.png")
	var bold geom.Point
	s.do(func() {
		b := s.w.Editor.FormatBarButtons()[0]
		bold = s.screen.PanelPoint(b, b.ContentRect(false).Center())
	})
	s.screen.Click(bold)
	if got := s.editorText(); got != "Select **a few** of these words" {
		t.Errorf("bold from the bar: %q", got)
	}
	s.screen.KeyPress(unison.KeyEnd, mod.None)
	s.do(func() { popups = len(s.w.Win.Popups()) })
	if popups != 0 {
		t.Errorf("the bar should go with the selection")
	}
}

// Ctrl+F finds in the note as the reader sees it, Enter moves between
// matches, Ctrl+H replaces one or all.
func TestFindAndReplace(t *testing.T) {
	s := openVault(t, notes{"A.md": "The **old** fox and the old hound\n\n- old bullet entry\n\nNothing to replace here\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	s.screen.KeyPress(unison.KeyF, mod.Control)
	s.screen.Type("old")
	count := func() string {
		var c string
		s.do(func() { _, c = s.w.FindOpen() })
		return c
	}
	if got := count(); got != "1 of 3" {
		t.Fatalf("count: %q", got)
	}
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	if got := count(); got != "2 of 3" {
		t.Errorf("Enter should move on: %q", got)
	}
	s.screen.KeyPress(unison.KeyReturn, mod.Shift)
	s.shot("features_07_find.png")
	// "old fox" across the bold markers.
	s.do(func() { s.w.finder.query.SetText("old fox") })
	if got := count(); got != "1 of 1" {
		t.Errorf("a match across markers: %q", got)
	}
	s.do(func() { s.w.finder.query.SetText("(") })
	flip := func(key string) {
		s.do(func() {
			b := s.w.finder.toggles[key]
			b.Checked = !b.Checked
			b.OnClick()
		})
	}
	flip("find.useRegex")
	if got := count(); got != "Invalid pattern" {
		t.Errorf("a broken regular expression: %q", got)
	}
	flip("find.useRegex")
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	s.screen.KeyPress(unison.KeyH, mod.Control)
	s.do(func() {
		s.w.finder.query.SetText("old")
		s.w.finder.repl.SetText("new")
	})
	s.do(func() { s.w.finder.replaceOne() })
	// Replacing all of a span's text replaces the span, as selecting it
	// and typing would.
	if got := s.editorText(); got != "The new fox and the old hound\nold bullet entry\nNothing to replace here" {
		t.Errorf("replace one: %q", got)
	}
	s.do(func() { s.w.finder.replaceAll() })
	s.press("Replace All")
	s.screen.KeyPress(unison.KeyS, mod.Control)
	if got := s.file("A.md"); got != "The new fox and the new hound\n\n- new bullet entry\n\nNothing to replace here\n" {
		t.Errorf("replace all: %q", got)
	}
}

// A block selection or a cross-block text selection arms the in-selection
// domain, with the toggle on; turning it off searches the whole note, and
// closing clears it.
func TestFindInSelection(t *testing.T) {
	s := openVault(t, notes{"A.md": "fox one fox\n\nfox two fox\n\nfox three fox\n"})
	count := func() string {
		var c string
		s.do(func() { _, c = s.w.FindOpen() })
		return c
	}
	inSel := func() (hidden, checked bool) {
		s.do(func() {
			hidden, checked = s.w.finder.inSel.Hidden, s.w.finder.inSel.Checked
		})
		return hidden, checked
	}
	flipInSel := func() {
		s.do(func() {
			b := s.w.finder.inSel
			b.Checked = !b.Checked
			b.OnClick()
		})
	}
	// A block selection arms a block domain: only its match counts, and
	// Replace All touches only it.
	s.do(func() {
		d := s.w.Editor.Doc
		s.w.Editor.SetBlockSelection([]int64{d.Blocks[2].ID})
	})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	s.do(func() { s.w.finder.query.SetText("fox") })
	if got := count(); got != "1 of 2" {
		t.Fatalf("only the selected block's matches should count: %q", got)
	}
	if hidden, checked := inSel(); hidden || !checked {
		t.Fatalf("the toggle should show on, hidden=%v checked=%v", hidden, checked)
	}
	flipInSel()
	if got := count(); got != "1 of 6" {
		t.Fatalf("turning the toggle off should search the note: %q", got)
	}
	flipInSel()
	if got := count(); got != "1 of 2" {
		t.Fatalf("turning it back on should narrow again: %q", got)
	}
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	s.screen.KeyPress(unison.KeyH, mod.Control)
	s.do(func() {
		s.w.finder.query.SetText("fox")
		s.w.finder.repl.SetText("cat")
	})
	s.do(func() { s.w.finder.replaceAll() })
	s.press("Replace All")
	s.screen.KeyPress(unison.KeyS, mod.Control)
	if got := s.file("A.md"); got != "fox one fox\n\nfox two fox\n\ncat three cat\n" {
		t.Fatalf("replace all should touch only the selected block: %q", got)
	}
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	// A cross-block text range arms a text domain: only matches inside it
	// count, with the edges filtered.
	s.do(func() {
		d := s.w.Editor.Doc
		s.w.Editor.SetBlockSelection(nil)
		// From inside block 0 (after its first "fox ") through the end of
		// block 1: block 0's later match plus block 1's two.
		d.Anchor = editor.Pos{Block: d.Blocks[0].ID, Off: 4}
		d.Caret = editor.Pos{Block: d.Blocks[1].ID, Off: len([]rune(d.Blocks[1].Text))}
		d.Focused = true
	})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	s.do(func() { s.w.finder.query.SetText("fox") })
	if got := count(); got != "1 of 3" {
		t.Fatalf("only the range's matches should count: %q", got)
	}
	if hidden, checked := inSel(); hidden || !checked {
		t.Fatalf("the toggle should show on for a text range, hidden=%v checked=%v", hidden, checked)
	}
	flipInSel()
	if got := count(); got != "1 of 4" {
		t.Fatalf("turning the toggle off should search the note: %q", got)
	}
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	// With no selection no domain is armed and the toggle hides.
	s.do(func() {
		d := s.w.Editor.Doc
		d.SetCaret(d.Blocks[0].ID, 0)
	})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	if hidden, _ := inSel(); !hidden {
		t.Fatalf("the toggle should hide with no selection")
	}
	if got := count(); got != "1 of 4" {
		t.Fatalf("with no domain the whole note should count: %q", got)
	}
	s.screen.KeyPress(unison.KeyEscape, mod.None)
}

// The search field finds notes by their text and title, lists the lines
// found, and opens a note at a line.
func TestSearchAcrossNotes(t *testing.T) {
	s := openVault(t, notes{
		"Foxes.md":             "The quick brown fox jumps over the lazy dog\n",
		"Ideas/Field notes.md": "Saw a **fox** near the fence today\n\nThe fox came back at dusk\n",
		"Ideas/Recipes.md":     "Nothing furry in here\n",
	})
	s.waitFor("the index", func() bool {
		var n int
		s.do(func() { n = s.w.index.Len() })
		return n == 3
	})
	s.do(func() { s.w.search.SetText("fox") })
	var rows []string
	s.do(func() { rows = s.w.Results() })
	want := []string{"Foxes", "  The quick brown fox jumps over the lazy dog", "Field notes", "  Saw a fox near the fence today", "  The fox came back at dusk"}
	if !slices.Equal(rows, want) {
		t.Fatalf("results:\n%q\nwant\n%q", rows, want)
	}
	var count string
	s.do(func() { count = s.w.searchCount.Text })
	if count != "3 match(es) in 2 note(s)" {
		t.Errorf("count: %q", count)
	}
	s.shot("features_08_search.png")
	s.do(func() { s.w.results.choose(4) })
	if s.openTitle() != "Field notes" {
		t.Fatalf("the line should open its note, open is %q", s.openTitle())
	}
	var from, to editor.Pos
	s.do(func() { from, to = s.w.Editor.Doc.SelRange() })
	if from.Off != 4 || to.Off != 7 {
		t.Errorf("the caret should select the match: %v to %v", from, to)
	}
	// A saved change is found at once.
	s.do(func() { s.w.Editor.FocusBlock(1, 0) })
	s.screen.Type("A fox again. ")
	s.screen.KeyPress(unison.KeyS, mod.Control)
	s.do(func() { s.w.refreshList(); rows = s.w.Results() })
	if !slices.Contains(rows, "  A fox again. The fox came back at dusk") {
		t.Errorf("the saved text should be found: %q", rows)
	}
	s.do(func() { s.w.search.SetText("") })
	if got := s.listed(); len(got) != 3 {
		t.Errorf("clearing the search should bring the list back: %q", got)
	}
}

// Following wiki links and Markdown links, making the note a link names, and
// the link dialog.
func TestFollowingLinksAndTheLinkDialog(t *testing.T) {
	s := openVault(t, notes{
		"Home.md":           "See [[Plan#Risks|the risks]] and [[New idea]] and [intro](#intro)\n\n## Intro\n\nText\n",
		"Ideas/Plan.md":     "# Plan\n\n## Goals\n\nG\n\n## Risks\n\nR\n",
		"Ideas/Old/Plan.md": "x\n",
	})
	open := func(title string) {
		s.t.Helper()
		s.clickRow(slices.Index(s.listed(), title))
		if s.openTitle() != title {
			s.t.Fatalf("could not open %s", title)
		}
	}
	open("Home")
	press := func(block int, text string) {
		s.t.Helper()
		var p geom.Point
		s.do(func() {
			src := s.w.Editor.Doc.Blocks[block].Text
			off := len([]rune(src[:strings.Index(src, text)])) + 1
			s.w.Editor.ClearFocus()
			p = s.screen.PanelPoint(s.w.Editor, s.w.Editor.TextPoint(block, off))
		})
		s.screen.Click(p)
	}
	// "Plan" names two notes: the choice is offered and nothing opens.
	press(0, "the risks")
	if s.openTitle() != "Home" {
		t.Fatalf("an ambiguous link must not open a note, %q is open", s.openTitle())
	}
	s.press("Ideas/Plan.md")
	if s.openTitle() != "Plan" {
		t.Fatalf("choosing a note should open it, %q is open", s.openTitle())
	}
	var caret string
	s.do(func() { caret = s.w.Editor.Doc.CaretBlock().Text })
	if caret != "Risks" {
		t.Errorf("the link should open at its heading, the caret is in %q", caret)
	}
	s.screen.KeyPress(unison.KeyLeft, mod.Option)
	// A link to a note that does not exist makes it beside the note.
	press(0, "New idea")
	if s.openTitle() != "New idea" || !s.exists("New idea.md") {
		t.Fatalf("following [[New idea]] should make it, %q is open", s.openTitle())
	}
	s.screen.KeyPress(unison.KeyLeft, mod.Option)
	press(0, "intro")
	s.do(func() { caret = s.w.Editor.Doc.CaretBlock().Text })
	if caret != "Intro" {
		t.Errorf("[intro](#intro) should go to the heading, the caret is in %q", caret)
	}
	// Ctrl+K on a selection makes a link; on a link, edits it.
	s.do(func() {
		d := s.w.Editor.Doc
		d.Anchor, d.Caret = editor.Pos{Block: d.Blocks[2].ID, Off: 0}, editor.Pos{Block: d.Blocks[2].ID, Off: 4}
		d.Focused = true
	})
	s.screen.KeyPress(unison.KeyK, mod.Control)
	s.screen.Type("https://kvit.app")
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	var text string
	s.do(func() { text = s.w.Editor.Doc.Blocks[2].Text })
	if text != "[Text](https://kvit.app)" {
		t.Fatalf("Ctrl+K on a selection: %q", text)
	}
	s.do(func() { s.w.Editor.FocusBlock(2, 3) })
	s.screen.KeyPress(unison.KeyK, mod.Control)
	s.shot("features_09_link_dialog.png")
	s.press("Remove link")
	s.do(func() { text = s.w.Editor.Doc.Blocks[2].Text })
	if text != "Text" {
		t.Errorf("Remove link should leave the text: %q", text)
	}
}

// Typing "[[" offers the notes; after "#", a note's headings.
func TestWikiLinkCompletion(t *testing.T) {
	s := openVault(t, notes{
		"Home.md":           "Start\n",
		"Ideas/Plan.md":     "# Plan\n\n## Risks\n\nR\n",
		"Ideas/Old/Plan.md": "x\n",
		"Planet facts.md":   "y\n",
		"Airplane.md":       "z\n",
	})
	s.clickRow(slices.Index(s.listed(), "Home"))
	s.do(func() { s.w.Editor.FocusBlock(0, 5) })
	s.screen.Type(" [[plan")
	var entries []string
	s.do(func() { entries, _ = s.w.Editor.WikiMenuEntries() })
	if len(entries) != 4 || entries[3] != "Airplane" {
		t.Fatalf("completion for plan: %q", entries)
	}
	s.shot("features_10_wiki_completion.png")
	// The first Plan: two notes share the name, so its path goes in.
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	text := s.editorText()
	if !strings.HasPrefix(text, "Start [[Ideas/") || !strings.HasSuffix(text, "Plan]]") {
		t.Fatalf("after choosing: %q", text)
	}
	s.screen.Type(" [[Planet facts#")
	s.do(func() { entries, _ = s.w.Editor.WikiMenuEntries() })
	if len(entries) != 0 {
		t.Errorf("a note without headings offers none: %q", entries)
	}
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	s.do(func() { entries, _ = s.w.Editor.WikiMenuEntries() })
	if entries != nil {
		t.Errorf("Escape should close the list")
	}
}

// Ctrl+Shift+B shows the notes linking to the open one.
func TestTheBacklinksPane(t *testing.T) {
	s := openVault(t, notes{
		"Plan.md":        "# Plan\n",
		"Meeting.md":     "We agreed on [[Plan]].\n\nSee [[plan|the plan]] again.\n",
		"Journal/Day.md": "Nothing here\n",
		"Other.md":       "Links to [[Journal/Day]]\n",
	})
	s.clickRow(slices.Index(s.listed(), "Plan"))
	s.screen.KeyPress(unison.KeyB, mod.Control|mod.Shift)
	var rows []string
	s.do(func() {
		for _, r := range s.w.backlinks.list.rows {
			rows = append(rows, fmt.Sprintf("%s|%d|%s", r.title, r.count, r.snippet))
		}
	})
	want := []string{"Meeting|2|", "|0|We agreed on [[Plan]].", "|0|See [[plan|the plan]] again."}
	if !slices.Equal(rows, want) {
		t.Fatalf("backlinks:\n%q\nwant\n%q", rows, want)
	}
	s.shot("features_11_backlinks.png")
	s.do(func() { s.w.backlinks.list.choose(0) })
	if s.openTitle() != "Meeting" {
		t.Errorf("a backlink should open its note, %q is open", s.openTitle())
	}
}

// Renaming a note that links name asks first, and Update links rewrites
// them; Rename only leaves them.
func TestRenamingUpdatesLinks(t *testing.T) {
	s := openVault(t, notes{
		"Target.md":    "The target\n",
		"Referrer.md":  "Go to [[Target]] and [[target#Head|there]]\n",
		"Unrelated.md": "Nothing\n",
	})
	s.clickRow(slices.Index(s.listed(), "Target"))
	s.screen.KeyPress(unison.KeyF2, mod.None)
	s.screen.Type("Renamed\n")
	s.shot("features_12_update_links.png")
	s.press("Update links")
	if !s.exists("Renamed.md") || s.exists("Target.md") {
		t.Fatalf("the note should be renamed")
	}
	if got := s.file("Referrer.md"); got != "Go to [[Renamed]] and [[Renamed#Head|there]]\n" {
		t.Errorf("the links should follow the rename: %q", got)
	}
	if s.exists(".kvit/redirects.json") {
		t.Errorf("no link needs the redirect any more, so the table should be gone")
	}
	s.clickRow(slices.Index(s.listed(), "Renamed"))
	s.screen.KeyPress(unison.KeyF2, mod.None)
	s.screen.Type("Again\n")
	s.press("Rename only")
	if got := s.file("Referrer.md"); got != "Go to [[Renamed]] and [[Renamed#Head|there]]\n" || !s.exists("Again.md") {
		t.Errorf("Rename only should leave the links: %q", got)
	}
}

// Exporting the notes of a vault and importing a folder of files.
func TestExportAndImport(t *testing.T) {
	s := openVault(t, notes{"Report.md": "# Quarterly Report\n\nRevenue rose **12%** this quarter.\n", "Existing.md": "x\n"})
	dest := t.TempDir()
	var files []string
	s.do(func() {
		notes := []export.VaultNote{}
		for _, e := range s.w.Vault.Entries {
			data, _ := os.ReadFile(s.w.Vault.Path(e.Path))
			notes = append(notes, export.VaultNote{RelPath: e.Path, Text: string(data), Title: e.Title})
		}
		out, err := export.Vault(export.VaultExport{Root: s.root, Notes: notes, Dest: dest, Format: export.FormatHTML})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range out {
			files = append(files, filepath.Base(f.Path))
		}
	})
	if !slices.Contains(files, "Report.html") {
		t.Errorf("export files: %q", files)
	}
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "Existing.md"), []byte("imported\n"), 0o644)
	os.MkdirAll(filepath.Join(src, "sub"), 0o755)
	os.WriteFile(filepath.Join(src, "sub", "Deep.txt"), []byte("deep\n"), 0o644)
	os.WriteFile(filepath.Join(src, "picture.png"), []byte("not a note"), 0o644)
	s.do(func() {
		sum, err := export.DryRunFolder(s.root, src, "")
		if err != nil || sum.Files != 2 || sum.Collisions != 1 || sum.Folders != 1 {
			t.Errorf("summary %+v: %v", sum, err)
		}
		s.w.runImport(func() (export.ImportPlan, error) { return export.ImportFolder(s.root, src, "", export.ImportOptions{}) })
	})
	if got := s.file("Existing.md"); got != "x\n" {
		t.Errorf("an import must never write over a note: %q", got)
	}
	names := s.listed()
	if len(names) != 4 {
		t.Errorf("after the import the list is %q", names)
	}
}

// Pasting HTML makes Markdown of it; copying puts HTML beside the text.
func TestHTMLOnTheClipboard(t *testing.T) {
	s := openVault(t, notes{"A.md": "Some **bold** words\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	s.screen.KeyPress(unison.KeyEnd, mod.Shift)
	s.screen.KeyPress(unison.KeyC, mod.Control)
	var html, text string
	s.do(func() {
		html = string(unison.ClipboardGetData(htmlType))
		text = unison.ClipboardGetText()
	})
	if text != "Some **bold** words" || !strings.Contains(html, "<strong>bold</strong>") {
		t.Errorf("copied text %q and HTML %q", text, html)
	}
	s.do(func() {
		unison.ClipboardSetData(drag.Data{Type: uti.UTF8PlainText, Data: []byte("one two")},
			drag.Data{Type: htmlType, Data: []byte("<ul><li>one</li><li><b>two</b></li></ul>")})
		s.w.Editor.FocusBlock(0, len([]rune("Some **bold** words")))
	})
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	s.screen.KeyPress(unison.KeyV, mod.Control)
	if got := s.editorText(); got != "Some **bold** words\none\n**two**" {
		t.Errorf("pasted HTML: %q", got)
	}
}

// A query block lists the notes its spec selects, and a row opens its note.
func TestAQueryBlock(t *testing.T) {
	s := openVault(t, notes{
		"Dashboard.md":       "# Dashboard\n\n```query\nfrom: projects/\nwhere: status = active\ncolumns: title, status, due\nsort: due asc\n```\n",
		"projects/Alpha.md":  "---\nstatus: active\ndue: 2026-10-01\n---\nA\n",
		"projects/Beta.md":   "---\nstatus: done\ndue: 2026-09-01\n---\nB\n",
		"projects/Gamma.md":  "---\nstatus: active\ndue: 2026-09-15\n---\nC\n",
		"elsewhere/Delta.md": "---\nstatus: active\n---\nD\n",
	})
	s.clickRow(slices.Index(s.listed(), "Dashboard"))
	var got string
	s.do(func() { s.w.Editor.ClearFocus(); got = s.w.Editor.QueryText(1) })
	if got != "[title status due]\n[Gamma active 2026-09-15]\n[Alpha active 2026-10-01]\n" {
		t.Fatalf("query rows:\n%s", got)
	}
	s.shot("features_13_query.png")
	var p geom.Point
	s.do(func() {
		r := s.w.Editor.RowRect(1)
		p = s.screen.PanelPoint(s.w.Editor, geom.NewPoint(r.X+120, r.Y+4+8+20+26+12))
	})
	s.screen.Click(p)
	if s.openTitle() != "Gamma" {
		t.Errorf("the first row should open Gamma, %q is open", s.openTitle())
	}
}

// Tags renamed, merged and given a colour from the sidebar.
func TestTagManagementFromTheSidebar(t *testing.T) {
	s := openVault(t, notes{"A.md": "---\ntags: [books]\n---\nA\n", "B.md": "---\ntags: [reading]\n---\nB\n"})
	var p geom.Point
	row := func(label string) {
		s.do(func() {
			tops, heights := s.w.scopes.geometry()
			for i, r := range s.w.scopes.Rows {
				if r.Label == label {
					p = s.screen.PanelPoint(s.w.scopes, geom.NewPoint(60, tops[i]+heights[i]/2))
				}
			}
		})
	}
	row("#books")
	s.screen.ClickWith(p, unison.ButtonRight, mod.None)
	s.press("Color")
	s.press("Red")
	var color string
	s.do(func() { color = s.w.Vault.State.TagColors["books"] })
	if color == "" {
		t.Fatalf("the tag should have a colour")
	}
	row("#books")
	s.screen.ClickWith(p, unison.ButtonRight, mod.None)
	s.press("Rename…")
	s.screen.KeyPress(unison.KeyA, mod.Control)
	s.screen.Type("reading\n")
	s.press("Merge")
	if got := s.file("A.md"); got != "---\ntags: [reading]\n---\nA\n" {
		t.Errorf("merged: %q", got)
	}
	var labels []string
	s.do(func() {
		for _, r := range s.w.scopes.Rows {
			labels = append(labels, r.Label)
		}
	})
	if slices.Contains(labels, "#books") || !slices.Contains(labels, "#reading") {
		t.Errorf("sidebar after the merge: %q", labels)
	}
}

// Picking notes with Ctrl and Shift, and pinning them together; the Manual
// order, changed by dragging a note in the list.
func TestBulkActionsAndManualOrder(t *testing.T) {
	s := openVault(t, notes{
		"F/Apricot.md":   "---\ncreated: 2026-01-01\n---\na\n",
		"F/Blueberry.md": "---\ncreated: 2026-01-02\n---\nb\n",
		"F/Citrus.md":    "---\ncreated: 2026-01-03\n---\nc\n",
	})
	s.clickScope("F")
	s.do(func() {
		s.w.ascend = true
		s.w.sortBy = "manual"
		s.w.refreshList()
	})
	if got := s.listed(); !slices.Equal(got, []string{"Apricot", "Blueberry", "Citrus"}) {
		t.Fatalf("manual order, oldest first: %q", got)
	}
	row := func(i int) geom.Point {
		var p geom.Point
		s.do(func() {
			h := s.w.list.rowHeight()
			p = s.screen.PanelPoint(s.w.list, geom.NewPoint(40, float32(i)*h+h/2))
		})
		return p
	}
	// Drag Citrus above Apricot.
	from, to := row(2), row(0)
	to.Y -= 20
	s.screen.MouseDown(from, unison.ButtonLeft, mod.None)
	s.screen.MouseMove(geom.NewPoint(from.X, from.Y-20), mod.None)
	s.screen.MouseMove(to, mod.None)
	s.screen.MouseUp(to, unison.ButtonLeft, mod.None)
	if got := s.listed(); !slices.Equal(got, []string{"Citrus", "Apricot", "Blueberry"}) {
		t.Errorf("after dragging Citrus to the top: %q", got)
	}
	// Pick Apricot and Blueberry and pin both.
	s.clickRow(1)
	s.screen.ClickWith(row(2), unison.ButtonLeft, mod.Shift)
	var count string
	s.do(func() { count = s.w.bulkCount.Text })
	if count != "2 selected" {
		t.Fatalf("the bar says %q", count)
	}
	s.shot("features_14_bulk.png")
	s.press("Pin or unpin the notes picked")
	if !strings.HasPrefix(s.file("F/Apricot.md"), "---\ncreated: 2026-01-01\npinned: true\n") ||
		!strings.Contains(s.file("F/Blueberry.md"), "pinned: true") || strings.Contains(s.file("F/Citrus.md"), "pinned") {
		t.Errorf("pinning the pick: %q %q", s.file("F/Apricot.md"), s.file("F/Blueberry.md"))
	}
}

// PDF export draws the note onto A4 pages.
func TestPDFExport(t *testing.T) {
	long := "# Report\n\nRevenue rose **12%** this quarter.\n\n"
	for i := 0; i < 80; i++ {
		long += fmt.Sprintf("Paragraph %d of the report, long enough to wrap onto a second line at the width of a page.\n\n", i)
	}
	s := openVault(t, notes{"Report.md": long})
	target := filepath.Join(t.TempDir(), "Report.pdf")
	if dir := os.Getenv("KVIT_SHOTS"); dir != "" {
		target = filepath.Join(dir, "features_15_export.pdf")
	}
	var err error
	s.do(func() { err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Report", target) })
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	if !bytes.HasPrefix(data, []byte("%PDF")) || bytes.Count(data, []byte("/Type /Page\n"))+bytes.Count(data, []byte("/Type /Page ")) < 1 {
		t.Fatalf("not a PDF: %d bytes", len(data))
	}
	pages := bytes.Count(data, []byte("/Type /Page"))
	if pages < 3 {
		t.Errorf("82 blocks should take several pages, the PDF has %d page objects", pages)
	}
	// The first page drawn to a picture as it is drawn into the PDF, to look
	// at when KVIT_SHOTS is set.
	if dir := os.Getenv("KVIT_SHOTS"); dir != "" {
		s.do(func() {
			ui, _ := kvitui.New(kvitui.Options{IgnoreDesktop: true})
			ed := editor.New(ui, editor.NewDoc(slices.Clone(s.w.Editor.Doc.Blocks)))
			pp := &pdfPages{ed, ed.Paginate(pdfPageW-2*pdfMargin, pdfPageH-2*pdfMargin)}
			img, err := unison.NewImageFromDrawing(pdfPageW, pdfPageH, 72, func(gc *unison.Canvas) {
				gc.DrawRect(geom.NewRect(0, 0, pdfPageW, pdfPageH), unison.White.Paint(gc, geom.Rect{}, paintstyle.Fill))
				_ = pp.DrawPage(gc, 1)
			})
			if err == nil {
				if png, err := img.ToPNG(6); err == nil {
					_ = os.WriteFile(filepath.Join(dir, "features_15_pdf_page1.png"), png, 0o644)
				}
			}
		})
	}
}

// Code in a PDF has the code font chosen in the settings, and the system's
// own, or Consolas on Windows, until one is chosen. Its words are in the PDF
// as text, which can be searched and copied.
func TestPDFCodeFont(t *testing.T) {
	s := openVault(t, notes{"Report.md": "a bee\n\n```\nqwx\n```\n\nand `zjv` too\n"})
	fonts := func(name string) map[string]bool {
		t.Helper()
		target := filepath.Join(t.TempDir(), name)
		if dir := os.Getenv("KVIT_SHOTS"); dir != "" {
			target = filepath.Join(dir, name)
		}
		var err error
		s.do(func() { err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Report", target) })
		if err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(target)
		chars := pdfChars(t, data)
		for _, r := range "beqwxzjv" {
			if !chars[r] {
				t.Errorf("%s: %q is not in the PDF as text: %q", name, r, keys(chars))
			}
		}
		out := map[string]bool{}
		for _, m := range regexp.MustCompile(`/BaseFont /[A-Z]+\+(\S+)`).FindAllSubmatch(data, -1) {
			out[string(m[1])] = true
		}
		return out
	}
	own := fonts("features_15_export_code.pdf")
	if len(own) != 2 {
		t.Errorf("the fonts are %v, want one for the text and one for the code", own)
	}
	if runtime.GOOS == "windows" && !own["Consolas"] {
		t.Errorf("the fonts are %v, want Consolas for the code", own)
	}
	// The text's own font, chosen for the code as well.
	s.do(func() { s.w.ui.Typography.SetMonoFamily(s.w.ui.Fonts.ResolveFamily("")) })
	if chosen := fonts("features_15_export_code_chosen.pdf"); len(chosen) != 1 {
		t.Errorf("with the text's font chosen for code the fonts are %v, want that one only", chosen)
	}
}

// A PDF holds only the characters it uses of a font. canvas's own releases put
// the whole font in, at least 0.25 MB here and on Windows 7 MB for an emoji or
// the marks of a done card, a due date and a callout; the copy go.mod names
// does not.
func TestPDFHoldsOnlyTheCharactersItUses(t *testing.T) {
	s := openVault(t, notes{"Report.md": "a **bee** and `code` ✓ 🎉\n\n" +
		"```kanban\n## todo\n- [x] read it 📅 2026-12-24\n```\n\n> [!tip] a title\n> its body.\n\n> [!note] a title\n> its body.\n"})
	target := filepath.Join(t.TempDir(), "Report.pdf")
	var err error
	s.do(func() { err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Report", target) })
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	if !bytes.Contains(data, []byte("/FontFile2")) {
		t.Error("no font is in the PDF")
	}
	if len(data) > 100<<10 {
		t.Errorf("a few lines of text make a PDF of %d KB", len(data)>>10)
	}
}

// An emoji is on the page of a PDF: as text where the system's emoji font has
// outlines, as on Windows, and as a picture where it has only pictures, as
// Linux's and macOS's have. canvas's own releases leave a gap for the second
// kind; the copy go.mod names does not.
func TestPDFShowsEmoji(t *testing.T) {
	if fontmgr.Default().MatchFamilyStyleCharacter("", font.NormalStyle(), nil, '🎉') == nil {
		t.Skip("no font here has emoji")
	}
	s := openVault(t, notes{"Report.md": "a bee 🎉 and ✅\n"})
	target := filepath.Join(t.TempDir(), "Report.pdf")
	if dir := os.Getenv("KVIT_SHOTS"); dir != "" {
		target = filepath.Join(dir, "features_15_export_emoji.pdf")
	}
	var err error
	s.do(func() { err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Report", target) })
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	chars := pdfChars(t, data)
	if !chars['b'] {
		t.Fatalf("the note's text should be on the page: %q", keys(chars))
	}
	if !chars['🎉'] && !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Errorf("the emoji is on the page neither as text nor as a picture: %q", keys(chars))
	}
}

// An exported PDF draws none of the controls a reader presses on screen,
// and its streams are compressed. The note is written in small letters
// only, so any capital letter on its pages is a control's word: Copy, a
// board's Filter, + Add card or + Column, a web page card's Load preview.
// The arrows are the language menu's and the folds'. Without the math
// library the equation is drawn as its source, in the code panel.
func TestPDFExportDrawsNoControls(t *testing.T) {
	note := "zebra crossing.\n\n```go\nq := 7\n```\n\n$$\nx^2\n$$\n\n" +
		"> [!info] an open callout\n> its body.\n\n> [!toggle]- a folded toggle\n> hidden.\n\n" +
		"```kanban\n## todo\n- [ ] write it #work\n- [x] read it\n## done\n```\n\n" +
		"![vivid page](https://example.org/a)\n"
	s := openVault(t, notes{"Report.md": note})
	target := filepath.Join(t.TempDir(), "Report.pdf")
	if dir := os.Getenv("KVIT_SHOTS"); dir != "" {
		target = filepath.Join(dir, "features_15_export_controls.pdf")
	}
	var err error
	s.do(func() { err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Report", target) })
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	if !bytes.Contains(data, []byte("/Filter /FlateDecode")) {
		t.Error("no stream in the PDF is compressed")
	}
	chars := pdfChars(t, data)
	for _, r := range "zq7v" {
		if !chars[r] {
			t.Fatalf("the note's text should be on the page, %q is not: %q", r, keys(chars))
		}
	}
	for r := range chars {
		if r >= 'A' && r <= 'Z' || strings.ContainsRune("▾▸‹›×+·", r) {
			t.Errorf("the page draws %q, which only a control says: %q", r, keys(chars))
		}
	}
}

// A PDF's web page cards show the previews read on screen, their pictures
// included, while a page that could not be read prints as a card that was
// never loaded: its title and site, without the error. The words are in
// small letters, so a capital is the error's.
func TestPDFExportKeepsLoadedPreviews(t *testing.T) {
	s := openVault(t, notes{"Pages.md": "![one](https://example.org/a)\n\n![two](https://example.org/b)\n"})
	var err error
	s.do(func() {
		img, ierr := unison.NewImageFromDrawing(8, 8, 72, func(gc *unison.Canvas) {
			gc.DrawRect(geom.NewRect(0, 0, 8, 8), unison.Red.Paint(gc, geom.Rect{}, paintstyle.Fill))
		})
		if ierr != nil {
			t.Fatal(ierr)
		}
		s.w.Editor.SetPreview("https://example.org/a", editor.Preview{Title: "jumbo", Description: "fuzzy", Image: img})
		s.w.Editor.SetPreview("https://example.org/b", editor.Preview{Failed: "Could not load the preview: 404 Not Found"})
	})
	target := filepath.Join(t.TempDir(), "Pages.pdf")
	if dir := os.Getenv("KVIT_SHOTS"); dir != "" {
		target = filepath.Join(dir, "features_15_export_previews.pdf")
	}
	s.do(func() { err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Pages", target) })
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	chars := pdfChars(t, data)
	for _, r := range "jzw" {
		if !chars[r] {
			t.Errorf("the cards should show the preview's title and description and the other card's title, %q is not drawn: %q", r, keys(chars))
		}
	}
	for r := range chars {
		if r >= 'A' && r <= 'Z' {
			t.Errorf("the page draws %q, from the failed page's error: %q", r, keys(chars))
		}
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Error("the preview's picture is not in the PDF")
	}
}

// Exporting a PDF from a window in the dark theme leaves the window in it.
// The pages are drawn in the light theme by an interface of their own,
// which must not write unison's colours, menu themes or light or dark mode,
// since every window draws with those.
func TestPDFExportLeavesTheWindowsTheme(t *testing.T) {
	s := openVault(t, notes{"Report.md": "# Report\n\nRevenue rose **12%** this quarter.\n"})
	type shared struct {
		surface unison.ThemeColor
		item    unison.MenuItemTheme
		menu    unison.MenuTheme
		mode    thememode.Enum
	}
	read := func() shared {
		return shared{*unison.ThemeSurface, unison.DefaultMenuItemTheme, unison.DefaultMenuTheme, unison.CurrentThemeMode()}
	}
	var before, after shared
	s.do(func() { s.w.ui.Theme.SetThemeID(tokens.Dark) })
	s.do(func() { before = read() })
	if before.mode != thememode.Dark {
		t.Fatalf("the window's interface in the dark theme should put unison in dark mode, it is %v", before.mode)
	}
	target := filepath.Join(t.TempDir(), "Report.pdf")
	var err error
	s.do(func() {
		err = s.w.writePDF(s.w.Editor.Doc.Blocks, "Report", target)
		after = read()
	})
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("not a PDF: %d bytes", len(data))
	}
	if after.mode != before.mode {
		t.Errorf("the export left unison in %v mode, the window is in %v", after.mode, before.mode)
	}
	if after.surface != before.surface {
		t.Errorf("the export changed unison's surface colour from %+v to %+v", before.surface, after.surface)
	}
	if after.item != before.item {
		t.Error("the export changed unison's menu line theme")
	}
	if after.menu != before.menu {
		t.Error("the export changed unison's menu theme")
	}
}

// pdfChars is every character a PDF's pages draw, read from the map from
// glyphs to text each of its fonts has, which lists only the glyphs used.
func pdfChars(t *testing.T, data []byte) map[rune]bool {
	t.Helper()
	chars := map[rune]bool{}
	hex := func(s string) []uint16 {
		var u []uint16
		for k := 0; k+4 <= len(s); k += 4 {
			var v uint16
			fmt.Sscanf(s[k:k+4], "%04x", &v)
			u = append(u, v)
		}
		return u
	}
	pair := regexp.MustCompile(`<([0-9A-Fa-f]+)>[ \t]*<([0-9A-Fa-f]+)>(?:[ \t]*<([0-9A-Fa-f]+)>)?`)
	section := regexp.MustCompile(`(?s)begin(bfchar|bfrange)(.*?)end(?:bfchar|bfrange)`)
	dict := regexp.MustCompile(`<<([^<>]*)>> stream\n`)
	for _, m := range dict.FindAllSubmatchIndex(data, -1) {
		d := string(data[m[2]:m[3]])
		var n int
		if k := strings.Index(d, "/Length "); k < 0 {
			continue
		} else {
			fmt.Sscanf(d[k+len("/Length "):], "%d", &n)
		}
		body := data[m[1]:min(len(data), m[1]+n)]
		if strings.Contains(d, "/FlateDecode") {
			zr, err := zlib.NewReader(bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			if body, err = io.ReadAll(zr); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Contains(body, []byte("begincmap")) {
			continue
		}
		for _, sec := range section.FindAllStringSubmatch(string(body), -1) {
			for _, p := range pair.FindAllStringSubmatch(sec[2], -1) {
				if sec[1] == "bfchar" {
					for _, r := range utf16.Decode(hex(p[2])) {
						chars[r] = true
					}
					continue
				}
				from, to := hex(p[1]), hex(p[2])
				first := []rune(string(utf16.Decode(hex(p[3]))))[0]
				for k := range rune(to[0]-from[0]) + 1 {
					chars[first+k] = true
				}
			}
		}
	}
	return chars
}

// keys is a set's members, sorted.
func keys(set map[rune]bool) string {
	var rs []rune
	for r := range set {
		rs = append(rs, r)
	}
	slices.Sort(rs)
	return string(rs)
}

// F6 moves the keyboard between the panes drawn.
func TestF6CyclesPanes(t *testing.T) {
	s := openVault(t, notes{"A.md": "text\n"})
	focused := func() string {
		var name string
		s.do(func() {
			switch {
			case s.w.search.Edit().Focused():
				name = "search"
			case s.w.list.Focused():
				name = "list"
			case s.w.Editor.Focused():
				name = "editor"
			case s.w.toolbar.FocusedChild():
				name = "toolbar"
			default:
				name = "other"
			}
		})
		return name
	}
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	if got := focused(); got != "editor" {
		t.Fatalf("starts in the editor, in %q", got)
	}
	// With everything drawn the cycle runs search, list, editor, toolbar.
	var seen []string
	for range 4 {
		s.screen.KeyPress(unison.KeyF6, mod.None)
		seen = append(seen, focused())
	}
	if !slices.Equal(seen, []string{"list", "editor", "toolbar", "search"}) {
		t.Errorf("F6 should cycle list, editor, toolbar, search: %q", seen)
	}
	// Hidden panes are skipped: with the sides hidden it stays between the
	// editor and the toolbar.
	s.do(func() {
		s.w.hidden = true
		s.w.arrange()
		s.w.f6Step = 0
	})
	seen = nil
	for range 2 {
		s.screen.KeyPress(unison.KeyF6, mod.None)
		seen = append(seen, focused())
	}
	if !slices.Equal(seen, []string{"toolbar", "editor"}) {
		t.Errorf("with the sides hidden F6 should stay editor and toolbar: %q", seen)
	}
}

// The toolbar's groups hide from its menu and stay hidden.
func TestToolbarGroupsHide(t *testing.T) {
	s := openVault(t, notes{"A.md": "text\n"})
	kind := func() string {
		var b string
		s.do(func() { b = s.w.toolbar.BlockKind() })
		return b
	}
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	if got := kind(); got != "Text" {
		t.Fatalf("block kind shows: %q", got)
	}
	s.do(func() {
		if !s.w.toolbar.SetGroup("toolbar.showFormatting", false) {
			t.Error("no formatting group")
		}
	})
	if got := kind(); got != "Text" {
		t.Errorf("hiding formatting keeps the kind list: %q", got)
	}
	var n int
	s.do(func() {
		for _, c := range s.w.toolbar.row.Children() {
			_ = c
			n++
		}
		if !s.w.toolbar.GroupOn("toolbar.showBlockType") {
			t.Error("block type should still be on")
		}
	})
	if n == 0 {
		t.Error("the strip should still draw")
	}
	s.do(func() { s.w.toolbar.SetGroup("toolbar.showFormatting", true) })
	var kept any
	s.do(func() { kept, _ = s.w.prefs.value("toolbar.showFormatting") })
	if v, ok := kept.(bool); !ok || !v {
		t.Errorf("the setting should keep true, is %v", kept)
	}
}

// The toolbar is one line: its groups side by side, every part inside the
// strip's height, left to right.
func TestTheToolbarIsOneLine(t *testing.T) {
	s := openVault(t, notes{"A.md": "text\n"})
	s.do(func() {
		strip := s.w.toolbar.row.ContentRect(false)
		parts := s.w.toolbar.row.Children()
		if len(parts) < 10 {
			t.Fatalf("the strip holds %d parts", len(parts))
		}
		right := float32(-1)
		for i, p := range parts {
			r := p.FrameRect()
			if r.Y < 0 || r.Bottom() > strip.Bottom()+1 || r.X <= right-1 {
				t.Errorf("part %d (%T) is at %v, outside the line of the strip %v", i, p.Self, r, strip)
				return
			}
			right = r.Right()
		}
	})
}

// Recent searches are kept and run again.
func TestRecentSearches(t *testing.T) {
	s := openVault(t, notes{"A.md": "a fox here\n", "B.md": "another fox there\n"})
	s.waitFor("the index", func() bool {
		var n int
		s.do(func() { n = s.w.index.Len() })
		return n == 2
	})
	var rec []string
	s.do(func() { rec = s.w.recentSearches() })
	if len(rec) != 0 {
		t.Fatalf("no searches yet: %q", rec)
	}
	s.do(func() {
		s.w.search.SetText("fox")
		s.w.search.Focus()
	})
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	s.do(func() { rec = s.w.recentSearches() })
	if !slices.Equal(rec, []string{"fox"}) {
		t.Fatalf("enter remembers: %q", rec)
	}
	s.do(func() {
		s.w.commitRecentSearch("fox")
		s.w.commitRecentSearch("den")
		s.w.commitRecentSearch("fox")
		rec = s.w.recentSearches()
	})
	if !slices.Equal(rec, []string{"fox", "den"}) {
		t.Errorf("newest first without repeats: %q", rec)
	}
	// The list is under the field while the field is empty and has the
	// keyboard, and nowhere else.
	folders := func() (top float32) {
		s.do(func() { top = s.w.scopes.RectToRoot(s.w.scopes.ContentRect(true)).Y })
		return top
	}
	before := folders()
	shown := func(when string, want ...string) {
		t.Helper()
		var got []string
		s.do(func() {
			if !s.w.recentOpen() {
				return
			}
			field := s.w.search.RectToRoot(s.w.search.ContentRect(true))
			for i := range s.w.recent.Children() {
				row := s.w.recentRow(i)
				got = append(got, row.Label)
				if at := row.RectToRoot(row.ContentRect(true)); at.Y < field.Bottom() || at.Height < 20 || at.Width < field.Width/2 {
					t.Errorf("%s: the row %q is at %v, under the field at %v", when, row.Label, at, field)
				}
			}
		})
		if !slices.Equal(got, want) {
			t.Errorf("%s: the recent searches shown are %q, want %q", when, got, want)
		}
		if now := folders(); now != before {
			t.Errorf("%s: the folders moved from %v to %v", when, before, now)
		}
	}
	// pressRow presses a row of the list with the pointer.
	pressRow := func(i int) {
		var at geom.Point
		s.do(func() { r := s.w.recentRow(i); at = r.RectToRoot(r.ContentRect(true)).Center() })
		s.screen.Click(at)
		s.screen.Sync()
	}
	text := func() (out string) {
		s.do(func() { out = s.w.search.Text() })
		return out
	}
	clearField := func() { s.do(func() { s.w.search.SetText(""); s.w.search.Focus(); s.w.syncRecent() }) }

	shown("with a search in the field")
	clearField()
	shown("in the empty field", "fox", "den")
	s.screen.Type("a")
	shown("after typing")
	s.screen.KeyPress(unison.KeyBackspace, mod.None)
	shown("after deleting what was typed", "fox", "den")

	// Pressing one runs it.
	pressRow(1)
	if got := text(); got != "den" {
		t.Errorf("pressing the second search looks for %q, want den", got)
	}
	shown("after pressing one")

	// So do the Down key and Enter, and Up goes back to the field.
	clearField()
	s.screen.KeyPress(unison.KeyDown, mod.None)
	s.screen.KeyPress(unison.KeyUp, mod.None)
	s.screen.Type("x")
	if got := text(); got != "x" {
		t.Errorf("after Down and Up, typing gives %q in the field, want x", got)
	}
	clearField()
	s.screen.KeyPress(unison.KeyDown, mod.None)
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	if got := text(); got != "fox" {
		t.Errorf("Down and Enter look for %q, want fox", got)
	}

	// Escape closes the list, from the field or from a row, until the
	// keyboard comes back to the field.
	clearField()
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	shown("after Escape in the field")
	s.do(func() { s.w.Editor.RequestFocus() })
	s.do(func() { s.w.search.Focus() })
	shown("back in the field", "fox", "den")
	s.screen.KeyPress(unison.KeyDown, mod.None)
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	shown("after Escape on a search")

	// Hiding the sidebar takes the list with it, and showing it again brings
	// the caret and the list back.
	s.do(func() { s.w.Editor.RequestFocus() })
	s.do(func() { s.w.search.Focus() })
	shown("back in the field again", "fox", "den")
	s.do(func() { s.w.showPane("panels.sidebarCollapsed", false) })
	var over int
	s.do(func() { over = len(s.w.Win.Popups()) })
	if over != 0 {
		t.Errorf("with the sidebar hidden, %d lists are still over the window", over)
	}
	s.do(func() { s.w.showPane("panels.sidebarCollapsed", true) })
	shown("with the sidebar shown again", "fox", "den")

	// Tab goes from a row to what follows the field, and leaving the field
	// takes the list away.
	s.screen.KeyPress(unison.KeyDown, mod.None)
	s.screen.KeyPress(unison.KeyTab, mod.None)
	var onFolders bool
	s.do(func() { onFolders = s.w.scopes.Focused() })
	if !onFolders {
		t.Error("Tab from a recent search should go to the folders")
	}
	shown("with the keyboard on the folders")

	// A press on a folder chooses it at once, though the list goes.
	s.do(func() { s.w.search.Focus() })
	shown("before a press on the trash", "fox", "den")
	var trash geom.Point
	s.do(func() {
		r := s.w.scopes.RectToRoot(s.w.scopes.ContentRect(true))
		trash = geom.NewPoint(r.X+40, r.Bottom()-8)
	})
	s.screen.Click(trash)
	s.screen.Sync()
	var scope ScopeKind
	s.do(func() { scope = s.w.scope.Kind })
	if scope != ScopeTrash {
		t.Errorf("a press on the trash shows %v", scope)
	}
	shown("after a press on the trash")
}

// The status line lists the caret's block, line and column first, then the
// block's kind, the path and the block count; saving adds the time to Saved,
// and a newer release leads as a notice.
func TestStatusOrderWithSavedTimeAndUpdateNotice(t *testing.T) {
	// The notice compares with the running version, which the command sets.
	old := Version
	t.Cleanup(func() { Version = old })
	Version = "2.0.0"
	s := openVault(t, notes{"A.md": "first line\nsecond line\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 11) })
	// The order: Block Ln Col, then kind, path, block and char counts.
	var facts []string
	s.do(func() { facts = s.w.status.Facts })
	want := []string{"Block 1 \u00b7 Ln 2, Col 1", "Paragraph", "A.md", "1 blocks"}
	for i, w := range want {
		if i >= len(facts) || facts[i] != w {
			t.Fatalf("facts: %q, want start %q", facts, want)
		}
	}
	// Saving stamps the last-saved time beside Saved.
	s.do(func() {
		s.w.Editor.Doc.Edit("test", func() { s.w.Editor.Doc.Blocks[0].Text += "!" })
		s.w.saveNow()
	})
	var activity string
	s.do(func() { activity = s.w.status.Activity })
	if activity != "Saved \u00b7 just now" {
		t.Errorf("save state with its time: %q", activity)
	}
	// A newer release leads as a passive notice.
	s.do(func() { s.w.updates.noteUpdateAvailable("9.9.9", "https://example.com/r/9.9.9") })
	s.do(func() { s.w.update() })
	s.do(func() { activity = s.w.status.Activity })
	if activity != "Update available: v9.9.9 \u00b7 Saved \u00b7 just now" {
		t.Errorf("update notice leads: %q", activity)
	}
}

func TestStatusShowsLineAndColumn(t *testing.T) {
	s := openVault(t, notes{"A.md": "first line\nsecond line\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 11) }) // start of "second"
	var facts []string
	s.do(func() { facts = s.w.status.Facts })
	if !slices.Contains(facts, "Block 1 \u00b7 Ln 2, Col 1") {
		t.Errorf("status facts: %q", facts)
	}
}

// The auto-save wait is a setting, in seconds.
func TestSaveIntervalSetting(t *testing.T) {
	s := openVault(t, notes{"A.md": "text\n"})
	var d time.Duration
	s.do(func() { d = s.w.saveInterval() })
	if d != saveDelay {
		t.Fatalf("default wait: %v", d)
	}
	s.do(func() {
		s.w.prefs.set("save.interval", 9)
		d = s.w.saveInterval()
	})
	if d != 9*time.Second {
		t.Fatalf("set wait: %v", d)
	}
	s.do(func() {
		s.w.prefs.set("save.interval", 0)
		d = s.w.saveInterval()
	})
	if d != time.Duration(minSaveInterval)*time.Second {
		t.Fatalf("clamped wait: %v", d)
	}
}

// Opening a vault that cannot be written says so aloud.
func TestReadOnlyAnnounced(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Note.md"), []byte("Text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	refuseWrites(t, root)
	s := openVaultAt(t, root)
	// The live announcement for production, and the standing status text
	// a reader meets in the tree, as Kvit's read-only chip names it.
	unison.AnnounceForAccessibility("probe")
	var announced bool
	s.do(func() { announced = slices.Contains(s.screen.Announcements(), "probe") })
	if !announced {
		t.Error("announcements should reach a screen reader")
	}
	var heard bool
	s.do(func() {
		tree := s.screen.AccessibilityTree(s.w.Win.Window)
		for _, n := range tree.Nodes {
			if strings.Contains(n.Name, "reading only") || strings.Contains(n.Value, "reading only") {
				heard = true
			}
		}
	})
	if !heard {
		t.Error("no accessible node says the vault is reading only")
	}
}

// A copy has the internal type and pastes back as its text, never through
// the HTML converter.
func TestInternalFormatPastesAsText(t *testing.T) {
	s := openVault(t, notes{"A.md": "text\n"})
	const md = "```go\nfunc main() {}\n```\n"
	s.do(func() { s.w.copyRich(md) })
	s.do(func() {
		if !unison.ClipboardHasDataType(internalType) {
			t.Error("the copy should carry the internal type")
		}
		if got := unison.ClipboardGetText(); got != md {
			t.Errorf("the text: %q", got)
		}
		if _, ok := pasteRich(); ok {
			t.Error("the internal copy should not go through the converter")
		}
	})
}

// F2 renames a note in its row; Enter keeps it, Escape drops it.
func TestRenameInRow(t *testing.T) {
	s := openVault(t, notes{"Old.md": "text\n"})
	s.do(func() { s.w.list.choose(0) })
	s.do(func() { s.w.list.RequestFocus() })
	s.screen.KeyPress(unison.KeyF2, mod.None)
	var popups int
	s.do(func() { popups = len(s.w.Win.Popups()) })
	if popups != 1 {
		t.Fatalf("%d popups, want the rename field", popups)
	}
	s.screen.Type("New")
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	if got := s.listed(); !slices.Equal(got, []string{"New"}) {
		t.Fatalf("renamed list: %q", got)
	}
	if s.openTitle() != "New" {
		t.Errorf("open note follows the rename: %q", s.openTitle())
	}
	// Escape leaves the name.
	s.screen.KeyPress(unison.KeyF2, mod.None)
	s.screen.Type("XXX")
	s.screen.KeyPress(unison.KeyEscape, mod.None)
	if got := s.listed(); !slices.Equal(got, []string{"New"}) {
		t.Errorf("escaped list: %q", got)
	}
}

// The block menu exports through the export dialog, scoped to the blocks; the
// dialog opens without a scope otherwise.
func TestBlockExportOpensScopedDialog(t *testing.T) {
	s := openVault(t, notes{"A.md": "first\n\nsecond\n"})
	if s.w.Editor.OnExport == nil {
		t.Fatal("the editor should export through the window")
	}
	var id int64
	s.do(func() { id = s.w.Editor.Doc.Blocks[0].ID })
	popups := func() int {
		var n int
		s.do(func() { n = len(s.w.Win.Popups()) })
		return n
	}
	before := popups()
	s.do(func() { s.w.openExportFor([]int64{id}) })
	if got := popups(); got != before+1 {
		t.Fatalf("%d popups, want one more for the export dialog", got)
	}
	s.screen.KeyPress(unison.KeyEscape, mod.None)
}

// The typography section lists the installed fonts.
func TestInstalledFontsListed(t *testing.T) {
	options := installedFontOptions()
	if len(options) == 0 || options[0].Value != "" {
		t.Fatalf("a placeholder first: %+v", options[:min(1, len(options))])
	}
	for _, name := range unison.FontFamilies() {
		if !slices.ContainsFunc(options[1:], func(o kvitui.Option) bool { return o.Value == name }) {
			t.Fatalf("%q missing from %+v", name, options)
		}
	}
	if len(options)-1 != len(unison.FontFamilies()) {
		t.Errorf("%d options for %d families", len(options)-1, len(unison.FontFamilies()))
	}
}

// Ctrl+E is the editor's inline code while the editor has the keyboard,
// though kvit-ui gives the key to a window's search field.
func TestCtrlEIsInlineCodeInTheEditor(t *testing.T) {
	s := openVault(t, notes{"A.md": "some words here\n"})
	s.do(func() {
		s.w.Editor.FocusBlock(0, 0)
		d := s.w.Editor.Doc
		id := d.Blocks[0].ID
		d.Anchor, d.Caret = editor.Pos{Block: id, Off: 5}, editor.Pos{Block: id, Off: 10}
	})
	s.screen.KeyPress(unison.KeyE, mod.Control)
	var got string
	s.do(func() { got = s.w.Editor.Doc.Blocks[0].Text })
	if got != "some `words` here" {
		t.Fatalf("Ctrl+E on a selection: %q", got)
	}
}
