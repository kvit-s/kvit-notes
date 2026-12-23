package app

// The vault window held to kvit-ui's interface rules
// (docs/ui-guidelines/rules.md in kvit-ui): the words, dialogs, menus,
// tooltips, access keys and Tab order of each screen below, read from the open
// window (uitest.Labels), in the Windows form and in the macOS form. The
// screens of a note file on its own, and the editor's as the scenarios drive
// it, are in the command's rules_test.go.
//
// A screen a person can open that is not in ruleScreens is not read, so a new
// dialog, menu or view needs an entry there.

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-notes/editor"
	"github.com/kvit-s/kvit-notes/export"
	"github.com/kvit-s/kvit-notes/internal/screenrules"
	"github.com/kvit-s/kvit-notes/vault"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// ruleNotes is the vault the screens are read over: a note with a block of
// each kind that has a menu or a dialog, notes in folders, with tags, pinned
// and favourite, unsaved changes to recover, and earlier versions.
var ruleNotes = notes{
	"Everything.md": `---
tags: [work, start]
pinned: true
---
# Everything

A [link](https://example.com), a note [[Plan]] and one of two [[Twin]].

| Name | Age |
|---|---|
| Alice | 30 |

` + "```kanban\n## To do\n- [ ] Write the spec #docs 📅 2026-08-01\n## Done\n- [x] Set up\n```\n\n```mermaid\nflowchart TD\n    A[Start] --> B[End]\n```\n" + `
> [!note] A callout
> Its text.

![A picture](missing.png)

![](https://example.com/page)

$$x^2$$

## The end
`,
	"Reading list.md":       "---\nfavorite: true\n---\nBooks to read this **summer**, see [[Everything]]\n",
	"Ideas/Plan.md":         "---\ntags: [work]\n---\nThe plan.\n",
	"Ideas/Twin.md":         "One\n",
	"Journal/Twin.md":       "Two\n",
	".kvit/collection.json": `{"folders":{"Ideas":{"color":"#e05c5c","expanded":true}},"tagColors":{"work":"#4a90d9"}}`,
	".kvit/backups/Everything.md/20260101-090000.md": "# Everything, in January\n",
}

// longCodeNote is a note of two code blocks whose lines are longer than their
// panels, which gives each of them Wrap.
var longCodeNote = notes{"Code.md": strings.Repeat("```text\n"+strings.Repeat("one long line ", 30)+"\n```\n\n", 2)}

// ruleScreen is one screen of the vault window, and how a person comes to it.
type ruleScreen struct {
	name string
	// notes are the vault's when not ruleNotes.
	notes notes
	// open brings the screen up in a vault window with the note Everything
	// open; nil for the window as it opens.
	open func(s *session)
	// over says that open only shows something over the window, which Escape
	// closes, so that one window serves every such screen.
	over bool
	// windowsOnly says that the macOS form has no such screen: File and View
	// are in its menu bar, whose menus are read with every screen there.
	windowsOnly bool
	// window is the window to read when it is not the vault's.
	window func(s *session) *kvitui.Window
}

// dialogScreen is a dialog or a popup a method of the window opens over it.
func dialogScreen(name string, open func(w *Window)) ruleScreen {
	return ruleScreen{name: name, over: true, open: func(s *session) { s.do(func() { open(s.w) }) }}
}

// pressCommand presses a button by its words as the Windows form writes them;
// the macOS form has them in title case.
func (s *session) pressCommand(words string) {
	s.t.Helper()
	s.press(s.w.ui.CommandCase(words))
}

// settingsScreen is the settings on one of their tabs.
func settingsScreen(tab string) ruleScreen {
	return ruleScreen{name: "Settings, " + tab, over: true, open: func(s *session) {
		s.do(s.w.openSettings)
		s.pressCommand(tab)
	}}
}

// rowMenu is the menu of the first note listed, opened with a right press.
func rowMenu(s *session) {
	var p geom.Point
	s.do(func() { p = s.screen.PanelPoint(s.w.list, geom.NewPoint(40, s.w.list.rowHeight()/2)) })
	s.screen.ClickWith(p, unison.ButtonRight, mod.None)
}

// pickTwo picks the first two notes listed.
func pickTwo(s *session) {
	s.clickRow(0)
	var p geom.Point
	s.do(func() { p = s.screen.PanelPoint(s.w.list, geom.NewPoint(40, s.w.list.rowHeight()*3/2)) })
	s.screen.ClickWith(p, unison.ButtonLeft, mod.Shift)
}

// scopeMenu is the menu of a sidebar row, opened with a right press.
func scopeMenu(label string) func(s *session) {
	return func(s *session) {
		s.t.Helper()
		p := geom.Point{X: -1}
		s.do(func() {
			tops, heights := s.w.scopes.geometry()
			for i, r := range s.w.scopes.Rows {
				if r.Label == label {
					p = s.screen.PanelPoint(s.w.scopes, geom.NewPoint(60, tops[i]+heights[i]/2))
				}
			}
		})
		if p.X < 0 {
			s.t.Fatalf("no sidebar row %q", label)
		}
		s.screen.ClickWith(p, unison.ButtonRight, mod.None)
	}
}

// blockWith is the index of the first block whose Markdown has text in it,
// scrolled into view.
func blockWith(s *session, text string) int {
	s.t.Helper()
	at := -1
	s.do(func() {
		at = slices.IndexFunc(s.w.Editor.Doc.Blocks, func(b editor.Block) bool { return strings.Contains(b.Text, text) })
		if at >= 0 {
			s.w.Editor.ScrollRectIntoView(s.w.Editor.RowRect(at))
		}
	})
	if at < 0 {
		s.t.Fatalf("no block with %q", text)
	}
	return at
}

// blockMenu is the menu a right press on a part of a block opens, the part
// given by where in the editor it is.
func blockMenu(text string, where func(e *editor.Editor, i int) geom.Point) func(s *session) {
	return func(s *session) {
		s.t.Helper()
		i := blockWith(s, text)
		var p geom.Point
		s.do(func() { p = s.screen.PanelPoint(s.w.Editor, where(s.w.Editor, i)) })
		s.screen.ClickWith(p, unison.ButtonRight, mod.None)
	}
}

// gutterMenu is the block menu, from the button beside a block that shows
// while the pointer is on its row.
func gutterMenu(text string) func(s *session) {
	return func(s *session) {
		s.t.Helper()
		i := blockWith(s, text)
		var row, button geom.Point
		s.do(func() {
			r := s.w.Editor.RowRect(i)
			row = s.screen.PanelPoint(s.w.Editor, geom.NewPoint(r.X+30, r.Y+r.Height/2))
			button = s.screen.PanelPoint(s.w.Editor, s.w.Editor.PartRect(i, "menu").Center())
		})
		s.screen.MouseMove(row, mod.None)
		s.screen.Click(button)
	}
}

// calloutMenu is the menu a press on a part of a callout's title line opens.
func calloutMenu(part string) func(s *session) {
	return func(s *session) {
		s.t.Helper()
		i := blockWith(s, "Its text")
		var p geom.Point
		s.do(func() { p = s.screen.PanelPoint(s.w.Editor, s.w.Editor.PartRect(i, part).Center()) })
		s.screen.Click(p)
	}
}

// diagramMenu is the menu of a diagram, which has it in place of the block
// menu once its drawing, made away from the interface's thread, is there.
func diagramMenu(s *session) {
	s.t.Helper()
	open := blockMenu("flowchart", func(e *editor.Editor, i int) geom.Point { return e.RowRect(i).Center() })
	for range 60 {
		open(s)
		var titles []string
		s.do(func() {
			for _, m := range s.w.Win.ShownMenus() {
				titles = append(titles, m.Title)
			}
		})
		if slices.Contains(titles, "Diagram") {
			return
		}
		s.closePopups()
		time.Sleep(50 * time.Millisecond)
	}
	s.t.Fatal("the diagram was not drawn within three seconds")
}

// closePopups closes what is open over the window, with Escape.
func (s *session) closePopups() {
	s.t.Helper()
	for range 10 {
		var open int
		s.do(func() { open = len(s.w.Win.Popups()) })
		if open == 0 {
			return
		}
		s.screen.KeyPress(unison.KeyEscape, mod.None)
		s.screen.Sync()
	}
	s.t.Fatal("Escape does not close what is open over the window")
}

var ruleScreens = []ruleScreen{
	{name: "the vault window"},
	{name: "an empty vault", notes: notes{}},
	{name: "a folder", open: func(s *session) { s.clickScope("Ideas") }},
	{name: "a tag", open: func(s *session) { s.clickScope("#work") }},
	{name: "the outline and backlinks", open: func(s *session) {
		s.do(func() { s.w.showPane("view.outline", true); s.w.showPane("view.backlinks", true) })
	}},
	{name: "the outline's heading levels", open: func(s *session) {
		s.do(func() { s.w.showPane("view.outline", true) })
		s.press("H…")
	}},
	{name: "focus mode", open: func(s *session) { s.do(s.w.toggleFocus) }},
	{name: "notes picked", open: pickTwo},
	{name: "search results", open: func(s *session) {
		s.do(func() { s.w.search.SetText("plan"); s.w.refreshList() })
	}},
	{name: "recent searches", open: func(s *session) {
		s.do(func() { s.w.commitRecentSearch("plan"); s.w.search.Focus() })
	}},
	dialogScreen("find", func(w *Window) { w.openFind(false) }),
	dialogScreen("find and replace", func(w *Window) { w.openFind(true) }),
	{name: "find in the selection", open: func(s *session) {
		s.do(func() { s.w.Editor.RequestFocus(); s.w.Editor.FocusBlock(0, 0) })
		s.screen.KeyPress(unison.KeyDown, mod.Shift)
		s.do(func() { s.w.openFind(true) })
	}},
	{name: "the formatting bar", open: func(s *session) {
		s.do(func() { s.w.Editor.RequestFocus(); s.w.Editor.FocusBlock(0, 0) })
		s.screen.KeyPress(unison.KeyEnd, mod.Shift)
	}},
	{name: "code blocks with a long line, one of them wrapped", notes: longCodeNote, open: func(s *session) {
		s.do(func() { s.w.openNote(s.w.Vault.Find("Code.md")) })
		var p geom.Point
		s.do(func() { p = s.screen.PanelPoint(s.w.Editor, s.w.Editor.PartRect(1, "wrap").Center()) })
		s.screen.Click(p)
		s.do(func() {
			e := s.w.Editor
			if e.PartRect(0, "wrap").Empty() || !e.CodeWrapped(e.Doc.Blocks[1].ID) || e.Doc.Dirty {
				s.t.Errorf("the first block's Wrap is at %v, the second is wrapped: %v, the note is changed: %v",
					e.PartRect(0, "wrap"), e.CodeWrapped(e.Doc.Blocks[1].ID), e.Doc.Dirty)
			}
		})
	}},

	{name: "the notice of unsaved changes recovered", notes: notes{"A.md": "Text\n", ".kvit/recovery/A.md": "Newer text\n"}},
	{name: "the notice that a note was changed", open: func(s *session) {
		s.do(func() { s.w.offerTheirs() })
	}},
	{name: "the status bar with an update", open: func(s *session) {
		old := Version
		s.t.Cleanup(func() { Version = old })
		Version = "2.0.0"
		s.do(func() {
			s.w.updates.noteUpdateAvailable("9.9.9", "https://example.com/r/9.9.9")
			s.w.update()
		})
	}},

	{name: "the File menu", over: true, windowsOnly: true, open: func(s *session) { s.do(func() { s.w.toolbar.OpenMenu(unison.KeyF) }) }},
	{name: "the View menu", over: true, windowsOnly: true, open: func(s *session) { s.do(func() { s.w.toolbar.OpenMenu(unison.KeyV) }) }},
	{name: "the Insert menu", over: true, open: func(s *session) { s.do(func() { s.w.toolbar.OpenMenu(unison.KeyI) }) }},
	{name: "the toolbar's text color menu", over: true, open: func(s *session) { s.press("A") }},
	{name: "the toolbar's groups menu", over: true, open: func(s *session) { s.do(s.w.toolbar.customize) }},
	{name: "a note's menu", over: true, open: rowMenu},
	{name: "a folder's menu", over: true, open: scopeMenu("Ideas")},
	{name: "a tag's menu", over: true, open: scopeMenu("#work")},
	{name: "a trashed note's menu", open: func(s *session) {
		s.do(func() { s.w.trash(s.w.Vault.Find("Reading list.md")) })
		s.clickScope("Trash")
		s.clickRow(0)
		rowMenu(s)
	}},
	{name: "a paragraph's menu", over: true, open: blockMenu("The end", func(e *editor.Editor, i int) geom.Point { return e.TextPoint(i, 3) })},
	{name: "a link's menu", over: true, open: blockMenu("[link]", func(e *editor.Editor, i int) geom.Point { return e.TextPoint(i, 5) })},
	{name: "a table's menu", over: true, open: blockMenu("Alice", func(e *editor.Editor, i int) geom.Point { return e.PartRect(i, "cell").Center() })},
	{name: "a card's menu", over: true, open: blockMenu("To do", func(e *editor.Editor, i int) geom.Point {
		card := e.BoardPart(i, "card", 0, 0)
		return geom.NewPoint(card.Center().X, card.Y+10)
	})},
	{name: "a picture's menu", over: true, open: gutterMenu("missing.png")},
	{name: "a web page card's menu", over: true, open: gutterMenu("example.com/page")},
	{name: "a diagram's menu", over: true, open: diagramMenu},
	{name: "a callout's menu", over: true, open: gutterMenu("Its text")},
	{name: "a callout's types", over: true, open: calloutMenu("type")},
	{name: "a callout's colors", over: true, open: calloutMenu("color")},
	{name: "the notes an ambiguous link names", over: true, open: func(s *session) {
		s.do(func() { s.w.followLink(editor.LinkRef{Wiki: true, Target: "Twin"}) })
	}},

	settingsScreen("Appearance"),
	settingsScreen("Typography"),
	settingsScreen("General"),
	settingsScreen("This vault"),
	{name: "Settings, This vault, which cannot be written", open: func(s *session) {
		s.do(func() { s.w.Vault.ReadOnly = true; s.w.openSettings() })
		s.pressCommand("This vault")
	}},
	{name: "Settings, General with a tray", open: func(s *session) {
		s.withTray()
		s.do(s.w.openSettings)
		s.press("General")
	}},
	dialogScreen("Keyboard shortcuts", (*Window).openShortcuts),
	dialogScreen("the quick switcher", (*Window).openSwitcher),
	dialogScreen("document statistics", (*Window).openStatistics),
	dialogScreen("Writing goal", (*Window).openGoal),
	dialogScreen("Manage templates", (*Window).openTemplates),
	{name: "New template", over: true, open: func(s *session) { s.do(s.w.openTemplates); s.pressCommand("New…") }},
	{name: "Save note as template", over: true, open: func(s *session) { s.do(s.w.openTemplates); s.pressCommand("Save current note…") }},
	dialogScreen("Export", (*Window).openExport),
	dialogScreen("Export of blocks", func(w *Window) { w.openExportFor([]int64{w.Editor.Doc.Blocks[0].ID}) }),
	dialogScreen("Import", (*Window).openImport),
	dialogScreen("Confirm import", func(w *Window) {
		w.confirmImport(export.DryRun{Files: 3, Folders: 1, Collisions: 2}, "the top level", nil)
	}),
	dialogScreen("Earlier versions", (*Window).openBackups),
	{name: "renaming a note in its row", over: true, open: func(s *session) { s.do(func() { s.w.askRename(s.w.open) }) }},
	dialogScreen("Rename note", func(w *Window) { w.askName("Rename note", "Plan", nil) }),
	dialogScreen("Rename folder", func(w *Window) { w.askRenameFolder("Ideas") }),
	dialogScreen("Update links", func(w *Window) { w.askUpdateLinks(2, 1, nil) }),
	dialogScreen("Move a note to the trash", func(w *Window) { w.confirmTrash(w.open) }),
	dialogScreen("Move a folder to the trash", func(w *Window) { w.confirmTrashFolder("Ideas") }),
	{name: "Move notes to the trash", open: func(s *session) {
		pickTwo(s)
		s.do(s.w.confirmTrashPicked)
	}},
	dialogScreen("Delete a note for good", func(w *Window) { w.confirmDeleteForever(vault.Trashed{Title: "Plan"}) }),
	{name: "Empty the trash", open: func(s *session) {
		s.do(func() { s.w.trash(s.w.Vault.Find("Reading list.md")); s.w.confirmEmptyTrash() })
	}},
	dialogScreen("Edit Tag", func(w *Window) { w.askRenameTag("work") }),
	{name: "Merge Tags", over: true, open: func(s *session) {
		s.do(func() { s.w.askRenameTag("work") })
		s.screen.KeyPress(unison.KeyA, mod.OSMenuCommand())
		s.screen.Type("start\n")
	}},
	dialogScreen("Delete Tag", func(w *Window) { w.confirmDeleteTag("work") }),
	dialogScreen("Insert Link", func(w *Window) { w.Editor.FocusBlock(0, 0); w.openLinkDialog() }),
	dialogScreen("Edit Link", func(w *Window) { w.Editor.FocusBlock(1, 4); w.openLinkDialog() }),
	{name: "Edit Link without a URL", over: true, open: func(s *session) {
		s.do(func() { s.w.Editor.FocusBlock(1, 4); s.w.openLinkDialog() })
		s.screen.Sync()
		s.screen.KeyPress(unison.KeyA, mod.OSMenuCommand())
		s.screen.KeyPress(unison.KeyBackspace, mod.None)
		s.pressCommand("Update link")
	}},
	dialogScreen("Edit Embed", func(w *Window) { w.editEmbed(0, "https://example.com/page") }),
	dialogScreen("Replace all", func(w *Window) {
		w.openFind(true)
		w.finder.query.SetText("the")
		w.finder.recompute(true)
		w.finder.replaceAll()
	}),
	{name: "Card details", over: true, open: func(s *session) {
		i := blockWith(s, "To do")
		s.do(func() { s.w.Editor.OpenCardDetails(i, 0, 0) })
	}},
	{name: "a card's due date", over: true, open: func(s *session) {
		i := blockWith(s, "To do")
		s.do(func() { s.w.Editor.OpenDuePicker(i, 0, 0) })
	}},
	{name: "quick capture", open: func(s *session) { s.do(s.w.openCapture) },
		window: func(s *session) *kvitui.Window { return s.w.capture }},
}

// TestScreensFollowTheInterfaceRules fails for a problem that
// knownScreenProblems does not list, and for an entry there that no problem
// matches any more, so the list only gets shorter.
func TestScreensFollowTheInterfaceRules(t *testing.T) {
	var readings screenrules.Readings
	read := func(s *session, scr ruleScreen) {
		s.t.Helper()
		if scr.open != nil {
			scr.open(s)
		}
		s.screen.Sync()
		s.do(func() {
			win := s.w.Win
			if scr.window != nil {
				win = scr.window(s)
			}
			if scr.over && len(win.Popups()) == 0 {
				s.t.Error("nothing opened over the window")
			}
			readings.Read(scr.name, win)
		})
	}
	open := func(t *testing.T, form kvitui.Form, n notes) *session {
		t.Helper()
		root := t.TempDir()
		if n == nil {
			writeNotes(t, root, ruleNotes)
		}
		writeNotes(t, root, n)
		s := openVaultIn(t, root, form)
		if n == nil {
			s.do(func() { s.w.openNote(s.w.Vault.Find("Everything.md")) })
		}
		return s
	}
	for _, form := range screenrules.Forms {
		var screens []ruleScreen
		for _, scr := range ruleScreens {
			if !scr.windowsOnly || form == kvitui.FormWindows {
				screens = append(screens, scr)
			}
		}
		t.Run(form.String()+" form", func(t *testing.T) {
			t.Run("over one window", func(t *testing.T) {
				s := open(t, form, nil)
				for _, scr := range screens {
					if scr.over {
						t.Run(scr.name, func(t *testing.T) {
							s.t = t
							read(s, scr)
							s.closePopups()
						})
					}
				}
			})
			for _, scr := range screens {
				if !scr.over {
					t.Run(scr.name, func(t *testing.T) { read(open(t, form, scr.notes), scr) })
				}
			}
		})
	}
	if t.Failed() {
		// A screen that did not open leaves its problems out, and entries of
		// the list would seem to be gone.
		return
	}
	readings.Report(t, knownScreenProblems...)
}

// knownScreenProblems are the problems the screens are known to have, as the
// test prints them, up to the colon after the words.
var knownScreenProblems = slices.Concat(
	screenrules.Shared,

	// The sidebar, the note list and the note's own row of tags.
	screenrules.Each("WRD-1: symbol button", "Newest first", "Earlier versions of this note"),
	screenrules.Each("WRD-2: symbol button", "Hide the note list", "Earlier versions of this note"),
	screenrules.Each("WRD-3: symbol button", "Hide the sidebar", "Hide the note list", "Empty the trash"),
	screenrules.Each("PTR-14: symbol button", "Remove work", "Remove start"),
	screenrules.Each("CMD-22: button", "H…"),
	screenrules.Each("WRD-1: button", "H…"),

	// The bar over the note list while notes are picked.
	screenrules.Each("WRD-2: symbol button", "Pin or unpin the notes picked", "Add the notes picked to favorites, or take them off",
		"Tag the notes picked", "Move the notes picked to the trash"),
	screenrules.Each("WRD-3: symbol button", "Pin or unpin the notes picked", "Add the notes picked to favorites, or take them off",
		"Tag the notes picked", "Move the notes picked to the trash", "Clear the pick"),

	// The find bar, and the notice that a note was changed.
	screenrules.Each("CMD-22: button", "Aa", "ab", ".*", "AB"),
	screenrules.Each("KEY-15 (Windows form): control", ".*"),
	screenrules.Each("WRD-1: button", "All"),
	screenrules.Each("WRD-6 (Windows form): button", "Replace All"),
	screenrules.Each("WRD-2: button", "Load the other version"),
	screenrules.Each("WRD-3: button", "Load the other version"),

	// The File and View menus.
	screenrules.Each(`WRD-1: menu "File", line`, "Manage templates…", "Quick capture note…", "Keyboard shortcuts…"),
	screenrules.Each(`WRD-2: menu "File", line`, "Open Folder in New Window…"),
	screenrules.Each(`WRD-6 (Windows form): menu "File", line`, "Open File…", "Open Folder…", "Open Folder in New Window…", "Save As…", "Open Recent"),
	screenrules.Each(`WRD-1: menu "View", line`, "Sidebar", "Outline", "Backlinks", "Focus mode", "Typewriter mode",
		"Status bar", "Equation numbers", "Reduced motion", "Focus editor"),
	screenrules.Each(`WRD-1: menu "View", line "Theme", line`, "Light", "Dark", "Sepia", "High contrast", "System"),

	// The toolbar's menus.
	screenrules.Each(`CMD-13: menu`, "Insert block"),
	screenrules.Each(`WRD-1: menu "Insert block", line`, "Text", "Bulleted List", "Numbered List", "To-do", "Callout", "Divider", "Table", "Math Block", "Image"),
	screenrules.Each(`WRD-6 (Windows form): menu "Insert block", line`, "Bulleted List", "Numbered List", "Code Block", "Math Block"),
	screenrules.Each(`WRD-1: menu "Text color", line`, "Red", "Orange", "Green", "Blue", "Purple", "Pink"),
	screenrules.Each(`WRD-1: menu "Toolbar", line`, "Formatting"),
	screenrules.Each(`WRD-1 (Windows form): menu "Toolbar", line`, "Menus and history"),
	screenrules.Each(`WRD-1 (macOS form): menu "Toolbar", line`, "History"),

	// The menus of a folder, a tag and a trashed note.
	screenrules.Each(`CMD-12 (Windows form): menu "Folder", line`, "Color"),
	screenrules.Each(`WRD-1: menu "Folder", line "Color", line`, "Red", "Amber", "Green", "Blue", "Purple", "Pink"),
	screenrules.Each(`CMD-12 (Windows form): menu "Tag", line`, "Color"),
	screenrules.Each(`WRD-1: menu "Tag", line "Color", line`, "Red", "Amber", "Green", "Blue", "Purple", "Pink"),
	screenrules.Each(`WRD-1: menu "Trash", line`, "Put back"),

	// The menus in the note: of text, a table, a card, a picture, a web page
	// card, a diagram and a callout.
	screenrules.Each(`WRD-2: menu "Text", line`, "Paste as plain text"),
	screenrules.Each(`WRD-1: menu "Text", line "Formatting", line`, "Inline code"),
	screenrules.Each(`CMD-12: menu "Text", line`, "Block"),
	screenrules.Each(`CMD-12: menu "Text", line "Block", line`, "Copy as", "Turn into", "Align", "Drop cap"),
	screenrules.Each(`CMD-13: menu "Text", line "Block", line`, "Turn into"),
	screenrules.Each(`WRD-6 (Windows form): menu "Text", line "Block", line "Turn into", line`, "Bulleted List", "Numbered List"),
	screenrules.Each(`WRD-1: menu "Text", line "Block", line`, "Indent", "Outdent"),
	screenrules.Each(`WRD-1: menu "Text", line "Block", line "Align", line`, "Left", "Center", "Right"),
	screenrules.Each(`WRD-1: menu "Text", line "Block", line "Drop cap", line`, "None", "2 lines", "3 lines", "5 lines"),
	screenrules.Each(`WRD-1: menu "Table", line "Alignment", line`, "None", "Left", "Center", "Right"),
	screenrules.Each(`WRD-1: menu "Card", line`, "Labels and due date…"),
	screenrules.Each(`WRD-2: menu "Card", line`, "Labels and due date…"),
	screenrules.Each(`WRD-1: menu "Block", line "Image effects", line`, "Rounded", "Shadow", "Border", "Plain"),
	screenrules.Each(`WRD-1: menu "Block", line "Embed size", line`, "Default", "320 px", "480 px", "640 px"),
	screenrules.Each(`CMD-12: menu "Diagram", line`, "Shape"),
	screenrules.Each(`CMD-13: menu "Diagram", line`, "Shape"),
	screenrules.Each(`WRD-1: menu "Diagram", line "Shape", line`, "Rectangle", "Rounded", "Stadium", "Subroutine", "Cylinder",
		"Circle", "Decision", "Hexagon", "Parallelogram", "Trapezoid"),
	screenrules.Each(`WRD-1: menu "Diagram", line "Edge style", line`, "Solid", "Dotted", "Thick"),
	screenrules.Each(`WRD-1: menu "Diagram", line "Color", line`, "Red", "Orange", "Yellow", "Green", "Blue", "Purple", "Gray"),
	screenrules.Each(`WRD-1: menu "Callout type", line`, "Info", "Tip", "Success", "Warning", "Error", "Toggle"),
	screenrules.Each(`WRD-1: menu "Callout color", line`, "Red", "Amber", "Green", "Blue", "Purple", "Pink", "Default for this type"),
	screenrules.Each(`WRD-2: menu "Callout color", line`, "Default for this type"),

	// Settings: the notes under Load remote content and Check for updates.
	[]string{"WRD-22: text under a control: 44 words", "WRD-22: text under a control: 26 words"},

	// The calendar of a card's due date, which has a button for each day.
	screenrules.Each("CMD-22: button", calendarButtons...),
	screenrules.Each("WRD-1: button", calendarButtons...),
	screenrules.Each("KEY-15 (Windows form): control", "‹", "›"),
	screenrules.Each("KEY-15 (Windows form): control", calendarButtons[12:]...),
)

// calendarButtons are the calendar's: the month before and after, and the
// days of the month it opens on.
var calendarButtons = func() []string {
	buttons := []string{"‹", "›"}
	for day := 1; day <= 31; day++ {
		buttons = append(buttons, strconv.Itoa(day))
	}
	return buttons
}()
