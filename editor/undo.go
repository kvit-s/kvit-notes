package editor

// Undo and redo. A step brings back the whole note as it was before it or after
// it, and keeps only the blocks that differ between the two, since a long note
// has tens of thousands of blocks and a step changes one or a few. Beside the
// steps there is one copy of the note, as it was at the end of the last step
// done (undoHistory.note), and going a step back or forward changes that copy.
//
// The note can also change between two steps: the editor writes a table of
// contents again, a drag is given up, an embedding program writes to Doc.Blocks.
// A step therefore keeps what changed between the step before it and its own
// start as well, so each step still brings back exactly the note it began with.

import (
	"slices"
	"time"

	"github.com/kvit-s/kvit-notes/internal/realign"
)

// DocState is a whole note and where the caret was, as Begin gives it.
type DocState struct {
	Blocks []Block
	Caret  Pos
	Anchor Pos
}

// hunk is a run of blocks that was replaced by another, the first of them at
// the same place in both notes.
type hunk struct {
	at       int
	was, now []Block
}

// patch is the difference between two notes, in order of place. With more than
// one hunk, every hunk has as many blocks after as before.
type patch []hunk

// diff is the patch from one note to another.
func diff(was, now []Block) patch {
	if len(was) != len(now) {
		head, tail := realign.Ends(len(was), len(now), func(i, j int) bool { return was[i] == now[j] })
		return patch{{at: head, was: slices.Clone(was[head : len(was)-tail]), now: slices.Clone(now[head : len(now)-tail])}}
	}
	var p patch
	for i := 0; i < len(was); i++ {
		if was[i] == now[i] {
			continue
		}
		from := i
		for i < len(was) && was[i] != now[i] {
			i++
		}
		p = append(p, hunk{at: from, was: slices.Clone(was[from:i]), now: slices.Clone(now[from:i])})
	}
	return p
}

// forward changes the note a patch starts from into the one it leads to, and
// back the other way round. Both write over blocks.
func (p patch) forward(blocks []Block) []Block {
	for _, h := range p {
		blocks = slices.Replace(blocks, h.at, h.at+len(h.was), h.now...)
	}
	return blocks
}

func (p patch) back(blocks []Block) []Block {
	for _, h := range p {
		blocks = slices.Replace(blocks, h.at, h.at+len(h.now), h.was...)
	}
	return blocks
}

// extend makes p lead to where more, which starts where p leads, does. It
// reports false, with p as it was, when more changes a block that p does not.
func (p patch) extend(more patch) bool {
	within := func(m hunk) *hunk {
		for i := range p {
			if h := &p[i]; len(m.was) == len(m.now) && m.at >= h.at && m.at+len(m.now) <= h.at+len(h.now) {
				return h
			}
		}
		return nil
	}
	for _, m := range more {
		if within(m) == nil {
			return false
		}
	}
	for _, m := range more {
		h := within(m)
		copy(h.now[m.at-h.at:], m.now)
	}
	return true
}

// carets are the caret and the selection's other end.
type carets struct{ caret, anchor Pos }

// undoEntry is one step.
type undoEntry struct {
	// between is what changed outside any step, from the end of the step
	// before to the start of this one.
	between patch
	// step is what the step changed.
	step          patch
	before, after carets
	kind          string
	block         int64
	at            time.Time
	chars         int
}

const undoLimit = 200

// undoHistory is the steps of a note.
type undoHistory struct {
	undo, redo []undoEntry
	// note is the note as it was at the end of the last step in undo. With
	// none there, it is what taking the first one back left.
	note []Block
	// open is the Edit that is running, the innermost when one is run by
	// another.
	open *openStep
	// one is set while asOne runs: an Edit inside it is part of its step.
	one bool
}

// openStep is an Edit while it runs. The note it began with is the history's
// own until apart is set, and before from then on.
type openStep struct {
	apart  bool
	before []Block
}

// moving is called before the history's note changes: a step that is being
// made, and counted on it as the note it began with, takes its own copy.
func (h *undoHistory) moving() {
	if h.open != nil && !h.open.apart {
		*h.open = openStep{apart: true, before: slices.Clone(h.note)}
	}
}

// start is called before the first step, and gives the history the note that
// step begins with.
func (h *undoHistory) start(blocks []Block) {
	if len(h.undo)+len(h.redo) == 0 {
		h.moving()
		h.note = append(h.note[:0], blocks...)
	}
}

// add puts a step at the end, with what it changed worked out from the note it
// began with and the note it left, and drops the oldest steps over the limit.
func (h *undoHistory) add(e undoEntry, began openStep, after []Block) {
	if began.apart {
		e.between = diff(h.note, began.before)
		e.step = diff(began.before, after)
	} else {
		e.step = diff(h.note, after)
	}
	h.moving()
	h.note = e.step.forward(e.between.forward(h.note))
	h.undo, h.redo = append(h.undo, e), nil
	if n := len(h.undo) - undoLimit; n > 0 {
		h.undo = slices.Delete(h.undo, 0, n)
	}
}

// merge makes the last step lead to another note than it did.
func (h *undoHistory) merge(after []Block) {
	top := &h.undo[len(h.undo)-1]
	more := diff(h.note, after)
	h.moving()
	if !top.step.extend(more) {
		h.note = top.step.back(h.note)
		top.step = diff(h.note, after)
		h.note = top.step.forward(h.note)
	} else {
		h.note = more.forward(h.note)
	}
	h.redo = nil
}

func (d *Doc) snapshot() DocState {
	return DocState{Blocks: slices.Clone(d.Blocks), Caret: d.Caret, Anchor: d.Anchor}
}

func (d *Doc) restore(s DocState) {
	d.Blocks = slices.Clone(s.Blocks)
	d.Caret, d.Anchor = s.Caret, s.Anchor
	d.Focused = d.Block(d.Caret.Block) != nil
	d.Dirty = true
}

// Edit runs fn as one undoable step. Consecutive typing in one block merges
// into one step while the keystrokes are under 500 ms apart and each adds
// fewer than 20 characters. What changed outside any step since the last one
// goes into that step with the typing.
func (d *Doc) Edit(kind string, fn func()) {
	if d.ReadOnly {
		return
	}
	if d.history.one {
		fn()
		return
	}
	now := d.Now()
	h := &d.history
	merges := false
	if kind == "typing" && len(h.undo) > 0 {
		top := &h.undo[len(h.undo)-1]
		merges = top.kind == "typing" && top.block == d.Caret.Block && now.Sub(top.at) < 500*time.Millisecond && top.chars < 20
	}
	outer, open := h.open, &openStep{}
	if !merges {
		h.start(d.Blocks)
		if !slices.Equal(h.note, d.Blocks) {
			*open = openStep{apart: true, before: slices.Clone(d.Blocks)}
		}
	}
	before := carets{d.Caret, d.Anchor}
	h.open = open
	defer func() { h.open = outer }()
	fn()
	if !merges {
		d.settleBlocks()
	}
	h.open = outer
	d.Dirty = true
	after := carets{d.Caret, d.Anchor}
	// When fn made a step of its own or took one back, the last step is not
	// the one the typing followed, so the typing is a step too.
	if merges && !open.apart {
		h.merge(d.Blocks)
		top := &h.undo[len(h.undo)-1]
		top.after, top.at = after, now
		top.chars++
		return
	}
	h.add(undoEntry{before: before, after: after, kind: kind, block: d.Caret.Block, at: now, chars: 1}, *open, d.Blocks)
}

// asOne runs fn, and every Edit it makes, as one undoable step. fn must not
// undo or redo.
func (d *Doc) asOne(kind string, fn func()) {
	d.Edit(kind, func() {
		outer := d.history.one
		d.history.one = true
		defer func() { d.history.one = outer }()
		fn()
	})
}

// Seal ends typing merge, so the next keystroke starts a new undo step
// (a click elsewhere or a caret move does this).
func (d *Doc) Seal() {
	if h := &d.history; len(h.undo) > 0 {
		h.undo[len(h.undo)-1].kind += "/sealed"
	}
}

// Begin and Commit bracket a gesture that changes the document several times
// but must undo as one step (a drag that reorders blocks live).
func (d *Doc) Begin() DocState { return d.snapshot() }

func (d *Doc) Commit(kind string, before DocState) {
	if d.ReadOnly {
		return
	}
	d.settleBlocks()
	d.history.start(before.Blocks)
	d.history.add(undoEntry{before: carets{before.Caret, before.Anchor}, after: carets{d.Caret, d.Anchor}, kind: kind, at: d.Now()},
		openStep{apart: true, before: before.Blocks}, d.Blocks)
	d.Dirty = true
}

// CanUndo and CanRedo report whether Undo and Redo would change the note.
func (d *Doc) CanUndo() bool { return len(d.history.undo) > 0 && !d.ReadOnly }

func (d *Doc) CanRedo() bool { return len(d.history.redo) > 0 && !d.ReadOnly }

func (d *Doc) Undo() bool {
	if !d.CanUndo() {
		return false
	}
	h := &d.history
	h.moving()
	e := h.undo[len(h.undo)-1]
	h.undo = slices.Delete(h.undo, len(h.undo)-1, len(h.undo))
	h.redo = append(h.redo, e)
	h.note = e.step.back(h.note)
	d.restore(DocState{Blocks: h.note, Caret: e.before.caret, Anchor: e.before.anchor})
	h.note = e.between.back(h.note)
	return true
}

func (d *Doc) Redo() bool {
	if !d.CanRedo() {
		return false
	}
	h := &d.history
	h.moving()
	e := h.redo[len(h.redo)-1]
	h.redo = slices.Delete(h.redo, len(h.redo)-1, len(h.redo))
	h.undo = append(h.undo, e)
	h.note = e.step.forward(e.between.forward(h.note))
	d.restore(DocState{Blocks: h.note, Caret: e.after.caret, Anchor: e.after.anchor})
	return true
}
