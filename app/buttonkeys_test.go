package app

// Icon buttons made from a command with a key: the tooltip shows the key on
// the Windows form, written as Windows writes it, and no key on the macOS
// form, as Mac apps do; a screen reader hears the name alone on both.

import (
	"slices"
	"strings"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui"
	"github.com/richardwilkes/unison"
)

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
