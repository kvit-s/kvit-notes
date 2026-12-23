package editor

// The find bar's matches, which the editor draws behind the text: every
// match in the search colour and the current one in its own. The find bar
// works out the matches; the editor only draws them.

import (
	"slices"
	"unicode/utf8"

	"github.com/kvit-s/kvit-notes/internal/realign"
	"github.com/richardwilkes/toolbox/v2/geom"
)

// Mark is one match to draw, in rune offsets of a block's Markdown source.
type Mark struct {
	Block      int64
	Start, End int
	Current    bool
}

// blockMarks are the matches in one block.
type blockMarks struct {
	marks []Mark
	// key is another number whenever the matches are others, for the layout
	// cache; 0 is a block without any.
	key int
	// text is the block's text the matches are in, and set the number of the
	// SetMarks call they were read after; after another call they are taken to
	// be in the text the block has by then.
	text string
	set  int
}

// SetMarks replaces the matches drawn; nil takes them all away. A match moves
// with the text around it as that is edited, and goes when it is edited itself,
// until SetMarks is called again. The find bar sets the matches again at every
// key typed in the note, thousands in a long one, so only the blocks whose
// matches are not the ones they have are touched.
func (e *Editor) SetMarks(marks []Mark) {
	was := e.markList
	head, tail := realign.Ends(len(was), len(marks), func(i, j int) bool { return was[i] == marks[j] })
	// The blocks that may have other matches: those whose matches are not what
	// SetMarks was given last, and those whose matches have moved since.
	changed := e.marksMoved
	if changed == nil {
		changed = map[int64]bool{}
	}
	for _, part := range [][]Mark{was[head : len(was)-tail], marks[head : len(marks)-tail]} {
		for _, m := range part {
			changed[m.Block] = true
		}
	}
	e.marksMoved = nil
	e.marksSet++
	if len(changed) > 0 {
		now := map[int64][]Mark{}
		for _, m := range marks {
			if changed[m.Block] {
				now[m.Block] = append(now[m.Block], m)
			}
		}
		if e.marks == nil {
			e.marks = map[int64]blockMarks{}
		}
		for id := range changed {
			if slices.Equal(now[id], e.marks[id].marks) {
				continue
			}
			delete(e.marks, id)
			if len(now[id]) > 0 {
				e.marks[id] = blockMarks{marks: now[id], key: e.nextMarksKey()}
			}
			e.rows.remeasure(id)
		}
		e.markList = slices.Clone(marks)
	}
	e.MarkForRedraw()
}

func (e *Editor) nextMarksKey() int {
	e.marksKey++
	return e.marksKey
}

// marksIn are the matches in b, moved with its text if that was edited since
// they were set. The find bar searches the note again after a key is drawn into
// its block's layout; with the matches moved first, what it finds is most often
// what is there, and the block is not laid out again for it.
func (e *Editor) marksIn(b *Block) blockMarks {
	m, ok := e.marks[b.ID]
	switch {
	case !ok || m.set == e.marksSet && m.text == b.Text:
		return m
	case m.set == e.marksSet:
		if moved := moveMarks(m.marks, m.text, b.Text); !slices.Equal(moved, m.marks) {
			m.marks, m.key = moved, e.nextMarksKey()
			if e.marksMoved == nil {
				e.marksMoved = map[int64]bool{}
			}
			e.marksMoved[b.ID] = true
		}
	}
	m.text, m.set = b.Text, e.marksSet
	e.marks[b.ID] = m
	return m
}

// moveMarks are the marks of a text where they are once it has been edited:
// those before the part that changed stay, those after it move with the text,
// and those that part is in go.
func moveMarks(marks []Mark, was, now string) []Mark {
	least := min(len(was), len(now))
	starts := func(s string, at int) bool { return at == len(s) || utf8.RuneStart(s[at]) }
	// The part that changed is of whole characters: two that are not the same
	// can start or end with the same bytes.
	front := 0
	for front < least && was[front] == now[front] {
		front++
	}
	for front > 0 && !(starts(was, front) && starts(now, front)) {
		front--
	}
	back := 0
	for back < least-front && was[len(was)-1-back] == now[len(now)-1-back] {
		back++
	}
	for back > 0 && !starts(was, len(was)-back) {
		back--
	}
	from := utf8.RuneCountInString(was[:front])
	to := from + utf8.RuneCountInString(was[front:len(was)-back])
	by := utf8.RuneCountInString(now[front:len(now)-back]) - (to - from)
	out := make([]Mark, 0, len(marks))
	for _, m := range marks {
		switch {
		case m.End <= from:
			out = append(out, m)
		case m.Start >= to:
			m.Start += by
			m.End += by
			out = append(out, m)
		}
	}
	return out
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
