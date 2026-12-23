package highlight

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// pieces are what the random edits put into a text: the marks that open and
// close comments and strings, in one language or another, and what is between.
var pieces = []string{"/*", "*/", "<!--", "-->", `"""`, "'''", "```", "%%{", "}%%", "//", "#", "--", `"`, "'", "`", "\\", "\n", "\n\n",
	" ", "\t", "x", "é", "日本", "😀", "return", "12.5e3", "<b a='c'>", "&amp;", "a: b", "f(", ")", "-->|yes|", "\r"}

// TestBlockColoursAsAFreshHighlightDoes makes random edits to the samples of
// every language, and checks after each that a Block, which colours only what
// the edit can have changed, has the spans Highlight has for the whole text.
func TestBlockColoursAsAFreshHighlightDoes(t *testing.T) {
	var texts []string
	for _, s := range corpus(t) {
		texts = append(texts, s.text)
	}
	texts = append(texts, "", "\n", strings.Join(texts, "\n"))
	const edits = 400
	for n, lang := range ids() {
		rnd := rand.New(rand.NewPCG(1, uint64(n)))
		var b Block
		text := []rune(texts[rnd.IntN(len(texts))])
		var before []rune
		for k := range edits {
			switch what := rnd.IntN(20); {
			case what == 0:
				// Another text altogether.
				text = []rune(texts[rnd.IntN(len(texts))])
			case what == 1 && before != nil:
				text = before // as undo does
			default:
				before = text
				from := rnd.IntN(len(text) + 1)
				to := from
				if rnd.IntN(2) == 0 {
					to = min(len(text), from+rnd.IntN(1+[]int{1, 4, 200}[rnd.IntN(3)]))
				}
				var put string
				for range rnd.IntN(3) {
					put += pieces[rnd.IntN(len(pieces))]
				}
				text = slices.Concat(text[:from], []rune(put), text[to:])
			}
			got, want := b.Highlight(lang, text), Highlight(lang, string(text))
			if !slices.Equal(got, want) {
				t.Fatalf("%s, edit %d: %q is coloured\n%v, want\n%v", lang, k, string(text), got, want)
			}
			if starts := lineStarts(text); !slices.EqualFunc(b.lines, starts, func(l keptLine, s int) bool { return l.start == s }) {
				t.Fatalf("%s, edit %d: %q has lines at %v, want %v", lang, k, string(text), b.lines, starts)
			}
		}
	}
}

// lineStarts is where each line of text starts.
func lineStarts(text []rune) []int {
	out := []int{0}
	for i, r := range text {
		if r == '\n' {
			out = append(out, i+1)
		}
	}
	return out
}

// TestBlockFollowsItsLanguage checks that a Block given another language, or
// one Kvit does not know, keeps nothing of the one before.
func TestBlockFollowsItsLanguage(t *testing.T) {
	text := "# a /* b\nreturn 1 // c\n*/ 'd'\n"
	var b Block
	for _, lang := range []string{"go", "python", "", "py", "nothing", "GO", "css"} {
		if got, want := b.Highlight(lang, []rune(text)), Highlight(lang, text); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", lang, got, want)
		}
	}
}
