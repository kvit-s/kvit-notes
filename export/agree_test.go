package export

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/kvit-s/kvit-notes/editor"
)

// agreeing are paragraphs with the characters a reader sees of each, in the
// editor and in an export.
var agreeing = []struct{ md, shown string }{
	{"The C++, Qt and C++20 parts", "The C++, Qt and C++20 parts"},
	{"i++ and j++ differ", "i++ and j++ differ"},
	{"takes ~5ms/~10ms, or ~5–~10 files", "takes ~5ms/~10ms, or ~5–~10 files"},
	{"PATH is $HOME/bin:$PATH here", "PATH is $HOME/bin:$PATH here"},
	{"costs $5/$10 or $5-$10, US$20/A$30", "costs $5/$10 or $5-$10, US$20/A$30"},
	{"if a==b or c==d then", "if a==b or c==d then"},
	{"HEAD^..HEAD^2 and HEAD^1..HEAD^2", "HEAD^..HEAD^2 and HEAD^1..HEAD^2"},
	{"It waits 1000 * 60 * 5 ms, and 2 * 3 is 6.", "It waits 1000 * 60 * 5 ms, and 2 * 3 is 6."},
	{"files *.go and *.md match", "files *.go and *.md match"},
	{"*on Windows `PowerShell(*)` beside `Bash(*)` in it*", "on Windows PowerShell(*) beside Bash(*) in it"},
	{"**bold `a**b` text**", "bold a**b text"},
	{"x^2^ and H~2~O, ==marked== and ++under++", "x2 and H2O, marked and under"},
	{"***both*** ___both___ __bold__ _it_ ~~gone~~", "both both bold it gone"},
	{"the __init__.py and a_b_c and _private_", "the init.py and a_b_c and private"},
	{"2 \\* 3 and \\_x\\_ and \\\\", "2 * 3 and _x_ and \\"},
	{"`` `x` `` and `$a` and `**`", " `x`  and $a and **"},
	{"Real maths $x+1$ and the $n$th", "Real maths x+1 and the nth"},
	{"**https://example.com/a** and \"https://example.com/b\" and <https://example.com/c>",
		"https://example.com/a and \"https://example.com/b\" and <https://example.com/c>"},
	{"See [Go](https://en.wikipedia.org/wiki/Go_(language)) and [page](app/(marketing)/page.tsx)", "See Go and page"},
	{"See [Go](https://go.dev \"The site\"), [my notes](docs/my notes.md) and [the\nplan](plan.md)", "See Go, my notes and the\nplan"},
	{"[label with `code`](x.go) and [**bold**](y.go) and [](empty.go)", "label with code and bold and [](empty.go)"},
	{"[![Build](https://example.com/b.svg)](https://example.com)", "!Build"},
	{"[ref link][1] and a note.[^1] and [0, 1), [1, 2)", "[ref link][1] and a note.[^1] and [0, 1), [1, 2)"},
	{"[[Note]] and [[Note|alias]] and [[0, 1], [2, 3]]", "Note and alias and [[0, 1], [2, 3]]"},
	{"<span style=\"color:red\">red **b**</span> and <kbd>Ctrl</kbd>", "red b and <kbd>Ctrl</kbd>"},
	{"Name: ____ and a===b || c===d", "Name: ____ and a===b || c===d"},
	{"\x1b[32m ok \x1b[0m reads", "\x1b[32m ok \x1b[0m reads"},
}

var tag = regexp.MustCompile(`<[^>]*>`)

// inPage is the text a browser shows of a page's body, maths as its TeX.
func inPage(page string) string {
	body := page[strings.Index(page, "<body>\n")+len("<body>\n") : strings.Index(page, "\n</body>")]
	body = tag.ReplaceAllString(strings.ReplaceAll(body, "<br>", "\n"), "")
	return html.UnescapeString(strings.NewReplacer(`\(`, "", `\)`, "").Replace(body))
}

func TestAnExportShowsWhatTheEditorDraws(t *testing.T) {
	for _, c := range agreeing {
		if got := editor.PlainText(c.md); got != c.shown {
			t.Errorf("%q: the editor draws\n%q, want\n%q", c.md, got, c.shown)
		}
		if got := inPage(HTMLFromMarkdown(c.md, "", Options{})); got != c.shown {
			t.Errorf("%q: the page shows\n%q, want\n%q", c.md, got, c.shown)
		}
		if got := strings.TrimSuffix(TextFromMarkdown(c.md, Options{}), "\n"); got != c.shown {
			t.Errorf("%q: the text is\n%q, want\n%q", c.md, got, c.shown)
		}
	}
}

func TestWikiLinksOffInAnExport(t *testing.T) {
	editor.SetWikiLinks(false)
	defer editor.SetWikiLinks(true)
	const md = "if [[ -f x ]] and [[0, 1]]"
	if got := editor.PlainText(md); got != md {
		t.Errorf("the editor draws %q", got)
	}
	if got := inPage(HTMLFromMarkdown(md, "", Options{})); got != md {
		t.Errorf("the page shows %q", got)
	}
}

func TestLinksInAPage(t *testing.T) {
	for md, want := range map[string]string{
		`see "https://example.com/b" and`:                            `see &quot;<a href="https://example.com/b">https://example.com/b</a>&quot; and`,
		"**https://example.com/a**":                                  `<strong><a href="https://example.com/a">https://example.com/a</a></strong>`,
		`[Go](https://go.dev "The site")`:                            `<a href="https://go.dev">Go</a>`,
		"[https://a.b/c](https://a.b/c)":                             `<a href="https://a.b/c">https://a.b/c</a>`,
		"[![Build](https://example.com/b.svg)](https://example.com)": `<a href="https://example.com">!Build</a>`,
	} {
		if got := inlineHTML(md, nil); got != want {
			t.Errorf("%s:\n%s, want\n%s", md, got, want)
		}
	}
}

// Marks that are never closed are read quickly, here as in the editor.
func TestUnclosedMarksExportQuickly(t *testing.T) {
	ranges := "The ranges are"
	for i := range 23 {
		ranges += fmt.Sprintf(" [%d, %d),", i, i+1)
	}
	for _, md := range []string{
		strings.Repeat("src/**/*.go, ", 40), strings.Repeat("**/*.test.ts ", 20), strings.Repeat("**a ", 40), strings.Repeat("[a ", 200), ranges,
		strings.Repeat("\x1b[32m ok \x1b[0m reads a file \x1b[90m(5 ms)\x1b[0m\n", 3),
	} {
		for name, read := range map[string]func(){
			"editor": func() { editor.PlainText(md) },
			"page":   func() { HTMLFromMarkdown(md, "", Options{}) },
			"text":   func() { TextFromMarkdown(md, Options{}) },
		} {
			best := time.Hour
			for range 5 {
				start := time.Now()
				read()
				if best = min(best, time.Since(start)); best < 50*time.Millisecond {
					break
				}
			}
			if best > 50*time.Millisecond {
				t.Errorf("%s: %.30q took %v", name, md, best)
			}
		}
	}
}
