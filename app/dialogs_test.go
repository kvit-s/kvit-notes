package app

// The words of dialogs, and that the button naming the action does it.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/editor"
	"github.com/kvit-s/kvit-notes/export"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/accessibility"
	"github.com/richardwilkes/unison/enums/mod"
	"github.com/richardwilkes/unison/enums/role"
)

// The question before an import says how many files go where, and only what
// else happens, in the singular and the plural.
func TestImportQuestion(t *testing.T) {
	s := openVault(t, notes{"Plan.md": "The plan.\n"})
	for _, c := range []struct {
		sum           export.DryRun
		where         string
		title, detail string
	}{
		{export.DryRun{Files: 1}, "the top level", "Import 1 file into the top level?", ""},
		{export.DryRun{Files: 3, Folders: 1, Collisions: 1}, "“Ideas”", "Import 3 files into “Ideas”?",
			"1 folder will be created.\n1 file has the name of a note already there, so a number is added to its name."},
		{export.DryRun{Files: 5, Folders: 2, Collisions: 2}, "the top level", "Import 5 files into the top level?",
			"2 folders will be created.\n2 files have the names of notes already there, so a number is added to their names."},
	} {
		var title, detail string
		s.do(func() {
			s.w.confirmImport(c.sum, c.where, nil)
			popups := s.w.Win.Popups()
			d := popups[len(popups)-1].Panel.(*kvitui.Dialog)
			title, detail = d.Title, d.Detail
		})
		if title != c.title || detail != c.detail {
			t.Errorf("%+v asks %q, %q, want %q, %q", c.sum, title, detail, c.title, c.detail)
		}
		s.press("Cancel")
	}
	if open := s.dialogTitles(); len(open) != 0 {
		t.Errorf("Cancel left %q open", open)
	}
}

// pressButton presses a button by its words as the Windows form writes them,
// and never the dialog it is on, which can have the same name.
func (s *session) pressButton(words string) {
	s.t.Helper()
	name := s.w.ui.CommandCase(words)
	for _, n := range s.screen.AccessibilityTree(s.w.Win.Window).Nodes {
		if n.Name == name && n.Role == role.Button && n.Actions.Has(accessibility.Press) {
			s.screen.PerformAccessibilityAction(accessibility.ActionRequest{Node: n.ID, Action: accessibility.Press})
			s.screen.Sync()
			return
		}
	}
	s.t.Fatalf("no button %q", name)
}

// Each dialog's button names its action, as the form writes it, and does it.
func TestDialogButtonsDoWhatTheySay(t *testing.T) {
	for _, form := range []kvitui.Form{kvitui.FormWindows, kvitui.FormMac} {
		t.Run(form.String()+" form", func(t *testing.T) {
			root := t.TempDir()
			writeNotes(t, root, notes{"Links.md": "Read \n\nA [page](https://example.com/old) here.\n\n![](https://example.com/card)\n"})
			s := openVaultIn(t, root, form)
			s.do(func() { s.w.openNote(s.w.Vault.Find("Links.md")) })
			text := func(i int) (out string) {
				s.do(func() { out = s.w.Editor.Doc.Blocks[i].Text })
				return out
			}

			s.do(func() { s.w.Editor.FocusBlock(0, 4); s.w.openLinkDialog() })
			s.screen.Sync()
			s.screen.Type("https://example.com/new")
			s.shot("insert-link.png")
			s.pressButton("Insert link")
			if got := text(0); !strings.Contains(got, "(https://example.com/new)") {
				t.Errorf("Insert link left %q", got)
			}

			s.do(func() { s.w.Editor.FocusBlock(1, 4); s.w.openLinkDialog() })
			s.screen.Sync()
			s.screen.Type("er")
			s.shot("edit-link.png")
			s.pressButton("Update link")
			if got := text(1); !strings.Contains(got, "[page](") || !strings.Contains(got, "er") || got == "A [page](https://example.com/old) here." {
				t.Errorf("Update link left %q", got)
			}

			var id int64
			var before, after string
			s.do(func() {
				b := s.w.Editor.Doc.Blocks[2]
				id, before = b.ID, editor.Serialize([]editor.Block{b})
				s.w.editEmbed(id, "https://example.com/card")
			})
			s.screen.Sync()
			s.screen.Type("https://example.com/other")
			s.shot("edit-embed.png")
			s.pressButton("Update URL")
			s.do(func() { after = editor.Serialize(s.w.Editor.Doc.Blocks[2:3]) })
			if !strings.Contains(after, "https://example.com/other") {
				t.Errorf("Update URL turned %q into %q", before, after)
			}

			src := filepath.Join(t.TempDir(), "Brought in.md")
			if err := os.WriteFile(src, []byte("Text.\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			s.do(func() {
				s.w.confirmImport(export.DryRun{Files: 3, Folders: 1, Collisions: 2}, "the top level", func() (export.ImportPlan, error) {
					return export.ImportFiles(root, []string{src}, "", export.ImportOptions{})
				})
			})
			s.shot("import.png")
			s.pressButton("Import")
			if !s.exists("Brought in.md") {
				t.Error("Import did not bring the file in")
			}
		})
	}
}

// The buttons of the settings of a vault that cannot be written say why they
// are greyed out.
func TestReadOnlyVaultSettingsSayWhy(t *testing.T) {
	s := openVault(t, notes{"Plan.md": "The plan.\n"})
	s.do(func() { s.w.Vault.ReadOnly = true; s.w.openSettings() })
	s.pressCommand("This vault")
	s.shot("read-only-settings.png")
	found := 0
	for _, n := range s.screen.AccessibilityTree(s.w.Win.Window).Nodes {
		if n.Name != "Save" && n.Name != "Reset" {
			continue
		}
		found++
		if !strings.Contains(n.Description, "cannot be written") {
			t.Errorf("%s is described as %q, want the reason it is greyed out", n.Name, n.Description)
		}
	}
	if found != 2 {
		t.Errorf("%d of Save and Reset are on the page, want both", found)
	}
}

// fieldIn is the field with a label in the dialog that is open, or nil.
func (s *session) fieldIn(label string) (found *kvitui.Field) {
	s.do(func() {
		var look func(p *unison.Panel)
		look = func(p *unison.Panel) {
			if f, ok := p.Self.(*kvitui.Field); ok && f.Label == label {
				found = f
			}
			for _, c := range p.Children() {
				look(c)
			}
		}
		for _, p := range s.w.Win.Popups() {
			look(p.Panel.AsPanel())
		}
	})
	return found
}

// A dialog that needs an address stays open without one, says what is missing
// at the field, which has the keyboard, and goes ahead once there is one.
func TestDialogsSayWhenTheURLIsMissing(t *testing.T) {
	const note = "Read \n\nA [page](https://example.com/old) here.\n\n![](https://example.com/card)\n"
	clear := func(s *session) {
		s.screen.KeyPress(unison.KeyA, mod.OSMenuCommand())
		s.screen.KeyPress(unison.KeyBackspace, mod.None)
		s.screen.Sync()
	}
	for _, c := range []struct {
		name, confirm string
		open          func(w *Window)
		typed         string // an address the dialog cannot use
		says          string
		block         int
		want          string // the block once https://example.com/new is typed
	}{
		{"inserting a link", "Insert link", func(w *Window) { w.Editor.FocusBlock(0, 4); w.openLinkDialog() },
			"", "Enter the URL the link goes to", 0, "Read[https://example.com/new](https://example.com/new) "},
		{"inserting a link to spaces", "Insert link", func(w *Window) { w.Editor.FocusBlock(0, 4); w.openLinkDialog() },
			"  ", "Enter the URL the link goes to", 0, "Read[https://example.com/new](https://example.com/new) "},
		{"editing a link", "Update link", func(w *Window) { w.Editor.FocusBlock(1, 4); w.openLinkDialog() },
			"", "Enter the URL the link goes to, or remove the link", 1, "A [page](https://example.com/new) here."},
		{"a card", "Update URL", func(w *Window) { w.editEmbed(w.Editor.Doc.Blocks[2].ID, "https://example.com/card") },
			"", "Enter the URL of the page", 2, "![](https://example.com/new)"},
		{"a card of no web address", "Update URL", func(w *Window) { w.editEmbed(w.Editor.Doc.Blocks[2].ID, "https://example.com/card") },
			"not an address", "Enter a web address, such as https://example.com", 2, "![](https://example.com/new)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := openVault(t, notes{"Links.md": note})
			s.do(func() { s.w.openNote(s.w.Vault.Find("Links.md")); c.open(s.w) })
			s.screen.Sync()
			var before string
			s.do(func() { before = editor.Serialize(s.w.Editor.Doc.Blocks) })
			clear(s)
			if c.typed != "" {
				s.screen.Type(c.typed)
			}
			field := s.fieldIn("URL")
			if field == nil {
				t.Fatal("the dialog has no URL field")
			}
			state := func() (says, text string, focused bool) {
				s.do(func() {
					says, focused = field.Error, field.Edit().Focused()
					text = editor.Serialize(s.w.Editor.Doc.Blocks)
				})
				return says, text, focused
			}
			if says, _, _ := state(); says != "" {
				t.Errorf("before %s is pressed the field says %q", c.confirm, says)
			}
			s.pressButton(c.confirm)
			says, text, focused := state()
			if len(s.dialogTitles()) != 1 || says != c.says || !focused || text != before {
				t.Fatalf("%s without an address: %q open, the field says %q with the keyboard %v, the note %q",
					c.confirm, s.dialogTitles(), says, focused, text)
			}
			s.shot("missing " + c.name + ".png")
			clear(s)
			s.screen.Type("https://example.com/new")
			if says, _, _ := state(); says != "" {
				t.Errorf("once an address is typed the field still says %q", says)
			}
			s.pressButton(c.confirm)
			var got string
			s.do(func() { got = s.w.Editor.Doc.Blocks[c.block].Text })
			if len(s.dialogTitles()) != 0 || got != c.want {
				t.Errorf("%s left %q open and the block %q, want %q", c.confirm, s.dialogTitles(), got, c.want)
			}
		})
	}
}

// Return in the link dialog's fields is the confirming button, and Cancel
// closes a dialog that says its URL is missing.
func TestLinkDialogKeys(t *testing.T) {
	s := openVault(t, notes{"Links.md": "Read \n"})
	s.do(func() {
		s.w.openNote(s.w.Vault.Find("Links.md"))
		s.w.Editor.FocusBlock(0, 4)
		s.w.openLinkDialog()
	})
	s.screen.Sync()
	s.screen.KeyPress(unison.KeyReturn, mod.None)
	s.screen.Sync()
	field := s.fieldIn("URL")
	if field == nil || field.Error == "" {
		t.Fatal("Return without an address should leave the dialog open and say so")
	}
	// A click on the button takes the keyboard from the field, which has it
	// back with the message.
	var button geom.Point
	var focused bool
	s.do(func() {
		popups := s.w.Win.Popups()
		b := popups[len(popups)-1].Panel.(*kvitui.Dialog).ConfirmButton()
		button = s.screen.PanelPoint(b, b.ContentRect(true).Center())
		b.Focus()
		focused = field.Edit().Focused()
	})
	if focused {
		t.Fatal("the button should have taken the keyboard")
	}
	s.screen.Click(button)
	s.screen.Sync()
	s.do(func() { focused = field.Edit().Focused() })
	if !focused {
		t.Error("the field with the message should have the keyboard after a click on the button")
	}
	s.press("Cancel")
	if open := s.dialogTitles(); len(open) != 0 {
		t.Errorf("Cancel left %q open", open)
	}
}

// Remove link takes the link away and keeps its words, whatever has been
// typed in the fields first.
func TestRemoveLinkAfterTyping(t *testing.T) {
	for _, typed := range []string{"", "https://example.com/new"} {
		t.Run("typed "+typed, func(t *testing.T) {
			s := openVault(t, notes{"Links.md": "A [page](https://example.com/old) here.\n"})
			s.do(func() {
				s.w.openNote(s.w.Vault.Find("Links.md"))
				s.w.Editor.FocusBlock(0, 4)
				s.w.openLinkDialog()
			})
			s.screen.Sync()
			s.screen.KeyPress(unison.KeyA, mod.OSMenuCommand())
			s.screen.KeyPress(unison.KeyBackspace, mod.None)
			if typed != "" {
				s.screen.Type(typed)
			}
			s.pressButton("Remove link")
			var text, says string
			s.do(func() { text, says = s.w.Editor.Doc.Blocks[0].Text, s.w.message })
			if text != "A page here." || says != "" || len(s.dialogTitles()) != 0 {
				t.Errorf("Remove link left %q, the status line %q and %q open", text, says, s.dialogTitles())
			}
		})
	}
}
