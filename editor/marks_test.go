package editor

import (
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/richardwilkes/unison"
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
			switch rnd.IntN(7) {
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
			case 6:
				// The matches move with the text, and are then set again.
				r.e.FocusBlock(rnd.IntN(8), 0)
				r.typed("ab")
				if rnd.IntN(2) == 0 {
					d.Undo()
				}
				r.e.Refresh()
			}
			r.e.SetMarks(marks)
			want := map[int64][]Mark{}
			for _, m := range marks {
				want[m.Block] = append(want[m.Block], m)
			}
			if !maps.EqualFunc(r.e.marks, want, func(got blockMarks, want []Mark) bool { return slices.Equal(got.marks, want) }) {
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

// TestMarksMoveWithTheText edits a text at random and checks that a match apart
// from the edit is still on the characters it was on, and that one the edit is
// in is gone.
func TestMarksMoveWithTheText(t *testing.T) {
	rnd := rand.New(rand.NewPCG(9, 10))
	// No character is there twice, so what an edit changed is never in doubt.
	var text []rune
	for r := 'a'; r <= 'z'; r++ {
		text = append(text, r, r-'a'+'α', r-'a'+'一', r-'a'+'😀')
	}
	fresh := '\U00020000'
	for n := range 2000 {
		from := rnd.IntN(len(text) + 1)
		to := min(len(text), from+rnd.IntN(4))
		var put []rune
		for range rnd.IntN(4) {
			put = append(put, fresh)
			fresh++
		}
		now := slices.Concat(text[:from], put, text[to:])
		var marks, want []Mark
		for range 5 {
			m := Mark{Start: rnd.IntN(len(text)), Current: rnd.IntN(2) == 0}
			m.End = min(len(text), m.Start+1+rnd.IntN(6))
			marks = append(marks, m)
			switch by := len(now) - len(text); {
			case from == to && len(put) == 0, m.End <= from:
				want = append(want, m)
			case m.Start >= to:
				m.Start, m.End = m.Start+by, m.End+by
				want = append(want, m)
			}
		}
		if got := moveMarks(marks, string(text), string(now)); !slices.Equal(got, want) {
			t.Fatalf("edit %d, %d to %d replaced by %d characters: %v moved to %v, want %v", n, from, to, len(put), marks, got, want)
		}
	}
}

// TestAKeyLaysABlockWithMatchesOutOnce checks that the matches found again after
// a key, which have only moved with the text, leave the layout the key made, and
// that matches which are others do not.
func TestAKeyLaysABlockWithMatchesOutOnce(t *testing.T) {
	s, e := openEditor(t, "```go\none := one + two\n// one\n```\n")
	s.Sync()
	s.Do(func() {
		b := &e.Doc.Blocks[0]
		found := func() []Mark {
			var out []Mark
			for at := 0; ; {
				i := strings.Index(b.Text[at:], "one")
				if i < 0 {
					return out
				}
				out = append(out, Mark{Block: b.ID, Start: at + i, End: at + i + 3})
				at += i + 3
			}
		}
		e.SetMarks(found())
		e.FocusBlock(0, 5)
		e.Refresh()
		for _, ch := range "x\n" {
			e.RuneTypedCallback(ch)
			l := e.layout(0)
			e.SetMarks(found())
			e.Refresh()
			if e.layout(0) != l {
				t.Errorf("the matches found after %q laid the block out again", ch)
			}
		}
		// A key in a match: there is one fewer.
		e.FocusBlock(0, 1)
		e.RuneTypedCallback('x')
		if got, want := e.marks[b.ID].marks, found(); !slices.Equal(got, want) || len(want) != 2 {
			t.Errorf("after a key in the first match the matches are %v, want %v", got, want)
		}
		// Taking it out makes the match again, which only a search can find.
		e.KeyDownCallback(unison.KeyBackspace, 0, false)
		l := e.layout(0)
		e.SetMarks(found())
		e.Refresh()
		if e.layout(0) == l || len(e.marks[b.ID].marks) != 3 {
			t.Errorf("a match found again is not drawn: %v", e.marks[b.ID].marks)
		}
	})
}
