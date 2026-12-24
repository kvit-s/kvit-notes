package app

import (
	"maps"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
	"github.com/kvit-s/kvit-ui/kvitui/text"

	"github.com/kvit-s/kvit-notes/mathtex"
)

// keeps reports whether a value is kept for an interface.
func (p *perUI[T]) keeps(ui weak.Pointer[kvitui.UI]) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.values[ui]
	return ok
}

// A closed vault window is let go of, with its interface and its fonts: not
// kept by the lists of open windows, the settings of an interface without a
// settings file, or the math menu's lists.
func TestAClosedWindowIsLetGo(t *testing.T) {
	var ui weak.Pointer[kvitui.UI]
	var fonts weak.Pointer[text.Fonts]
	var win weak.Pointer[Window]
	var kvitWin weak.Pointer[kvitui.Window]
	// The screen stops as the inner test ends.
	t.Run("open", func(t *testing.T) {
		s := openVault(t, demo)
		s.do(func() {
			ui, fonts = weak.Make(s.w.ui), weak.Make(s.w.ui.Fonts)
			win, kvitWin = weak.Make(s.w), weak.Make(s.w.Win)
			MathCommands(s.w.ui).NoteUsed(`\alpha`)
			if got := newPrefs(s.w.ui).strings("math.recentCommands"); len(got) != 1 {
				t.Errorf("the command used is not in the settings: %q", got)
			}
		})
		s.do(func() { s.w.Win.AttemptClose() })
	})
	if len(windows) != 0 || len(mainWindows) != 0 {
		t.Errorf("%d vault windows and %d windows are listed as open", len(windows), len(mainWindows))
	}
	// The math library keeps the fonts it was given last until it is given
	// others, which is one interface's at most.
	mathtex.UseFonts(nil)
	// The window's half-second tick may hold it until it runs again, and
	// the settings and the list are taken out just after the interface goes.
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		runtime.GC()
		held := map[string]bool{
			"the interface":           ui.Value() != nil,
			"its fonts":               fonts.Value() != nil,
			"the vault window":        win.Value() != nil,
			"its kvit-ui window":      kvitWin.Value() != nil,
			"its settings":            memPrefs.keeps(ui),
			"its math commands' list": mathCommandLists.keeps(ui),
		}
		maps.DeleteFunc(held, func(_ string, still bool) bool { return !still })
		if len(held) == 0 {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("still held: %q", slices.Sorted(maps.Keys(held)))
		}
	}
}

// A window whose screen stopped without closing it leaves the lists of open
// windows as another opens.
func TestAWindowGoneWithoutClosingLeavesTheLists(t *testing.T) {
	t.Run("gone", func(t *testing.T) { openVault(t, demo) })
	s := openVault(t, demo)
	s.do(func() {
		if len(windows) != 1 || windows[0] != s.w {
			t.Errorf("%d vault windows are listed as open, want the one", len(windows))
		}
		if len(mainWindows) != 1 || mainWindows[0] != s.w.Win {
			t.Errorf("%d windows are listed as open, want the one", len(mainWindows))
		}
	})
}
