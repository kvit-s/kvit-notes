package app

// Image optimisation: large pictures are downscaled to the display width on
// load, decoded pictures are kept over a byte budget, and loading is lazy
// (only when drawn).

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"

	"github.com/kvit-s/kvit-notes/editor"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

func TestLargePicturesAreDownscaledOnLoad(t *testing.T) {
	nw, nh, ok := scaledSize(3000, 1500)
	if !ok || nw != maxImageWidth || nh != 700 {
		t.Errorf("scaled 3000x1500 = %dx%d ok=%v, want %dx700 true", nw, nh, ok, maxImageWidth)
	}
	if _, _, ok := scaledSize(100, 50); ok {
		t.Error("a small picture must keep its size")
	}
	if _, _, ok := scaledSize(maxImageWidth, 800); ok {
		t.Error("a picture at the limit must keep its size")
	}
	nw, nh, ok = scaledSize(5000, 10)
	if !ok || nw != maxImageWidth || nh < 1 {
		t.Errorf("a thin panorama must keep a line: %dx%d ok=%v", nw, nh, ok)
	}
}

type stubPicture struct{ w, h float32 }

func (d stubPicture) LogicalSize() geom.Size { return geom.NewSize(d.w, d.h) }
func (d stubPicture) DrawInRect(*unison.Canvas, geom.Rect, *unison.SamplingOptions, *unison.Paint) {
}

func TestImageCacheEvictsOverBudget(t *testing.T) {
	c := &imageCache{}
	// Each entry reports 32 MB; the third must evict the oldest.
	c.add("a", stubPicture{w: 10, h: 10}, 32<<20)
	c.add("b", stubPicture{w: 10, h: 10}, 32<<20)
	c.add("c", stubPicture{w: 10, h: 10}, 32<<20)
	if _, ok := c.get("a"); ok {
		t.Error("over budget: the oldest entry should be evicted")
	}
	if _, ok := c.get("c"); !ok {
		t.Error("the newest entry must stay")
	}
	if _, ok := c.get("b"); !ok {
		t.Error("only the oldest entry should go")
	}
}

// A GIF of several frames is loaded as the editor's moving still, which
// plays while the pointer is on it: a file's is read again to play, and a
// picture from the web keeps its bytes, which count in its size.
func TestAMovingGIFIsLoadedAsAMovingStill(t *testing.T) {
	palette := color.Palette{color.RGBA{A: 255}, color.RGBA{R: 255, A: 255}}
	g := &gif.GIF{Delay: []int{10, 10}, Config: image.Config{ColorModel: palette, Width: 30, Height: 20}}
	for _, c := range []uint8{0, 1} {
		f := image.NewPaletted(image.Rect(0, 0, 30, 20), palette)
		for i := range f.Pix {
			f.Pix[i] = c
		}
		g.Image = append(g.Image, f)
	}
	var data bytes.Buffer
	if err := gif.EncodeAll(&data, g); err != nil {
		t.Fatal(err)
	}
	reread := []byte("read again")
	d, size, err := decodeImage(data.Bytes(), ".gif", func() ([]byte, error) { return reread, nil })
	still, ok := d.(*editor.MovingStill)
	if err != nil || !ok || still.LogicalSize() != geom.NewSize(30, 20) || size != 30*20*4 {
		t.Fatalf("a moving GIF file was loaded as %T, size %d (%v)", d, size, err)
	}
	if got, _ := still.Read(); !bytes.Equal(got, reread) {
		t.Errorf("its Read answered %q, want the file read again", got)
	}
	d, size, err = decodeImage(data.Bytes(), ".gif", nil)
	still, ok = d.(*editor.MovingStill)
	if err != nil || !ok || size != 30*20*4+data.Len() {
		t.Fatalf("a moving GIF from the web was loaded as %T, size %d (%v)", d, size, err)
	}
	if got, _ := still.Read(); !bytes.Equal(got, data.Bytes()) {
		t.Error("a moving GIF from the web does not keep its bytes")
	}
}
