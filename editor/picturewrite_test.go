package editor

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/uti"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/drag"
	"github.com/richardwilkes/unison/enums/mod"
)

func jpegBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = byte(i / 7)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// heldWrites holds the writing of every picture back until release is called.
func heldWrites(t *testing.T) (release func()) {
	t.Helper()
	gate := make(chan struct{})
	pictureAsPNG = func(data []byte) ([]byte, error) {
		<-gate
		return asPNG(data)
	}
	t.Cleanup(func() { pictureAsPNG = asPNG })
	return func() { close(gate) }
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// told are the calls of done.
type told struct {
	stored []string
	errs   []error
}

func (d *told) done(stored string, err error) {
	d.stored, d.errs = append(d.stored, stored), append(d.errs, err)
}

// The file a picture is named by is there, and is a picture, before it has
// been written as a PNG, and WaitForPictures returns once it has been.
func TestAPictureIsWrittenInTheBackground(t *testing.T) {
	s, _ := openEditor(t, "")
	release := heldWrites(t)
	dir := t.TempDir()
	at := time.Date(2026, 9, 21, 8, 15, 0, 0, time.Local)
	data := jpegBytes(t, 40, 30)
	want, err := asPNG(data)
	if err != nil {
		t.Fatal(err)
	}
	var d told
	s.Do(func() {
		for _, name := range []string{"assets/message-20260921-081500.png", "assets/message-20260921-081500-1.png"} {
			stored, err := StorePictureInBackground(dir, "assets", "message", data, at, d.done)
			if err != nil || stored != name {
				t.Fatalf("stored as %q (%v), want %q", stored, err, name)
			}
			if !bytes.Equal(readFile(t, filepath.Join(dir, stored)), data) {
				t.Errorf("%s is not the picture as it was copied while it is being written", name)
			}
		}
		if len(d.stored) != 0 {
			t.Error("done was called before the pictures were written")
		}
		release()
		WaitForPictures()
		if len(d.stored) != 2 || d.stored[0] != "assets/message-20260921-081500.png" || d.errs[0] != nil || d.errs[1] != nil {
			t.Fatalf("done was called with %v (%v)", d.stored, d.errs)
		}
		for _, stored := range d.stored {
			if !bytes.Equal(readFile(t, filepath.Join(dir, stored)), want) {
				t.Errorf("%s is not the PNG StorePicture writes", stored)
			}
		}
		WaitForPictures()
	})
	s.Sync()
	if len(d.stored) != 2 {
		t.Errorf("done was called %d times for 2 pictures", len(d.stored))
	}
	if files, err := os.ReadDir(filepath.Join(dir, "assets")); err != nil || len(files) != 2 {
		t.Errorf("%d files are left in the folder, want 2 (%v)", len(files), err)
	}
}

// Without a wait, done is called when the picture is written.
func TestAPictureWrittenInTheBackgroundSaysSo(t *testing.T) {
	s, _ := openEditor(t, "")
	dir := t.TempDir()
	for name, data := range map[string][]byte{"JPEG": jpegBytes(t, 40, 30), "PNG": pngBytes(t, 40, 30)} {
		var d told
		s.Do(func() {
			stored, err := StorePictureInBackground(dir, "assets", "message", data, time.Now(), d.done)
			if err != nil {
				t.Fatal(err)
			}
			if len(d.stored) != 0 {
				t.Errorf("%s: done was called before the name was known", name)
			}
			if got := readFile(t, filepath.Join(dir, stored)); name == "PNG" && !bytes.Equal(got, data) {
				t.Error("a PNG was not written whole at once")
			}
		})
		calls := 0
		s.WaitFor(name+" written", func() bool { s.Do(func() { calls = len(d.stored) }); return calls > 0 })
		if calls != 1 || d.errs[0] != nil {
			t.Errorf("%s: done was called %d times (%v)", name, calls, d.errs)
		}
	}
}

func TestAPictureThatCannotBeWrittenInTheBackground(t *testing.T) {
	s, _ := openEditor(t, "")
	dir := t.TempDir()
	whole := jpegBytes(t, 200, 200)
	s.Do(func() {
		var d told
		if _, err := StorePictureInBackground(dir, "assets", "message", []byte("not a picture"), time.Now(), d.done); err == nil {
			t.Error("bytes that are no picture were stored")
		}
		WaitForPictures()
		if len(d.stored) != 0 {
			t.Error("done was called for bytes that were refused")
		}
		if files, _ := os.ReadDir(filepath.Join(dir, "assets")); len(files) != 0 {
			t.Errorf("%d files were made for bytes that were refused", len(files))
		}

		// Damaged past its first bytes: the file stays as it was copied.
		cut := whole[:len(whole)/2]
		stored, err := StorePictureInBackground(dir, "assets", "message", cut, time.Now(), d.done)
		if err != nil {
			t.Fatal(err)
		}
		WaitForPictures()
		if len(d.errs) != 1 || d.errs[0] == nil {
			t.Errorf("a damaged picture was reported as %v", d.errs)
		}
		if !bytes.Equal(readFile(t, filepath.Join(dir, stored)), cut) {
			t.Error("a damaged picture's file was changed")
		}

		// A decoder that panics is an error like any other.
		pictureAsPNG = func([]byte) ([]byte, error) { panic("damaged") }
		if _, err = StorePictureInBackground(dir, "assets", "message", whole, time.Now(), d.done); err != nil {
			t.Fatal(err)
		}
		WaitForPictures()
		if len(d.errs) != 2 || d.errs[1] == nil {
			t.Errorf("a decoder's panic was reported as %v", d.errs)
		}
	})

	// A file removed before its picture is written is not made again.
	release := heldWrites(t)
	s.Do(func() {
		var d told
		stored, err := StorePictureInBackground(dir, "gone", "message", whole, time.Now(), d.done)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.Remove(filepath.Join(dir, stored)); err != nil {
			t.Fatal(err)
		}
		release()
		WaitForPictures()
		if len(d.errs) != 1 || !errors.Is(d.errs[0], os.ErrNotExist) {
			t.Errorf("a picture whose file was removed was reported as %v", d.errs)
		}
		if files, _ := os.ReadDir(filepath.Join(dir, "gone")); len(files) != 0 {
			t.Errorf("%d files are there after the picture's was removed", len(files))
		}
	})
}

// Whoever reads the file while the PNG takes its place finds one picture or
// the other, whole, and does not stop it from being replaced.
func TestAPictureReadWhileItIsWrittenIsWhole(t *testing.T) {
	s, _ := openEditor(t, "")
	dir := t.TempDir()
	data := jpegBytes(t, 600, 400)
	want, err := asPNG(data)
	if err != nil {
		t.Fatal(err)
	}
	var d told
	stop, read := make(chan struct{}), make(chan int)
	s.Do(func() {
		var files []string
		for range 12 {
			stored, err := StorePictureInBackground(dir, "assets", "message", data, time.Now(), d.done)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, filepath.Join(dir, stored))
		}
		go func() {
			n := 0
			defer func() { read <- n }()
			for {
				for _, f := range files {
					select {
					case <-stop:
						return
					default:
					}
					if got, err := os.ReadFile(f); err == nil && !bytes.Equal(got, data) && !bytes.Equal(got, want) {
						t.Errorf("%d bytes read, which are neither picture", len(got))
					} else if err == nil {
						n++
					}
				}
			}
		}()
		WaitForPictures()
		close(stop)
		if n := <-read; n == 0 {
			t.Error("no picture was read while they were written")
		}
		for i, f := range files {
			if d.errs[i] != nil || !bytes.Equal(readFile(t, f), want) {
				t.Errorf("picture %d was not replaced with its PNG (%v)", i, d.errs[i])
			}
		}
	})
}

// A JPEG pasted into a message box is drawn at its size while it is written,
// and the message sent after the wait names a PNG.
func TestAPicturePastedInTheBackgroundIsDrawnAtOnce(t *testing.T) {
	release := heldWrites(t)
	dir := t.TempDir()
	data := jpegBytes(t, 40, 30)
	var c *Compact
	var d told
	s := uitest.Open(t, uitest.Options{Width: 500, Height: 400}, func(ui *kvitui.UI) unison.Paneler {
		c = NewCompact(ui, CompactOptions{Pictures: PictureFolders{Base: dir}, PasteImage: func() (string, bool) {
			return SavePastedPictureInBackground(dir, "assets", "message", d.done)
		}})
		return c
	})
	s.Do(func() {
		c.Editor.FocusBlock(0, 0)
		unison.ClipboardSetData(drag.Data{Type: uti.JPEG, Data: data})
		c.Editor.KeyDownCallback(unison.KeyV, mod.Control, false)
	})
	s.Sync()
	var stored string
	s.Do(func() {
		ref, ok := ParseImageLine(c.Editor.Doc.Blocks[0].Text)
		if !ok {
			t.Fatalf("the box has %q after the paste", c.Markdown())
		}
		stored = ref.Path
		if p := c.Editor.pictureFor(ref); p.img == nil || p.img.LogicalSize().Width != 40 {
			t.Errorf("the picture is not drawn while it is being written: %s", p.failed)
		}
		if len(d.stored) != 0 {
			t.Error("the picture was written while its writing was held back")
		}
		release()
		WaitForPictures()
	})
	if len(d.stored) != 1 || d.stored[0] != stored || d.errs[0] != nil {
		t.Errorf("done was called with %v (%v), and the box names %q", d.stored, d.errs, stored)
	}
	if _, whole := plainPNG(readFile(t, filepath.Join(dir, stored))); !whole {
		t.Error("the file the message names is not a PNG")
	}
}
