package editor

// The moving picture on its own: how each frame is built, how long each is
// shown and how often the GIF loops, pausing, the cheap check of whether a
// GIF moves, and which pictures the loader answers as moving.

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"
)

// The colours of the test GIFs, index 0 transparent.
var (
	clearColour = color.RGBA{}
	red         = color.RGBA{R: 255, A: 255}
	blue        = color.RGBA{B: 255, A: 255}
	green       = color.RGBA{G: 255, A: 255}
	white       = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	testPalette = color.Palette{clearColour, red, blue, green, white}
)

// frameOf is a frame covering r in one colour of testPalette, with the pixels
// at holes left transparent.
func frameOf(r image.Rectangle, colour uint8, holes ...image.Point) *image.Paletted {
	f := image.NewPaletted(r, testPalette)
	for i := range f.Pix {
		f.Pix[i] = colour
	}
	for _, h := range holes {
		f.SetColorIndex(h.X, h.Y, 0)
	}
	return f
}

// gifOf is the GIF g, encoded as a file of it would be.
func gifOf(t *testing.T, g *gif.GIF) []byte {
	t.Helper()
	var data bytes.Buffer
	if err := gif.EncodeAll(&data, g); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

// solidGIF is a GIF w by h of one frame in each colour, each shown for
// hundredths of a second.
func solidGIF(t *testing.T, w, h, hundredths int, colours ...uint8) []byte {
	t.Helper()
	g := &gif.GIF{Config: image.Config{ColorModel: testPalette, Width: w, Height: h}}
	for _, c := range colours {
		g.Image = append(g.Image, frameOf(image.Rect(0, 0, w, h), c))
		g.Delay = append(g.Delay, hundredths)
	}
	return gifOf(t, g)
}

func decodeMovingForTest(t *testing.T, data []byte) *MovingPicture {
	t.Helper()
	m, err := DecodeMovingPicture(data, 0)
	if err != nil {
		t.Fatalf("the GIF was not read as moving: %v", err)
	}
	return m
}

// pixelAt is the colour of the frame shown at x, y.
func pixelAt(m *MovingPicture, x, y int) color.RGBA {
	at := (y*m.bounds.Dx() + x) * 4
	return color.RGBA{R: m.canvas[at], G: m.canvas[at+1], B: m.canvas[at+2], A: m.canvas[at+3]}
}

func wantPixels(t *testing.T, m *MovingPicture, want map[image.Point]color.RGBA) {
	t.Helper()
	for at, colour := range want {
		if got := pixelAt(m, at.X, at.Y); got != colour {
			t.Errorf("frame %d at %v is %v, want %v", m.Frame(), at, got, colour)
		}
	}
}

// steppedClock replaces the timer frames wait on with a list of what is due,
// run by the test, and records how long each wait was.
type steppedClock struct {
	due    []func()
	delays []time.Duration
}

func useSteppedClock(t *testing.T) *steppedClock {
	c := &steppedClock{}
	was := movingAfter
	movingAfter = func(f func(), d time.Duration) {
		c.due = append(c.due, f)
		c.delays = append(c.delays, d)
	}
	t.Cleanup(func() { movingAfter = was })
	return c
}

// tick runs what is due, as the time passing would.
func (c *steppedClock) tick() {
	due := c.due
	c.due = nil
	for _, f := range due {
		f()
	}
}

// A GIF of several frames is read as a moving picture; one of a single
// frame, a picture of another kind and a broken GIF are not.
func TestOnlyAGIFOfSeveralFramesMoves(t *testing.T) {
	two := solidGIF(t, 4, 4, 10, 1, 2)
	m, err := DecodeMovingPicture(two, 0)
	if err != nil || m.Frames() != 2 || m.LogicalSize() != geom.NewSize(4, 4) {
		t.Fatalf("a GIF of two frames was read as %+v (%v)", m, err)
	}
	for name, data := range map[string][]byte{
		"a GIF of one frame": solidGIF(t, 4, 4, 10, 1),
		"a PNG":              pngBytes(t, 4, 4),
		"a broken GIF":       []byte("GIF89a and then nothing"),
	} {
		if _, err := DecodeMovingPicture(data, 0); !errors.Is(err, ErrStillPicture) {
			t.Errorf("%s was read as moving (%v)", name, err)
		}
	}
}

// Each frame is drawn over the one before, its transparent pixels showing
// what is under them, after the frame before is taken away as it asks: left,
// cleared to transparent, or put back to what was under it. A loop starts
// again from a clear picture.
func TestFramesAreDrawnAsTheGIFAsks(t *testing.T) {
	g := &gif.GIF{
		Image: []*image.Paletted{
			// A red square with a hole at 3,3.
			frameOf(image.Rect(0, 0, 4, 4), 1, image.Pt(3, 3)),
			// Blue over the middle, cleared when its time is up.
			frameOf(image.Rect(1, 1, 3, 3), 2),
			// Green at the top left corner, taken back when its time is up.
			frameOf(image.Rect(0, 0, 1, 1), 3),
			// White at the bottom left corner.
			frameOf(image.Rect(0, 3, 1, 4), 4),
		},
		Delay:    []int{10, 10, 10, 10},
		Disposal: []byte{gif.DisposalNone, gif.DisposalBackground, gif.DisposalPrevious, gif.DisposalNone},
		Config:   image.Config{Width: 4, Height: 4},
	}
	m := decodeMovingForTest(t, gifOf(t, g))
	wantPixels(t, m, map[image.Point]color.RGBA{{0, 0}: red, {1, 1}: red, {3, 3}: clearColour})
	m.step(1)
	wantPixels(t, m, map[image.Point]color.RGBA{{0, 0}: red, {1, 1}: blue, {2, 2}: blue, {3, 3}: clearColour})
	m.step(2)
	wantPixels(t, m, map[image.Point]color.RGBA{{0, 0}: green, {1, 1}: clearColour, {2, 2}: clearColour, {3, 0}: red})
	m.step(3)
	wantPixels(t, m, map[image.Point]color.RGBA{{0, 0}: red, {1, 1}: clearColour, {0, 3}: white, {3, 0}: red})
	m.step(0)
	wantPixels(t, m, map[image.Point]color.RGBA{{0, 0}: red, {1, 1}: red, {0, 3}: red, {3, 3}: clearColour})
}

// A frame is shown for its own time; one asking for 0 or 10 ms is shown for
// 100 ms, as a web browser shows it. A GIF asking to be played once stays on
// its last frame, one asking to loop goes on, and one asking for one loop
// more plays twice.
func TestFramesTakeTheirTimeAndLoopAsTheGIFAsks(t *testing.T) {
	square := image.Rect(0, 0, 2, 2)
	frames := []*image.Paletted{frameOf(square, 1), frameOf(square, 2), frameOf(square, 3)}

	once := &gif.GIF{Image: frames, Delay: []int{0, 1, 50}, LoopCount: -1}
	clock := useSteppedClock(t)
	m := decodeMovingForTest(t, gifOf(t, once))
	shown := 0
	m.Play(func() bool { shown++; return true })
	for range 5 {
		clock.tick()
	}
	if m.Frame() != 2 || m.Playing() || shown != 2 {
		t.Errorf("played once: on frame %d, playing %v, %d frames shown", m.Frame(), m.Playing(), shown)
	}
	if want := []time.Duration{browserDelay, browserDelay}; len(clock.delays) != 2 ||
		clock.delays[0] != want[0] || clock.delays[1] != want[1] {
		t.Errorf("the frames waited %v, want %v", clock.delays, want)
	}
	m.Play(nil)
	if m.Playing() || len(clock.due) != 0 {
		t.Error("a picture played to its end started again")
	}

	forever := &gif.GIF{Image: frames, Delay: []int{5, 7, 9}, LoopCount: 0}
	clock = useSteppedClock(t)
	m = decodeMovingForTest(t, gifOf(t, forever))
	m.Play(func() bool { m.image(); return true })
	for range 7 {
		clock.tick()
	}
	if m.Frame() != 1 || !m.Playing() {
		t.Errorf("looping: on frame %d after 7 frames, playing %v", m.Frame(), m.Playing())
	}
	want := []time.Duration{50, 70, 90, 50, 70, 90, 50, 70}
	for i, d := range clock.delays {
		if i >= len(want) || d != want[i]*time.Millisecond {
			t.Fatalf("looping: the frames waited %v, want %v ms", clock.delays, want)
		}
	}
	// The second time through, each frame's image is the one made the first
	// time.
	if m.kept[0] == nil || m.image() != m.kept[1] {
		t.Error("the frames' images were not kept")
	}

	twice := &gif.GIF{Image: frames, Delay: []int{5, 5, 5}, LoopCount: 1}
	clock = useSteppedClock(t)
	m = decodeMovingForTest(t, gifOf(t, twice))
	m.Play(func() bool { return true })
	for range 10 {
		clock.tick()
	}
	if m.Frame() != 2 || m.Playing() || len(clock.delays) != 5 {
		t.Errorf("played twice: on frame %d, playing %v, %d waits", m.Frame(), m.Playing(), len(clock.delays))
	}
}

// Pause holds the frame shown, and the frame that was due when it was held
// does not come; Play goes on from there. A panel that has gone stops it.
func TestAPausedPictureHoldsItsFrame(t *testing.T) {
	clock := useSteppedClock(t)
	m := decodeMovingForTest(t, solidGIF(t, 2, 2, 5, 1, 2, 3))
	m.Play(func() bool { return true })
	clock.tick()
	m.Pause()
	clock.tick()
	if m.Frame() != 1 || m.Playing() {
		t.Fatalf("paused on frame 1, now on %d, playing %v", m.Frame(), m.Playing())
	}
	m.Play(nil)
	clock.tick()
	if m.Frame() != 2 {
		t.Errorf("played on to frame %d, want 2", m.Frame())
	}
	gone := false
	m.Play(func() bool { return !gone })
	gone = true
	clock.tick()
	if m.Playing() || m.Frame() != 0 {
		t.Errorf("with its panel gone, on frame %d, playing %v", m.Frame(), m.Playing())
	}
	clock.tick()
	if m.Frame() != 0 {
		t.Errorf("a held picture moved on to frame %d", m.Frame())
	}
}

// Whether a GIF moves is read from its blocks: two frames move, with or
// without colour tables of their own and extensions between them; one frame,
// a cut-off file, a frame outside the picture and another kind of picture do
// not.
func TestAGIFMovesWhenItsBlocksHoldTwoFrames(t *testing.T) {
	square := image.Rect(0, 0, 4, 4)
	own := frameOf(square, 2)
	own.Palette = color.Palette{clearColour, blue, green}
	for name, g := range map[string]*gif.GIF{
		"two frames":      {Image: []*image.Paletted{frameOf(square, 1), frameOf(square, 2)}, Delay: []int{5, 5}},
		"looping":         {Image: []*image.Paletted{frameOf(square, 1), frameOf(square, 2)}, Delay: []int{5, 5}, LoopCount: 0},
		"played once":     {Image: []*image.Paletted{frameOf(square, 1), frameOf(square, 2)}, Delay: []int{5, 5}, LoopCount: -1},
		"own colours":     {Image: []*image.Paletted{frameOf(square, 1), own}, Delay: []int{5, 5}},
		"global and none": {Image: []*image.Paletted{frameOf(square, 1), frameOf(square, 3)}, Delay: []int{5, 5}, Config: image.Config{ColorModel: testPalette, Width: 4, Height: 4}},
		"disposals":       {Image: []*image.Paletted{frameOf(square, 1), frameOf(image.Rect(1, 1, 3, 3), 3)}, Delay: []int{5, 5}, Disposal: []byte{gif.DisposalBackground, gif.DisposalPrevious}},
	} {
		if !IsMovingGIF(gifOf(t, g)) {
			t.Errorf("%s: not read as moving", name)
		}
	}
	one := gifOf(t, &gif.GIF{Image: []*image.Paletted{frameOf(square, 1)}, Delay: []int{5}})
	if IsMovingGIF(one) {
		t.Error("a GIF of one frame was read as moving")
	}
	two := solidGIF(t, 4, 4, 5, 1, 2)
	for name, data := range map[string][]byte{
		"cut in the second frame":  two[:len(two)-8],
		"cut before the trailer":   two[:len(two)-1],
		"cut in the header":        two[:12],
		"a PNG":                    pngBytes(t, 4, 4),
		"nothing":                  nil,
		"a second frame too large": withScreen(two, 4, 2),
	} {
		if IsMovingGIF(data) {
			t.Errorf("%s was read as moving", name)
		}
	}
}

// withScreen is a GIF's bytes with its logical screen made w by h.
func withScreen(data []byte, w, h int) []byte {
	out := bytes.Clone(data)
	out[6], out[7], out[8], out[9] = byte(w), byte(w>>8), byte(h), byte(h>>8)
	return out
}

// A GIF whose frames hold more than the most kept is drawn as its first
// frame, without being decoded whole, and the loader answers it as a still
// picture.
func TestAGIFTooLargeToKeepIsDrawnStill(t *testing.T) {
	startUnison(t)
	was := maxMovingBytes
	maxMovingBytes = 8 * 8 * 2
	t.Cleanup(func() { maxMovingBytes = was })
	large, small := solidGIF(t, 9, 9, 5, 1, 2), solidGIF(t, 8, 8, 5, 1, 2)
	if IsMovingGIF(large) {
		t.Error("a GIF over the most kept was read as moving")
	}
	if _, err := DecodeMovingPicture(large, 0); !errors.Is(err, ErrStillPicture) {
		t.Errorf("a GIF over the most kept was decoded as moving (%v)", err)
	}
	if !IsMovingGIF(small) {
		t.Error("a GIF within the most kept was not read as moving")
	}
	img, err := decodePicture(large, ".gif", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, moves := img.(*MovingStill); moves || img.LogicalSize() != geom.NewSize(9, 9) {
		t.Errorf("a GIF over the most kept was loaded as %T of %v", img, img.LogicalSize())
	}
}

// A moving picture asked for within a width is laid out within it, its
// shape kept, as a still picture is scaled; its frames keep their own size.
func TestAMovingPictureIsLaidOutWithinTheWidthAsked(t *testing.T) {
	data := solidGIF(t, 40, 20, 5, 1, 2)
	m, err := DecodeMovingPicture(data, 10)
	if err != nil || m.LogicalSize() != geom.NewSize(10, 5) || m.bounds.Dx() != 40 {
		t.Errorf("within 10: %+v (%v)", m, err)
	}
	if m, _ := DecodeMovingPicture(data, 0); m.LogicalSize() != geom.NewSize(40, 20) {
		t.Errorf("at its own size: %v", m.LogicalSize())
	}
	still, err := NewMovingStill(data, 10, nil)
	if err != nil || still.LogicalSize() != geom.NewSize(10, 5) {
		t.Errorf("its still within 10: %v (%v)", still, err)
	}
}

// startUnison starts unison on a headless screen, which is what registers
// the decoders the loader reads a PNG with, so a test of the loader passes
// when it runs on its own.
func startUnison(t *testing.T) {
	t.Helper()
	openEditor(t, "")
}

// The still of a moving GIF is its first frame on the GIF's whole picture,
// as the moving picture draws it: a first frame smaller than the picture
// leaves the rest clear, so the picture keeps its size when it plays.
func TestTheStillOfAMovingGIFIsItsFirstFrameOnTheWholePicture(t *testing.T) {
	g := &gif.GIF{
		Image:  []*image.Paletted{frameOf(image.Rect(2, 1, 6, 3), 1), frameOf(image.Rect(0, 0, 8, 4), 2)},
		Delay:  []int{5, 5},
		Config: image.Config{ColorModel: testPalette, Width: 8, Height: 4},
	}
	first, err := firstFrame(gifOf(t, g))
	if err != nil {
		t.Fatal(err)
	}
	if first.Bounds() != image.Rect(0, 0, 8, 4) {
		t.Fatalf("the still is %v, want the whole 8 by 4", first.Bounds())
	}
	for at, want := range map[image.Point]color.NRGBA{{2, 1}: {R: 255, A: 255}, {5, 2}: {R: 255, A: 255}, {0, 0}: {}, {7, 3}: {}} {
		if got := first.NRGBAAt(at.X, at.Y); got != want {
			t.Errorf("the still at %v is %v, want %v", at, got, want)
		}
	}
}

// The loader answers a GIF of several frames as a moving still that reads
// its file again to play, and every still picture as before: a PNG and a GIF
// of one frame are images of their own size.
func TestTheLoaderAnswersAMovingGIFAsAMovingStill(t *testing.T) {
	startUnison(t)
	dir := t.TempDir()
	moving := solidGIF(t, 6, 4, 5, 1, 2, 3)
	for name, data := range map[string][]byte{
		"moving.gif": moving,
		"one.gif":    solidGIF(t, 6, 4, 5, 1),
		"still.png":  pngBytes(t, 6, 4),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	load := PictureFolders{Base: dir}.Loader()
	img, err := load("moving.gif")
	if err != nil {
		t.Fatal(err)
	}
	still, ok := img.(*MovingStill)
	if !ok || still.LogicalSize() != geom.NewSize(6, 4) {
		t.Fatalf("the moving GIF was loaded as %T", img)
	}
	if data, err := still.Read(); err != nil || !bytes.Equal(data, moving) {
		t.Errorf("its Read answered %d bytes (%v), want the file's %d", len(data), err, len(moving))
	}
	for _, name := range []string{"one.gif", "still.png"} {
		img, err := load(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, moves := img.(*MovingStill); moves || img.LogicalSize() != geom.NewSize(6, 4) {
			t.Errorf("%s was loaded as %T of %v", name, img, img.LogicalSize())
		}
	}
}
