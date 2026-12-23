package editor

// Pictures written while the window goes on. StorePicture decodes a picture
// that is not a PNG and writes it as one before it returns, which takes about
// a second for one the size of a large screen. StorePictureInBackground
// returns once the file is there, holding the picture's bytes as they were
// copied, and puts the PNG in its place from a goroutine. The file is a whole
// picture all along, so a box can draw it and a document can name it at once.
// What needs the PNG, such as sending the message, calls WaitForPictures
// first.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/richardwilkes/unison"
)

// pictureWrite is one picture StorePictureInBackground was given.
type pictureWrite struct {
	stored   string
	done     func(stored string, err error)
	finished chan struct{} // closed once err says how the writing went
	err      error
}

// pictureWrites are the pictures whose done has not been called, in the order
// they were given. Only the interface's thread reads or changes it.
var pictureWrites []*pictureWrite

// pictureAsPNG is asPNG. Tests replace it to hold a picture's writing back.
var pictureAsPNG = asPNG

// SavePastedPictureInBackground is SavePastedPicture without the wait for a
// picture that is not a PNG: it is written as StorePictureInBackground writes
// it. done is not called when it reports false. A bitmap on Windows' clipboard
// still takes its time here, since kvit-ui answers it as a PNG.
func SavePastedPictureInBackground(dir, folder, slug string, done func(stored string, err error)) (string, bool) {
	return savePasted(dir, func(data []byte) (string, error) {
		return StorePictureInBackground(dir, folder, slug, data, time.Now(), done)
	})
}

// StorePictureInBackground is StorePicture without the wait for a picture
// that is not a PNG. When it returns, the file it names is there with the
// bytes as they were copied, whatever its name says they are, and a goroutine
// then puts the PNG in its place. A PNG is written whole before it returns.
//
// done, which may be nil, is called once for each picture stored, on the
// interface's thread and after this has returned, when the file is the PNG:
// a program that sends the file elsewhere does it there. With an error the
// file still has the bytes as they were copied, or is gone if something
// removed it. Data whose first bytes are not a picture's is refused here, and
// done is not called.
//
// Call it on the interface's thread, as WaitForPictures.
func StorePictureInBackground(dir, folder, slug string, data []byte, at time.Time, done func(stored string, err error)) (string, error) {
	out, whole := plainPNG(data)
	if !whole {
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", err
		}
		out = data
	}
	stored, file, err := writePictureFile(dir, folder, slug, out, at)
	if err != nil {
		return "", err
	}
	w := &pictureWrite{stored: stored, done: done, finished: make(chan struct{})}
	pictureWrites = append(pictureWrites, w)
	finish := func() {
		close(w.finished)
		unison.InvokeTask(w.tell)
	}
	if whole {
		finish()
		return stored, nil
	}
	go func() {
		defer finish()
		w.err = replaceWithPNG(file, data)
	}()
	return stored, nil
}

// WaitForPictures returns once every picture StorePictureInBackground was
// given is written and its done has been called, which is at once when there
// is none. Call it on the interface's thread before a message that names a
// picture is sent; the window waits meanwhile.
func WaitForPictures() {
	for len(pictureWrites) > 0 {
		w := pictureWrites[0]
		<-w.finished
		w.tell()
	}
}

// tell calls done, unless it has been called.
func (w *pictureWrite) tell() {
	i := slices.Index(pictureWrites, w)
	if i < 0 {
		return
	}
	pictureWrites = slices.Delete(pictureWrites, i, i+1)
	if w.done != nil {
		w.done(w.stored, w.err)
	}
}

// replaceWithPNG writes data, a picture, as a PNG in place of file, in one
// step, so that whoever reads the file finds one picture or the other whole.
func replaceWithPNG(file string, data []byte) (err error) {
	defer func() {
		// A decoder that fails on a damaged picture must not end the program.
		if r := recover(); r != nil {
			err = fmt.Errorf("the picture could not be read: %v", r)
		}
	}()
	out, err := pictureAsPNG(data)
	if err != nil {
		return err
	}
	part := filepath.Join(filepath.Dir(file), "."+filepath.Base(file)+".part")
	defer func() {
		if err != nil {
			_ = os.Remove(part)
		}
	}()
	if err = os.WriteFile(part, out, 0o644); err != nil {
		return err
	}
	// Windows refuses to replace a file while a program is reading it.
	for wait := 5 * time.Millisecond; ; wait *= 2 {
		if _, err = os.Stat(file); err != nil {
			return err
		}
		if err = os.Rename(part, file); err == nil || errors.Is(err, fs.ErrNotExist) || wait > time.Second {
			return err
		}
		time.Sleep(wait)
	}
}
