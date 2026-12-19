package vault

// Noticing changes made by other programs: the vault's folders are watched,
// and what changed is reported in batches, a moment after the changes stop.
// The vault's own writes are told apart by their content rather than by
// timing: a note whose text is what this app last wrote or read is unchanged.
//
// A system can refuse to watch: Linux gives a user 128 watchers and a number
// of folders over all programs, and macOS opens a file for each file watched.
// The vault is then read every few seconds instead, by the rules of the scan,
// and what differs from the time before is reported.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/kvit-s/kvit-notes/ignore"
)

// batchDelay is how long after the last change a batch is reported.
const batchDelay = 400 * time.Millisecond

// pollEvery is how long a vault the system will not watch is left between two
// readings, and pollShare how many times as long as a reading takes, so a
// large vault on a slow disk is not read without end.
var pollEvery = 2 * time.Second // shorter in tests

const pollShare = 20

// Watch reports changed vault paths to changed, from another goroutine,
// until stop is called. When the system refuses to watch the vault, or a
// folder made in it later, refused is called once with why, perhaps before
// Watch returns, and the changes are found by reading the vault every few
// seconds.
func (v *Vault) Watch(changed func(paths []string), refused func(why error)) (stop func()) {
	done := make(chan struct{})
	poll := func(seen map[string]stamp, why error) {
		refused(why)
		go v.poll(seen, done, changed)
	}
	// What the window shows is what the scan read, so a change made since
	// then is one to report.
	shown := make(map[string]stamp, len(v.Entries)+len(v.Folders))
	for _, e := range v.Entries {
		shown[e.Path] = stamp{e.Modified, e.Size}
	}
	for _, f := range v.Folders {
		shown[f.Path] = stamp{}
	}
	w, err := v.watcher()
	if err != nil {
		poll(shown, err)
		return func() { close(done) }
	}
	var mu sync.Mutex
	pending := map[string]bool{}
	var timer *time.Timer
	flush := func() {
		mu.Lock()
		paths := make([]string, 0, len(pending))
		for p := range pending {
			paths = append(paths, p)
		}
		clear(pending)
		mu.Unlock()
		slices.Sort(paths)
		if len(paths) > 0 {
			changed(paths)
		}
	}
	go func() {
		polling := false
		for {
			select {
			case <-done:
				return
			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				rel, err := filepath.Rel(v.Root, ev.Name)
				if err != nil {
					continue
				}
				rel = filepath.ToSlash(rel)
				if hiddenPath(rel) {
					continue
				}
				if ev.Has(fsnotify.Create) {
					if info, err := os.Lstat(ev.Name); err == nil && info.IsDir() && !polling {
						if why := v.watchNew(w, rel); why != nil {
							// The folder is reported below, after this
							// reading, so nothing made in it is missed.
							if seen, err := v.stamps(); err == nil {
								polling = true
								poll(seen, why)
							}
						}
					}
				}
				mu.Lock()
				pending[rel] = true
				if timer == nil {
					timer = time.AfterFunc(batchDelay, flush)
				} else {
					timer.Reset(batchDelay)
				}
				mu.Unlock()
			case <-w.Errors:
			}
		}
	}()
	return func() {
		close(done)
		_ = w.Close()
	}
}

// watcher is the system's watcher on every folder of the vault, or why the
// system refuses one.
func (v *Vault) watcher() (*fsnotify.Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	dirs := []string{v.Root}
	for _, f := range v.Folders {
		dirs = append(dirs, v.abs(f.Path))
	}
	for _, dir := range dirs {
		if err := v.watchDir(w, dir); refusal(err) {
			_ = w.Close()
			return nil, err
		}
	}
	return w, nil
}

func (v *Vault) watchDir(w *fsnotify.Watcher, dir string) error {
	if v.RefuseWatch != nil {
		if err := v.RefuseWatch(dir); err != nil {
			return err
		}
	}
	return w.Add(dir)
}

// watchNew watches a folder that appeared in the vault, and the folders that
// came with it, as in a tree copied there, but for those the scan leaves out.
// It returns why when the system refuses one.
func (v *Vault) watchNew(w *fsnotify.Watcher, rel string) (why error) {
	rules := ignore.New(v.Root, v.IgnorePatterns).Snapshot().ThroughDirectory(Parent(rel))
	if rules.IsExcluded(rel, true) {
		return nil
	}
	var walk func(rel string, rules ignore.Snapshot) error
	walk = func(rel string, rules ignore.Snapshot) error {
		// Watched before it is read, so a folder made in it meanwhile is
		// either read here or reported.
		if err := v.watchDir(w, v.abs(rel)); err != nil {
			if refusal(err) {
				return err
			}
			return nil
		}
		rules = rules.WithDirectory(rel)
		entries, _ := os.ReadDir(v.abs(rel))
		for _, d := range entries {
			child := rel + "/" + d.Name()
			if !d.IsDir() || strings.HasPrefix(d.Name(), ".") || hiddenOnDisk(d) || rules.IsExcluded(child, true) {
				continue
			}
			if err := walk(child, rules); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(rel, rules)
}

// refusal reports whether an error of watching a folder is the system
// refusing, rather than the folder being gone or closed to this user, which
// reading the vault would not help with.
func refusal(err error) bool {
	return err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission)
}

// stamp is what tells two readings of a note apart: when it was changed and
// its size. A folder's is empty.
type stamp struct {
	modified time.Time
	size     int64
}

// stamps is the stamp of every note and folder of the vault on disk. It
// reads nothing of the vault that changes while it is open, so it can run
// beside the window.
func (v *Vault) stamps() (map[string]stamp, error) {
	notes, folders, err := scan(v.Root, ignore.New(v.Root, v.IgnorePatterns).Snapshot())
	if err != nil {
		return nil, err
	}
	all := make(map[string]stamp, len(notes)+len(folders))
	for _, n := range notes {
		all[n.Path] = stamp{n.Modified, n.Size}
	}
	for _, f := range folders {
		all[f.Path] = stamp{}
	}
	return all, nil
}

// poll reads the vault again and again until done is closed, and reports
// what differs from the reading before, the first from seen. A vault that
// cannot be read, as on a drive that was taken out, is left until it can.
func (v *Vault) poll(seen map[string]stamp, done <-chan struct{}, changed func(paths []string)) {
	wait := pollEvery
	for {
		select {
		case <-done:
			return
		case <-time.After(wait):
		}
		start := time.Now()
		now, err := v.stamps()
		wait = max(pollEvery, pollShare*time.Since(start))
		if err != nil {
			continue
		}
		paths := differing(seen, now)
		seen = now
		select {
		case <-done:
			return
		default:
		}
		if len(paths) > 0 {
			changed(paths)
		}
	}
}

// differing lists the paths that are in one of two readings only, or changed
// between them, in order.
func differing(before, after map[string]stamp) []string {
	var paths []string
	for p, s := range after {
		if was, ok := before[p]; !ok || !was.modified.Equal(s.modified) || was.size != s.size {
			paths = append(paths, p)
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			paths = append(paths, p)
		}
	}
	slices.Sort(paths)
	return paths
}

// hiddenPath reports whether a vault path is inside something the scan
// leaves out: a hidden entry or the vault's own directories.
func hiddenPath(rel string) bool {
	parts := strings.Split(rel, "/")
	for _, p := range parts {
		if strings.HasPrefix(p, ".") {
			return true
		}
	}
	return controlDirs[parts[0]]
}

// Refresh brings the vault up to date after other programs changed paths
// in it, and reports which notes' texts changed (not counting ones this app
// wrote). A changed folder reads the tree again; a changed note is read
// again.
func (v *Vault) Refresh(paths []string) (changedNotes []string) {
	structural := false
	for _, rel := range paths {
		info, err := os.Lstat(v.abs(rel))
		isNote := strings.EqualFold(filepath.Ext(rel), ".md")
		switch {
		case err != nil && isNote:
			// A note that is gone.
			if e := v.Find(rel); e != nil {
				v.Entries = slices.DeleteFunc(v.Entries, func(x *Entry) bool { return x == e })
				changedNotes = append(changedNotes, rel)
			}
		case err != nil || info.IsDir():
			structural = true
		case isNote && info.Mode().IsRegular():
			data, err := os.ReadFile(v.abs(rel))
			if err != nil {
				continue
			}
			if v.written[rel] == string(data) {
				continue
			}
			v.written[rel] = string(data)
			e := v.Find(rel)
			if e == nil {
				e = &Entry{Note: Note{Path: rel, Title: strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel)), Folder: Parent(rel)}}
				v.Entries = append(v.Entries, e)
				v.sortEntries()
			}
			e.Modified, e.Size = info.ModTime(), info.Size()
			v.fill(e, parsePage(string(data)))
			changedNotes = append(changedNotes, rel)
		}
	}
	if structural {
		_ = v.Rescan()
	}
	return changedNotes
}
