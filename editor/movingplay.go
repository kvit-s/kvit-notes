package editor

// Playing a GIF of several frames in a document. Such a picture is drawn
// still, as its first frame with a "GIF" mark at its top left-hand corner,
// and plays while the pointer is on it: from its first frame when the pointer
// arrives, back to its first frame when the pointer leaves. It does the same
// when opened full size (imagelight.go).
//
// It plays only then because every frame of a moving picture is a frame of
// the whole window: unison has no partial redraw, and a window drawn on the
// processor at 3840 by 2160 pixels takes 100 ms or more a frame, which is
// also why the caret stops blinking after a while. A GIF playing by itself
// would redraw the window 10 to 50 times a second for as long as it is on
// the screen. Only the picture playing is decoded whole; the others keep
// their first frame alone (MovingStill).
//
// A program whose own panels lie over the pictures, and so take the pointer
// from the editor, plays them through PlayPicture and StillPicture.

import (
	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

// moving is the picture playing, or being decoded to play.
type moving struct {
	// path is the picture's name as the document writes it.
	path string
	// still is the picture drawn until it plays.
	still *MovingStill
	// pointer says the pointer coming onto the picture started it, so its
	// leaving stops it; a picture PlayPicture started plays until
	// StillPicture.
	pointer bool
	// ask is the playAsks count it was started with.
	ask int64
	// pic is the moving picture once decoded, nil before.
	pic *MovingPicture
}

// movingDecodes lets one moving picture be decoded at a time, so a pointer
// passing over many GIFs does not hold all of them in memory at once: a
// decode waiting its turn is dropped when its picture is no longer wanted.
var movingDecodes = make(chan struct{}, 1)

// PictureMoves reports whether the picture the document names by stored is a
// GIF of several frames, which plays while the pointer is on it or when
// PlayPicture asks. It is known once the picture is loaded, which drawing it
// does.
func (e *Editor) PictureMoves(stored string) bool {
	return e.movingStill(stored) != nil
}

// movingStill is the still of a moving picture the document names by stored,
// nil for a still picture or one not loaded.
func (e *Editor) movingStill(stored string) *MovingStill {
	p, ok := e.pictures[stored]
	if !ok {
		return nil
	}
	still, moves := p.img.(*MovingStill)
	if !moves || still.Read == nil {
		return nil
	}
	return still
}

// PlayingPicture is the name of the picture playing, or being decoded to
// play; "" for none.
func (e *Editor) PlayingPicture() string {
	if e.play == nil {
		return ""
	}
	return e.play.path
}

// PlayPicture has the moving picture the document names by stored play,
// decoded whole off the interface's thread, until StillPicture, another
// PlayPicture, or the pointer coming onto another moving picture. A picture
// that does not move is left as it is. It answers whether the picture moves.
// Every block naming the picture shows it playing.
func (e *Editor) PlayPicture(stored string) bool {
	return e.playPicture(stored, false)
}

// StillPicture stops the picture playing, and draws it as its first frame
// again.
func (e *Editor) StillPicture() {
	if e.play == nil {
		return
	}
	e.playAsks.Add(1)
	if e.play.pic != nil {
		e.play.pic.Stop()
	}
	e.play = nil
	e.MarkForRedraw()
}

// playPicture starts the picture named stored, as the pointer coming onto it
// asks or as PlayPicture does.
func (e *Editor) playPicture(stored string, byPointer bool) bool {
	still := e.movingStill(stored)
	if still == nil {
		return false
	}
	if e.play != nil && e.play.path == stored {
		if !byPointer {
			e.play.pointer = false
		}
		return true
	}
	e.StillPicture()
	ask := e.playAsks.Add(1)
	e.play = &moving{path: stored, still: still, pointer: byPointer, ask: ask}
	asks := &e.playAsks
	go func() {
		movingDecodes <- struct{}{}
		defer func() { <-movingDecodes }()
		if asks.Load() != ask {
			return
		}
		data, err := still.Read()
		var pic *MovingPicture
		if err == nil {
			pic, err = DecodeMovingPicture(data, maxPictureWidth)
		}
		unison.InvokeTask(func() { e.decodedMoving(ask, pic, err) })
	}()
	// The mark goes as it starts.
	e.MarkForRedraw()
	return true
}

// decodedMoving starts the picture decoded for the ask, unless it was
// stopped or another started since. A picture that cannot be decoded is
// drawn still from then on, without the mark.
func (e *Editor) decodedMoving(ask int64, pic *MovingPicture, err error) {
	play := e.play
	if play == nil || play.ask != ask {
		return
	}
	if err != nil {
		if p, ok := e.pictures[play.path]; ok && p.img == play.still {
			e.pictures[play.path] = picture{img: play.still.Drawable}
		}
		e.play = nil
		e.MarkForRedraw()
		return
	}
	play.pic = pic
	pic.Play(func() bool {
		if e.play != play {
			return false
		}
		if e.Window() == nil || play.pointer && !e.pointerOn(play.path) {
			e.StillPicture()
			return false
		}
		e.MarkForRedraw()
		return true
	})
	e.MarkForRedraw()
}

// pointerOn reports whether the pointer, where it last moved over the editor,
// is still on the picture named stored, which scrolling or a change above it
// may have taken from under it.
func (e *Editor) pointerOn(stored string) bool {
	return e.movingAt(e.PointFromRoot(e.pointerRoot)) == stored
}

// pointMoving plays the moving picture under the pointer, at where, and
// stops the one the pointer started once it is on none; inside is false when
// the pointer has left the editor.
func (e *Editor) pointMoving(where geom.Point, inside bool) {
	target := ""
	if inside {
		e.pointerRoot = e.PointToRoot(where)
		target = e.movingAt(where)
	}
	if target != "" {
		e.playPicture(target, true)
		return
	}
	if e.play != nil && e.play.pointer {
		e.StillPicture()
	}
}

// movingAt is the name of the moving picture drawn at where, "" for none.
// With a picture open full size, that is the only one drawn: nothing under
// it plays.
func (e *Editor) movingAt(where geom.Point) string {
	if e.light != nil {
		ref, _, r, ok := e.lightboxPicture()
		if !ok || e.movingStill(ref.Path) == nil || !where.In(r) {
			return ""
		}
		return ref.Path
	}
	i := e.rowAt(where)
	if i < 0 {
		return ""
	}
	ref, ok, _ := e.pictureBlock(i)
	if !ok || ref.Media {
		return ""
	}
	if _, _, embed := e.embedCard(i); embed {
		return ""
	}
	if e.movingStill(ref.Path) == nil || !where.In(e.pictureRect(i)) {
		return ""
	}
	return ref.Path
}

// pictureDrawn is what an image block draws for its picture p: the frame
// playing, when it is the picture playing, and otherwise the still.
func (e *Editor) pictureDrawn(ref ImageRef, p picture) unison.Drawable {
	if e.play != nil && e.play.path == ref.Path && e.play.pic != nil {
		return e.play.pic
	}
	return p.img
}

// drawMovingMark draws the "GIF" mark at the top left-hand corner of a
// moving picture drawn in r, while it is still, as kvit-ui draws a strong
// neutral chip. A picture too small to hold it goes without, and so does a
// page printed, where nothing plays.
func (e *Editor) drawMovingMark(gc *unison.Canvas, ref ImageRef, p picture, r geom.Rect) {
	if _, moves := p.img.(*MovingStill); !moves || e.Printing || e.play != nil && e.play.path == ref.Path {
		return
	}
	if e.gifMark == nil {
		e.gifMark = kvitui.NewChip(e.ui, "GIF")
		e.gifMark.Tone, e.gifMark.Strong = kvitui.ToneNeutral, true
	}
	in := float32(kvitui.SizeSpaceTight.Of(e.ui))
	_, size, _ := e.gifMark.Sizes(geom.Size{})
	if size.Width+2*in > r.Width || size.Height+2*in > r.Height {
		return
	}
	e.gifMark.SetFrameRect(geom.NewRect(0, 0, size.Width, size.Height))
	gc.Save()
	gc.Translate(geom.NewPoint(r.X+in, r.Y+in))
	e.gifMark.DrawCallback(gc, e.gifMark.ContentRect(false))
	gc.Restore()
}
