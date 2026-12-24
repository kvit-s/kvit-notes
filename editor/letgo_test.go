package editor

import (
	"runtime"
	"testing"
	"time"
	"weak"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"
	"github.com/kvit-s/kvit-ui/kvitui/uitest"
	"github.com/richardwilkes/unison"

	"github.com/kvit-s/kvit-notes/mathtex"
)

// linesMeasuredWith is how many line heights are kept for an interface's
// fonts.
func linesMeasuredWith(fonts weak.Pointer[text.Fonts]) int {
	naturalMu.Lock()
	defer naturalMu.Unlock()
	n := 0
	for key := range naturalLines {
		if key.fonts == fonts {
			n++
		}
	}
	return n
}

// An interface's fonts, with their font files and the text they laid out, are
// let go of once its editor and its window are gone, and so are the line
// heights measured with them. The line heights once kept the fonts of every
// interface that drew an editor, about 11 MB each, which added up to
// gigabytes in a test run, where each test makes an interface.
func TestAnInterfaceNoLongerUsedLetsItsFontsGo(t *testing.T) {
	const note = "# Heading\n\nText with **bold**, `code` and $x^2$.\n\n- [x] Done\n\n> Quoted\n\n" +
		"```go\nfunc main() {}\n```\n\n| A | B |\n|---|---|\n| 1 | $y$ |\n\n$$\\frac{a}{b}$$\n\n" +
		"```mermaid\nflowchart LR\n  A --> B\n```\n\n```kanban\n## To do\n- [ ] Card\n```\n"
	var ui weak.Pointer[kvitui.UI]
	var fonts weak.Pointer[text.Fonts]
	var ed weak.Pointer[Editor]
	// The screen stops as the inner test ends.
	t.Run("in use", func(t *testing.T) {
		s := uitest.Open(t, uitest.Options{Width: 700, Height: 900}, func(u *kvitui.UI) unison.Paneler {
			e := New(u, NewDoc(ParseMarkdown(note)))
			ui, fonts, ed = weak.Make(u), weak.Make(u.Fonts), weak.Make(e)
			return e
		})
		s.Sync()
		if linesMeasuredWith(fonts) == 0 {
			t.Error("no line height was kept for the fonts in use")
		}
	})
	// The math library keeps the fonts it was given last until it is given
	// others, which is one interface's at most.
	mathtex.UseFonts(nil)
	// What runs after a delay, such as the caret's blinking, may hold the
	// editor until then.
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		runtime.GC()
		lines := linesMeasuredWith(fonts)
		if ui.Value() == nil && fonts.Value() == nil && ed.Value() == nil && lines == 0 {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("still held: the interface %v, its fonts %v, its editor %v, and %d line heights",
				ui.Value() != nil, fonts.Value() != nil, ed.Value() != nil, lines)
		}
	}
}
