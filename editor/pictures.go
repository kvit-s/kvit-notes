package editor

// Pictures in a document drawn away from a vault: where a picture a document
// names is found, and where a picture pasted into a message box is written.
// The editor itself only asks Editor.LoadImage for a picture by the path the
// document writes and Editor.PasteImage for a pasted one; these are what a
// program without a vault of its own gives it.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	_ "image/gif" // pictures a document names may be GIFs
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kvit-s/kvit-ui/kvitui/platform"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/toolbox/v2/uti"
	"github.com/richardwilkes/unison"
	"golang.org/x/image/draw"
)

// PictureFolders are the folders a document's pictures are looked up in.
type PictureFolders struct {
	// Base is the folder a relative path is written against: the folder
	// the document is in, or for a transcript the session folder.
	Base string
	// Root is the folder a path is also looked up in when it is not beside
	// the document: a note in a subfolder names assets/a.png from the
	// project's top. For a file from a track's copy it is that copy, so the
	// pictures drawn are the copy's own.
	Root string
	// Site is the folder a path starting with "/" is looked up in, as a
	// website names a file at its root: static/ in a Hugo site. Root when
	// empty.
	Site string
}

// Resolve is the file a stored picture path names: beside the document, then
// from the top of Root, then as written, and a path starting with "/" from
// the site folder last, the first that is a file. A web address comes back as
// it is, and a path that names no file comes back "".
func (f PictureFolders) Resolve(stored string) string {
	if stored == "" {
		return ""
	}
	if remotePicture(stored) {
		return stored
	}
	native := filepath.FromSlash(stored)
	var candidates []string
	against := func(dir string) {
		if dir == "" {
			return
		}
		if filepath.IsAbs(native) {
			candidates = append(candidates, native)
			return
		}
		candidates = append(candidates, filepath.Join(dir, native))
	}
	against(f.Base)
	against(f.Root)
	if abs, err := filepath.Abs(native); err == nil {
		candidates = append(candidates, abs)
	}
	site := f.Site
	if site == "" {
		site = f.Root
	}
	if rel, ok := strings.CutPrefix(stored, "/"); ok && rel != "" && !strings.HasPrefix(rel, "/") && site != "" {
		candidates = append(candidates, filepath.Join(site, filepath.FromSlash(rel)))
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.Mode().IsRegular() {
			return filepath.Clean(c)
		}
	}
	return ""
}

// remotePicture reports whether a stored path is a web address or a data
// address rather than a file.
func remotePicture(stored string) bool {
	lower := strings.ToLower(strings.TrimSpace(stored))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:")
}

// Loader is what Editor.LoadImage takes for these folders: each picture
// found by Resolve, read once and kept while the file is unchanged, and a
// picture wider than the text column is ever drawn scaled down as it is
// read. A GIF of several frames is answered as a *MovingStill, which reads
// the file again when the picture is to play. A web address is refused; the
// editor draws it as a card.
func (f PictureFolders) Loader() func(stored string) (unison.Drawable, error) {
	type kept struct {
		img      unison.Drawable
		size     int64
		modified time.Time
	}
	var mu sync.Mutex
	cache := map[string]kept{}
	return func(stored string) (unison.Drawable, error) {
		if remotePicture(stored) {
			return nil, errors.New("not a file: " + stored)
		}
		path := f.Resolve(stored)
		if path == "" {
			return nil, errors.New("no such picture")
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if info.Size() > maxPictureBytes {
			return nil, errors.New("picture too large: " + stored)
		}
		mu.Lock()
		k, ok := cache[path]
		mu.Unlock()
		if ok && k.size == info.Size() && k.modified.Equal(info.ModTime()) {
			return k.img, nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		img, err := decodePicture(data, filepath.Ext(path), func() ([]byte, error) { return os.ReadFile(path) })
		if err != nil {
			return nil, err
		}
		mu.Lock()
		cache[path] = kept{img, info.Size(), info.ModTime()}
		mu.Unlock()
		return img, nil
	}
}

// The largest picture file read, and the widest a picture is kept at: the
// text column with room for a high-density screen.
const (
	maxPictureBytes = 64 << 20
	maxPictureWidth = 1400
)

// decodePicture turns picture bytes into something to draw, scaled down to
// maxPictureWidth. A GIF of several frames is a *MovingStill whose Read is
// read, or the bytes themselves when read is nil.
func decodePicture(data []byte, ext string, read func() ([]byte, error)) (unison.Drawable, error) {
	if strings.EqualFold(ext, ".svg") {
		svg, err := unison.NewSVGFromReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		return svgPicture{svg}, nil
	}
	if IsMovingGIF(data) {
		if read == nil {
			read = func() ([]byte, error) { return data, nil }
		}
		if still, err := NewMovingStill(data, maxPictureWidth, read); err == nil {
			return still, nil
		}
		// A GIF whose frames Go cannot read is drawn as the decoder below
		// reads its first frame.
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		// A format the standard library does not read, such as WebP.
		return unison.NewImageFromBytes(data, geom.NewPoint(1, 1))
	}
	b := img.Bounds()
	if b.Dx() > maxPictureWidth {
		h := max(1, b.Dy()*maxPictureWidth/b.Dx())
		dst := image.NewNRGBA(image.Rect(0, 0, maxPictureWidth, h))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
		img = dst
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return unison.NewImageFromBytes(out.Bytes(), geom.NewPoint(1, 1))
}

// svgPicture draws an SVG as a picture of its own size.
type svgPicture struct{ *unison.SVG }

func (s svgPicture) LogicalSize() geom.Size { return s.Size() }

// SavePastedPicture writes the picture on the clipboard into dir/folder as
// "<slug>-<yyyyMMdd-HHmmss>.png", with "-1", "-2" and so on added when that
// name is taken, and answers the path from dir, which is what the image block
// names. It reports false when the clipboard holds no picture or dir is "",
// which leaves a paste to take the clipboard's text instead. Kvit Works'
// message box passes its project's .kvit/pasted folder, "assets" and
// "message".
//
// Under WSL a picture copied in Windows is not on unison's clipboard, so
// Windows' clipboard is asked last. Found there, the paste is done before
// the text is read, which is also the read that crashes WSLg's compositor
// while it is still fetching the picture from Windows.
func SavePastedPicture(dir, folder, slug string) (string, bool) {
	return savePasted(dir, func(data []byte) (string, error) {
		return StorePicture(dir, folder, slug, data, time.Now())
	})
}

// savePasted gives store the picture on the clipboard, in each form it is
// there as until store takes one.
func savePasted(dir string, store func(data []byte) (string, error)) (string, bool) {
	if dir == "" {
		return "", false
	}
	for _, dt := range []*uti.DataType{uti.PNG, uti.JPEG, uti.GIF, uti.WEBP, uti.BMP, uti.TIFF, uti.Image} {
		if !unison.ClipboardHasDataType(dt) {
			continue
		}
		data := unison.ClipboardGetData(dt)
		if len(data) == 0 {
			continue
		}
		if stored, err := store(data); err == nil {
			return stored, true
		}
	}
	if data, ok := platform.WindowsClipboardPicture(); ok {
		if stored, err := store(data); err == nil {
			return stored, true
		}
	}
	return "", false
}

// StorePicture writes picture bytes into dir/folder as SavePastedPicture
// names them, and answers the path from dir. The file is whole when it
// returns. A PNG is written as it is, without what it says about itself
// (plainPNG), which takes a few milliseconds for a screenshot of a whole
// screen; any other picture is decoded and written as PNG, which takes a
// quarter of a second or more for one that size, and which
// StorePictureInBackground does while the window goes on.
func StorePicture(dir, folder, slug string, data []byte, at time.Time) (string, error) {
	out, ok := plainPNG(data)
	if !ok {
		var err error
		if out, err = asPNG(data); err != nil {
			return "", err
		}
	}
	stored, _, err := writePictureFile(dir, folder, slug, out, at)
	return stored, err
}

// asPNG is a picture in any format Go reads as a PNG, with the fastest
// compression, since a paste or a message being sent waits for it.
func asPNG(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// writePictureFile writes a picture's bytes into dir/folder under a name no
// file there has, as SavePastedPicture says, and answers the path from dir
// and the file itself.
func writePictureFile(dir, folder, slug string, data []byte, at time.Time) (stored, file string, err error) {
	if folder == "" {
		folder = "assets"
	}
	target := filepath.Join(dir, filepath.FromSlash(folder))
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", "", err
	}
	base := assetSegment(slug, "image") + "-" + at.Format("20060102-150405")
	name := base + ".png"
	for n := 1; ; n++ {
		if _, err := os.Stat(filepath.Join(target, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s-%d.png", base, n)
	}
	file = filepath.Join(target, name)
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return "", "", err
	}
	rel, err := filepath.Rel(dir, file)
	if err != nil {
		return filepath.ToSlash(file), file, nil
	}
	return filepath.ToSlash(rel), file, nil
}

// pngChunks are the parts of a PNG that say what the picture looks like. The
// others say who or what made it, when and where, or are a program's own.
var pngChunks = map[string]bool{
	"IHDR": true, "PLTE": true, "IDAT": true, "IEND": true, "tRNS": true,
	"cHRM": true, "gAMA": true, "iCCP": true, "sRGB": true, "sBIT": true, "cICP": true,
	"bKGD": true, "pHYs": true,
}

// plainPNG is a whole PNG's bytes without the parts that are not the picture,
// and without anything after its end, where Windows' clipboard can leave
// some bytes. It is false for data that is not a PNG or is damaged. Every
// part of a PNG has a checksum, so nothing has to be decoded to find that out.
func plainPNG(data []byte) ([]byte, bool) {
	const signature = "\x89PNG\r\n\x1a\n"
	if !bytes.HasPrefix(data, []byte(signature)) {
		return nil, false
	}
	if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, false
	}
	out := make([]byte, len(signature), len(data))
	copy(out, signature)
	pixels := false
	for rest := data[len(signature):]; ; {
		// A length, a name of four letters, that many bytes, and a checksum of
		// the name and the bytes.
		if len(rest) < 12 {
			return nil, false
		}
		size := uint64(binary.BigEndian.Uint32(rest))
		if size > uint64(len(rest)-12) {
			return nil, false
		}
		chunk, name := rest[:size+12], string(rest[4:8])
		if crc32.ChecksumIEEE(chunk[4:size+8]) != binary.BigEndian.Uint32(chunk[size+8:]) {
			return nil, false
		}
		if pngChunks[name] {
			out = append(out, chunk...)
		}
		pixels = pixels || name == "IDAT"
		if name == "IEND" {
			return out, pixels
		}
		rest = rest[len(chunk):]
	}
}

// assetSegment keeps letters, digits, "-", "_" and spaces, turning any run
// of other characters into one "-".
func assetSegment(value, fallback string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == ' ' || r > 0x7f && isWord(r):
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	out := strings.TrimRight(strings.TrimSpace(b.String()), "-")
	if out == "" {
		return fallback
	}
	return out
}
