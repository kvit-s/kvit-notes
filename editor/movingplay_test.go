package editor

// A GIF of several frames in a document: drawn still with its "GIF" mark,
// played while the pointer is on it and still again once it leaves, and
// played and stopped from outside the editor by its name.

import (
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison/enums/mod"
)

// movingNote is a note with a GIF of three frames, red, blue and green,
// between two paragraphs, and a PNG under them.
const movingNote = "A recording of the change:\n\n![The change](anim.gif)\n\nAnd a still picture.\n\n![Still](still.png)\n"

// openMovingNote opens movingNote with its pictures in a folder of their own,
// read through the editor's loader, on a clock the test steps.
func openMovingNote(t *testing.T) (*uitest.Session, *Editor, *steppedClock) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "anim.gif"), solidGIF(t, 160, 100, 10, 1, 2, 3), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "still.png"), pngBytes(t, 160, 100), 0o644); err != nil {
		t.Fatal(err)
	}
	clock := useSteppedClock(t)
	s, e := openEditor(t, movingNote)
	s.Do(func() {
		e.LoadImage = PictureFolders{Base: dir}.Loader()
		e.ClearPictures()
	})
	s.Sync()
	return s, e, clock
}

// blockOf is the index of the block naming a picture.
func blockOf(s *uitest.Session, e *Editor, stored string) int {
	at := -1
	s.Do(func() {
		for _, spot := range e.PictureSpots() {
			if spot.Path == stored {
				at = spot.Block
			}
		}
	})
	return at
}

// colourAt is the colour the window draws at a point of the editor.
func colourAt(s *uitest.Session, e *Editor, at geom.Point) color.RGBA {
	var x, y int
	s.Do(func() {
		p := s.Screen.PanelPoint(e, at)
		sc := s.Screen.Scale()
		x, y = int(p.X*sc), int(p.Y*sc)
	})
	r, g, b, a := s.Capture().At(x, y).RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

// within is the point of r a fraction of its width and height in from its
// top left.
func within(r geom.Rect, fx, fy float32) geom.Point {
	return geom.NewPoint(r.X+r.Width*fx, r.Y+r.Height*fy)
}

// pictureColour is the colour the window draws at a point of block i's
// picture, a fraction of its width and height in from its top left.
func pictureColour(s *uitest.Session, e *Editor, i int, fx, fy float32) color.RGBA {
	var r geom.Rect
	s.Do(func() { r = e.pictureRect(i) })
	return colourAt(s, e, within(r, fx, fy))
}

// pointTo moves the pointer to a point of the editor.
func pointTo(s *uitest.Session, e *Editor, at geom.Point) {
	var p geom.Point
	s.Do(func() { p = s.Screen.PanelPoint(e, at) })
	s.Screen.MouseMove(p, mod.None)
	s.Sync()
}

// pointAt moves the pointer onto block i's picture, a fraction of its width
// and height in from its top left.
func pointAt(s *uitest.Session, e *Editor, i int, fx, fy float32) {
	var r geom.Rect
	s.Do(func() { r = e.pictureRect(i) })
	pointTo(s, e, within(r, fx, fy))
}

// pointAtRow moves the pointer onto the text of row i.
func pointAtRow(s *uitest.Session, e *Editor, i int) {
	var p geom.Point
	s.Do(func() { p = s.Screen.PanelPoint(e, e.RowRect(i).Center()) })
	s.Screen.MouseMove(p, mod.None)
	s.Sync()
}

// tickFrames runs the frames due, n times, as the time passing would.
func tickFrames(s *uitest.Session, clock *steppedClock, n int) {
	for range n {
		s.Do(clock.tick)
	}
	s.Sync()
}

// markShows reports whether the "GIF" mark is drawn at the top left of
// block i's picture.
func markShows(s *uitest.Session, e *Editor, i int) bool {
	var r geom.Rect
	s.Do(func() { r = e.pictureRect(i) })
	return markShowsIn(s, e, r)
}

// markShowsIn reports whether the "GIF" mark is drawn at the top left of a
// still picture drawn in r: the strong neutral chip's fill, which is not the
// red of the first frame.
func markShowsIn(s *uitest.Session, e *Editor, r geom.Rect) bool {
	var in float32
	s.Do(func() { in = float32(e.ui.Interface.SpaceTight()) })
	return colourAt(s, e, geom.NewPoint(r.X+in+3, r.Y+in+3)) != red
}

func TestAMovingPicturePlaysWhileThePointerIsOnIt(t *testing.T) {
	s, e, clock := openMovingNote(t)
	gifAt, pngAt := blockOf(s, e, "anim.gif"), blockOf(s, e, "still.png")
	if gifAt < 0 || pngAt < 0 {
		t.Fatalf("the pictures are not drawn: %d, %d", gifAt, pngAt)
	}
	var moves, stillMoves bool
	s.Do(func() { moves, stillMoves = e.PictureMoves("anim.gif"), e.PictureMoves("still.png") })
	if !moves || stillMoves {
		t.Fatalf("the GIF moves: %v, the PNG moves: %v", moves, stillMoves)
	}
	// Still, it is its first frame with the mark at its corner.
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != red {
		t.Fatalf("the still GIF is drawn %v, want its first frame's red", got)
	}
	if !markShows(s, e, gifAt) {
		t.Error("the still GIF has no mark at its corner")
	}

	// The pointer coming onto it plays it: decoded off the interface's
	// thread, then a frame each tick of the clock.
	pointAt(s, e, gifAt, 0.5, 0.5)
	s.WaitFor("the GIF to be decoded", func() bool { return e.play != nil && e.play.pic != nil })
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != red {
		t.Errorf("the GIF starts on %v, want its first frame's red", got)
	}
	if markShows(s, e, gifAt) {
		t.Error("the mark is drawn on the GIF playing")
	}
	tickFrames(s, clock, 1)
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != blue {
		t.Errorf("after one frame's time the GIF is %v, want the second frame's blue", got)
	}
	tickFrames(s, clock, 1)
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != green {
		t.Errorf("after two frames' time the GIF is %v, want the third frame's green", got)
	}
	// Moving about on it does not start it again.
	pointAt(s, e, gifAt, 0.3, 0.6)
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != green {
		t.Errorf("moving on the GIF made it %v, want it still on green", got)
	}

	// The pointer leaving it stops it, back on its first frame, with its mark.
	pointAtRow(s, e, 0)
	var playing string
	s.Do(func() { playing = e.PlayingPicture() })
	if playing != "" {
		t.Errorf("with the pointer gone, %q plays", playing)
	}
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != red {
		t.Errorf("the GIF left is drawn %v, want its first frame's red", got)
	}
	if !markShows(s, e, gifAt) {
		t.Error("the GIF left has no mark")
	}
	if len(clock.due) != 0 {
		tickFrames(s, clock, 1)
		if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != red {
			t.Errorf("a frame due when the pointer left was shown: %v", got)
		}
	}

	// A still picture does not play, and the pointer leaving the editor
	// stops the GIF it started.
	pointAt(s, e, pngAt, 0.5, 0.5)
	s.Do(func() { playing = e.PlayingPicture() })
	if playing != "" {
		t.Errorf("the pointer on the PNG plays %q", playing)
	}
	pointAt(s, e, gifAt, 0.5, 0.5)
	s.WaitFor("the GIF to be decoded again", func() bool { return e.play != nil && e.play.pic != nil })
	s.Screen.MouseMove(geom.NewPoint(1, 1), mod.None)
	s.Sync()
	s.Do(func() { playing = e.PlayingPicture() })
	if playing != "" {
		t.Errorf("with the pointer out of the editor, %q plays", playing)
	}
}

// A program whose own panels lie over the pictures plays one by its name,
// and the editor's pointer leaving does not stop it; StillPicture does.
func TestAMovingPicturePlaysWhenTheProgramAsks(t *testing.T) {
	s, e, clock := openMovingNote(t)
	gifAt := blockOf(s, e, "anim.gif")
	var played, stillPlayed bool
	s.Do(func() { played, stillPlayed = e.PlayPicture("anim.gif"), e.PlayPicture("still.png") })
	if !played || stillPlayed {
		t.Fatalf("PlayPicture answered %v for the GIF and %v for the PNG", played, stillPlayed)
	}
	s.WaitFor("the GIF to be decoded", func() bool { return e.play != nil && e.play.pic != nil })
	tickFrames(s, clock, 1)
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); got != blue {
		t.Errorf("the GIF asked to play is %v after a frame, want blue", got)
	}
	pointAtRow(s, e, 0)
	s.Screen.MouseMove(geom.NewPoint(1, 1), mod.None)
	s.Sync()
	var playing string
	s.Do(func() { playing = e.PlayingPicture() })
	if playing != "anim.gif" {
		t.Errorf("the pointer moving about stopped the GIF the program played: %q plays", playing)
	}
	s.Do(e.StillPicture)
	s.Sync()
	s.Do(func() { playing = e.PlayingPicture() })
	if got := pictureColour(s, e, gifAt, 0.5, 0.5); playing != "" || got != red {
		t.Errorf("after StillPicture %q plays and the GIF is %v", playing, got)
	}
}

// A GIF whose whole cannot be read is drawn still from then on, without its
// mark, and is not asked for again.
func TestAMovingPictureThatCannotBeReadStaysStill(t *testing.T) {
	s, e, _ := openMovingNote(t)
	gifAt := blockOf(s, e, "anim.gif")
	reads := 0
	s.Do(func() {
		p := e.pictures["anim.gif"]
		still := p.img.(*MovingStill)
		e.pictures["anim.gif"] = picture{img: &MovingStill{Drawable: still.Drawable, Read: func() ([]byte, error) {
			reads++
			return nil, errors.New("gone")
		}}}
	})
	pointAt(s, e, gifAt, 0.5, 0.5)
	s.WaitFor("the read to fail", func() bool { return e.play == nil })
	var moves bool
	s.Do(func() { moves = e.PictureMoves("anim.gif") })
	if moves || markShows(s, e, gifAt) {
		t.Errorf("a GIF that cannot be read still moves (%v) or has its mark", moves)
	}
	pointAtRow(s, e, 0)
	pointAt(s, e, gifAt, 0.5, 0.5)
	if reads != 1 {
		t.Errorf("the GIF was read %d times, want once", reads)
	}
}

// A moving picture opened full size plays while the pointer is on it there,
// and stops when the pointer goes to the cover around it.
func TestAMovingPictureOpenedFullSizePlaysWhileThePointerIsOnIt(t *testing.T) {
	s, e, clock := openMovingNote(t)
	gifAt := blockOf(s, e, "anim.gif")
	var note, full geom.Rect
	s.Do(func() {
		note = e.pictureRect(gifAt)
		e.OpenLightbox("anim.gif", "The change")
		_, _, full, _ = e.lightboxPicture()
	})
	s.Sync()
	if full.Width <= note.Width {
		t.Fatalf("the full-size picture is %v, no larger than the note's %v", full, note)
	}
	if got := colourAt(s, e, within(full, 0.5, 0.5)); got != red {
		t.Fatalf("the full-size GIF is drawn %v, want its first frame's red", got)
	}
	if !markShowsIn(s, e, full) {
		t.Error("the full-size GIF has no mark while still")
	}
	pointTo(s, e, within(full, 0.5, 0.5))
	s.WaitFor("the GIF to be decoded", func() bool { return e.play != nil && e.play.pic != nil })
	tickFrames(s, clock, 1)
	if got := colourAt(s, e, within(full, 0.5, 0.5)); got != blue {
		t.Errorf("the full-size GIF is %v after a frame, want blue", got)
	}
	// The cover around the picture is not the picture.
	pointTo(s, e, geom.NewPoint(full.X-10, full.Y+full.Height/2))
	var playing string
	s.Do(func() { playing = e.PlayingPicture() })
	if got := colourAt(s, e, within(full, 0.5, 0.5)); playing != "" || got != red {
		t.Errorf("with the pointer on the cover, %q plays and the GIF is %v", playing, got)
	}
	// Closing it with the GIF playing stops it once the pointer is no longer
	// on a picture that moves.
	pointTo(s, e, within(full, 0.5, 0.5))
	s.WaitFor("the GIF to be decoded again", func() bool { return e.play != nil && e.play.pic != nil })
	s.Do(e.CloseLightbox)
	pointAtRow(s, e, 0)
	s.Do(func() { playing = e.PlayingPicture() })
	if playing != "" {
		t.Errorf("after closing, with the pointer on text, %q plays", playing)
	}
}
