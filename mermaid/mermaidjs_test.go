package mermaid

// These tests hold the reader to mermaid.js 11.16.0's verdicts: a diagram
// mermaid.js rejects must read with an error here, and one it reads must read
// without one, because a note drawn on the desktop is also shown by
// mermaid.js on the phone and on GitHub.

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// mermaidjsCase is one diagram and what mermaid.js 11.16.0's `mermaid.parse`
// said of it: "ok" when it read it, "error" when it threw.
type mermaidjsCase struct {
	Source    string `json:"source"`
	Mermaidjs string `json:"mermaidjs"`
}

func loadMermaidjsCases(t *testing.T, file string) map[string]mermaidjsCase {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]mermaidjsCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// TestMermaidjsVerdicts reads every diagram of testdata/mermaidjs-verdicts.json
// and expects an error exactly where mermaid.js gave one. The verdicts there
// were taken from mermaid.js 11.16.0 in Node; testdata/README.md says how to
// take them again.
func TestMermaidjsVerdicts(t *testing.T) {
	checkMermaidjsVerdicts(t, "testdata/mermaidjs-verdicts.json")
}

// TestMermaidjsGrammarCases does the same for
// testdata/mermaidjs-grammar-cases.json: the constructs next to those of the
// first list that the same rules decide. Their verdicts were taken from
// mermaid.js 11.16.0 the same way; testdata/README.md says how.
func TestMermaidjsGrammarCases(t *testing.T) {
	checkMermaidjsVerdicts(t, "testdata/mermaidjs-grammar-cases.json")
}

func checkMermaidjsVerdicts(t *testing.T, file string) {
	t.Helper()
	cases := loadMermaidjsCases(t, file)
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		c := cases[name]
		if c.Mermaidjs != "ok" && c.Mermaidjs != "error" {
			t.Errorf("%s: verdict %q is neither ok nor error", name, c.Mermaidjs)
			continue
		}
		r := Parse(c.Source)
		if !r.Supported {
			t.Errorf("%s: the family is not read", name)
			continue
		}
		got := "ok"
		if r.HasErrors() {
			got = "error"
		}
		if got != c.Mermaidjs {
			msg := ""
			if r.HasErrors() {
				e := r.FirstError()
				msg = fmt.Sprintf(": line %d: %s", e.Line, e.Message)
			}
			t.Errorf("%s: read as %s, mermaid.js says %s%s\n%s", name, got, c.Mermaidjs, msg, c.Source)
		}
	}
}

// TestMermaidjsErrorsPointAtTheConstruct checks that the error reported for
// each construct mermaid.js rejects is on the line it stops at and names the
// fix in its first twelve words, because that is what an agent is shown.
func TestMermaidjsErrorsPointAtTheConstruct(t *testing.T) {
	tests := []struct {
		name   string
		source string
		line   int
		words  string // what the message's first twelve words must hold
	}{
		{"flow-parens-box", "flowchart TD\n  A[f(x)] --> B", 2, "double quotes"},
		{"flow-brackets-box", "flowchart TD\n  A[list [1]] --> B", 2, "double quotes"},
		{"flow-braces-box", "flowchart TD\n  A[map {k}] --> B", 2, "double quotes"},
		{"flow-pipe-box", "flowchart TD\n  A[a | b] --> B", 2, "double quotes"},
		{"flow-quote-in-box", "flowchart TD\n  A[say \"hi\"] --> B", 2, "#quot;"},
		{"flow-edge-label-parens", "flowchart TD\n  A -->|f(x)| B", 2, "double quotes"},
		{"flow-end-word", "flowchart TD\n  start --> end", 2, "rename"},
		{"class-semicolon-label", "classDiagram\n  A --> B : one; two", 2, "#59;"},
		{"flow-brackets-later-line", "flowchart TD\n  A --> B\n  B --> C[list [1]]", 3, "double quotes"},
	}
	for _, tc := range tests {
		r := Parse(tc.source)
		if !r.HasErrors() {
			t.Errorf("%s: no error", tc.name)
			continue
		}
		e := r.FirstError()
		if e.Line != tc.line {
			t.Errorf("%s: error on line %d, want %d (%s)", tc.name, e.Line, tc.line, e.Message)
		}
		first := strings.Join(firstWords(e.Message, 12), " ")
		if !strings.Contains(first, tc.words) {
			t.Errorf("%s: the first twelve words %q do not hold %q", tc.name, first, tc.words)
		}
	}
}

func firstWords(s string, n int) []string {
	words := strings.Fields(s)
	if len(words) > n {
		words = words[:n]
	}
	return words
}

// ---- the drawing's edits write what mermaid.js reads ----

// labelsAgentsWrite are labels holding the characters mermaid.js refuses
// outside quotes, and words it reads as keywords elsewhere.
var labelsAgentsWrite = []string{
	"f(x)", "list [1]", "map {k}", "a | b", "one; two", "a & b", "x < y > z",
	"the end", "end", "class", "50%% off", "issue #5", "  padded  ", "docs/plan.md",
}

func TestEditLabelWritesWhatMermaidjsReads(t *testing.T) {
	for _, src := range []string{
		"flowchart TD\n  A[old] --> B\n",
		"flowchart TD\n  A --> B\n",
		"flowchart TD\n  A[/old/] --> B\n",
		"flowchart TD\n  A((old)) --> B\n",
	} {
		for _, label := range labelsAgentsWrite {
			r := SetNodeLabel(src, "A", label)
			if !r.OK {
				t.Errorf("%q in %q: refused: %s", label, src, r.Error)
				continue
			}
			if after := Parse(r.Source); after.HasErrors() {
				t.Errorf("%q in %q: wrote %q: %s", label, src, r.Source, errorsOf(after))
			}
		}
	}
	// What cannot be written is refused, never written.
	for _, label := range []string{"", `say "hi"`} {
		if r := SetNodeLabel("flowchart TD\n  A[old] --> B\n", "A", label); r.OK {
			t.Errorf("%q was written: %q", label, r.Source)
		}
	}
}

func TestEditShapeQuotesALabelTheNewBracketsWouldCut(t *testing.T) {
	// `|` is text between `[/` and `/]` and ends the text between `[` and `]`.
	r := SetNodeShape("flowchart TD\n  A[/a | b/] --> B\n", "A", ShapeRect)
	if !r.OK {
		t.Fatal(r.Error)
	}
	if !strings.Contains(r.Source, `A["a | b"]`) {
		t.Errorf("source = %q", r.Source)
	}
	if after := Parse(r.Source); after.HasErrors() || after.Flowchart.Nodes[0].Label != "a | b" {
		t.Errorf("reads as %q: %s", after.Flowchart.Nodes[0].Label, errorsOf(after))
	}
}

func TestEditRenameRefusesKeywordIds(t *testing.T) {
	src := "flowchart TD\n  A --> B\n"
	for _, id := range []string{"end", "end-x", "class", "subgraph", "style", "interpolate", "_self", "click", "href"} {
		if r := RenameNode(src, "A", id); r.OK {
			t.Errorf("renaming A to %q was not refused: %q", id, r.Source)
		}
	}
	for _, id := range []string{"ending", "end_x", "classes", "default", "finish"} {
		r := RenameNode(src, "A", id)
		if !r.OK {
			t.Errorf("renaming A to %q was refused: %s", id, r.Error)
		} else if after := Parse(r.Source); after.HasErrors() {
			t.Errorf("renaming A to %q wrote %q: %s", id, r.Source, errorsOf(after))
		}
	}
}

// Edge labels written between pipes are one statement, `;` and all, for
// every edit that finds statements.
func TestEditsKeepAPipeLabelWithASemicolonWhole(t *testing.T) {
	src := "flowchart TD\n  A -->|one; two| B\n  B --> C\n"
	pr := Parse(src)
	if pr.HasErrors() || len(pr.Flowchart.Edges) != 2 || pr.Flowchart.Edges[0].Label != "one; two" {
		t.Fatalf("edges %+v: %s", pr.Flowchart.Edges, errorsOf(pr))
	}
	steps := []struct {
		name string
		edit func(string) EditResult
	}{
		{"stroke", func(s string) EditResult { return SetEdgeStroke(s, 0, StrokeThick) }},
		{"quick add", func(s string) EditResult { return QuickAddNode(s, "A") }},
		{"insert edge", func(s string) EditResult { return InsertEdge(s, "A", "C") }},
		{"rename", func(s string) EditResult { return RenameNode(s, "A", "Start") }},
		{"label", func(s string) EditResult { return SetNodeLabel(s, "B", "f(x)") }},
		{"shape", func(s string) EditResult { return SetNodeShape(s, "B", ShapeHexagon) }},
	}
	for _, step := range steps {
		r := step.edit(src)
		if !r.OK {
			t.Fatalf("%s: refused: %s", step.name, r.Error)
		}
		src = r.Source
		after := Parse(src)
		if after.HasErrors() {
			t.Fatalf("%s: wrote %q: %s", step.name, src, errorsOf(after))
		}
		if after.Flowchart.Edges[0].Label != "one; two" {
			t.Fatalf("%s: the label became %q in %q", step.name, after.Flowchart.Edges[0].Label, src)
		}
	}
	r := DeleteEdge(src, 0)
	if !r.OK {
		t.Fatal(r.Error)
	}
	if strings.Contains(r.Source, "one; two") || strings.Contains(r.Source, "|") {
		t.Errorf("the edge's statement was not removed whole: %q", r.Source)
	}
	if after := Parse(r.Source); after.HasErrors() {
		t.Errorf("delete wrote %q: %s", r.Source, errorsOf(after))
	}
}

// An edge's inline label keeps its text when its stroke changes, and the
// arrow written around it is one mermaid.js reads.
func TestEditStrokeOfAnInlineLabelWritesWhatMermaidjsReads(t *testing.T) {
	for _, stroke := range []EdgeStroke{StrokeThick, StrokeDotted, StrokeSolid} {
		r := SetEdgeStroke("flowchart TD\n  A -- f(x); y --> B\n", 0, stroke)
		if !r.OK {
			t.Errorf("stroke %v: refused: %s", stroke, r.Error)
			continue
		}
		after := Parse(r.Source)
		if after.HasErrors() || after.Flowchart.Edges[0].Label != "f(x); y" {
			t.Errorf("stroke %v: wrote %q: label %q, %s", stroke, r.Source, after.Flowchart.Edges[0].Label, errorsOf(after))
		}
	}
}
