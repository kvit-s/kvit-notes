package main

// A note file's window held to kvit-ui's interface rules
// (docs/ui-guidelines/rules.md in kvit-ui): the words, dialogs, menus,
// tooltips, access keys and Tab order of what it shows, read from the open
// window (uitest.Labels), in the Windows form and in the macOS form. The
// vault window's screens are in app/rules_test.go.
//
// TestSourceRules reads the source instead, and cannot see words that reach a
// control through a function or a type of kvit-notes.

import (
	"os"
	"slices"
	"testing"

	"github.com/kvit-s/kvit-notes/app"
	"github.com/kvit-s/kvit-notes/internal/screenrules"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// TestScreensFollowTheInterfaceRules reads the window at each step the
// scenarios take a screenshot of and as each one ends, so with the menus and
// popups the steps open, and then what else a note file's window shows: the
// settings, the keyboard shortcuts, and the notices that its file changed.
//
// A problem the list below does not name fails the test, and so does an entry
// that no problem matches any more, so the list only gets shorter.
func TestScreensFollowTheInterfaceRules(t *testing.T) {
	var readings screenrules.Readings
	for _, form := range screenrules.Forms {
		for _, scn := range scenarios {
			dr, err := startDriver(scn.md, "", form, storyWidth, storyHeight)
			if err != nil {
				t.Fatal(err)
			}
			read := func() { dr.do(func() { readings.Read("scenario "+scn.name, dr.n.win) }) }
			dr.onShot = func(string) { read() }
			dr.play(scn)
			read()
			dr.stop()
			for _, f := range dr.fails {
				t.Errorf("%s, %v form: %s", scn.name, form, f)
			}
		}
		readFileWindow(t, form, &readings)
	}
	readings.Report(t, knownScreenProblems...)
}

// readFileWindow reads what a window editing one file shows besides the note.
func readFileWindow(t *testing.T, form kvitui.Form, readings *screenrules.Readings) {
	t.Helper()
	screen, n, path := openLooseIn(t, form)
	defer screen.Stop()
	read := func(name string) {
		screen.Sync()
		screen.Do(func() { readings.Read(name, n.win) })
	}
	read("a note file's window")
	if form == kvitui.FormWindows {
		// The macOS form has this menu in its menu bar, read with every screen.
		screen.Do(func() { n.strip.OpenMenu(unison.KeyF) })
		read("a note file's File menu")
		screen.KeyPress(unison.KeyEscape, 0)
		screen.Sync()
	}
	for _, dialog := range []struct {
		name string
		open func()
	}{
		{"Settings over a note file", n.openSettings},
		{"Keyboard shortcuts over a note file", func() { app.OpenShortcuts(n.ui, n.win) }},
	} {
		screen.Do(dialog.open)
		read(dialog.name)
		screen.KeyPress(unison.KeyEscape, 0)
		screen.Sync()
	}
	// The file changed, and then gone, under a window with unsaved changes.
	screen.Do(func() { n.ed.FocusBlock(0, 0) })
	screen.Type("Mine ")
	if err := os.WriteFile(path, []byte("Theirs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	screen.Do(n.save)
	read("the notice that the file was changed")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	screen.Do(n.save)
	read("the notice that the file is gone")
	screen.Do(func() {
		if n.notice == nil {
			t.Error("no notice that the file is gone was shown")
		}
	})
}

// knownScreenProblems are the problems these screens are known to have, as the
// test prints them, up to the colon after the words.
var knownScreenProblems = slices.Concat(
	screenrules.Shared,

	// The File menu, and the notice that the file was changed.
	screenrules.Each(`WRD-1: menu "File", line`, "Keyboard shortcuts…"),
	screenrules.Each(`WRD-6 (Windows form): menu "File", line`, "Open File…", "Open Folder…", "Save As…"),
	screenrules.Each("WRD-2: button", "Load the other version"),
	screenrules.Each("WRD-3: button", "Load the other version"),

	// The menu of a code block's language. A language's name has no verb.
	screenrules.Each("CMD-13: menu", "Code language"),
	screenrules.Each(`WRD-1: menu "Code language", line`, "Plain text", "Plain code", "Mermaid", "Text diagram", "Python",
		"JavaScript", "typescript", "C++", "csharp", "Java", "rust", "qml", "HTML", "CSS", "SQL", "Bash", "JSON", "XML", "Markdown"),
)
