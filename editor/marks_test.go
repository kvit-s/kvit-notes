package editor

import (
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// SetMarks touches only the blocks whose matches changed, and leaves each block
// with the matches it was given, whatever was there before.
func TestSetMarksLeavesEachBlockItsMatches(t *testing.T) {
	r := openRows(t)
	rnd := rand.New(rand.NewPCG(5, 6))
	done := 0
	const steps = 300
	r.s.Do(func() {
		d := r.e.Doc
		var marks []Mark
		for n := range steps {
			switch rnd.IntN(6) {
			case 0:
				marks = nil
				for range rnd.IntN(12) {
					// In no order, and a block's not together.
					marks = append(marks, Mark{Block: d.Blocks[rnd.IntN(8)].ID, Start: rnd.IntN(5), End: 5 + rnd.IntN(5)})
				}
			case 1:
				marks = slices.Insert(marks, rnd.IntN(len(marks)+1), Mark{Block: d.Blocks[rnd.IntN(8)].ID, End: 3})
			case 2:
				if len(marks) > 0 {
					marks = slices.Delete(marks, 0, 1)
				}
			case 3:
				if len(marks) > 0 {
					marks[rnd.IntN(len(marks))].Current = rnd.IntN(2) == 0
				}
			case 4:
				if len(marks) > 0 {
					marks[rnd.IntN(len(marks))].End++
				}
			}
			r.e.SetMarks(marks)
			want := map[int64][]Mark{}
			for _, m := range marks {
				want[m.Block] = append(want[m.Block], m)
			}
			if !maps.EqualFunc(r.e.marks, want, slices.Equal[[]Mark]) {
				t.Errorf("step %d: the matches are\n%v\nwant\n%v", n, r.e.marks, want)
				return
			}
			done++
		}
	})
	if done != steps && !t.Failed() {
		t.Errorf("%d of %d steps ran", done, steps)
	}
}

// A match is shaped apart from the text around it, so "AV", drawn closer
// together than the two letters alone, takes more room with a match on one of
// them, and the paragraph can need another line. Its row follows as the matches
// come and go.
func TestARowFollowsTheMatchesInIt(t *testing.T) {
	r := openRows(t)
	ran := false
	r.s.Do(func() {
		d := r.e.Doc
		b := &d.Blocks[2]
		b.Kind, b.Text = Paragraph, strings.Repeat("AVAVAVAV ", 300)
		r.e.FocusBlock(0, 0)
		r.e.Refresh()
		checkRows(t, r.e, "a paragraph of close letters")
		before := r.e.heights[2]
		var marks []Mark
		for i, c := range b.Text {
			if c == 'V' {
				marks = append(marks, Mark{Block: b.ID, Start: i, End: i + 1})
			}
		}
		r.e.SetMarks(marks)
		r.e.Refresh()
		checkRows(t, r.e, "a match on every V")
		if r.e.heights[2] == before {
			t.Errorf("the matches left the row %v tall, so this note does not test that a row follows them", before)
		}
		r.e.SetMarks(nil)
		r.e.Refresh()
		checkRows(t, r.e, "no matches")
		ran = true
	})
	if !ran {
		t.Error("the steps did not run to their end")
	}
}
