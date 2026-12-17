package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// On the macOS form a window editing one file has a menu bar too: File with
// its own lines, Settings in the app menu rather than in File, Edit, and no
// View, which that window does not have.
func TestAFileWindowHasAMenuBarOnTheMacForm(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Loose.md")
	if err := os.WriteFile(path, []byte("Loose note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.SetForm(kvitui.FormMac)
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1100, Height: 720})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	var menus []kvitui.BarMenu
	screen.Do(func() {
		doc, _, _, err := loadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		n, err := newNoteWindow(ui, doc, path)
		if err != nil {
			t.Fatal(err)
		}
		if bar := n.win.MenuBar(); bar != nil {
			menus = bar.Menus()
		}
	})
	var titles []string
	var file []string
	for _, m := range menus {
		title, _, _ := kvitui.AccessText(m.Title)
		titles = append(titles, title)
		if title == "File" {
			for _, it := range m.Items {
				if !it.Separator && it.Command == nil {
					words, _, _ := kvitui.AccessText(it.Text)
					file = append(file, words)
				}
			}
		}
	}
	if len(titles) < 4 || !slices.Equal(titles[1:], []string{"File", "Edit", "Window"}) {
		t.Fatalf("the bar's menus are %q, want the app menu, File, Edit and Window", titles)
	}
	if !slices.Contains(file, "Save") || slices.Contains(file, "Settings") {
		t.Errorf("File should have Save and not Settings: %q", file)
	}
}
