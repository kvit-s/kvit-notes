package export

import (
	"strings"
	"testing"

	"github.com/kvit-s/kvit-notes/editor"
)

// A list item's second paragraph is inside the item in a page and indented
// under it in text, and the numbering goes on past it.
func TestAnItemsParagraphIsExportedInsideTheItem(t *testing.T) {
	const md = "1. one\n\n   more of **one**\n\n2. two\n   - in it\n\n     more of it\n\nplain\n"
	page := HTMLFromMarkdown(md, "", Options{})
	for _, want := range []string{
		"<ol><li>one<p>more of <strong>one</strong></p></li><li>two</li></ol>",
		"<li>in it<p>more of it</p></li>",
		"</ul><p>plain</p>",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q in\n%s", want, page[strings.Index(page, "<body"):])
		}
	}
	want := "1. one\n\n  more of one\n\n2. two\n\n  - in it\n\n    more of it\n\nplain\n"
	if got := TextFromMarkdown(md, Options{}); got != want {
		t.Errorf("as text\n%s\nwant\n%s", got, want)
	}
	// Two paragraphs of an outer item around a nested list.
	page = HTMLFromMarkdown("- one\n  - in it\n\n  more of one\n\n- two\n", "", Options{})
	if want := "<ul><li>one<ul><li>in it</li></ul><p>more of one</p></li><li>two</li></ul>"; !strings.Contains(page, want) {
		t.Errorf("no %q in\n%s", want, page[strings.Index(page, "<body"):])
	}
	// Copied without its item it is a paragraph of its own.
	blocks := editor.ParseMarkdown(md)
	if got := MarkdownFromSelection(blocks, []int{1}); got != "more of **one**" {
		t.Errorf("copied alone: %q", got)
	}
	if got := MarkdownFromSelection(blocks, []int{0, 1}); got != "1. one\n\n   more of **one**" {
		t.Errorf("copied with its item: %q", got)
	}
}
