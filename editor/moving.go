package editor

// Moving pictures: a GIF of several frames, such as a recording of a terminal
// an agent makes to show a change working. Go's image packages read only a
// GIF's first frame, which is what a document draws while the GIF is still;
// MovingPicture is the whole GIF, played frame by frame. The editor plays a
// GIF only while the pointer is on it (movingplay.go says why), and a program
// that shows a picture on its own, such as a viewer, may play one for as long
// as it is shown.
//
// A loader tells the editor a picture moves by answering a *MovingStill for
// it: the still picture to draw, and how to read the whole GIF when it is to
// play.

import (
	"bytes"
	"errors"
	"image"
	"image/gif"
	"time"

	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
	"golang.org/x/image/draw"
)

// maxMovingBytes is the most a moving picture's frames may hold, one byte to
// a pixel as GIF keeps them. A GIF over it is drawn as its first frame and
// never plays, since its frames would be kept in memory while it plays. A
// variable so a test can lower it.
var maxMovingBytes = 128 << 20

// maxKeptFrameBytes is the most the frames of one loop may hold as images,
// four bytes to a pixel. A moving picture within it makes each frame's image
// once, the first time through, and reuses it; one over it makes each again
// every time it is shown, which holds no more than one frame in memory but
// copies a frame each time.
const maxKeptFrameBytes = 96 << 20

// A frame asking to be shown for less than shortestDelay (0 or 10 ms) is
// shown for browserDelay, as web browsers show it, since such a GIF was made
// for them.
const (
	shortestDelay = 20 * time.Millisecond
	browserDelay  = 100 * time.Millisecond
)

// movingAfter runs f on unison's thread once d has passed. Tests replace it
// with a clock they step.
var movingAfter = unison.InvokeTaskAfter

// ErrStillPicture is what DecodeMovingPicture answers for bytes that are not
// a GIF of several frames within maxMovingBytes: another kind of picture, a
// GIF of one frame, one too large to play, or a file cut off.
var ErrStillPicture = errors.New("not a moving picture")

// MovingStill is what a picture loader (Editor.LoadImage) answers for a GIF
// of several frames. It draws as its Drawable, the GIF's first frame, and the
// editor reads the whole GIF through Read when the picture is to play:
// while the pointer is on it, or when Editor.PlayPicture asks. Read is called
// off the interface's thread, and only for the one picture playing, so a
// document of many GIFs keeps only their first frames in memory.
type MovingStill struct {
	unison.Drawable
	// Read answers the GIF's bytes, such as by reading its file again.
	Read func() ([]byte, error)
}

// NewMovingStill decodes the first frame of a GIF of several frames as the
// picture a document draws while it is still, within maxWidth pixels (0 for
// its own width) as the editor's loader scales a picture, and answers it
// with read as the way to read the whole GIF. It answers ErrStillPicture for
// any other bytes, which are a still picture.
//
// The first frame is drawn on the GIF's whole logical screen, as the moving
// picture draws it, so the picture keeps its size and place when it starts
// to play.
func NewMovingStill(data []byte, maxWidth int, read func() ([]byte, error)) (*MovingStill, error) {
	img, err := firstFrame(data)
	if err != nil {
		return nil, err
	}
	if w, h := keptSize(img.Rect.Dx(), img.Rect.Dy(), maxWidth); w != img.Rect.Dx() {
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, img.Rect, draw.Over, nil)
		img = dst
	}
	still, err := unison.NewImageFromPixels(img.Rect.Dx(), img.Rect.Dy(), img.Pix, geom.NewPoint(1, 1))
	if err != nil {
		return nil, err
	}
	return &MovingStill{Drawable: still, Read: read}, nil
}

// firstFrame is the first frame of a GIF of several frames on its logical
// screen, unpremultiplied, or ErrStillPicture for anything else.
func firstFrame(data []byte) (*image.NRGBA, error) {
	if !IsMovingGIF(data) {
		return nil, ErrStillPicture
	}
	first, err := gif.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	frame, ok := first.(*image.Paletted)
	if !ok {
		return nil, ErrStillPicture
	}
	config, err := gif.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := screenOf(config, frame)
	if bounds.Empty() {
		return nil, ErrStillPicture
	}
	canvas := make([]byte, bounds.Dx()*bounds.Dy()*4)
	drawFrame(canvas, bounds, frame)
	return &image.NRGBA{Pix: canvas, Stride: bounds.Dx() * 4, Rect: image.Rect(0, 0, bounds.Dx(), bounds.Dy())}, nil
}

// screenOf is a GIF's logical screen, or its first frame's bounds when the
// screen is empty.
func screenOf(config image.Config, first *image.Paletted) image.Rectangle {
	bounds := image.Rect(0, 0, config.Width, config.Height)
	if bounds.Empty() {
		bounds = first.Bounds()
	}
	return bounds
}

// IsMovingGIF reports whether data is a GIF of two frames or more whose
// frames come to maxMovingBytes or less, one byte to a pixel: a GIF
// DecodeMovingPicture reads as a moving picture. It walks the file's blocks
// (the header, the logical screen and its colour table, then each extension
// and each frame's descriptor), skipping each run of compressed data, without
// decoding a pixel, so it is cheap enough to ask of every GIF a document
// names. A file cut off before its trailer, which Go's decoder refuses, does
// not move.
func IsMovingGIF(data []byte) bool {
	if len(data) < 13 || !bytes.HasPrefix(data, []byte("GIF87a")) && !bytes.HasPrefix(data, []byte("GIF89a")) {
		return false
	}
	screenW := int(data[6]) | int(data[7])<<8
	screenH := int(data[8]) | int(data[9])<<8
	at := 13
	// The global colour table, of 2^(n+1) colours of 3 bytes.
	if flags := data[10]; flags&0x80 != 0 {
		at += 3 << (flags&7 + 1)
	}
	// subBlocks skips a run of data sub-blocks, each its length and its
	// bytes, ended by one of length 0.
	subBlocks := func() bool {
		for at < len(data) {
			n := int(data[at])
			at++
			if n == 0 {
				return true
			}
			at += n
		}
		return false
	}
	frames, pixels := 0, 0
	for at < len(data) {
		switch data[at] {
		case 0x21: // an extension: its introducer, its label, its sub-blocks
			at += 2
			if !subBlocks() {
				return false
			}
		case 0x2C: // a frame: its descriptor, colour table, code size, pixels
			if at+10 > len(data) {
				return false
			}
			left := int(data[at+1]) | int(data[at+2])<<8
			top := int(data[at+3]) | int(data[at+4])<<8
			w := int(data[at+5]) | int(data[at+6])<<8
			h := int(data[at+7]) | int(data[at+8])<<8
			// Go's decoder refuses a frame outside the logical screen.
			if left+w > screenW || top+h > screenH {
				return false
			}
			frames++
			if pixels += w * h; pixels > maxMovingBytes {
				return false
			}
			flags := data[at+9]
			at += 10
			if flags&0x80 != 0 {
				at += 3 << (flags&7 + 1)
			}
			at++ // the LZW code size
			if !subBlocks() {
				return false
			}
		case 0x3B: // the trailer
			return frames > 1
		default: // bytes that are no GIF block
			return false
		}
	}
	return false
}

// MovingPicture is a GIF of several frames, drawn as the frame due now. Play
// starts it and Pause holds it on the frame shown; it plays as many times as
// the GIF asks, which is usually for ever, and then stays on its last frame.
// It is used on unison's thread only, except DecodeMovingPicture, which may
// run anywhere.
type MovingPicture struct {
	frames   []*image.Paletted
	delays   []time.Duration
	disposal []byte
	// restarts is how many times it starts again after the first time
	// through, -1 for ever, and restarted how many times it has.
	restarts, restarted int
	// bounds is the GIF's logical screen, which every frame is drawn on.
	bounds image.Rectangle
	// size is the size it is laid out at, kept within the width asked for.
	size geom.Size

	// canvas is the frame shown, unpremultiplied RGBA, and saved what was
	// under a frame that is taken away again when its time is up.
	canvas, saved []byte
	index         int
	// current is the image of the frame shown, made when it is first drawn.
	current *unison.Image
	// kept are the frames' images, made the first time through, when they
	// fit within maxKeptFrameBytes; nil otherwise.
	kept []*unison.Image

	playing bool
	// generation counts the times it was started and held, so a frame due
	// from before is not shown.
	generation int
	onFrame    func() bool
}

// DecodeMovingPicture reads data as a moving picture showing its first frame,
// laid out within maxWidth (0 for its own width) as the editor's loader
// scales a still picture, its shape kept; its frames stay at their own size
// and are drawn scaled. It answers ErrStillPicture for anything IsMovingGIF
// does not accept, and the decoder's error for a GIF it cannot read. It
// decodes every frame, so call it off the interface's thread.
func DecodeMovingPicture(data []byte, maxWidth int) (*MovingPicture, error) {
	if !IsMovingGIF(data) {
		return nil, ErrStillPicture
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return newMovingPicture(g, maxWidth)
}

// newMovingPicture is the moving picture g holds, at its first frame, laid
// out within maxWidth.
func newMovingPicture(g *gif.GIF, maxWidth int) (*MovingPicture, error) {
	if len(g.Image) < 2 {
		return nil, ErrStillPicture
	}
	total := 0
	for _, f := range g.Image {
		total += len(f.Pix)
	}
	bounds := screenOf(g.Config, g.Image[0])
	if total > maxMovingBytes || bounds.Empty() {
		return nil, ErrStillPicture
	}
	w, h := keptSize(bounds.Dx(), bounds.Dy(), maxWidth)
	m := &MovingPicture{frames: g.Image, bounds: bounds, size: geom.NewSize(float32(w), float32(h)),
		canvas: make([]byte, bounds.Dx()*bounds.Dy()*4)}
	switch {
	case g.LoopCount == 0:
		m.restarts = -1
	case g.LoopCount < 0:
		m.restarts = 0
	default:
		m.restarts = g.LoopCount
	}
	m.delays = make([]time.Duration, len(g.Image))
	m.disposal = make([]byte, len(g.Image))
	for i := range g.Image {
		if i < len(g.Delay) {
			m.delays[i] = time.Duration(g.Delay[i]) * 10 * time.Millisecond
		}
		if m.delays[i] < shortestDelay {
			m.delays[i] = browserDelay
		}
		if i < len(g.Disposal) {
			m.disposal[i] = g.Disposal[i]
		}
	}
	if len(g.Image)*len(m.canvas) <= maxKeptFrameBytes {
		m.kept = make([]*unison.Image, len(g.Image))
	}
	m.step(0)
	return m, nil
}

// keptSize is the size a picture w by h pixels is kept at within maxWidth (0
// for no limit): narrower to fit, its shape kept, as decodePicture scales a
// still picture.
func keptSize(w, h, maxWidth int) (int, int) {
	if maxWidth <= 0 || w <= maxWidth {
		return w, h
	}
	return maxWidth, max(1, h*maxWidth/w)
}

// Frames is how many frames it has.
func (m *MovingPicture) Frames() int { return len(m.frames) }

// Frame is the frame shown, counted from 0.
func (m *MovingPicture) Frame() int { return m.index }

// Playing reports whether it is moving on from frame to frame.
func (m *MovingPicture) Playing() bool { return m.playing }

// LogicalSize is the picture's size, within the width it was decoded for.
func (m *MovingPicture) LogicalSize() geom.Size { return m.size }

// DrawInRect draws the frame shown.
func (m *MovingPicture) DrawInRect(gc *unison.Canvas, rect geom.Rect, sampling *unison.SamplingOptions, paint *unison.Paint) {
	if img := m.image(); img != nil {
		img.DrawInRect(gc, rect, sampling, paint)
	}
}

// Play has it move on from frame to frame, from the frame shown, each in its
// time. onFrame runs after each frame is shown, and answering false holds it
// there, as when the panel drawing it has left its window; nil keeps the one
// given before. Once it has played as many times as the GIF asks, it stays on
// its last frame and Play does nothing.
func (m *MovingPicture) Play(onFrame func() bool) {
	if onFrame != nil {
		m.onFrame = onFrame
	}
	if m.playing || m.finished() {
		return
	}
	m.playing = true
	m.generation++
	m.wait()
}

// Pause holds it on the frame shown. A frame that was due is not shown.
func (m *MovingPicture) Pause() {
	if m.playing {
		m.playing = false
		m.generation++
	}
}

// Stop holds it on the frame shown, and lets go of its frames' images.
// unison's image cache hands the same image to anyone who makes one from the
// same pixels, such as a document's still of the first frame, so the images
// are left to the garbage collector rather than disposed of.
func (m *MovingPicture) Stop() {
	m.Pause()
	if m.kept != nil {
		m.kept = make([]*unison.Image, len(m.frames))
	}
}

// finished reports whether it is on its last frame with no time through
// left.
func (m *MovingPicture) finished() bool {
	return m.index == len(m.frames)-1 && m.restarts >= 0 && m.restarted >= m.restarts
}

// wait shows the next frame once the frame shown has had its time.
func (m *MovingPicture) wait() {
	generation := m.generation
	movingAfter(func() {
		if m.playing && m.generation == generation {
			m.advance()
		}
	}, m.delays[m.index])
}

// advance shows the next frame, and waits for the one after it.
func (m *MovingPicture) advance() {
	if m.finished() {
		m.playing = false
		return
	}
	next := m.index + 1
	if next == len(m.frames) {
		next = 0
		m.restarted++
	}
	m.step(next)
	if m.onFrame != nil && !m.onFrame() {
		m.Pause()
		return
	}
	if !m.playing {
		// onFrame held it.
		return
	}
	if m.finished() {
		m.playing = false
		return
	}
	m.wait()
}

// image is the image of the frame on the canvas: the one kept from the first
// time through, or one made now.
func (m *MovingPicture) image() *unison.Image {
	if m.current != nil {
		return m.current
	}
	if m.kept != nil && m.kept[m.index] != nil {
		m.current = m.kept[m.index]
		return m.current
	}
	img, err := unison.NewImageFromPixels(m.bounds.Dx(), m.bounds.Dy(), m.canvas, geom.NewPoint(1, 1))
	if err != nil {
		return nil
	}
	m.current = img
	if m.kept != nil {
		m.kept[m.index] = img
	}
	return img
}

// step puts frame i on the canvas, first taking away the frame before it as
// that frame asks: leaving it, clearing its rectangle, or putting back what
// was under it. The first frame starts from a clear canvas.
func (m *MovingPicture) step(i int) {
	if i == 0 {
		clear(m.canvas)
	} else {
		switch m.disposal[i-1] {
		case gif.DisposalBackground:
			m.clearRect(m.frames[i-1].Bounds())
		case gif.DisposalPrevious:
			if m.saved != nil {
				copy(m.canvas, m.saved)
			}
		}
	}
	if m.disposal[i] == gif.DisposalPrevious {
		if m.saved == nil {
			m.saved = make([]byte, len(m.canvas))
		}
		copy(m.saved, m.canvas)
	}
	drawFrame(m.canvas, m.bounds, m.frames[i])
	m.index = i
	m.current = nil
}

// clearRect makes the canvas within r transparent. A web browser clears to
// transparent rather than to the GIF's background colour, and so does this.
func (m *MovingPicture) clearRect(r image.Rectangle) {
	r = r.Intersect(m.bounds)
	w := m.bounds.Dx()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		at := ((y-m.bounds.Min.Y)*w + r.Min.X - m.bounds.Min.X) * 4
		clear(m.canvas[at : at+r.Dx()*4])
	}
}

// drawFrame puts a frame's opaque pixels over a canvas of unpremultiplied
// RGBA covering bounds; its transparent ones leave what is there. A GIF's
// colours are opaque or wholly transparent, so they are the same
// premultiplied or not.
func drawFrame(canvas []byte, bounds image.Rectangle, f *image.Paletted) {
	var colours [256][4]byte
	var opaque [256]bool
	for k, c := range f.Palette {
		if k >= len(colours) {
			break
		}
		r, g, b, alpha := c.RGBA()
		if alpha == 0 {
			continue
		}
		colours[k] = [4]byte{byte(r >> 8), byte(g >> 8), byte(b >> 8), byte(alpha >> 8)}
		opaque[k] = true
	}
	r := f.Bounds().Intersect(bounds)
	w := bounds.Dx()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		from := f.Pix[f.PixOffset(r.Min.X, y):]
		to := canvas[((y-bounds.Min.Y)*w+r.Min.X-bounds.Min.X)*4:]
		for x := range r.Dx() {
			if k := from[x]; opaque[k] {
				copy(to[x*4:x*4+4], colours[k][:])
			}
		}
	}
}
