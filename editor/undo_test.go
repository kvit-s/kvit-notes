package editor

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

// wholeSteps are a note's undo steps with the whole note kept before and after
// each, which the steps Doc keeps have to bring back exactly.
type wholeSteps struct{ undo, redo [][2]DocState }

func (w *wholeSteps) add(before, after DocState) {
	w.undo, w.redo = append(w.undo, [2]DocState{before, after}), nil
	if len(w.undo) > undoLimit {
		w.undo = w.undo[1:]
	}
}

// step runs an edit of d, and notes it as the step or the merged typing that
// Doc made of it.
func (w *wholeSteps) step(d *Doc, edit func()) {
	before, chars := d.snapshot(), 0
	if h := d.history; len(h.undo) > 0 {
		chars = h.undo[len(h.undo)-1].chars
	}
	edit()
	if h := d.history; chars > 0 && h.undo[len(h.undo)-1].chars == chars+1 {
		w.undo[len(w.undo)-1][1], w.redo = d.snapshot(), nil
		return
	}
	w.add(before, d.snapshot())
}

func (w *wholeSteps) back(d *Doc) (want DocState, ok bool) {
	ok = d.Undo()
	if n := len(w.undo) - 1; n >= 0 {
		want = w.undo[n][0]
		w.undo, w.redo = w.undo[:n], append(w.redo, w.undo[n])
	}
	return want, ok
}

func (w *wholeSteps) forward(d *Doc) (want DocState, ok bool) {
	ok = d.Redo()
	if n := len(w.redo) - 1; n >= 0 {
		want = w.redo[n][1]
		w.redo, w.undo = w.redo[:n], append(w.undo, w.redo[n])
	}
	return want, ok
}

// Each step back and forward brings back the note exactly as it was, after
// edits of every kind, changes outside any step, steps made inside another,
// and an edit that stops partway.
func TestUndoBringsBackExactlyTheNoteEachStepBeganAndEndedWith(t *testing.T) {
	for seed := range uint64(6) {
		rnd := rand.New(rand.NewPCG(7, seed))
		d := NewDoc(ParseMarkdown("```toc\n```\n\n" + longProse(3_000)))
		clock := time.Unix(0, 0)
		d.Now = func() time.Time { return clock }
		w := &wholeSteps{}
		back, far := 0, 0
		for n := range 3_000 {
			clock = clock.Add(time.Duration(rnd.IntN(3)) * 200 * time.Millisecond)
			at := rnd.IntN(len(d.Blocks))
			id := d.Blocks[at].ID
			what := ""
			var want *DocState
			ok := true
			switch k := rnd.IntN(26); {
			case k < 8:
				what = "typing"
				if rnd.IntN(4) == 0 {
					d.SetCaret(id, rnd.IntN(len(runes(d.Blocks[at].Text))+1))
				}
				w.step(d, func() { d.InsertText([]string{"a", " ", "word"}[rnd.IntN(3)]) })
			case k == 8:
				what = "Enter"
				d.SetCaret(id, rnd.IntN(len(runes(d.Blocks[at].Text))+1))
				w.step(d, func() {
					d.Edit("split", func() { d.Blocks = slices.Insert(d.Blocks, at+1, NewBlock(Paragraph, "split off")) })
				})
			case k == 9 && len(d.Blocks) > 5:
				what = "taking blocks out"
				w.step(d, func() {
					d.Edit("delete", func() { d.Blocks = slices.Delete(d.Blocks, at, min(at+3, len(d.Blocks))) })
				})
			case k == 10:
				what = "changing blocks far apart"
				w.step(d, func() {
					d.Edit("replace all", func() {
						for i := at % 3; i < len(d.Blocks); i += 3 {
							d.Blocks[i].Text += "!"
						}
					})
				})
			case k == 11:
				what = "a step that changes nothing"
				w.step(d, func() { d.Edit("nothing", func() {}) })
			case k == 12:
				what = "a gesture"
				before := d.Begin()
				for range 3 {
					i := rnd.IntN(len(d.Blocks) - 1)
					d.Blocks[i], d.Blocks[i+1] = d.Blocks[i+1], d.Blocks[i]
				}
				d.Commit("move", before)
				w.add(before, d.snapshot())
			case k == 13:
				what = "a change outside any step"
				d.Blocks[0].Text = fmt.Sprintf("contents %d", n)
			case k == 14:
				what = "blocks put in outside any step"
				d.Blocks = slices.Insert(d.Blocks, at, NewBlock(Bullet, "put in"), NewBlock(Bullet, "by a program"))
			case k == 22:
				what = "the block after the caret's taken out outside any step"
				if i := d.Index(d.Caret.Block); i >= 0 && i+1 < len(d.Blocks) && len(d.Blocks) > 5 {
					d.Blocks = slices.Delete(d.Blocks, i+1, i+2)
				}
			case k == 15:
				what = "a step made inside another"
				before := d.snapshot()
				d.Edit("outer", func() {
					d.Blocks[at].Text += " first"
					w.step(d, func() { d.Edit("inner", func() { d.Blocks[0].Text += " inner" }) })
					w.step(d, func() { d.Edit("inner", func() { d.Blocks = slices.Insert(d.Blocks, 1, NewBlock(Quote, "inner")) }) })
					d.Blocks[len(d.Blocks)-1].Text += " last"
				})
				w.add(before, d.snapshot())
			case k == 23:
				what = "steps taken back and done again inside another"
				before := d.snapshot()
				d.Edit("outer", func() {
					for range 1 + rnd.IntN(3) {
						w.back(d)
					}
					if rnd.IntN(2) == 0 {
						w.forward(d)
					}
					d.Blocks[0].Text += " outer"
				})
				w.add(before, d.snapshot())
			case k == 16:
				what = "an edit that stops partway"
				func() {
					defer func() { _ = recover() }()
					d.Edit("stops", func() { d.Blocks[at].Text += " half"; panic("stops") })
				}()
			case k == 17:
				what = "sealing"
				d.Seal()
			case k < 22:
				what = "undo"
				var s DocState
				steps := len(w.undo)
				if s, ok = w.back(d); steps > 0 {
					want, back = &s, back+1
				}
				ok = ok == (steps > 0)
			default:
				what = "redo"
				var s DocState
				steps := len(w.redo)
				if s, ok = w.forward(d); steps > 0 {
					want, far = &s, far+1
				}
				ok = ok == (steps > 0)
			}
			if d.history.open != nil {
				t.Fatalf("seed %d, step %d, %s: a step is still open", seed, n, what)
			}
			if !ok || d.UndoSteps() != len(w.undo) || len(d.history.redo) != len(w.redo) {
				t.Fatalf("seed %d, step %d, %s: %d steps back and %d forward, want %d and %d",
					seed, n, what, d.UndoSteps(), len(d.history.redo), len(w.undo), len(w.redo))
			}
			if want != nil && (!slices.Equal(d.Blocks, want.Blocks) || d.Caret != want.Caret || d.Anchor != want.Anchor) {
				t.Fatalf("seed %d, step %d, %s: the note that came back is not the one that was there", seed, n, what)
			}
		}
		// All the way back, and all the way forward again.
		for len(w.undo) > 0 {
			if want, _ := w.back(d); !slices.Equal(d.Blocks, want.Blocks) {
				t.Fatalf("seed %d: %d steps from the start the note is another one", seed, len(w.undo))
			}
		}
		for len(w.redo) > 0 {
			if want, _ := w.forward(d); !slices.Equal(d.Blocks, want.Blocks) {
				t.Fatalf("seed %d: %d steps from the end the note is another one", seed, len(w.redo))
			}
		}
		if back < 100 || far < 30 {
			t.Errorf("seed %d: only %d steps back and %d forward were tried", seed, back, far)
		}
	}
}

// An edit that stops partway leaves the steps taken back as they were, with none
// left to take back as well.
func TestAnEditThatStopsLeavesTheStepsToRedo(t *testing.T) {
	d := NewDoc([]Block{NewBlock(Paragraph, "one"), NewBlock(Paragraph, "two")})
	d.Edit("split", func() { d.Blocks = slices.Insert(d.Blocks, 1, NewBlock(Paragraph, "between")) })
	want := slices.Clone(d.Blocks)
	d.Undo()
	func() {
		defer func() { _ = recover() }()
		d.Blocks = d.Blocks[:1] // changed by a program since
		d.Edit("stops", func() { panic("stops") })
	}()
	if !d.Redo() || !slices.Equal(d.Blocks, want) {
		t.Errorf("redo brought back %v, want %v", d.Blocks, want)
	}
	if !d.Undo() || len(d.Blocks) != 2 {
		t.Errorf("undo then brought back %v", d.Blocks)
	}
}

// Typing that would merge into the step before is a step of its own when the
// history changes while it is made: another step made in it, or one taken back.
func TestTypingThatChangesTheHistoryIsAStepOfItsOwn(t *testing.T) {
	open := func() (*Doc, func() string) {
		d := NewDoc([]Block{NewBlock(Paragraph, ""), NewBlock(Paragraph, "two")})
		d.SetCaret(d.Blocks[0].ID, 0)
		d.Now = func() time.Time { return time.Unix(0, 0) }
		d.InsertText("a")
		return d, func() string { return d.Blocks[0].Text + "|" + d.Blocks[1].Text }
	}
	for _, c := range []struct {
		name string
		in   func(d *Doc)
		// back is the note after the typing, and after each step taken back.
		back []string
	}{
		{"nothing", func(*Doc) {}, []string{"ab|two", "|two"}},
		{"a step", func(d *Doc) { d.Edit("other", func() { d.Blocks[1].Text += "!" }) }, []string{"ab|two!", "a|two", "a|two", "|two"}},
		{"merged typing", func(d *Doc) { d.InsertText("c") }, []string{"acb|two", "a|two", "|two"}},
		{"undo", func(d *Doc) { d.Undo() }, []string{"b|two", "a|two"}},
	} {
		d, text := open()
		d.Edit("typing", func() { c.in(d); d.Blocks[0].Text += "b" })
		if got := text(); got != c.back[0] {
			t.Fatalf("%s: the typing made %q, want %q", c.name, got, c.back[0])
		}
		if d.UndoSteps() != len(c.back)-1 {
			t.Errorf("%s: %d steps, want %d", c.name, d.UndoSteps(), len(c.back)-1)
		}
		for i, want := range c.back[1:] {
			d.Undo()
			if got := text(); got != want {
				t.Errorf("%s: %d steps back the note is %q, want %q", c.name, i+1, got, want)
			}
		}
		for d.Redo() {
		}
		if got := text(); got != c.back[0] {
			t.Errorf("%s: all steps done again the note is %q, want %q", c.name, got, c.back[0])
		}
	}
}

// The steps keep the blocks they changed and one copy of the note, however
// many steps there are.
func TestUndoStepsKeepOnlyTheBlocksTheyChanged(t *testing.T) {
	d := NewDoc(ParseMarkdown(longProse(50_000)))
	kept := func() (n int) {
		for _, steps := range [][]undoEntry{d.history.undo, d.history.redo} {
			for _, e := range steps {
				for _, h := range slices.Concat(e.between, e.step) {
					n += len(h.was) + len(h.now)
				}
			}
		}
		return n
	}
	for i := range undoLimit + 50 {
		d.SetCaret(d.Blocks[i%len(d.Blocks)].ID, 0)
		d.Seal()
		for _, c := range "typed" {
			d.InsertText(string(c))
		}
	}
	if d.UndoSteps() != undoLimit {
		t.Fatalf("%d steps, want %d", d.UndoSteps(), undoLimit)
	}
	if got := kept(); got != 2*undoLimit {
		t.Errorf("%d steps of typing keep %d blocks, want one before and one after each", undoLimit, got)
	}
	for range 80 {
		d.Undo()
	}
	if got := kept(); got != 2*undoLimit {
		t.Errorf("with some taken back they keep %d blocks, want %d", got, 2*undoLimit)
	}
	// A word replaced all over the note keeps the blocks it was in.
	d = NewDoc(ParseMarkdown(longProse(50_000)))
	changed := 0
	d.Edit("replace all", func() {
		for i := range d.Blocks {
			if strings.Contains(d.Blocks[i].Text, "another") {
				d.Blocks[i].Text = strings.ReplaceAll(d.Blocks[i].Text, "another", "one more")
				changed++
			}
		}
	})
	if got := kept(); changed == 0 || got != 2*changed {
		t.Errorf("replacing in %d blocks keeps %d, want %d", changed, got, 2*changed)
	}
}
