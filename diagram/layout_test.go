package diagram

// These tests check the flowchart layout and the renderer, measured as
// helpers_test.go describes: shapes and paths are produced, the same source
// gives the same scene, nodes do not overlap, edges end on node borders,
// subgraphs become groups, cycles and a 100-node flowchart lay out in time,
// the renderer flags a family it does not draw and reuses its cache, edges
// and their labels keep clear of nodes, and labels that are one $$…$$
// expression are typeset. Drawing a scene is tested in the editor.

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestProducesShapesAndPaths(t *testing.T) {
	s := LayoutFlowchart(parseFlow("flowchart TD\nA[Start]-->B{Choice}\nB-->C([End])\nB-->D((Stop))"), testOpts())
	if len(s.Shapes) != 4 {
		t.Fatalf("shapes = %d, want 4", len(s.Shapes))
	}
	if len(s.Paths) != 3 {
		t.Errorf("paths = %d, want 3", len(s.Paths))
	}
	if len(s.Texts) < 4 { // one label per node, and any edge labels
		t.Errorf("texts = %d, want at least 4", len(s.Texts))
	}
	if s.Bounds.W <= 0 || s.Bounds.H <= 0 {
		t.Errorf("bounds = %v", s.Bounds)
	}
	want := map[string]ShapeKind{"B": KindRhombus, "C": KindStadium, "D": KindCircle}
	for _, sh := range s.Shapes {
		if k, ok := want[sh.NodeID]; ok && sh.Kind != k {
			t.Errorf("node %s kind = %d, want %d", sh.NodeID, sh.Kind, k)
		}
	}
}

func TestDeterministicScene(t *testing.T) {
	src := "flowchart LR\nA-->B-->C\nA-->C\nC-->D\nB-->D\nZ-->A"
	s1 := LayoutFlowchart(parseFlow(src), testOpts())
	s2 := LayoutFlowchart(parseFlow(src), testOpts())
	if !reflect.DeepEqual(s1, s2) {
		t.Error("two layouts of the same source differ")
	}
	if len(s1.Shapes) != 5 || len(s1.Paths) != 6 {
		t.Errorf("shapes, paths = %d, %d; want 5, 6", len(s1.Shapes), len(s1.Paths))
	}
}

func TestNodesDoNotOverlap(t *testing.T) {
	s := LayoutFlowchart(parseFlow("flowchart TB\nA-->B\nA-->C\nB-->D\nC-->D"), testOpts())
	for i := range s.Shapes {
		for j := i + 1; j < len(s.Shapes); j++ {
			// Shrunk a little so touching borders do not count.
			a := s.Shapes[i].Rect.Adjusted(1, 1, -1, -1)
			b := s.Shapes[j].Rect.Adjusted(1, 1, -1, -1)
			if a.Intersects(b) {
				t.Errorf("overlap %s/%s", s.Shapes[i].NodeID, s.Shapes[j].NodeID)
			}
		}
	}
}

func TestEdgeEndpointsOnBorders(t *testing.T) {
	s := LayoutFlowchart(parseFlow("flowchart TB\nA-->B"), testOpts())
	if len(s.Shapes) != 2 || len(s.Paths) != 1 {
		t.Fatalf("shapes, paths = %d, %d; want 2, 1", len(s.Shapes), len(s.Paths))
	}
	ra, rb := s.Shapes[0].Rect, s.Shapes[1].Rect
	p := s.Paths[0]
	onBorder := func(r Rect, pt Point) bool {
		const eps = 1.5
		inX := pt.X >= r.Left()-eps && pt.X <= r.Right()+eps
		inY := pt.Y >= r.Top()-eps && pt.Y <= r.Bottom()+eps
		nearEdge := math.Abs(pt.X-r.Left()) < eps || math.Abs(pt.X-r.Right()) < eps ||
			math.Abs(pt.Y-r.Top()) < eps || math.Abs(pt.Y-r.Bottom()) < eps
		return inX && inY && nearEdge
	}
	if !onBorder(rb, p.EndPoint) {
		t.Errorf("end %v is not on B's border %v", p.EndPoint, rb)
	}
	if !onBorder(ra, p.StartPoint) {
		t.Errorf("start %v is not on A's border %v", p.StartPoint, ra)
	}
	if p.EndMarker != MarkerArrow {
		t.Errorf("end marker = %d, want an arrow", p.EndMarker)
	}
}

func TestSubgraphProducesGroup(t *testing.T) {
	s := LayoutFlowchart(parseFlow("flowchart TB\nsubgraph g [Box]\nA-->B\nend\nB-->C"), testOpts())
	if len(s.Groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(s.Groups))
	}
	g := s.Groups[0]
	if g.Title != "Box" {
		t.Errorf("title = %q, want Box", g.Title)
	}
	// The group holds its members A and B.
	for _, id := range []string{"A", "B"} {
		if !g.Rect.Contains(shapeRect(s, id).Center()) {
			t.Errorf("the group does not hold %s", id)
		}
	}
}

func TestCyclesDoNotHang(t *testing.T) {
	// A cycle of three must rank and lay out without hanging.
	s := LayoutFlowchart(parseFlow("flowchart LR\nA-->B\nB-->C\nC-->A"), testOpts())
	if len(s.Shapes) != 3 || len(s.Paths) != 3 {
		t.Errorf("shapes, paths = %d, %d; want 3, 3", len(s.Shapes), len(s.Paths))
	}
}

func TestRendererFlagsUnsupportedFamily(t *testing.T) {
	ClearCache()
	r := Render("gantt\n  title Deferred family", testOpts())
	if r.Valid {
		t.Error("a gantt chart is valid")
	}
	if !r.UnsupportedFamily {
		t.Error("a gantt chart is not flagged as unsupported")
	}
	if !r.HasError {
		t.Error("a gantt chart has no error")
	}
}

func TestRendererCacheHit(t *testing.T) {
	ClearCache()
	src := "flowchart LR\nA-->B-->C"
	r1 := Render(src, testOpts())
	afterFirst := CacheCount()
	r2 := Render(src, testOpts())
	if !r1.Valid || !r2.Valid {
		t.Fatal("not valid")
	}
	if afterFirst < 1 {
		t.Errorf("cache count = %d after the first render", afterFirst)
	}
	if len(r1.Scene.Shapes) != len(r2.Scene.Shapes) {
		t.Errorf("shapes = %d then %d", len(r1.Scene.Shapes), len(r2.Scene.Shapes))
	}
}

func TestLargeFlowchartWithinBudget(t *testing.T) {
	// A flowchart of 100 nodes and about 150 edges lays out well within
	// budget.
	var b strings.Builder
	b.WriteString("flowchart TB\n")
	for i := range 100 {
		fmt.Fprintf(&b, "n%d[Node %d]\n", i, i)
	}
	for i := range 99 {
		fmt.Fprintf(&b, "n%d --> n%d\n", i, i+1)
	}
	for i := range 50 {
		fmt.Fprintf(&b, "n%d --> n%d\n", i, (i+7)%100)
	}
	a := parseFlow(b.String())
	if len(a.Nodes) != 100 {
		t.Fatalf("nodes = %d, want 100", len(a.Nodes))
	}
	start := time.Now()
	s := LayoutFlowchart(a, testOpts())
	elapsed := time.Since(start)
	if len(s.Shapes) != 100 {
		t.Errorf("shapes = %d, want 100", len(s.Shapes))
	}
	t.Logf("100-node layout: %v", elapsed)
	if elapsed > 1500*time.Millisecond {
		t.Errorf("layout took %v", elapsed)
	}
}

// ---- edge labels and the nodes they must keep clear of ----

// An edge whose ends are more than one rank apart passes over the ranks
// between them. Its route and its label both have to keep out of whatever
// stands in those ranks, or the label is printed over a box and the line
// runs through it.
func TestRankSkippingEdgeClearsTheNodeBetween(t *testing.T) {
	// B->C spans two ranks (B, then D, then C), so it passes over D.
	s := layoutAny("flowchart LR\n" +
		"A([Start]) --> B{Vault set?}\n" +
		"B -- yes --> C[Open collection]\n" +
		"B -- no --> D[(Seed Welcome)]\n" +
		"D --> C\n" +
		"C --> E[/Render note/]")
	d := shapeRect(s, "D")
	if d.IsNull() {
		t.Fatal("no node D")
	}
	for _, tx := range s.Texts {
		if tx.Role == RoleEdgeLabel && tx.Rect.Intersects(d) {
			t.Errorf("edge label %q printed over node D", tx.Text)
		}
	}
	// The route must not cross D either: the same defect seen as a line
	// through a box rather than text over one.
	for _, p := range s.Paths {
		if p.Outline.Intersects(d.Adjusted(2, 2, -2, -2)) {
			t.Errorf("edge %d is routed through node D", p.EdgeIndex)
		}
	}
}

// runsInto reports whether the line an outline draws enters r: a point of
// it inside r, or a stretch of it across r. Unlike Outline.Intersects, it
// follows the line alone, without the closing line back to the start that
// an open path does not draw.
func runsInto(o Outline, r Rect) bool {
	for _, poly := range o.Flatten(0.25) {
		for i, pt := range poly {
			if r.Contains(pt) {
				return true
			}
			if i > 0 && lineCrossesRect(poly[i-1], pt, r) {
				return true
			}
		}
	}
	return false
}

// An edge that skips a rank keeps to its own lane beside the box standing
// in that rank, whichever way the chart flows. Here B -> S passes the rank
// of C, which stands right under B, so a line drawn straight or curved from
// B to S would cross it.
func TestRankSkippingEdgeKeepsToItsLaneInEveryDirection(t *testing.T) {
	for _, dir := range []string{"TD", "BT", "LR", "RL"} {
		src := "flowchart " + dir + "\n" +
			"A[Morning check] --> B{Rain in the last day?}\n" +
			"B -->|No| C{Soil dry at 5 cm?}\n" +
			"B -->|Yes| S[Skip watering]\n" +
			"C -->|Yes| W[Water the beds]\n" +
			"C -->|No| S\n" +
			"W --> L[Log the amount]\n" +
			"S --> L"
		ast := parseFlow(src)
		s := layoutAny(src)
		c := shapeRect(s, "C")
		if c.IsNull() {
			t.Fatalf("%s: no node C", dir)
		}
		for _, p := range s.Paths {
			// An edge joined to C reaches into its rectangle, to the
			// diamond's sides; only the edges passing it must stay out.
			if e := ast.Edges[p.EdgeIndex]; e.From == "C" || e.To == "C" {
				continue
			}
			if runsInto(p.Outline, c.Adjusted(2, 2, -2, -2)) {
				t.Errorf("%s: edge %d runs through node C", dir, p.EdgeIndex)
			}
		}
	}
}

// segmentsCross reports whether segments pq and rs cross at a point inside
// both.
func segmentsCross(p, q, r, s Point) bool {
	side := func(a, b, c Point) float64 { return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X) }
	return side(r, s, p)*side(r, s, q) < 0 && side(p, q, r)*side(p, q, s) < 0
}

// linesCross reports whether the lines two outlines draw cross each other.
func linesCross(a, b Outline) bool {
	for _, pa := range a.Flatten(0.25) {
		for _, pb := range b.Flatten(0.25) {
			for i := 1; i < len(pa); i++ {
				for j := 1; j < len(pb); j++ {
					if segmentsCross(pa[i-1], pa[i], pb[j-1], pb[j]) {
						return true
					}
				}
			}
		}
	}
	return false
}

// The boxes of each rank are ordered so that edges cross as little as they
// can. This chart can be drawn with no crossing at all, so no two edges
// between different nodes cross, whichever way it flows.
func TestEdgesDoNotCrossWhereTheyNeedNot(t *testing.T) {
	const src = "A[Morning check] --> B{Rain in the last day?}\n" +
		"B -->|No| C{Soil dry at 5 cm?}\n" +
		"B -->|Yes| S[Skip watering]\n" +
		"C -->|Yes| W[Water the beds]\n" +
		"C -->|No| S\n" +
		"W --> L[Log the amount]\n" +
		"S --> L"
	for _, dir := range []string{"TD", "BT", "LR", "RL"} {
		ast := parseFlow("flowchart " + dir + "\n" + src)
		s := layoutAny("flowchart " + dir + "\n" + src)
		paths := map[int]Path{}
		for _, p := range s.Paths {
			if p.EdgeIndex >= 0 {
				paths[p.EdgeIndex] = p
			}
		}
		if len(paths) != len(ast.Edges) {
			t.Fatalf("%s: %d edge paths for %d edges", dir, len(paths), len(ast.Edges))
		}
		for i, ei := range ast.Edges {
			for j := i + 1; j < len(ast.Edges); j++ {
				ej := ast.Edges[j]
				if ei.From == ej.From || ei.From == ej.To || ei.To == ej.From || ei.To == ej.To {
					continue
				}
				if linesCross(paths[i].Outline, paths[j].Outline) {
					t.Errorf("%s: %s->%s crosses %s->%s", dir, ei.From, ei.To, ej.From, ej.To)
				}
			}
		}
	}
}

// inversions counts the pairs out of order, which is how crossings between
// two ranks are counted.
func TestInversions(t *testing.T) {
	for _, c := range []struct {
		s    []int
		want int
	}{
		{nil, 0}, {[]int{1}, 0}, {[]int{0, 1, 2}, 0}, {[]int{2, 1, 0}, 3},
		{[]int{1, 1, 0}, 2}, {[]int{0, 2, 1, 3, 1}, 3},
	} {
		if got := inversions(slices.Clone(c.s)); got != c.want {
			t.Errorf("inversions(%v) = %d, want %d", c.s, got, c.want)
		}
	}
}

// onOutline reports whether p lies on the outline shape s is drawn with,
// within tolerance.
func onOutline(s Shape, p Point, tolerance float64) bool {
	return ShapeOutline(s).DistanceTo(p) <= tolerance
}

// Lines start and end on the outline a node is drawn with: on a diamond's
// slanted side, a circle's curve or a hexagon's point, not on the rectangle
// around it, so no gap opens between a line and its node.
func TestEdgesMeetTheShapeTheyJoin(t *testing.T) {
	const src = "A((Start)) --> B{Rain in the last day?}\n" +
		"B -->|No| C{{Soil dry at 5 cm?}}\n" +
		"B -->|Yes| S([Skip watering])\n" +
		"C -->|Yes| W[Water the beds]\n" +
		"C -->|No| S\n" +
		"W --> L((Log))\n" +
		"S --> L"
	for _, dir := range []string{"TD", "LR"} {
		ast := parseFlow("flowchart " + dir + "\n" + src)
		s := layoutAny("flowchart " + dir + "\n" + src)
		shapes := map[string]Shape{}
		for _, sh := range s.Shapes {
			shapes[sh.NodeID] = sh
		}
		for _, p := range s.Paths {
			if p.EdgeIndex < 0 {
				continue
			}
			e := ast.Edges[p.EdgeIndex]
			if !onOutline(shapes[e.From], p.StartPoint, 1) {
				t.Errorf("%s: %s->%s starts at %v, off %s's outline", dir, e.From, e.To, p.StartPoint, e.From)
			}
			if !onOutline(shapes[e.To], p.EndPoint, 1) {
				t.Errorf("%s: %s->%s ends at %v, off %s's outline", dir, e.From, e.To, p.EndPoint, e.To)
			}
		}
	}

	// A state diagram's start and end are circles and a choice a diamond.
	st := parse("stateDiagram-v2\n" +
		"state check <<choice>>\n" +
		"[*] --> Idle\n" +
		"Idle --> check\n" +
		"check --> Busy: work\n" +
		"check --> [*]: none\n" +
		"Busy --> Idle\n").State
	s := LayoutState(&st, testOpts())
	shapes := map[int]Shape{}
	for _, sh := range s.Shapes {
		if sh.NodeID == "" {
			continue
		}
		if i := st.IndexOfState(sh.NodeID); i >= 0 {
			if _, ok := shapes[i]; !ok {
				shapes[i] = sh // the outer circle of an end state comes first
			}
		}
	}
	for _, p := range s.Paths {
		if p.EdgeIndex < 0 {
			continue
		}
		tr := st.Transitions[p.EdgeIndex]
		from, to := shapes[st.IndexOfState(tr.From)], shapes[st.IndexOfState(tr.To)]
		if from.Kind != KindRoundRect && !onOutline(from, p.StartPoint, 1) {
			t.Errorf("state: %s->%s starts at %v, off the outline", tr.From, tr.To, p.StartPoint)
		}
		if to.Kind != KindRoundRect && !onOutline(to, p.EndPoint, 1) {
			t.Errorf("state: %s->%s ends at %v, off the outline", tr.From, tr.To, p.EndPoint)
		}
	}
}

// Every edge label sits in open space, in one diagram of each family.
func TestChecklistDiagramsKeepLabelsOffBoxes(t *testing.T) {
	cases := []struct{ name, src string }{
		{"flowchart", "flowchart LR\n" +
			"    A([Start]) --> B{Vault set?}\n" +
			"    B -- yes --> C[Open collection]\n" +
			"    B -- no --> D[(Seed Welcome)]\n" +
			"    D --> C\n" +
			"    C --> E[/Render note/]\n"},
		{"sequence", "sequenceDiagram\n" +
			"    autonumber\n" +
			"    participant U as User\n" +
			"    participant E as Editor\n" +
			"    participant S as Serializer\n" +
			"    U->>E: type a heading\n" +
			"    activate E\n" +
			"    E->>S: block changed\n" +
			"    S-->>E: markdown\n" +
			"    deactivate E\n" +
			"    Note over S: debounced save\n"},
		{"class", "classDiagram\n" +
			"    class Block {\n" +
			"        +BlockType type\n" +
			"        +QString content\n" +
			"        +render() void\n" +
			"    }\n" +
			"    class CodeBlock {\n" +
			"        +QString language\n" +
			"    }\n" +
			"    Block <|-- CodeBlock\n" +
			"    Block \"1\" o-- \"0..*\" Attribute\n"},
		{"state", "stateDiagram-v2\n" +
			"    [*] --> Idle\n" +
			"    Idle --> Editing: keypress\n" +
			"    Editing --> Saving: debounce\n" +
			"    Saving --> Idle: written\n" +
			"    Saving --> Conflict: file changed\n" +
			"    Conflict --> Idle: resolved\n" +
			"    Conflict --> [*]: discarded\n"},
		{"er", "erDiagram\n" +
			"    COLLECTION ||--o{ NOTE : contains\n" +
			"    NOTE ||--o{ BLOCK : \"is made of\"\n" +
			"    NOTE }o--o{ NOTE : links-to\n" +
			"    NOTE {\n" +
			"        string title PK\n" +
			"        date created\n" +
			"        string tags \"comma separated\"\n" +
			"    }\n"},
	}
	for _, c := range cases {
		s := layoutAny(c.src)
		if len(s.Shapes) == 0 {
			t.Errorf("%s: no shapes", c.name)
			continue
		}

		// The ground an arrowhead, diamond or crow's foot covers: from the
		// end it sits on, back along the line it came in on, widened a
		// little across the line, since every marker has some width.
		var markers []Rect
		addMarker := func(kind Marker, tip, outward Point) {
			reach := MarkerLength(kind)
			l := outward.Len()
			if reach <= 0 || l < 0.001 {
				return
			}
			end := tip.Add(outward.Neg().Div(l).Mul(reach))
			r := Rect{tip.X, tip.Y, end.X - tip.X, end.Y - tip.Y}.Normalized()
			markers = append(markers, r.Adjusted(-2, -2, 2, 2))
		}
		for _, p := range s.Paths {
			addMarker(p.StartMarker, p.StartPoint, p.StartDir)
			addMarker(p.EndMarker, p.EndPoint, p.EndDir)
		}

		var seen []Rect
		for _, tx := range s.Texts {
			if tx.Role != RoleEdgeLabel || tx.Text == "" {
				continue
			}
			for _, sh := range s.Shapes {
				// Two pixels of contact with a border is contact rather
				// than an overlap.
				if tx.Rect.Intersects(sh.Rect.Adjusted(2, 2, -2, -2)) {
					t.Errorf("%s: label %q over node %q", c.name, tx.Text, sh.NodeID)
				}
			}
			// A text rectangle has the font's leading above and below the
			// glyphs, so a label set just clear of a line brushes the
			// marker's box without a reader seeing them touch. The ink is
			// what is judged.
			ink := tx.Rect.Adjusted(2, 3, -2, -3)
			for _, m := range markers {
				if ink.Intersects(m) {
					t.Errorf("%s: label %q over a line end", c.name, tx.Text)
				}
			}
			for _, other := range seen {
				if tx.Rect.Intersects(other) {
					t.Errorf("%s: label %q over another label", c.name, tx.Text)
				}
			}
			seen = append(seen, tx.Rect)
		}
	}
}

// ---- mathematics in labels ----

// Only a whole `$$…$$` label is an expression. Everything else stays text,
// which keeps every diagram written before math labels drawn as it was.
func TestMathLabelRecognizesWholeLabelsOnly(t *testing.T) {
	for in, want := range map[string]string{
		"$$x^2$$":             "x^2",
		"$$x^2$$<br>":         "x^2", // line-break markup is normalized first
		`  $$\frac{a}{b}$$  `: `\frac{a}{b}`,
	} {
		if got := MathLabel(in); got != want {
			t.Errorf("MathLabel(%q) = %q, want %q", in, got, want)
		}
	}
	for _, in := range []string{
		// A single dollar is text: currency and shell variables in existing
		// diagrams must not start typesetting.
		"costs $5 and $6",
		"$PATH",
		// Mixed labels stay text.
		"Step $$x^2$$ done",
		// Two expressions are not one label's worth of mathematics.
		"$$a$$ $$b$$",
		"$$$$",
		"plain",
	} {
		if got := MathLabel(in); got != "" {
			t.Errorf("MathLabel(%q) = %q, want none", in, got)
		}
	}
}

// An expression that does not typeset falls back to its source: no size, so
// layout measures the label's text and the editor draws it. Here fakeMath
// rejects the expression as MicroTeX would.
func TestUnparseableMathFallsBackToItsSource(t *testing.T) {
	o := testOpts()
	if _, ok := o.mathSize(MathLabel("$$x^2$$")); !ok {
		t.Error("x^2 does not typeset")
	}
	// An unmatched brace and a bare alignment ampersand are the two shapes
	// MicroTeX rejects outright.
	for _, tex := range []string{"}", "a & b", ""} {
		if _, ok := o.mathSize(tex); ok {
			t.Errorf("%q typesets", tex)
		}
	}

	// A node whose expression does not typeset is laid out and drawn from
	// its source, so it has no TeX in the scene.
	s := LayoutFlowchart(parseFlow("flowchart LR\nA[\"$$}$$\"]"), testOpts())
	if len(s.Texts) == 0 {
		t.Fatal("no texts")
	}
	if s.Texts[0].Tex != "" {
		t.Errorf("tex = %q, want none", s.Texts[0].Tex)
	}
	if s.Texts[0].Text != "$$}$$" {
		t.Errorf("text = %q", s.Texts[0].Text)
	}
}

func TestFlowchartTypesetsMathNodeAndEdgeLabels(t *testing.T) {
	s := LayoutFlowchart(parseFlow("flowchart LR\n"+
		"A[\"$$\\frac{a}{b}$$\"] -->|\"$$x^2$$\"| B[plain]\n"), testOpts())
	var node, edge, plain *Text
	for i := range s.Texts {
		tx := &s.Texts[i]
		switch {
		case tx.Role == RoleEdgeLabel:
			edge = tx
		case tx.Text == "plain":
			plain = tx
		case strings.Contains(tx.Text, "frac"):
			node = tx
		}
	}
	if node == nil || edge == nil || plain == nil {
		t.Fatalf("node, edge, plain = %v, %v, %v", node, edge, plain)
	}
	// The expression goes to the editor, and the source stays beside it for
	// the fallback and for screen readers.
	if node.Tex != `\frac{a}{b}` {
		t.Errorf("node tex = %q", node.Tex)
	}
	if node.Text != `$$\frac{a}{b}$$` {
		t.Errorf("node text = %q", node.Text)
	}
	if edge.Tex != "x^2" {
		t.Errorf("edge tex = %q", edge.Tex)
	}
	if plain.Tex != "" {
		t.Errorf("plain tex = %q", plain.Tex)
	}
	// The node box was sized from the formula: a fraction is taller than a
	// line of text.
	if node.Rect.H <= plain.Rect.H {
		t.Errorf("a fraction's node (%g high) is not taller than a word's (%g)", node.Rect.H, plain.Rect.H)
	}
}

func TestSequenceTypesetsMessageParticipantAndNote(t *testing.T) {
	r := parse("sequenceDiagram\n" +
		"participant A as \"$$\\alpha$$\"\n" +
		"participant B\n" +
		"A->>B: $$\\int_0^1 f$$\n" +
		"Note right of B: $$e^{i\\pi}+1=0$$\n")
	s := LayoutSequence(&r.Sequence, testOpts())
	var found []string
	for _, tx := range s.Texts {
		if tx.Tex != "" {
			found = append(found, tx.Tex)
		}
	}
	// The participant's label is at the top and the bottom of its lifeline,
	// so its expression is there twice.
	if !slices.Contains(found, `\alpha`) {
		t.Errorf("a participant name is not typeset: %q", found)
	}
	if !slices.Contains(found, `\int_0^1 f`) {
		t.Errorf("a message label is not typeset: %q", found)
	}
	if !slices.Contains(found, `e^{i\pi}+1=0`) {
		t.Errorf("a note is not typeset: %q", found)
	}

	// The diagram's title is not one of the kinds Mermaid typesets, so it
	// stays text even when it looks like an expression.
	titled := parse("sequenceDiagram\ntitle $$x^2$$\nA->>B: hi\n")
	for _, tx := range LayoutSequence(&titled.Sequence, testOpts()).Texts {
		if tx.Text == "$$x^2$$" && tx.Tex != "" {
			t.Error("a title is typeset")
		}
	}
}
