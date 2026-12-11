package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	kvitui "github.com/kvit-s/kvit-ui"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// openVaultMac opens a vault of one note in a window of kvit-ui's macOS
// form, which on a Mac puts the menu bar in the system's. Away from a Mac
// kvit-ui draws that bar in the window, so its menus can be read here.
func openVaultMac(t *testing.T) *session {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "A.md"), []byte("The old fox\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return openVaultIn(t, root, kvitui.FormMac)
}

// On the Windows form, which Windows and Linux take, a vault window has no
// menu bar: File and View are on its toolbar.
func TestNoMenuBarOnWindowsForm(t *testing.T) {
	s := openVault(t, notes{"A.md": "A\n"})
	var has bool
	s.do(func() { has = s.w.Win.MenuBar() != nil })
	if has {
		t.Error("a window of the Windows form should have no menu bar: File and View are on its toolbar")
	}
}

// On the macOS form a vault window has the macOS menu bar: an app menu with
// Settings and Quit among the system's lines, File and View with the
// toolbar's lines (Settings… only in the app menu), Edit, and Window.
func TestMacMenuBar(t *testing.T) {
	s := openVaultMac(t)
	var menus []kvitui.BarMenu
	s.do(func() {
		if bar := s.w.Win.MenuBar(); bar != nil {
			menus = bar.Menus()
		}
	})
	if len(menus) == 0 {
		t.Fatal("a window of the macOS form has no menu bar")
	}
	var titles []string
	for _, m := range menus {
		titles = append(titles, m.Title)
	}
	if want := []string{"&File", "&Edit", "&View", "&Window"}; len(titles) != 5 || !slices.Equal(titles[1:], want) {
		t.Errorf("menus %q, want the app menu, then %q", titles, want)
	}
	lines := func(m kvitui.BarMenu) []string {
		var out []string
		for _, it := range m.Items {
			out = append(out, it.Text)
		}
		return out
	}
	if len(menus) == 5 {
		if file := lines(menus[1]); !slices.Contains(file, "&Open File…") || slices.ContainsFunc(file, func(l string) bool { return strings.HasPrefix(l, "Se&ttings") }) {
			t.Errorf("File's lines %q: want the toolbar's, without Settings…", file)
		}
		var edit []kvitui.StdCommand
		for _, it := range menus[2].Items {
			if it.Command != nil {
				edit = append(edit, it.Command.Std)
			}
		}
		for _, c := range []kvitui.StdCommand{kvitui.StdUndo, kvitui.StdRedo, kvitui.StdCut, kvitui.StdCopy, kvitui.StdPaste, kvitui.StdSelectAll} {
			if !slices.Contains(edit, c) {
				t.Errorf("Edit's commands %v lack %v", edit, c)
			}
		}
		if view := lines(menus[3]); !slices.Contains(view, "&Outline") {
			t.Errorf("View's lines %q: want the toolbar's", view)
		}
	}
	var std []kvitui.StdCommand
	for _, it := range menus[0].Items {
		if it.Command != nil {
			std = append(std, it.Command.Std)
		}
	}
	if !slices.Contains(std, kvitui.StdSettings) || !slices.Contains(std, kvitui.StdQuit) {
		t.Errorf("the app menu's commands are %v, want Settings and Quit", std)
	}

	// Settings opens over the window in front, with its This vault section.
	run := func(c kvitui.StdCommand) {
		for _, it := range menus[0].Items {
			if it.Command != nil && it.Command.Std == c {
				s.do(it.Command.Run)
				return
			}
		}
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

	// Quit closes the window, which saves its note, and ends the app.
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
	s := openVaultMac(t)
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
	s := openVaultMac(t)
	templates := func() []string {
		var out []string
		s.do(func() {
			for _, m := range s.w.Win.MenuBar().Menus() {
				if m.Title != "&File" {
					continue
				}
				for _, it := range m.Items {
					if it.Text == "&New from template" {
						for _, sub := range it.Items {
							out = append(out, sub.Text)
						}
					}
				}
			}
		})
		return out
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
	s := openVaultMac(t)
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
