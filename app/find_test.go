package app

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/editor"
	"github.com/kvit-s/kvit-notes/search"
	"github.com/richardwilkes/unison"
	"github.com/richardwilkes/unison/enums/mod"
)

// checkFound compares the find bar's matches, which it keeps for the blocks
// that have not changed, with those of a search of the whole note made here.
func checkFound(t *testing.T, w *Window, after string) bool {
	t.Helper()
	f, d := w.finder, w.Editor.Doc
	blocks := searchBlocks(d)
	texts := make([]string, len(blocks))
	for i, b := range blocks {
		texts[i] = b.Text()
	}
	want, err := search.Find(texts, f.query.Text(), f.opts)
	if f.invalid != (err != nil) {
		t.Errorf("after %s the query's being invalid is %v, want %v", after, f.invalid, err)
		return false
	}
	same := func(a, b search.Match) bool {
		return a.Block == b.Block && a.Start == b.Start && a.Length == b.Length && slices.Equal(a.Captures, b.Captures)
	}
	if !slices.EqualFunc(f.matches, want, same) {
		t.Errorf("after %s %q finds\n%v\nwant\n%v", after, f.query.Text(), f.matches, want)
		return false
	}
	var marks []editor.Mark
	for k, m := range want {
		b := blocks[m.Block]
		marks = append(marks, editor.Mark{Block: d.Blocks[m.Block].ID, Start: b.MarkdownPos(m.Start),
			End: b.MarkdownPos(m.Start + m.Length), Current: k == f.current})
	}
	if !slices.Equal(f.marks, marks) {
		t.Errorf("after %s %q is drawn at\n%v\nwant\n%v", after, f.query.Text(), f.marks, marks)
		return false
	}
	if len(want) > 0 && (f.current < 0 || f.current >= len(want)) || len(want) == 0 && f.current != -1 {
		t.Errorf("after %s the current match is %d of %d", after, f.current, len(want))
		return false
	}
	return true
}

// The find bar stays open while the note is edited, and has at each step what
// a search of the whole note finds.
func TestTheFindBarFollowsTheNoteAsItIsEdited(t *testing.T) {
	s := openVault(t, notes{"A.md": "# An **old** fox\n\nThe old **fox** and the *old* hound\n\n- an old item\n\n---\n\n" +
		"```\nan **old** line\n```\n\n| old | new |\n| --- | --- |\n| fox | old |\n\n> older than old\n\nthe last\n"})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	rnd := rand.New(rand.NewPCG(3, 4))
	queries := []string{"old", "o", "old fox", "**", "OLD", "nothing here", "", "(o)ld|fox", "("}
	kinds := []editor.Kind{editor.Paragraph, editor.Heading2, editor.Bullet, editor.Quote, editor.Code, editor.Divider}
	done := 0
	steps := 400
	for n := range steps {
		ok := true
		s.do(func() {
			w := s.w
			f, e, d := w.finder, w.Editor, w.Editor.Doc
			at := rnd.IntN(len(d.Blocks))
			what := ""
			switch k := rnd.IntN(13); k {
			case 0, 1, 2:
				what = "typing"
				e.FocusBlock(at, rnd.IntN(len([]rune(d.Blocks[at].Text))+1))
				for _, r := range []string{"old", "*", " fox ", "`", "o"}[rnd.IntN(5)] {
					e.RuneTypedCallback(r)
				}
			case 3:
				what = "Enter"
				e.FocusBlock(at, rnd.IntN(len([]rune(d.Blocks[at].Text))+1))
				e.KeyDownCallback(unison.KeyReturn, mod.None, false)
			case 4:
				what = "Backspace"
				e.FocusBlock(at, 0)
				e.KeyDownCallback(unison.KeyBackspace, mod.None, false)
			case 5:
				what = "undo"
				e.KeyDownCallback(unison.KeyZ, mod.Control, false)
			case 6:
				what = "changing a kind"
				d.Convert(d.Blocks[at].ID, kinds[rnd.IntN(len(kinds))])
				e.Refresh()
				w.edited()
			case 7:
				what = "moving a block"
				d.Move([]int64{d.Blocks[at].ID}, 1-2*rnd.IntN(2))
				e.Refresh()
				w.edited()
			case 8:
				what = "inserting blocks"
				d.InsertMarkdownAt(at, "put in, **old** and new\n\n- an old *fox*")
				e.Refresh()
				w.edited()
			case 9:
				what = "another query"
				f.query.SetText(queries[rnd.IntN(len(queries))])
				f.recompute(true)
			case 10:
				keys := []string{"find.caseSensitive", "find.wholeWord", "find.useRegex", "find.preserveCase"}
				key := keys[rnd.IntN(len(keys))]
				what = "the option " + key
				b := f.toggles[key]
				b.Checked = !b.Checked
				b.OnClick()
			case 11:
				what = "the next match"
				f.step(1 - 2*rnd.IntN(2))
			case 12:
				what = "a search in a selection, or no longer in one"
				f.domainBlocks, f.domainText = nil, nil
				to := min(len(d.Blocks)-1, at+rnd.IntN(4))
				switch rnd.IntN(3) {
				case 0:
					f.domainBlocks = []int64{d.Blocks[at].ID, d.Blocks[to].ID}
				case 1:
					f.domainText = &textDomainEnds{startBlock: d.Blocks[at].ID, endBlock: d.Blocks[to].ID, startOff: 2, endOff: 9}
				}
				f.setInSel(f.hasDomain())
				f.recompute(true)
			}
			ok = checkFound(t, w, fmt.Sprintf("step %d, %s", n, what))
			done++
		})
		if !ok {
			break
		}
	}
	if done != steps && !t.Failed() {
		t.Errorf("%d of %d steps ran to their end", done, steps)
	}
}

// Typing in the note while the find bar is open leaves the view at the caret,
// and searching or stepping to another match scrolls to the match.
func TestTypingWithTheFindBarOpenStaysAtTheCaret(t *testing.T) {
	var md strings.Builder
	md.WriteString("the needle at the top\n\n")
	for i := range 300 {
		fmt.Fprintf(&md, "Paragraph %d.\n\n", i)
	}
	s := openVault(t, notes{"A.md": md.String()})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	const at = 250
	view := func() (y float32) {
		s.do(func() { _, y = s.w.region.Position() })
		return y
	}
	s.do(func() {
		s.w.finder.query.SetText("needle")
		s.w.finder.recompute(true)
	})
	if y := view(); y > 100 {
		t.Errorf("a search left the view at %v, away from its match at the top", y)
	}
	s.do(func() { s.w.Editor.FocusBlock(at, 0) })
	caret := view()
	if caret < 1000 {
		t.Fatalf("with the caret in block %d the view is at %v, so this note does not test that it stays there", at, caret)
	}
	for _, key := range []struct {
		name  string
		press func(e *editor.Editor)
	}{
		{"a character", func(e *editor.Editor) { e.RuneTypedCallback('x') }},
		{"Backspace", func(e *editor.Editor) { e.KeyDownCallback(unison.KeyBackspace, mod.None, false) }},
		{"a word that is a match", func(e *editor.Editor) {
			for _, r := range "needle " {
				e.RuneTypedCallback(r)
			}
		}},
		{"undo", func(e *editor.Editor) { e.KeyDownCallback(unison.KeyZ, mod.Control, false) }},
	} {
		s.do(func() { key.press(s.w.Editor) })
		if y := view(); y != caret {
			t.Errorf("%s moved the view from %v to %v", key.name, caret, y)
		}
	}
	s.do(func() { s.w.finder.step(1) })
	if y := view(); y > 100 {
		t.Errorf("the next match left the view at %v, away from the match at the top", y)
	}
}

// A key typed in the note has only its own block searched again.
func TestAKeySearchesItsOwnBlock(t *testing.T) {
	s := openVault(t, notes{"A.md": "an old fox\n\nanother old fox\n\nthe old hound\n"})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	ran := false
	s.do(func() {
		f, e := s.w.finder, s.w.Editor
		f.query.SetText("old")
		// A place nobody would find, to see which blocks are searched again.
		const planted = 99
		for i := range f.blocks {
			f.blocks[i].places[0].start = planted
		}
		e.FocusBlock(1, 0)
		e.RuneTypedCallback('x')
		for i, want := range []int{planted, len("xanother "), planted} {
			if got := f.blocks[i].places[0].start; got != want {
				t.Errorf("the match in block %d is at %d, want %d", i, got, want)
			}
		}
		ran = true
	})
	if !ran {
		t.Error("the step did not run to its end")
	}
}

// What is no longer found is let go of: the text a regular expression captured
// when the note is edited, and the room for the matches when the query changes.
func TestMatchesNoLongerFoundAreLetGoOf(t *testing.T) {
	s := openVault(t, notes{"A.md": strings.Repeat("an old fox\n\n", 60)})
	s.screen.KeyPress(unison.KeyF, mod.Control)
	ran := false
	s.do(func() {
		f, d := s.w.finder, s.w.Editor.Doc
		f.opts.Regex = true
		f.query.SetText("(o)ld|fox")
		if len(f.matches) != 120 {
			t.Errorf("%d matches, want 120", len(f.matches))
			return
		}
		for i := range 50 {
			d.Blocks[i].Text = "nothing"
		}
		d.Dirty = true
		s.w.edited()
		if len(f.matches) != 20 {
			t.Errorf("%d matches left, want 20", len(f.matches))
			return
		}
		for _, m := range f.matches[len(f.matches):cap(f.matches)] {
			if m.Captures != nil {
				t.Errorf("a match no longer found still has its text %q", m.Captures)
				return
			}
		}
		f.query.SetText("nowhere")
		if n := cap(f.matches) + cap(f.marks); n != 0 {
			t.Errorf("another query keeps room for %d matches", n)
		}
		ran = true
	})
	if !ran {
		t.Error("the steps did not run to their end")
	}
}
