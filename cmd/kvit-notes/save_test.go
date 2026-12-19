package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-notes/editor"
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/unison"
)

// A note file opened on its own is saved as a vault's notes are: a little
// after it changes, and before its window closes. A window whose note cannot
// be saved stays open and says why. Each test keeps a second window, without
// a file, open beside the note's, so closing the note's window does not end
// the headless session.

// openLoose writes a note file holding "Loose note", opens it on its own
// on a headless screen, and returns the screen, the note's window and the
// file's path.
func openLoose(t *testing.T) (*unison.HeadlessScreen, *noteWindow, string) {
	t.Helper()
	return openLooseIn(t, kvitui.SystemForm())
}

// openLooseIn is openLoose with the window in one of kvit-ui's forms.
func openLooseIn(t *testing.T, form kvitui.Form) (*unison.HeadlessScreen, *noteWindow, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Loose.md")
	if err := os.WriteFile(path, []byte("Loose note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ui, err := kvitui.New(kvitui.Options{IgnoreDesktop: true})
	if err != nil {
		t.Fatal(err)
	}
	ui.SetForm(form)
	screen, err := unison.StartHeadless(unison.HeadlessConfig{Width: 1100, Height: 720})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Stop)
	var n *noteWindow
	var openErr error
	screen.Do(func() {
		if _, openErr = newNoteWindow(ui, editor.NewDoc(nil), ""); openErr != nil {
			return
		}
		n, openErr = openNoteFile(ui, path)
	})
	screen.Sync()
	if openErr != nil {
		t.Fatal(openErr)
	}
	return screen, n, path
}

func fileText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestNoteFileSavesAfterTyping(t *testing.T) {
	screen, n, path := openLoose(t)
	screen.Type("Edited ")
	screen.Sync()
	if got := fileText(t, path); got != "Loose note\n" {
		t.Fatalf("the file changed before the auto-save time: %q", got)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !strings.HasPrefix(fileText(t, path), "Edited Loose note") {
		if time.Now().After(deadline) {
			t.Fatalf("the typing was not saved within 10 seconds; the file holds %q", fileText(t, path))
		}
		time.Sleep(100 * time.Millisecond)
		screen.Sync()
	}
	var dirty, open bool
	var status string
	screen.Do(func() { dirty, open, status = n.ed.Doc.Dirty, n.win.IsValid(), n.status.Activity })
	if dirty || !open || status != "Saved" {
		t.Errorf("after the auto-save: unsaved %v, window open %v, status %q; want false, true, \"Saved\"", dirty, open, status)
	}
}

func TestNoteFileSavesWhenClosed(t *testing.T) {
	screen, n, path := openLoose(t)
	screen.Type("Edited ")
	screen.Sync()
	var closed bool
	screen.Do(func() { closed = n.win.AttemptClose() })
	screen.Sync()
	if !closed {
		t.Fatal("the window refused to close")
	}
	if got := fileText(t, path); !strings.HasPrefix(got, "Edited Loose note") {
		t.Errorf("closing the window did not save the typing; the file holds %q", got)
	}
}

func TestNoteFileWindowStaysOpenWhenSaveFails(t *testing.T) {
	screen, n, path := openLoose(t)
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("this account can write a read-only file, so the save cannot be made to fail")
	}
	screen.Type("Edited ")
	screen.Sync()
	var closed, open bool
	var status string
	screen.Do(func() {
		closed = n.win.AttemptClose()
		open, status = n.win.IsValid(), n.status.Activity
	})
	if closed || !open {
		t.Fatalf("closed %v, window open %v: a note that could not be saved must keep its window", closed, open)
	}
	if !strings.HasPrefix(status, "Save failed: ") {
		t.Errorf("the status line says %q, want the reason the save failed", status)
	}
	if got := fileText(t, path); got != "Loose note\n" {
		t.Errorf("the read-only file changed: %q", got)
	}

	// Once the file can be written, closing saves and closes.
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	screen.Do(func() { closed = n.win.AttemptClose() })
	screen.Sync()
	if !closed {
		t.Fatal("the window refused to close after the file became writable")
	}
	if got := fileText(t, path); !strings.HasPrefix(got, "Edited Loose note") {
		t.Errorf("closing the window did not save the typing; the file holds %q", got)
	}
}

// changedElsewhere types into the note, then has "another program" change
// its file, or delete it when text is "", and asks for the save auto-save
// makes. It returns the notice the window shows, or nil.
func changedElsewhere(t *testing.T, screen *unison.HeadlessScreen, n *noteWindow, path, text string) *kvitui.Notice {
	t.Helper()
	screen.Type("Edited ")
	screen.Sync()
	if text == "" {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	} else if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	var notice *kvitui.Notice
	var status string
	screen.Do(func() {
		n.saveToFile()
		notice, status = n.notice, n.status.Activity
	})
	if !strings.HasPrefix(status, "Not saved: ") {
		t.Errorf("the status line says %q, want why the note was not saved", status)
	}
	return notice
}

// A save does not write over a change another program made to the file:
// the window says so, stays open, and loading the other version drops the
// typing, after which it closes and the file is as the other program left
// it.
func TestNoteFileKeepsAnotherProgramsChange(t *testing.T) {
	screen, n, path := openLoose(t)
	notice := changedElsewhere(t, screen, n, path, "Changed elsewhere\n")
	if got := fileText(t, path); got != "Changed elsewhere\n" {
		t.Fatalf("the save wrote over the other program's change: %q", got)
	}
	if notice == nil || notice.Action != "Load the other version" || !notice.Dismissible {
		t.Fatalf("notice %+v, want one offering the other version and a close control", notice)
	}
	var closed bool
	screen.Do(func() { closed = n.win.AttemptClose() })
	if closed {
		t.Fatal("the window closed with the note unsaved and the other version not chosen")
	}
	var text string
	screen.Do(func() {
		notice.OnAction()
		text = editor.Serialize(n.ed.Doc.Blocks)
		closed = n.win.AttemptClose()
	})
	screen.Sync()
	if !strings.HasPrefix(text, "Changed elsewhere") {
		t.Errorf("after loading the other version the note is %q", text)
	}
	if !closed {
		t.Error("the window refused to close after the other version was loaded")
	}
	if got := fileText(t, path); got != "Changed elsewhere\n" {
		t.Errorf("the file changed after the other version was loaded: %q", got)
	}
}

// Closing the notice keeps the window's text, saved over the other
// program's version; later saves then go through as before.
func TestNoteFileKeepYoursOverAnotherProgramsChange(t *testing.T) {
	screen, n, path := openLoose(t)
	notice := changedElsewhere(t, screen, n, path, "Changed elsewhere\n")
	if notice == nil {
		t.Fatal("no notice")
	}
	screen.Do(notice.OnDismiss)
	if got := fileText(t, path); !strings.HasPrefix(got, "Edited Loose note") {
		t.Fatalf("keeping yours did not save it: the file holds %q", got)
	}
	screen.Type("Again ")
	screen.Sync()
	var left *kvitui.Notice
	var dirty bool
	screen.Do(func() {
		n.saveToFile()
		left, dirty = n.notice, n.ed.Doc.Dirty
	})
	if left != nil || dirty {
		t.Errorf("the window's own last save was taken for another program's: notice %v, unsaved %v", left != nil, dirty)
	}
	if got := fileText(t, path); !strings.HasPrefix(got, "Edited Again Loose note") {
		t.Errorf("the second save did not go through: the file holds %q", got)
	}
}

// A file moved or deleted by another program is not made again unasked;
// Save it again makes it with the window's text.
func TestNoteFileMovedAway(t *testing.T) {
	screen, n, path := openLoose(t)
	notice := changedElsewhere(t, screen, n, path, "")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the save made the deleted file again: %v", err)
	}
	if notice == nil || notice.Action != "Save it again" {
		t.Fatalf("notice %+v, want one offering to save the file again", notice)
	}
	screen.Do(notice.OnAction)
	if got := fileText(t, path); !strings.HasPrefix(got, "Edited Loose note") {
		t.Errorf("Save it again did not make the file: it holds %q", got)
	}
}
