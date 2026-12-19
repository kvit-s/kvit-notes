package vault

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

var errRefused = errors.New("no more watchers")

// watched is a vault being watched, with what Watch reported.
type watched struct {
	t       *testing.T
	v       *Vault
	changes chan []string
	refused chan error
	stop    func()
}

func watch(t *testing.T, root string, refuse func(dir string) error) *watched {
	t.Helper()
	every := pollEvery
	pollEvery = 50 * time.Millisecond
	t.Cleanup(func() { pollEvery = every })
	v, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Close)
	v.RefuseWatch = refuse
	w := &watched{t: t, v: v, changes: make(chan []string, 100), refused: make(chan error, 100)}
	w.stop = v.Watch(func(paths []string) { w.changes <- paths }, func(why error) { w.refused <- why })
	return w
}

// until refreshes the vault with what is reported until cond holds, and
// gives the notes that were reported changed.
func (w *watched) until(what string, cond func() bool) (changed []string) {
	w.t.Helper()
	timeout := time.After(10 * time.Second)
	for !cond() {
		select {
		case paths := <-w.changes:
			changed = append(changed, w.v.Refresh(paths)...)
		case <-timeout:
			w.t.Fatalf("waited ten seconds for %s", what)
		}
	}
	return changed
}

func (w *watched) text(rel string) string {
	if e := w.v.Find(rel); e != nil {
		return strings.TrimSpace(e.Text)
	}
	return ""
}

// Changes other programs make are reported, whether the system watches the
// vault or refuses to, when it is read every so often instead.
func TestWatchReportsOtherProgramsChanges(t *testing.T) {
	for name, refuse := range map[string]func(string) error{
		"watched": nil,
		"refused": func(string) error { return errRefused },
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, "Plan.md", "The plan\n")
			write(t, root, "Old.md", "Old\n")
			write(t, root, "Ideas/One.md", "One\n")
			w := watch(t, root, refuse)
			stopped := false
			defer func() {
				if !stopped {
					w.stop()
				}
			}()
			select {
			case why := <-w.refused:
				if refuse == nil || why != errRefused {
					t.Errorf("refused with %v", why)
				}
			default:
				if refuse != nil {
					t.Error("the refusal was not told")
				}
			}

			write(t, root, "Plan.md", "Another plan\n")
			if got := w.until("a changed note", func() bool { return w.text("Plan.md") == "Another plan" }); !slices.Contains(got, "Plan.md") {
				t.Errorf("the notes reported changed are %q", got)
			}
			write(t, root, "New.md", "New\n")
			w.until("a new note", func() bool { return w.text("New.md") == "New" })
			write(t, root, "Later/Deep/Two.md", "Two\n")
			w.until("a note in new folders", func() bool { return w.text("Later/Deep/Two.md") == "Two" })
			write(t, root, "Later/Deep/Two.md", "Two again\n")
			w.until("a change in a new folder", func() bool { return w.text("Later/Deep/Two.md") == "Two again" })
			if err := os.Remove(filepath.Join(root, "Old.md")); err != nil {
				t.Fatal(err)
			}
			w.until("a note that went", func() bool { return w.v.Find("Old.md") == nil })
			if err := os.RemoveAll(filepath.Join(root, "Ideas")); err != nil {
				t.Fatal(err)
			}
			w.until("a folder that went", func() bool {
				return w.v.Find("Ideas/One.md") == nil && !slices.ContainsFunc(w.v.Folders, func(f Folder) bool { return f.Path == "Ideas" })
			})

			// Nothing more is reported once it is stopped.
			w.stop()
			stopped = true
			time.Sleep(2 * batchDelay)
			for len(w.changes) > 0 {
				<-w.changes
			}
			write(t, root, "Plan.md", "After\n")
			time.Sleep(2 * batchDelay)
			if len(w.changes) > 0 || len(w.refused) > 0 {
				t.Errorf("after stopping, %v was reported and %d refusals", <-w.changes, len(w.refused))
			}
		})
	}
}

// A change made between the scan and Watch is reported by the first reading.
func TestRefusedWatchMissesNoChangeBeforeIt(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Plan.md", "The plan\n")
	v, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	v.Close()
	write(t, root, "Plan.md", "Changed before watching\n")
	every := pollEvery
	pollEvery = 20 * time.Millisecond
	defer func() { pollEvery = every }()
	v.RefuseWatch = func(string) error { return errRefused }
	changes := make(chan []string, 1)
	stop := v.Watch(func(paths []string) { changes <- paths }, func(error) {})
	defer stop()
	select {
	case paths := <-changes:
		if !slices.Equal(paths, []string{"Plan.md"}) {
			t.Errorf("reported %q", paths)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the change was not reported")
	}
}

// When a folder made later is the one the system refuses to watch, what is
// in it is found by reading.
func TestRefusingALaterFolder(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Plan.md", "The plan\n")
	w := watch(t, root, func(dir string) error {
		if filepath.Base(dir) == "Later" {
			return errRefused
		}
		return nil
	})
	defer w.stop()
	if len(w.refused) != 0 {
		t.Fatal("nothing was refused yet")
	}
	write(t, root, "Later/Two.md", "Two\n")
	w.until("a note in the folder", func() bool { return w.text("Later/Two.md") == "Two" })
	write(t, root, "Later/Two.md", "Two again\n")
	w.until("a change in the folder", func() bool { return w.text("Later/Two.md") == "Two again" })
	if n := len(w.refused); n != 1 {
		t.Errorf("the refusal was told %d times, want once", n)
	}
}

// A folder that comes with others inside is watched all the way down, but for
// what the vault ignores.
func TestWatchFollowsACopiedTree(t *testing.T) {
	root, from := t.TempDir(), t.TempDir()
	write(t, root, "Plan.md", "The plan\n")
	write(t, root, ".gitignore", "node_modules/\n")
	write(t, from, "Tree/A/B/Deep.md", "Deep\n")
	write(t, from, "Tree/node_modules/x/Read.md", "No\n")
	var asked []string
	w := watch(t, root, func(dir string) error { asked = append(asked, dir); return nil })
	defer w.stop()
	if err := os.Rename(filepath.Join(from, "Tree"), filepath.Join(root, "Tree")); err != nil {
		t.Skip("the two folders are on different disks:", err)
	}
	w.until("the tree", func() bool { return w.text("Tree/A/B/Deep.md") == "Deep" })
	write(t, root, "Tree/A/B/Deep.md", "Deep again\n")
	w.until("a change deep in it", func() bool { return w.text("Tree/A/B/Deep.md") == "Deep again" })
	var want []string
	for _, rel := range []string{"", "Tree", "Tree/A", "Tree/A/B"} {
		want = append(want, w.v.abs(rel))
	}
	if !slices.Equal(asked, want) {
		t.Errorf("watched %q, want %q", asked, want)
	}
}

// Only notes and folders the scan reads are reported by reading, and a vault
// whose folder is away for a while loses nothing.
func TestPollFollowsTheScan(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vault")
	write(t, root, "Plan.md", "The plan\n")
	write(t, root, ".gitignore", "private/\n")
	w := watch(t, root, func(string) error { return errRefused })
	defer w.stop()
	write(t, root, "private/Secret.md", "No\n")
	write(t, root, ".hidden/Note.md", "No\n")
	write(t, root, "assets/Note.md", "No\n")
	write(t, root, "picture.png", "No\n")
	time.Sleep(6 * pollEvery)
	if len(w.changes) > 0 {
		t.Errorf("reported %q, which the scan leaves out", <-w.changes)
	}
	// Windows renames no folder while a file in it is open, such as the
	// vault's lock, or the note being read at that moment.
	w.v.Close()
	rename := func(from, to string) {
		t.Helper()
		err := os.Rename(from, to)
		for end := time.Now().Add(5 * time.Second); err != nil && time.Now().Before(end); err = os.Rename(from, to) {
			time.Sleep(pollEvery / 5)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	rename(root, root+" away")
	time.Sleep(6 * pollEvery)
	rename(root+" away", root)
	time.Sleep(6 * pollEvery)
	if len(w.changes) > 0 {
		t.Errorf("reported %q after the folder was away", <-w.changes)
	}
	// One change is reported once.
	write(t, root, "Plan.md", "Another plan\n")
	w.until("the change", func() bool { return w.text("Plan.md") == "Another plan" })
	time.Sleep(6 * pollEvery)
	if len(w.changes) > 0 {
		t.Errorf("reported %q again", <-w.changes)
	}
}

func TestRefusal(t *testing.T) {
	for err, want := range map[error]bool{
		syscall.ENOSPC: true, syscall.EMFILE: true, errRefused: true,
		fs.ErrNotExist: false, fs.ErrPermission: false,
		&fs.PathError{Op: "watch", Err: syscall.ENOENT}: false,
	} {
		if refusal(err) != want {
			t.Errorf("refusal(%v) is %v", err, !want)
		}
	}
	if refusal(nil) {
		t.Error("no error is no refusal")
	}
}
