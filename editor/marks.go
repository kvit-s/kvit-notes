package editor

// The find bar's matches, which the editor draws behind the text: every
// match in the search colour and the current one in its own. The find bar
// works out the matches; the editor only draws them.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kvit-s/kvit-notes/internal/realign"
	"github.com/richardwilkes/toolbox/v2/geom"
)

// Mark is one match to draw, in rune offsets of a block's Markdown source.
type Mark struct {
	Block      int64
	Start, End int
	Current    bool
}

// SetMarks replaces the matches drawn; nil takes them all away. The find bar
// sets them again at every key typed in the note, thousands in a long one, so
// only the blocks whose matches are not the ones they had are touched.
func (e *Editor) SetMarks(marks []Mark) {
	was := e.markList
	head, tail := realign.Ends(len(was), len(marks), func(i, j int) bool { return was[i] == marks[j] })
	changed := map[int64]bool{}
	for _, part := range [][]Mark{was[head : len(was)-tail], marks[head : len(marks)-tail]} {
		for _, m := range part {
			changed[m.Block] = true
		}
	}
	if len(changed) > 0 {
		if e.marks == nil {
			e.marks = map[int64][]Mark{}
		}
		if e.rows.marked == nil {
			e.rows.marked = map[int64]bool{}
		}
		for id := range changed {
			delete(e.marks, id)
			e.rows.marked[id] = true
		}
		for _, m := range marks {
			if changed[m.Block] {
				e.marks[m.Block] = append(e.marks[m.Block], m)
			}
		}
		e.markList = slices.Clone(marks)
	}
	e.MarkForRedraw()
}

// RevealBlockRange scrolls the view to a range of a block's source.
func (e *Editor) RevealBlockRange(id int64, start int) {
	i := e.Doc.Index(id)
	if i < 0 || i >= len(e.tops) {
		return
	}
	l := e.layout(i)
	x, top := l.caretAt(l.drawn(start))
	o := e.textOrigin(i)
	room := e.px(40)
	e.ScrollRectIntoView(geom.NewRect(o.X+x, o.Y+top-room, 1, l.pitch+2*room))
}

// marksKey writes a block's marks as text, for the layout cache's key.
func marksKey(ms []Mark) string {
	if len(ms) == 0 {
		return ""
	}
	var b strings.Builder
	for _, m := range ms {
		fmt.Fprintf(&b, "%d-%d-%t;", m.Start, m.End, m.Current)
	}
	return b.String()
}

// SpanRange is an inline span of a block's source, in rune offsets: its
// opening marker is [Start, ContentStart) and its closing marker
// [ContentEnd, End).
type SpanRange struct {
	Start, End, ContentStart, ContentEnd int
}

// Spans are the inline spans of a block's source, as the editor reads
// them, for the find bar's mapping of what the reader sees to the source.
func Spans(src string) []SpanRange {
	var out []SpanRange
	for _, sp := range parseInline([]rune(src)) {
		out = append(out, SpanRange{sp.Start, sp.End, sp.CStart, sp.CEnd})
	}
	return out
}
