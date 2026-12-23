package editor

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Where a document's pictures are found, where a pasted one is written, and
// when the loader reads a picture again.

func TestAPictureIsFoundBesideTheDocumentThenFromTheRootThenTheSite(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "notes")
	site := filepath.Join(root, "static")
	writePicture(t, filepath.Join(base, "a.png"))
	writePicture(t, filepath.Join(root, "a.png"))
	writePicture(t, filepath.Join(root, "assets", "b.png"))
	writePicture(t, filepath.Join(site, "img", "c.png"))
	f := PictureFolders{Base: base, Root: root, Site: site}
	for stored, want := range map[string]string{
		"a.png":                          filepath.Join(base, "a.png"),
		"assets/b.png":                   filepath.Join(root, "assets", "b.png"),
		"/img/c.png":                     filepath.Join(site, "img", "c.png"),
		filepath.Join(root, "a.png"):     filepath.Join(root, "a.png"),
		"missing.png":                    "",
		"https://example.com/p.png":      "https://example.com/p.png",
		"//img/c.png":                    "",
		"":                               "",
		filepath.ToSlash("assets/b.png"): filepath.Join(root, "assets", "b.png"),
	} {
		if got := f.Resolve(stored); got != want {
			t.Errorf("%q resolved to %q, want %q", stored, got, want)
		}
	}
	// With no site folder, "/" paths are looked up in the root.
	if got := (PictureFolders{Root: root}).Resolve("/assets/b.png"); got != filepath.Join(root, "assets", "b.png") {
		t.Errorf("a site path with no site folder resolved to %q", got)
	}
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAPastedPictureIsStoredUnderANameOfItsOwn(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 9, 21, 8, 15, 0, 0, time.Local)
	first, err := StorePicture(dir, "assets", "message", pngBytes(t, 8, 8), at)
	if err != nil || first != "assets/message-20260921-081500.png" {
		t.Fatalf("stored as %q (%v)", first, err)
	}
	second, err := StorePicture(dir, "assets", "message", pngBytes(t, 8, 8), at)
	if err != nil || second != "assets/message-20260921-081500-1.png" {
		t.Errorf("the second was stored as %q (%v)", second, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(first)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Errorf("the stored file is not a PNG: %v", err)
	}
	if _, err := StorePicture(dir, "assets", "message", []byte("not a picture"), at); err == nil {
		t.Error("bytes that are no picture were stored")
	}
	if got, err := StorePicture(dir, "", "Été & co", pngBytes(t, 2, 2), at); err != nil || got != "assets/Été - co-20260921-081500.png" {
		t.Errorf("a name with other characters was stored as %q (%v)", got, err)
	}
	if _, ok := SavePastedPicture("", "assets", "message"); ok {
		t.Error("a picture was pasted with nowhere to put it")
	}
}

func TestTheLoaderReadsAPictureOnceAndAgainWhenItChanges(t *testing.T) {
	startUnison(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "wide.png")
	if err := os.WriteFile(path, pngBytes(t, 3000, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	load := PictureFolders{Base: dir}.Loader()
	first, err := load("wide.png")
	if err != nil {
		t.Fatal(err)
	}
	if w := first.LogicalSize().Width; w != maxPictureWidth {
		t.Errorf("a picture 3000 wide is kept %v wide", w)
	}
	again, _ := load("wide.png")
	if again != first {
		t.Error("an unchanged picture was read again")
	}
	if err := os.WriteFile(path, pngBytes(t, 20, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := load("wide.png")
	if err != nil || changed.LogicalSize().Width != 20 {
		t.Errorf("a changed picture was not read again (%v)", err)
	}
	if _, err := load("https://example.com/p.png"); err == nil {
		t.Error("a web address was loaded as a file")
	}
	if _, err := load("missing.png"); err == nil {
		t.Error("a missing picture loaded")
	}
}

// A pasted PNG is written as it is, since decoding and encoding a screenshot
// again held the window for up to half a second, but without what it says about
// itself and without the bytes Windows' clipboard leaves after its end.
func TestAPastedPNGIsWrittenAsItIs(t *testing.T) {
	dir := t.TempDir()
	img := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for i := range img.Pix {
		img.Pix[i] = byte(i * i)
	}
	// Stored without compression, so that a PNG encoded again is another file.
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	plain := b.Bytes()
	chunk := func(name, body string) []byte {
		out := binary.BigEndian.AppendUint32(nil, uint32(len(body)))
		out = append(append(out, name...), body...)
		return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[4:]))
	}
	headerEnd := 8 + 12 + 13
	noted := slices.Concat(plain[:headerEnd], chunk("tEXt", "Author\x00Ada Example"), chunk("gAMA", "\x00\x00\xb1\x8f"), plain[headerEnd:], make([]byte, 7))
	want := slices.Concat(plain[:headerEnd], chunk("gAMA", "\x00\x00\xb1\x8f"), plain[headerEnd:])
	store := func(data []byte) ([]byte, error) {
		name, err := StorePicture(dir, "assets", "message", data, time.Now())
		if err != nil {
			return nil, err
		}
		return os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	}
	if got, err := store(noted); err != nil || !bytes.Equal(got, want) {
		t.Errorf("a PNG with an author's name and bytes after its end was written as %d bytes, want %d (%v)", len(got), len(want), err)
	} else if back, err := png.Decode(bytes.NewReader(got)); err != nil || !bytes.Equal(back.(*image.NRGBA).Pix, img.Pix) {
		t.Errorf("the picture written is not the one pasted (%v)", err)
	}
	damaged := bytes.Clone(plain)
	damaged[len(damaged)/2] ^= 1
	for name, data := range map[string][]byte{"damaged": damaged, "cut short": plain[:len(plain)-20], "without its end": plain[:len(plain)-12]} {
		if _, ok := plainPNG(data); ok {
			t.Errorf("a PNG %s was taken as whole", name)
		}
	}
	if _, err := store(damaged); err == nil {
		t.Error("a damaged PNG was stored")
	}
	// Another format is still written as a PNG.
	b.Reset()
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	got, err := store(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if c, err := png.DecodeConfig(bytes.NewReader(got)); err != nil || c.Width != 40 || c.Height != 30 {
		t.Errorf("a JPEG was stored as %dx%d (%v)", c.Width, c.Height, err)
	}
}

// BenchmarkStoreScreenshot is what pasting a screenshot of a whole screen holds
// the window for.
func BenchmarkStoreScreenshot(b *testing.B) {
	for _, size := range []image.Point{{X: 1280, Y: 720}, {X: 3840, Y: 2160}} {
		img := image.NewNRGBA(image.Rectangle{Max: size})
		for i := range img.Pix {
			img.Pix[i] = 0xff
			if i/4%size.X > size.X/2 && i%4 != 3 {
				img.Pix[i] = byte(i / 640 * (i%4 + 1))
			}
		}
		var asPNG, asJPEG bytes.Buffer
		if err := errors.Join(png.Encode(&asPNG, img), jpeg.Encode(&asJPEG, img, nil)); err != nil {
			b.Fatal(err)
		}
		for _, f := range []struct {
			name string
			data []byte
		}{{"png", asPNG.Bytes()}, {"jpeg", asJPEG.Bytes()}} {
			if f.name == "jpeg" && size.X > 1280 {
				continue // seconds a time
			}
			b.Run(fmt.Sprintf("%dx%d/%s", size.X, size.Y, f.name), func(b *testing.B) {
				dir := b.TempDir()
				for b.Loop() {
					if _, err := StorePicture(dir, "assets", "shot", f.data, time.Now()); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
