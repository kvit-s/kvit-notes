package export

import (
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/editor"
)

// A quote read as blocks is one blockquote in a page, with its list, table
// and code inside, and has its mark before each line in text.
func TestAQuoteOfBlocksIsExportedAsOneQuote(t *testing.T) {
	was := editor.QuotedBlocks()
	editor.SetQuotedBlocks(true)
	t.Cleanup(func() { editor.SetQuotedBlocks(was) })
	const md = "before\n\n> said **this**\n>\n> 1. a\n> 2. b\n>\n>    more of b\n>\n> ```\n> x\n>\n> y\n> ```\n>\n> > deeper\n\n1. c\n"
	page := HTMLFromMarkdown(md, "", Options{})
	want := "<p>before</p><blockquote><p>said <strong>this</strong></p><ol><li>a</li><li>b<p>more of b</p></li></ol>" +
		"<pre><code>x\n\ny</code></pre><blockquote>deeper</blockquote></blockquote><ol><li>c</li></ol>"
	if !strings.Contains(page, want) {
		t.Errorf("no\n%s\nin\n%s", want, page[strings.Index(page, "<body"):])
	}
	text := "before\n\n> said this\n>\n> 1. a\n>\n> 2. b\n>\n>   more of b\n>\n> x\n> \n> y\n>\n> deeper\n\n1. c\n"
	if got := TextFromMarkdown(md, Options{}); got != text {
		t.Errorf("as text\n%q\nwant\n%q", got, text)
	}
	blocks := editor.ParseMarkdown(md)
	if got, want := MarkdownFromSelection(blocks, []int{2, 3, 4}), "> 1. a\n> 2. b\n>\n>    more of b"; got != want {
		t.Errorf("copied\n%s\nwant\n%s", got, want)
	}
	if got := string(must(Note(blocks, "", FormatMarkdown, Options{}))); got != md {
		t.Errorf("saved as\n%s", got)
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
