package editor

// The caret blinks for blinkFor after it last moved or text was typed, and
// then stays shown with nothing redrawn for it, until a key, typed text or a
// press starts the blink again. The test sets the editor's clock, so it waits
// a few of the blink task's ticks rather than blinkFor.

import (
	"testing"
	"time"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/toolbox/v2/geom"
	"github.com/richardwilkes/unison"
)

func TestCaretBlinkStopsWhenIdle(t *testing.T) {
	var e *Editor
	s := uitest.Open(t, uitest.Options{Width: 700, Height: 500, Motion: true}, func(ui *kvitui.UI) unison.Paneler {
		e = New(ui, NewDoc(ParseMarkdown("A paragraph to type in.\n\nA second one.\n")))
		return e
	})
	// clock and draws are read and written on the interface thread only.
	clock := time.Now()
	draws := 0
	s.Do(func() {
		e.now = func() time.Time { return clock }
		draw := e.DrawCallback
		e.DrawCallback = func(gc *unison.Canvas, dirty geom.Rect) {
			draws++
			draw(gc, dirty)
		}
	})
	type state struct {
		blinking, off bool
		draws         int
	}
	read := func() (st state) {
		s.Do(func() { st = state{e.blinking, e.blinkOff, draws} })
		return st
	}
	// at sets the clock to since after the caret was last touched.
	at := func(since time.Duration) {
		s.Do(func() { clock = e.blinkFrom.Add(since) })
	}
	// until waits for the blink task's ticks to make ok true.
	until := func(what string, ok func(state) bool) {
		t.Helper()
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if ok(read()) {
				return
			}
		}
		t.Fatalf("waited 3 s for %s: %+v", what, read())
	}
	// offHalf is a time in the caret's off half; pastLimit is one after
	// blinkFor that is also in an off half, so a blink that did not stop
	// would hide the caret there.
	offHalf := blinkPeriod + blinkPeriod/2
	n := int(blinkFor/blinkPeriod) + 1
	if n%2 == 0 {
		n++
	}
	pastLimit := time.Duration(n)*blinkPeriod + blinkPeriod/2
	// blinks checks that the caret blinks, and then that it stops shown.
	blinks := func(after string) {
		t.Helper()
		if st := read(); !st.blinking || st.off {
			t.Fatalf("after %s the caret is not blinking from shown: %+v", after, st)
		}
		drawn := read().draws
		at(offHalf)
		until("the caret's off half after "+after, func(st state) bool { return st.off && st.draws > drawn })
		at(pastLimit)
		until("the blink to stop after "+after, func(st state) bool { return !st.blinking })
		if st := read(); st.off {
			t.Errorf("after the blink stopped following %s the caret is hidden", after)
		}
	}

	press := func(i, off int) {
		var p geom.Point
		s.Do(func() { p = e.TextPoint(i, off) })
		s.Screen.Click(s.Screen.PanelPoint(e, p))
		s.Sync()
	}

	press(0, 3)
	blinks("a press")

	// Stopped, the clock passing several halves of the blink redraws
	// nothing and leaves the caret shown.
	before := read().draws
	for range 6 {
		s.Do(func() { clock = clock.Add(blinkPeriod) })
		time.Sleep(blinkPeriod / 2)
	}
	if st := read(); st.draws != before || st.off || st.blinking {
		t.Errorf("with the blink stopped, %d frames were drawn over %d blink periods (want none), the caret hidden %v, blinking %v",
			st.draws-before, 6, st.off, st.blinking)
	}

	s.Screen.KeyPress(unison.KeyRight, 0)
	s.Sync()
	blinks("a key that moves the caret")

	s.Screen.Type("x")
	s.Sync()
	blinks("typed text")

	press(1, 2)
	blinks("a press in another block")

	// The key and the typed text reached the note: the press put the caret
	// after "A p", and Right moved it past the "a".
	var text string
	s.Do(func() { text = e.Doc.Blocks[0].Text })
	if want := "A paxragraph to type in."; text != want {
		t.Errorf("the first block reads %q, want %q", text, want)
	}
}
