package app

// Buttons made from a command with a key: the tooltip shows the key on the
// Windows form, written as Windows writes it, and no key on the macOS form,
// as Mac apps do; a screen reader hears the name alone on both.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// buttonKey is a button's command name and the key its tooltip shows
// on the Windows form; inFindBar says it is in the find bar.
type buttonKey struct {
	name, key string
	inFindBar bool
}

// TestIconButtonKeysByForm checks the buttons made from commands with a
// shortcut: the toolbar's Back, Forward and Link, the note list's New note,
// and the find bar's Previous match, Next match and Close. On the Windows
// form the tooltip is the name with the key after it in parentheses, written
// by kvit-ui. On the macOS form a symbol button's tooltip is the name alone,
// as Mac apps show it, and Link, which draws its name as words, has none,
// since it would only say the word the button shows. A screen reader is told
// the name alone on both.
func TestIconButtonKeysByForm(t *testing.T) {
	buttons := []buttonKey{
		{"Back", "Alt+Left", false},
		{"Forward", "Alt+Right", false},
		{"Link", "Ctrl+K", false},
		{"New note", "Ctrl+N", false},
		{"Previous match", "Shift+Enter", true},
		{"Next match", "Enter", true},
		{"Close", "Esc", true},
	}
	forms := []struct {
		name string
		form kvitui.Form
	}{{"Windows", kvitui.FormWindows}, {"macOS", kvitui.FormMac}}
	for _, f := range forms {
		// A subtest each, since one headless screen runs at a time and each
		// is stopped when its test ends.
		t.Run(f.name, func(t *testing.T) { checkButtonKeys(t, f.form, buttons) })
	}
}

// checkButtonKeys opens a vault window in a form, opens the find bar, and
// checks each button's tooltip and the name a screen reader is told.
func checkButtonKeys(t *testing.T, form kvitui.Form, buttons []buttonKey) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Inbox.md"), []byte("# Inbox\n\nfirst line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := openVaultIn(t, root, form)
	s.do(func() { s.w.openFind(false) })
	for _, want := range buttons {
		var tip, said string
		found, words := false, false
		s.do(func() {
			in := s.w.Win.Content()
			if want.inFindBar {
				in = s.w.finder.panel
			}
			if b := commandButton(in, want.name); b != nil {
				found = true
				_, words = b.Self.(*kvitui.Button)
				tip = b.Self.(interface{ TooltipWords() string }).TooltipWords()
				said = s.screen.AccessibilityNodeFor(b).Name
			}
		})
		if !found {
			t.Errorf("no button runs %q", want.name)
			continue
		}
		// On the macOS form, which writes no key in a tooltip, a button
		// that draws its name as words has no tooltip, since it would only
		// repeat them.
		wantTip := want.name
		switch {
		case form == kvitui.FormWindows:
			wantTip += " (" + want.key + ")"
		case words:
			wantTip = ""
		}
		if tip != wantTip {
			t.Errorf("%s's tooltip is %q, want %q", want.name, tip, wantTip)
		}
		if said != want.name {
			t.Errorf("a screen reader is told %q for %s, want %q", said, want.name, want.name)
		}
	}
}

// TestAddButtonInTheTrash checks that the note list's button is Empty the
// trash, with no key, while the trash is shown, and New note with Ctrl+N
// again once another scope is chosen; and that pressing it does what it
// says in each.
func TestAddButtonInTheTrash(t *testing.T) {
	s := openVault(t, notes{"Inbox.md": "# Inbox\n", "Old.md": "# Old\n"})
	s.do(func() { s.w.trash(s.w.Vault.Find("Old.md")) })
	check := func(where, wantTip, wantName string) {
		t.Helper()
		var tip, said string
		s.do(func() {
			tip = s.w.addButton.TooltipWords()
			said = s.screen.AccessibilityNodeFor(s.w.addButton).Name
		})
		if tip != wantTip || said != wantName {
			t.Errorf("%s: the add button's tooltip is %q and its name %q, want %q and %q",
				where, tip, said, wantTip, wantName)
		}
	}
	check("All Notes", "New note (Ctrl+N)", "New note")
	s.clickScope("Trash")
	check("Trash", "Empty the trash", "Empty the trash")
	s.press("Empty the trash")
	if dialogs := s.dialogTitles(); len(dialogs) != 1 || !strings.HasPrefix(dialogs[0], "Empty the trash") {
		t.Errorf("Empty the trash opened %q, want its confirmation", dialogs)
	}
	s.do(func() {
		for _, p := range s.w.Win.Popups() {
			if d, ok := p.Panel.(*kvitui.Dialog); ok {
				d.Close()
			}
		}
	})
	s.clickScope("All Notes")
	check("All Notes again", "New note (Ctrl+N)", "New note")
	before := len(s.listed())
	s.press("New note")
	if after := len(s.listed()); after != before+1 {
		t.Errorf("New note should add a note to the list: %d notes before, %d after", before, after)
	}
}

// TestLinkButtonOpensTheLinkDialog checks that the toolbar's Link, a
// command, still opens the link dialog when pressed.
func TestLinkButtonOpensTheLinkDialog(t *testing.T) {
	s := openVault(t, notes{"Inbox.md": "# Inbox\n\nfirst line\n"})
	s.clickRow(0)
	s.do(func() { s.w.Editor.FocusBlock(1, 0) })
	s.press("Link")
	if dialogs := s.dialogTitles(); len(dialogs) != 1 || dialogs[0] != "Insert Link" {
		t.Errorf("Link opened %q, want the Insert Link dialog", dialogs)
	}
}

// dialogTitles are the titles of the dialogs open over the window.
func (s *session) dialogTitles() []string {
	var titles []string
	s.do(func() {
		for _, p := range s.w.Win.Popups() {
			if d, ok := p.Panel.(*kvitui.Dialog); ok {
				titles = append(titles, d.Title)
			}
		}
	})
	return titles
}

// commandButton is the button under a panel, with a symbol or with words,
// that runs the command of this name.
func commandButton(in *unison.Panel, name string) *unison.Panel {
	var c *kvitui.Command
	switch b := in.Self.(type) {
	case *kvitui.IconButton:
		c = b.Command
	case *kvitui.Button:
		c = b.Command
	}
	if c != nil && strings.EqualFold(c.Name, name) {
		return in
	}
	for _, c := range in.Children() {
		if b := commandButton(c, name); b != nil {
			return b
		}
	}
	return nil
}

// iconButtonNamed is the icon button under a panel whose name, as a screen
// reader hears it, starts with words, ignoring case; nil for none.
func iconButtonNamed(p *unison.Panel, words string) *kvitui.IconButton {
	if b, ok := p.Self.(*kvitui.IconButton); ok && strings.HasPrefix(strings.ToLower(b.Name()), strings.ToLower(words)) {
		return b
	}
	for _, c := range p.Children() {
		if b := iconButtonNamed(c, words); b != nil {
			return b
		}
	}
	return nil
}

// TestIconButtonsShowTheirKeysInTheFormsWay checks Back, Next match and New
// note in each form: their tooltips, what a screen reader hears, that no
// node in the screen reader's tree has a key in its name, that New note and
// Back still act, and that in the trash the note list's button shows no key.
func TestIconButtonsShowTheirKeysInTheFormsWay(t *testing.T) {
	// What a screen reader hears, on both forms.
	names := []string{"Back", "Next match", "New note"}
	for _, c := range []struct {
		form                kvitui.Form
		back, next, newNote string // the tooltips
	}{
		{kvitui.FormWindows, "Back (Alt+Left)", "Next match (Enter)", "New note (Ctrl+N)"},
		{kvitui.FormMac, "Back", "Next match", "New note"},
	} {
		t.Run(c.form.String(), func(t *testing.T) {
			root := t.TempDir()
			writeNotes(t, root, notes{"A.md": "Alpha\n"})
			s := openVaultIn(t, root, c.form)
			s.do(func() { s.w.openFind(false) })
			var back, next, newNote *kvitui.IconButton
			s.do(func() {
				back = iconButtonNamed(s.w.toolbar.AsPanel(), "Back")
				next = iconButtonNamed(s.w.finder.panel, "Next match")
				newNote = s.w.addButton
			})
			if back == nil || next == nil {
				t.Fatalf("no Back button (%v) or Next match button (%v)", back != nil, next != nil)
			}
			var tips, heard []string
			s.do(func() {
				tips = []string{back.TooltipWords(), next.TooltipWords(), newNote.TooltipWords()}
				heard = []string{back.Name(), next.Name(), newNote.Name()}
			})
			if want := []string{c.back, c.next, c.newNote}; !slices.Equal(tips, want) {
				t.Errorf("tooltips %q, want %q", tips, want)
			}
			if !slices.Equal(heard, names) {
				t.Errorf("names %q, want %q", heard, names)
			}
			// What the screen reader is told: the names, with no key in them.
			tree := s.screen.AccessibilityTree(s.w.Win.Window)
			found := map[string]bool{}
			for _, n := range tree.Nodes {
				if strings.Contains(n.Name, "(Alt+") || strings.Contains(n.Name, "(Enter)") || strings.Contains(n.Name, "(Ctrl+") {
					t.Errorf("a screen reader hears a key in %q", n.Name)
				}
				found[n.Name] = true
			}
			for _, name := range []string{"Back", "New note"} {
				if !found[name] {
					t.Errorf("no node a screen reader hears as %q", name)
				}
			}
			// The buttons still act: New note opens a new note, Back the one
			// before it.
			s.press("New note")
			if got := s.openTitle(); got != "Untitled" {
				t.Errorf("New note opened %q", got)
			}
			s.press("Back")
			if got := s.openTitle(); got != "A" {
				t.Errorf("Back opened %q, want A", got)
			}
			// In the trash the same button empties it, with no key.
			s.clickScope("Trash")
			var trash string
			s.do(func() { trash = s.w.addButton.TooltipWords() })
			if trash != "Empty the trash" {
				t.Errorf("in the trash the button's tooltip is %q, want %q", trash, "Empty the trash")
			}
		})
	}
}
