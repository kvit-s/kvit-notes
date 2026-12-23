package editor

import (
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/highlight"
)

// TestLongCodeLinesAreNotColoured checks that a line of code past
// maxColouredLine is drawn without syntax colours, which makes laying it out
// take many times longer, and that the lines beside it keep theirs.
func TestLongCodeLinesAreNotColoured(t *testing.T) {
	short := `{"name": "a", "size": 12}`
	piece := `{"name": "a", "size": 12},`
	long := "[" + strings.Repeat(piece, maxColouredLine/len(piece)+1) + "]"
	atLimit := long[:maxColouredLine]
	coloured := func(code string) []bool {
		src := []rune(code)
		fl := make([]runeFlags, len(src))
		addSyntax(fl, code, src, highlight.Highlight("json", code))
		var out []bool
		at := 0
		for _, line := range strings.Split(code, "\n") {
			any := false
			for _, f := range fl[at : at+len([]rune(line))] {
				any = any || f != 0
			}
			out = append(out, any)
			at += len([]rune(line)) + 1
		}
		return out
	}
	got := coloured(strings.Join([]string{short, long, short, atLimit}, "\n"))
	want := []bool{true, false, true, true}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d drawn in syntax colours: %v, want %v", i+1, got[i], want[i])
		}
	}
}
