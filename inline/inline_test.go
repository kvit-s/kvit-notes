package inline

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/kvit-s/kvit-notes/links"
)

// shown is a text without the markers of its spans, which is what the editor
// draws and an export writes.
func shown(text string) string {
	src := []rune(text)
	hidden := make([]bool, len(src))
	for _, sp := range Parse(src) {
		for i := sp.Start; i < sp.End; i++ {
			if i < sp.CStart || i >= sp.CEnd {
				hidden[i] = true
			}
		}
	}
	var out []rune
	for i, r := range src {
		if !hidden[i] {
			out = append(out, r)
		}
	}
	return string(out)
}

// spanTexts are the spans of a text as they are written, the escapes left
// out.
func spanTexts(text string) []string {
	src := []rune(text)
	var out []string
	for _, sp := range Parse(src) {
		if sp.Kind != Escape {
			out = append(out, string(src[sp.Start:sp.End]))
		}
	}
	return out
}

func TestSignsInOrdinaryWordsStay(t *testing.T) {
	for _, text := range []string{
		"The C++, Qt and C++20 parts",
		"C++/C++17 and C# code",
		"i++ and j++ differ",
		"takes ~5ms/~10ms, or ~5–~10 files",
		"0.77/~0.87 of ~0.9",
		"HEAD^..HEAD^2 and HEAD^1..HEAD^2",
		"PATH=~/bin:~/go/bin",
		"PATH is $HOME/bin:$PATH here",
		"costs $5/$10 or $5-$10, US$20/A$30",
		"if a==b or c==d then",
		"1000 * 60 * 5 and 2 * 3",
		"files *.go and *.md match",
		"[^a-z]+[^0-9]",
		"Title\n=====",
		"Name: ____ Date: ________",
		"**** and ~~~~ and ++++",
		"a===b || c===d and === one ===",
		"[](docs/plan.md)",
		"the snake_case_name of it",
	} {
		if got := shown(text); got != text {
			t.Errorf("%q is shown as %q", text, got)
		}
	}
}

func TestFormattingIsRead(t *testing.T) {
	for _, c := range []struct {
		text, shown string
		spans       []string
	}{
		{"x^2^ and H~2~O", "x2 and H2O", []string{"^2^", "~2~"}},
		{"C~12~H~22~O~11~ and x^(n+1)^", "C12H22O11 and x(n+1)", []string{"~12~", "~22~", "~11~", "^(n+1)^"}},
		{"the ^13^C isotope", "the 13C isotope", []string{"^13^"}},
		{"un==believ==able and ==two words==.", "unbelievable and two words.", []string{"==believ==", "==two words=="}},
		{"这是==重点，内容==的", "这是重点，内容的", []string{"==重点，内容=="}},
		{"公式$x$是", "公式x是", []string{"$x$"}},
		{"the $n$th and $k$-th", "the nth and k-th", []string{"$n$", "$k$"}},
		{"++under++, ~~gone~~", "under, gone", []string{"++under++", "~~gone~~"}},
		{"___both___ and ***both***", "both and both", []string{"___both___", "***both***"}},
		{"*a `b*c` d*", "a b*c d", []string{"*a `b*c` d*", "`b*c`"}},
		{"[t **x**](u) [a](b(c)d) [a](b(c)", "t x a a", []string{"[t **x**](u)", "**x**", "[a](b(c)d)", "[a](b(c)"}},
		{"[Go](https://en.wikipedia.org/wiki/Go_(language)).", "Go.", []string{"[Go](https://en.wikipedia.org/wiki/Go_(language))"}},
		{"[[Note|alias]]", "alias", []string{"[[Note|alias]]"}},
	} {
		if got := shown(c.text); got != c.shown {
			t.Errorf("%q is shown as %q, want %q", c.text, got, c.shown)
		}
		if got := spanTexts(c.text); !reflect.DeepEqual(got, c.spans) {
			t.Errorf("%q: spans %q, want %q", c.text, got, c.spans)
		}
	}
}

// A bare web address ends before the signs that close what it is in.
func TestABareAddressEnds(t *testing.T) {
	const url = "https://example.com/page"
	for _, around := range []string{
		"**%s**", "*%s*", "***%s***", "__%s__", "_%s_", "~~%s~~", "==%s==", "++%s++", "**_%s_**", "**%s**.", "_%s_, and", "**%s**(note)",
		`"%s"`, "“%s”", "'%s'", "<%s>", "(%s)", "(%s).", "see %s, or", "%s?", "%s!", "[%s]", "%s`", "a (see %s) b",
	} {
		text := fmt.Sprintf(around, url)
		found := ""
		for _, sp := range Parse([]rune(text)) {
			if sp.Bare() {
				found = sp.Address([]rune(text))
			}
		}
		if found != url {
			t.Errorf("%s: the address is %q", text, found)
		}
		if strings.ContainsAny(around[:1], "*_~=+") && strings.ContainsAny(shown(text), "*_~=+") {
			t.Errorf("%s is shown as %q", text, shown(text))
		}
	}
	for _, whole := range []string{
		"https://en.wikipedia.org/wiki/Go_(language)", "https://example.com/?t=abc==", "https://web.archive.org/web/*/http://a.b",
		"http://[::1]:8080/a_b_", "https://example.com/~name/a+b",
	} {
		if got := spanTexts("see " + whole + " now"); !reflect.DeepEqual(got, []string{whole}) {
			t.Errorf("%s: %q", whole, got)
		}
	}
	if got := spanTexts("[https://a.b/c](https://a.b/c)"); len(got) != 2 {
		t.Errorf("an address as a link's text: %q", got)
	}
	if got := spanTexts("https:// alone"); got != nil {
		t.Errorf("https:// alone: %q", got)
	}
}

func TestLinkAddresses(t *testing.T) {
	for text, want := range map[string]string{
		"[Go](https://go.dev)":                 "https://go.dev",
		`[Go](https://go.dev "Go's own site")`: "https://go.dev",
		`[Go](https://go.dev 'The site')`:      "https://go.dev",
		"[notes](<docs/my notes.md>)":          "docs/my notes.md",
		"[notes](docs/my notes.md)":            "docs/my notes.md",
		"[page](app/(marketing)/page.tsx)":     "app/(marketing)/page.tsx",
		"[empty]()":                            "",
		"https://example.com/a?b=c":            "https://example.com/a?b=c",
		`[quoted](docs/the"odd"name)`:          `docs/the"odd"name`,
	} {
		src := []rune(text)
		spans := Parse(src)
		if len(spans) == 0 || spans[0].Kind != Link {
			t.Errorf("%s is no link", text)
			continue
		}
		if got := spans[0].Address(src); got != want {
			t.Errorf("%s: address %q, want %q", text, got, want)
		}
	}
}

func TestWikiLinksOff(t *testing.T) {
	texts := []string{"[[0, 1], [2, 3]] and [[0, 1]]", "if [[ -f x ]]; then", "[[Note|alias]]"}
	if got := shown(texts[2]); got != "alias" {
		t.Errorf("wiki links are on until they are turned off: %q", got)
	}
	SetWikiLinks(false)
	defer SetWikiLinks(true)
	for _, text := range texts {
		if got := shown(text); got != text {
			t.Errorf("%q is shown as %q", text, got)
		}
	}
	if got := shown("see [[a] b](c)"); got != "see [[a] b](c)" {
		t.Errorf("brackets in a link's text: %q", got)
	}
}

// Marks that are never closed do not make a text slow to read. Each of these
// took from a second to more than a day when every mark's end was looked for
// by itself.
func TestUnclosedMarksAreReadQuickly(t *testing.T) {
	ranges := "The ranges are"
	for i := range 23 {
		ranges += fmt.Sprintf(" [%d, %d),", i, i+1)
	}
	texts := map[string]string{
		"ranges":        ranges,
		"terminal":      strings.Repeat("\x1b[32m ok \x1b[0m reads a file \x1b[90m(5 ms)\x1b[0m\n", 3),
		"terminal bare": strings.Repeat("[32m ok [0m reads a file [90m(5 ms)[0m\n", 3),
	}
	for piece, most := range map[string]int{
		"src/**/*.go, ": 40, "**/*.test.ts ": 20, "**a ": 40, "[a ": 200, "*a **b ": 400, "[a *b ": 400, "_a __b ": 400,
		"~a ": 400, "^a ": 400, "~a^b": 400, "==a ++b ": 400, "$a ": 400, "`a ``b ": 400, "[[a ": 400, "[a](": 400, "[**a ": 400,
		`<span style="color:red">a `: 400, "http://a,": 400, "http://a*_": 400, "(": 4000, "*": 4000, "_": 4000, "[": 4000, `\`: 4000,
	} {
		for n := min(12, most); ; n = min(2*n, most) {
			texts[fmt.Sprintf("%s %d times", piece, n)] = strings.Repeat(piece, n)
			if n == most {
				break
			}
		}
	}
	for name, text := range texts {
		if took := fastest(func() { Parse([]rune(text)) }, 50*time.Millisecond); took > 50*time.Millisecond {
			t.Errorf("%s: %d characters took %v", name, len([]rune(text)), took)
		}
	}
}

// fastest is the shortest of up to five runs of f, stopping at the first
// that is within limit, since another program can hold up any one of them.
func fastest(f func(), limit time.Duration) time.Duration {
	best := time.Duration(1 << 62)
	for range 5 {
		start := time.Now()
		f()
		if best = min(best, time.Since(start)); best <= limit {
			break
		}
	}
	return best
}

// Reading a text four times as long takes about four times as long.
func TestTimeGrowsWithTheText(t *testing.T) {
	for _, piece := range []string{"src/**/*.go, ", "[a ", "[a](", "*a _b ", "http://a,", "`a ``b ", "some **bold** words with `code` and [a link](b.md). "} {
		text := []rune(strings.Repeat(piece, 240_000/len(piece)))
		if took := fastest(func() { Parse(text) }, time.Second); took > time.Second {
			t.Errorf("%q: %d characters took %v", piece, len(text), took)
		}
	}
}

// slow reads a text as Parse does, but looks for each mark's end by itself,
// by the rules as they are said: a span ends at the first closing marker that
// is not inside a further span.
type slow struct {
	*parser
	out []Span
}

func slowParse(src []rune) []Span {
	s := slow{parser: &parser{s: src, wiki: true}}
	if s.findMarks() {
		s.parse(0, len(src), 0)
	}
	return s.out
}

func (p *slow) parse(lo, hi, depth int) {
	for i := lo; i < hi; {
		sp, ok := p.spanAt(i, hi, anyMarker)
		if !ok {
			i++
			continue
		}
		p.out = append(p.out, sp)
		if nests(sp) && depth < maxDepth {
			p.parse(sp.CStart, sp.CEnd, depth+1)
		}
		i = sp.End
	}
}

func (p *slow) spanAt(i, hi, closing int) (Span, bool) {
	s := p.s
	fail := Span{}
	switch {
	case s[i] == '\\':
		return Span{Escape, i, i + 2, i + 1, i + 2, ""}, i+1 < hi && isASCIIPunct(s[i+1])
	case s[i] == '`':
		n := 0
		for i+n < hi && s[i+n] == '`' {
			n++
		}
		for j := i + n; j < hi; j++ {
			k := 0
			for j+k < hi && s[j+k] == '`' {
				k++
			}
			if k == n {
				return Span{Code, i, j + n, i + n, j, ""}, true
			}
			j += k
		}
		return fail, false
	case s[i] == '$':
		if isSpace(p.char(i+1)) || p.char(i+1) == '$' || p.char(i-1) == '$' {
			return fail, false
		}
		for j := i + 1; j < hi && s[j] != '\n'; j++ {
			if s[j] == '\\' {
				j++
			} else if s[j] == '$' {
				return Span{Math, i, j + 1, i + 1, j, ""}, links.ClosesMath(s, j)
			}
		}
		return fail, false
	case p.has(i, "[["):
		l, ok := links.MatchAt(s, i)
		start := i + 2
		if l.AliasStart >= 0 {
			start += l.TargetLength + 1
		}
		return Span{Wiki, i, i + l.Length, start, i + l.Length - 2, ""}, ok && i+l.Length <= hi
	case s[i] == '[':
		text := p.find(i+1, hi, anyMarker, func(j int) bool { return s[j] == ']' })
		if text <= i+1 || text+2 > hi || s[text+1] != '(' {
			return fail, false
		}
		end := p.unmatched(text+2, hi, '(', ')')
		if end < 0 {
			for j := text + 2; j < hi && s[j] != '\n' && end < 0; j++ {
				if s[j] == ')' {
					end = j
				}
			}
		}
		return Span{Link, i, end + 1, i + 1, text, ""}, end >= 0
	case s[i] == '<':
		n, value := p.colorOpen(i, hi)
		if n < 0 {
			return fail, false
		}
		depth := 0
		for j := i + n; j+len(colorClose) <= hi; j++ {
			if m, _ := p.colorOpen(j, hi); m > 0 {
				depth++
				j += m - 1
			} else if p.has(j, colorClose) {
				if depth == 0 {
					return Span{Color, i, j + len(colorClose), i + n, j, value}, j > i+n
				}
				depth--
				j += len(colorClose) - 1
			}
		}
		return fail, false
	case p.startsURL(i):
		end := i
		for end < hi && !unicode.IsSpace(s[end]) && !strings.ContainsRune("\"“”<>`", s[end]) && !p.has(end, "**") {
			end++
		}
		for _, pair := range []string{"()", "[]"} {
			if at := p.unmatched(i, end, rune(pair[0]), rune(pair[1])); at >= 0 {
				end = at
			}
		}
		for end > i && strings.ContainsRune(afterURL, s[end-1]) {
			end--
		}
		if closing != anyMarker {
			from := end
			for from > i && end-from < 8 && strings.ContainsRune("*_~=+^", s[from-1]) {
				from--
			}
			for ; from < end; from++ {
				if p.isMark(from) && p.closesAt(closing, from, hi) {
					return Span{Link, i, from, i, from, ""}, true
				}
			}
		}
		for end > i && strings.ContainsRune(afterURL+"*", s[end-1]) {
			end--
		}
		scheme := len("http://")
		if s[i+4] == 's' {
			scheme++
		}
		return Span{Link, i, end, i, end, ""}, end > i+scheme
	}
	if !p.isMark(i) {
		return fail, false
	}
	for m, d := range markers {
		n := len(d.m)
		if m == closing || i+n > hi || !p.has(i, d.m) {
			continue
		}
		next, before := p.char(i+n), p.char(i-1)
		if unicode.IsSpace(next) || n == 1 && next == s[i] || d.m[0] == '_' && isWord(before) {
			continue
		}
		to := hi
		if d.kind == Sup || d.kind == Sub {
			for to = i; to < hi && !unicode.IsSpace(s[to]); to++ {
			}
		}
		at := none
		if d.shy() {
			at = p.wordPair(d, i, to)
			if at < 0 && (n == 2 && links.Joined(before) || d.kind == Sub && next == '/') {
				continue
			}
		}
		if at < 0 {
			at = p.find(i+n, to, m, func(j int) bool { return p.isMark(j) && p.closesAt(m, j, to) })
		}
		if at > i+n {
			return Span{d.kind, i, at + n, i + n, at, ""}, true
		}
	}
	return fail, false
}

// find is the first place from lo where is holds, outside any span.
func (p *slow) find(lo, hi, closing int, is func(int) bool) int {
	for j := lo; j < hi; {
		if is(j) {
			return j
		}
		if sp, ok := p.spanAt(j, hi, closing); ok {
			j = sp.End
			continue
		}
		j++
	}
	return none
}

// unmatched is the first closing bracket from lo, on its line, that closes
// one opened before lo; a bracket opened after lo and never closed hides the
// rest.
func (p *slow) unmatched(lo, hi int, open, close rune) int {
	depth := 0
	for j := lo; j < hi && p.s[j] != '\n'; j++ {
		if p.s[j] == open {
			depth++
		} else if p.s[j] == close {
			if depth == 0 {
				return j
			}
			depth--
		}
	}
	return none
}

// Parse reads random texts made of marks as the slow parser does.
func TestParseReadsAsTheSlowParserDoes(t *testing.T) {
	pieces := []string{"*", "*", "**", "***", "_", "__", "~", "~~", "==", "=", "++", "^", "`", "``", "$", "\\", "[", "[", "[[", "]", "]", "](", "](u)", "(", ")",
		"]]", "|", "#", " ", " ", "\n", "a", "b", "2", "/", ".", "é", "字", "http://a", "https://", "\"", ">", "<span style=\"color:red\">", "</span>"}
	r := rand.New(rand.NewSource(1))
	for n := range 150_000 {
		var b strings.Builder
		for range 1 + r.Intn(13) {
			b.WriteString(pieces[r.Intn(len(pieces))])
		}
		src := []rune(b.String())
		if got, want := Parse(src), slowParse(src); !reflect.DeepEqual(got, want) {
			t.Fatalf("text %d, %q:\n got %+v\nwant %+v", n, string(src), got, want)
		}
	}
}
