package app

// The menu bar on the macOS form. On a Mac it is the system's menu bar; on
// the macOS form elsewhere, as here, kvit-ui draws the same menus in the
// window, so they can be read and opened in a test. The Windows form has no
// bar: File and View are the toolbar's buttons there.

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-notes/editor"
	"github.com/kvit-s/kvit-notes/internal/screenrules"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
)

// toolbarGroups are the lines of the menu a right press on the toolbar
// shows, which shows and hides its groups.
func toolbarGroups(s *session) []string {
	var lines []string
	s.do(s.w.toolbar.customize)
	s.do(func() {
		if menus := s.w.Win.ShownMenus(); len(menus) > 0 {
			for _, it := range menus[len(menus)-1].Items {
				words, _, _ := kvitui.AccessText(it.Text)
				lines = append(lines, words)
			}
		}
	})
	s.screen.KeyPress(unison.KeyEscape, 0)
	return lines
}

// openVaultOnMac opens a new vault of notes on the macOS form.
func openVaultOnMac(t *testing.T, n notes) *session {
	t.Helper()
	root := t.TempDir()
	writeNotes(t, root, n)
	return openVaultIn(t, root, kvitui.FormMac)
}

// barMenu is the menu of a title on a window's bar, its lines made now.
func barMenu(t *testing.T, s *session, w *Window, title string) kvitui.BarMenu {
	t.Helper()
	var found kvitui.BarMenu
	var titles []string
	s.do(func() {
		bar := w.Win.MenuBar()
		if bar == nil {
			t.Fatal("the window has no menu bar")
		}
		for _, m := range bar.Menus() {
			words, _, _ := kvitui.AccessText(m.Title)
			titles = append(titles, words)
			if words == title {
				found = m
			}
		}
	})
	if found.Title == "" {
		t.Fatalf("no menu %q on the bar, which has %q", title, titles)
	}
	return found
}

// lineTexts are the words of a menu's lines that are not commands, without
// separators.
func lineTexts(items []kvitui.MenuItem) []string {
	var out []string
	for _, it := range items {
		if !it.Separator && it.Command == nil {
			words, _, _ := kvitui.AccessText(it.Text)
			out = append(out, words)
		}
	}
	return out
}

// hasCommand reports whether a menu has a line for a standard command.
func hasCommand(items []kvitui.MenuItem, std kvitui.StdCommand) bool {
	return slices.ContainsFunc(items, func(it kvitui.MenuItem) bool { return it.Command != nil && it.Command.Std == std })
}

// lineOf is the line with these words, or nil; a line's "…", typed or
// added for Asks, is left out of its words.
func lineOf(items []kvitui.MenuItem, words string) *kvitui.MenuItem {
	for i, it := range items {
		if w, _, _ := kvitui.AccessText(it.Text); strings.TrimSuffix(w, "…") == words && !it.Separator {
			return &items[i]
		}
	}
	return nil
}

// On the macOS form each vault window has a menu bar: the app menu with
// Settings and Quit, File without Settings, Edit, View and Window. Each
// window's bar makes its File lines from its own folder, when the menu
// opens: the lines show what is true then, and act on that window.
func TestMacMenuBar(t *testing.T) {
	s := openVaultOnMac(t, notes{"Alpha note.md": "Alpha\n", ".kvit/templates/Alpha plan.md": "# {{title}}\n"})
	var titles []string
	s.do(func() {
		for _, m := range s.w.Win.MenuBar().Menus() {
			words, _, _ := kvitui.AccessText(m.Title)
			titles = append(titles, words)
		}
	})
	if len(titles) < 5 || !slices.Equal(titles[1:], []string{"File", "Edit", "View", "Window"}) {
		t.Fatalf("the bar's menus are %q, want the app menu, File, Edit, View and Window", titles)
	}
	var app []kvitui.MenuItem
	s.do(func() { app = s.w.Win.MenuBar().Menus()[0].Items })
	if !hasCommand(app, kvitui.StdSettings) || !hasCommand(app, kvitui.StdQuit) {
		t.Error("the app menu should hold Settings and Quit")
	}
	file := barMenu(t, s, s.w, "File")
	if lineOf(file.Items, "Settings") != nil {
		t.Errorf("Settings is in the app menu, so not in File: %q", lineTexts(file.Items))
	}
	for _, words := range []string{"Open File", "Save", "Open Recent", "New from template", "Export", "Keyboard shortcuts"} {
		if lineOf(file.Items, words) == nil {
			t.Errorf("File has no %q: %q", words, lineTexts(file.Items))
		}
	}
	edit := barMenu(t, s, s.w, "Edit").Items
	for i, c := range []kvitui.StdCommand{kvitui.StdUndo, kvitui.StdRedo, kvitui.StdCut, kvitui.StdCopy, kvitui.StdPaste, kvitui.StdSelectAll} {
		if !hasCommand(edit, c) {
			t.Errorf("Edit has no line for the %s command", []string{"Undo", "Redo", "Cut", "Copy", "Paste", "Select all"}[i])
		}
	}
	if lineOf(barMenu(t, s, s.w, "View").Items, "Outline") == nil {
		t.Error("View has no Outline")
	}
	var buttons []string
	s.do(func() {
		for key, b := range s.w.toolbar.menus {
			if key == unison.KeyF || key == unison.KeyV {
				buttons = append(buttons, b.Text)
			}
		}
	})
	if len(buttons) > 0 {
		t.Errorf("the toolbar should leave out the menus the bar has: %q", buttons)
	}
	if groups := toolbarGroups(s); len(groups) == 0 || groups[0] != "History" {
		t.Errorf("with File and View in the bar, the toolbar's first group is Back and Forward, named History: %q", groups)
	}

	// A second window, on another folder with its own template, opened
	// after the first window's bar was made.
	rootB := t.TempDir()
	writeNotes(t, rootB, notes{"Beta note.md": "Beta\n", ".kvit/templates/Beta plan.md": "# {{title}}\n"})
	var b *Window
	s.do(func() {
		var err error
		if b, err = OpenVault(s.w.ui, rootB); err != nil {
			t.Fatal(err)
		}
	})
	t.Cleanup(func() { s.do(func() { b.Win.AttemptClose() }) })
	templates := func(w *Window) []string {
		line := lineOf(barMenu(t, s, w, "File").Items, "New from template")
		if line == nil {
			t.Fatal("File has no New from template")
		}
		return lineTexts(line.Items)
	}
	if got := templates(s.w); !slices.Equal(got, []string{"Alpha plan"}) {
		t.Errorf("the first window's templates are %q, want its own folder's", got)
	}
	if got := templates(b); !slices.Equal(got, []string{"Beta plan"}) {
		t.Errorf("the second window's templates are %q, want its own folder's", got)
	}
	recent := lineOf(barMenu(t, s, s.w, "File").Items, "Open Recent")
	if !slices.Contains(lineTexts(recent.Items), rootB) {
		t.Errorf("Open Recent on the first window's bar, made as it opens, should list the folder opened since: %q",
			lineTexts(recent.Items))
	}

	// A template chosen from the first window's bar makes the note in the
	// first window's folder.
	alpha := lineOf(lineOf(barMenu(t, s, s.w, "File").Items, "New from template").Items, "Alpha plan")
	s.do(alpha.OnSelect)
	if s.openTitle() != "Alpha plan" || !s.exists("Alpha plan.md") {
		t.Errorf("the note from the template: open is %q, in the first folder %v", s.openTitle(), s.exists("Alpha plan.md"))
	}

	// The built-in templates are written only into a folder that has none,
	// when its window opens.
	if s.exists(filepath.Join(".kvit", "templates", "Daily Journal.md")) {
		t.Error("a folder with templates of its own should not get the built-in ones")
	}
}

// The Edit commands on the macOS form's bar reach the editor: their keys,
// which the window takes before the editor sees them, mean in the editor
// what they mean without a bar, and their lines are enabled while the
// editor has the keyboard. The editor reads Command as Ctrl on Linux, so
// Cmd+Z here undoes only by way of the bar's command.
func TestMacMenuBarEditCommands(t *testing.T) {
	s := openVaultOnMac(t, notes{"A.md": "Alpha\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, len("Alpha")) })
	s.screen.Type(" beta")
	if got := s.editorText(); got != "Alpha beta" {
		t.Fatalf("typed: %q", got)
	}
	s.screen.KeyPress(unison.KeyZ, mod.Command)
	if got := s.editorText(); got != "Alpha" {
		t.Errorf("Cmd+Z should undo the typing in the editor: %q", got)
	}
	s.screen.KeyPress(unison.KeyZ, mod.Command|mod.Shift)
	if got := s.editorText(); got != "Alpha beta" {
		t.Errorf("Cmd+Shift+Z should redo it: %q", got)
	}
	s.screen.KeyPress(unison.KeyA, mod.Command)
	var selected bool
	s.do(func() {
		d := s.w.Editor.Doc
		selected = d.Anchor.Off == 0 && d.Caret.Off == len("Alpha beta")
	})
	if !selected {
		t.Error("Cmd+A should select the block's text")
	}
	// A text selection shows the formatting bar, a popup, and kvit-ui leaves
	// a window's command keys to the control with the keyboard while one is
	// open: on a Mac the editor then takes Cmd+C itself. Escape twice
	// selects the block instead, with no popup.
	s.screen.KeyPress(unison.KeyEscape, 0)
	s.screen.KeyPress(unison.KeyEscape, 0)
	s.screen.KeyPress(unison.KeyC, mod.Command)
	var copied string
	s.do(func() { copied = unison.ClipboardGetText() })
	if copied != "Alpha beta" {
		t.Errorf("Cmd+C on the selected block should copy it: %q", copied)
	}

	// The Undo line, as the Edit menu shows it when it opens.
	undoEnabled := func() (enabled bool) {
		edit := -1
		s.do(func() {
			for i, m := range s.w.Win.MenuBar().Menus() {
				if words, _, _ := kvitui.AccessText(m.Title); words == "Edit" {
					edit = i
				}
			}
			s.w.Win.MenuBar().OpenMenu(edit)
		})
		s.do(func() {
			shown := s.w.Win.ShownMenus()
			if len(shown) == 0 {
				t.Fatal("Edit did not open")
			}
			for _, it := range shown[len(shown)-1].Items {
				if it.Command != nil && it.Command.Std == kvitui.StdUndo {
					enabled = !it.Disabled
				}
			}
		})
		s.screen.KeyPress(unison.KeyEscape, 0)
		return enabled
	}
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	if !undoEnabled() {
		t.Error("Undo should be enabled while the editor has the keyboard")
	}
	s.do(func() { s.w.list.RequestFocus() })
	if undoEnabled() {
		t.Error("Undo should be disabled with the keyboard in the note list, which has nothing to undo")
	}
}

// On the Windows form, which Linux takes, a window has no menu bar: File
// and View are the toolbar's buttons, File with Settings, and the editor
// takes Ctrl+Z itself.
func TestNoMenuBarOnWindowsForm(t *testing.T) {
	root := t.TempDir()
	writeNotes(t, root, notes{"A.md": "Alpha\n"})
	s := openVaultIn(t, root, kvitui.FormWindows)
	var bar *kvitui.MenuBar
	s.do(func() { bar = s.w.Win.MenuBar() })
	if bar != nil {
		t.Error("a window on the Windows form should have no menu bar")
	}
	s.press("File")
	var shown []string
	var capture kvitui.MenuItem
	s.do(func() {
		if menus := s.w.Win.ShownMenus(); len(menus) > 0 {
			for _, it := range menus[len(menus)-1].Items {
				words, _, _ := kvitui.AccessText(it.Text)
				shown = append(shown, words)
				if strings.HasPrefix(words, "Quick capture") {
					capture = it
				}
			}
		}
	})
	// A line that asks for more before acting shows "…", which kvit-ui adds
	// for Asks.
	for _, words := range []string{"Save As…", "Quick capture note…", "Export…", "Settings…", "Keyboard shortcuts…"} {
		if !slices.Contains(shown, words) {
			t.Errorf("the toolbar's File should show %q: %q", words, shown)
		}
	}
	if capture.Key.KeyCode != unison.KeyN || capture.Key.Modifiers != mod.OSMenuCommand()|mod.Option {
		t.Errorf("Quick capture should show its key, Ctrl+Alt+N here: %v", capture.Key)
	}
	s.screen.KeyPress(unison.KeyEscape, 0)
	if groups := toolbarGroups(s); len(groups) == 0 || groups[0] != "Menus and history" {
		t.Errorf("the toolbar's first group holds File, View, Back and Forward: %q", groups)
	}
	s.do(func() { s.w.Editor.FocusBlock(0, len("Alpha")) })
	s.screen.Type(" beta")
	s.screen.KeyPress(unison.KeyZ, mod.Control)
	if got := s.editorText(); got != "Alpha" {
		t.Errorf("Ctrl+Z should undo the typing: %q", got)
	}
}

// Settings in the app menu opens over the window in front, and Quit closes
// the window, which saves its note, and ends the app.
func TestMacAppMenuSettingsAndQuit(t *testing.T) {
	s := openVaultOnMac(t, notes{"A.md": "The old fox\n"})
	var app []kvitui.MenuItem
	s.do(func() { app = s.w.Win.MenuBar().Menus()[0].Items })
	run := func(c kvitui.StdCommand) {
		for _, it := range app {
			if it.Command != nil && it.Command.Std == c {
				s.do(it.Command.Run)
				return
			}
		}
		t.Fatalf("the app menu has no line for the %v command", c)
	}
	run(kvitui.StdSettings)
	var dialogs []string
	s.do(func() {
		for _, p := range s.w.Win.Popups() {
			if d, ok := p.Panel.(*kvitui.Dialog); ok {
				dialogs = append(dialogs, d.Title)
			}
		}
	})
	if !slices.Contains(dialogs, "Settings") {
		t.Errorf("Settings from the app menu opened %q, want the Settings dialog", dialogs)
	}

	s.screen.KeyPress(unison.KeyEscape, mod.None)
	run(kvitui.StdQuit)
	select {
	case <-s.screen.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("Quit from the app menu did not end the app")
	}
}

// On the macOS form find and replace is Cmd+Option+F, kvit-ui's standard
// Replace there, and Cmd+H is left to the system, which hides the app. Here
// Ctrl stands for Cmd, as OSMenuCommand does away from a Mac.
func TestReplaceKeyOnMacForm(t *testing.T) {
	s := openVaultOnMac(t, notes{"A.md": "The old fox\n"})
	s.do(func() { s.w.Editor.FocusBlock(0, 0) })
	s.screen.KeyPress(unison.KeyH, mod.Control)
	s.screen.Sync()
	var open, replace bool
	state := func() {
		s.do(func() {
			open, _ = s.w.FindOpen()
			replace = s.w.finder != nil && s.w.finder.replaceRow.Parent() != nil
		})
	}
	state()
	if open {
		t.Error("Cmd+H opened the find bar on the macOS form, where it hides the app")
	}
	s.screen.KeyPress(unison.KeyF, mod.Control|mod.Option)
	s.screen.Sync()
	state()
	if !open || !replace {
		t.Errorf("Cmd+Option+F: find bar open %v, replace row shown %v; want both", open, replace)
	}
}

// File's lines are made each time the menu opens: a template added to the
// vault is in New from template the next time.
func TestMacMenuBarFileFollowsTheVault(t *testing.T) {
	s := openVaultOnMac(t, notes{"A.md": "The old fox\n"})
	templates := func() []string {
		line := lineOf(barMenu(t, s, s.w, "File").Items, "New from template")
		if line == nil {
			t.Fatal("File has no New from template")
		}
		return lineTexts(line.Items)
	}
	if got := templates(); len(got) != 3 {
		t.Fatalf("New from template lists %q, want the three built-in templates", got)
	}
	if err := s.w.Vault.WriteTemplate("Reading list", "# {{title}}\n"); err != nil {
		t.Fatal(err)
	}
	if got := templates(); len(got) != 4 || !slices.Contains(got, "Reading list") {
		t.Errorf("after a template was added, New from template lists %q", got)
	}
}

// With the Edit commands on the bar the window takes their keys first and
// hands them to the editor, which does what the keys do: select all, copy,
// cut and undo. Here the macOS form's Cmd is mod.Command; the editor's own
// key handling away from a Mac answers Ctrl, so only the handlers can act.
// The format bar is off: shown over a selection, it is a popup that leaves
// every key to the editor, which on a Mac answers Cmd itself, and the
// system's menu takes Cmd+C, Cmd+X and Cmd+V before the window does.
func TestMacEditKeysReachTheEditor(t *testing.T) {
	s := openVaultOnMac(t, notes{"A.md": "The old fox\n"})
	s.do(func() {
		s.w.Editor.FormatBar = false
		s.w.Editor.FocusBlock(0, 0)
	})
	unison.ClipboardSetText("")
	text := func() string {
		var out string
		s.do(func() { out = s.w.Editor.Doc.Blocks[0].Text })
		return out
	}
	s.screen.KeyPress(unison.KeyA, mod.Command)
	s.screen.KeyPress(unison.KeyC, mod.Command)
	s.screen.Sync()
	if got := unison.ClipboardGetText(); got != "The old fox" {
		t.Errorf("Cmd+A, Cmd+C copied %q, want the block's text", got)
	}
	s.screen.KeyPress(unison.KeyX, mod.Command)
	s.screen.Sync()
	if got := text(); got != "" {
		t.Errorf("Cmd+X left %q", got)
	}
	s.screen.KeyPress(unison.KeyZ, mod.Command)
	s.screen.Sync()
	if got := text(); got != "The old fox" {
		t.Errorf("Cmd+Z after the cut gives %q", got)
	}
}

// The macOS form writes a menu's commands in title case, but the names a
// person gave, of folders, templates, notes and a task board's columns, stay
// as they wrote them.
func TestMacMenusKeepNamesAsWritten(t *testing.T) {
	s := openVaultOnMac(t, notes{
		".kvit/templates/weekly plan.md": "# {{title}}\n",
		"ideas/summer trip notes.md":     "One\n",
		"journal/summer trip notes.md":   "Two\n",
		"Board.md":                       "# Board\n\n```kanban\n## to do\n- [ ] A card\n## in review\n```\n",
	})
	s.do(func() {
		s.w.prefs.setStrings("session.recentVaults", []string{"/home/me/my notes"})
		s.w.openNote(s.w.Vault.Find("Board.md"))
	})
	// under is what the lines of a submenu say, of a menu's lines as shown.
	under := func(items []kvitui.MenuItem, words string) []string {
		t.Helper()
		line := lineOf(items, words)
		if line == nil {
			t.Fatalf("no line %q among %q", words, lineTexts(items))
		}
		return lineTexts(line.Items)
	}
	// shown are the lines of the menu open in the window.
	shown := func() []kvitui.MenuItem {
		t.Helper()
		var items []kvitui.MenuItem
		s.do(func() {
			if menus := s.w.Win.ShownMenus(); len(menus) > 0 {
				items = menus[len(menus)-1].Items
			}
		})
		if items == nil {
			t.Fatal("no menu is open")
		}
		return items
	}

	file := barMenu(t, s, s.w, "File").Items
	s.do(func() { file = s.w.ui.MenuLines(file, false) })
	if got, want := under(file, "Open Recent"), []string{"/home/me/my notes"}; !slices.Equal(got, want) {
		t.Errorf("Open Recent lists %q, want %q", got, want)
	}
	if got, want := under(file, "New From Template"), []string{"weekly plan"}; !slices.Equal(got, want) {
		t.Errorf("New From Template lists %q, want %q", got, want)
	}
	s.do(func() { s.w.followLink(editor.LinkRef{Wiki: true, Target: "summer trip notes"}) })
	if got, want := lineTexts(shown()), []string{"ideas/summer trip notes.md", "journal/summer trip notes.md"}; !slices.Equal(got, want) {
		t.Errorf("the notes a link may mean are %q, want %q", got, want)
	}
	s.closePopups()
	blockMenu("to do", func(e *editor.Editor, i int) geom.Point {
		card := e.BoardPart(i, "card", 0, 0)
		return geom.NewPoint(card.Center().X, card.Y+10)
	})(s)
	if got, want := under(shown(), "Move to Column"), []string{"in review"}; !slices.Equal(got, want) {
		t.Errorf("a card moves to %q, want %q", got, want)
	}
}

// Buttons that show a name a person gave, of a card's label or a task board's
// column, keep it as they wrote it on both forms: the macOS form's title case
// and the "&" that marks an access key are for the app's own words.
func TestButtonsKeepNamesAsWritten(t *testing.T) {
	for _, form := range screenrules.Forms {
		t.Run(form.String()+" form", func(t *testing.T) {
			root := t.TempDir()
			writeNotes(t, root, notes{
				"Board.md": "# Board\n\n```kanban\n## to do\n- [ ] A card\n- [ ] Another #docs #q&a\n## in review\n## R&D ideas\n```\n",
			})
			s := openVaultIn(t, root, form)
			// check looks for names among the words of the buttons in a panel,
			// and among the names a screen reader is told.
			check := func(what string, in func() unison.Paneler, want ...string) {
				t.Helper()
				var say, told []string
				var walk func(p *unison.Panel)
				walk = func(p *unison.Panel) {
					if b, ok := p.Self.(*kvitui.Button); ok {
						say = append(say, b.Words())
					}
					for _, c := range p.Children() {
						walk(c)
					}
				}
				s.do(func() { walk(in().AsPanel()) })
				for _, n := range s.screen.AccessibilityTree(s.w.Win.Window).Nodes {
					if n.Actions.Has(accessibility.Press) {
						told = append(told, n.Name)
					}
				}
				for _, name := range want {
					if !slices.Contains(say, name) {
						t.Errorf("%s: the buttons say %q, want %q among them", what, say, name)
					}
					if !slices.Contains(told, name) {
						t.Errorf("%s: no button is named %q to a screen reader", what, name)
					}
				}
			}
			popup := func() unison.Paneler {
				popups := s.w.Win.Popups()
				return popups[len(popups)-1].Panel
			}

			s.do(func() { s.w.openNote(s.w.Vault.Find("Board.md")) })
			i := blockWith(s, "to do")
			s.do(func() { s.w.Editor.BeginTagEdit(i, 0, 0) })
			check("labels for a card", popup, "#docs", "#q&a")
			s.closePopups()
			s.do(func() { s.w.Editor.OpenCardDetails(i, 0, 0) })
			check("columns a card can move to", popup, "in review", "R&D ideas")
			s.closePopups()

			// The recent searches are rows rather than buttons.
			s.do(func() {
				s.w.prefs.setStrings("search.recent", []string{"summer trip", "R&D plans"})
				s.w.search.Focus()
			})
			var rows []string
			for _, n := range s.screen.AccessibilityTree(s.w.Win.Window).Nodes {
				if strings.HasPrefix(n.Description, "Search again for") {
					rows = append(rows, n.Name)
				}
			}
			slices.Sort(rows)
			if want := []string{"R&D plans", "summer trip"}; !slices.Equal(rows, want) {
				t.Errorf("the recent searches are %q to a screen reader, want %q", rows, want)
			}
		})
	}
}
