package diagram

// The layered core every family but the sequence diagram is placed with, and
// the helpers the family layouts share. The flowchart's own layout is in
// flowchart.go.
//
// Layout is deterministic: node index and edge order break every tie, so an
// edit never reorders unrelated nodes, and it does not depend on the width
// the diagram is shown at, because the editor scales the finished scene.

import (
	"math"
	"slices"
	"unicode/utf8"

	"github.com/kvit-s/kvit-notes/mermaid"
)

// LayeredEdge is an edge given to the layered core.
type LayeredEdge struct {
	U, V   int // indexes into the sizes
	MinLen int // ranks the edge spans at least; below 1 counts as 1
	// LabelMain is the room along the flow axis the edge's label needs. The
	// gap between two ranks grows to fit the widest label crossing it, so a
	// label is never squeezed between two boxes closer together than it is
	// long. Zero for an edge without a label.
	LabelMain float64
}

// LayeredLayout is one placement by the layered core.
type LayeredLayout struct {
	// Centers holds one centre per node, in input order.
	Centers []Point
	// EdgeBends holds, per input edge in input order, the points an edge
	// spanning more than one rank passes through: two per rank between its
	// ends, from U towards V, and none for an edge between neighbouring
	// ranks. In each such rank the edge has a placeholder node of no
	// thickness, which takes part in ordering and takes its own slot in the
	// rank, and the two points are where the line enters that slot and where
	// it leaves it, on the near and far sides of the rank along the flow. A
	// line through them runs beside the rank's boxes for the rank's whole
	// depth, so it passes between them rather than over them, and its label
	// has somewhere clear to sit.
	EdgeBends [][]Point
}

// laneWidth is the room across the flow a placeholder takes in a rank an
// edge only passes through: enough for the line and its stroke to clear the
// boxes on either side without opening a gap that reads as an empty column.
const laneWidth = 10.0

// labelGapPad is the slack around a label that sets how far apart two ranks
// must be for it to fit between them.
const labelGapPad = 16.0

// horizontal reports whether ranks run across the page.
func horizontal(d mermaid.Direction) bool { return d == mermaid.LR || d == mermaid.RL }

// PlaceLayered places boxes of the given sizes in ranks along direction:
// it breaks cycles by dropping the edges a depth-first search finds going
// back, ranks by longest path, reserves a placeholder in every rank an edge
// passes over, orders each rank to cross as few edges as it can (sweeps by
// the mean place of each node's neighbours, then swaps of neighbours), and
// centres each rank against the widest. rankGap is the room
// between ranks and nodeGap between neighbours in a rank.
func PlaceLayered(sizesIn []Size, edges []LayeredEdge, direction mermaid.Direction, rankGap, nodeGap float64) LayeredLayout {
	n := len(sizesIn)
	out := LayeredLayout{
		Centers:   make([]Point, n),
		EdgeBends: make([][]Point, len(edges)),
	}
	if n == 0 {
		return out
	}
	size := slices.Clone(sizesIn)
	usable := func(e LayeredEdge) bool {
		return e.U >= 0 && e.V >= 0 && e.U < n && e.V < n && e.U != e.V
	}

	// ---- adjacency, cycle breaking, ranking ----
	type arc struct{ to, minLen int }
	adj := make([][]arc, n)
	for _, e := range edges {
		if usable(e) {
			adj[e.U] = append(adj[e.U], arc{e.V, max(1, e.MinLen)})
		}
	}

	// A depth-first search calls an edge to a node still on the stack a back
	// edge, which closes a cycle; those are left out of ranking so that the
	// longest-path ranking ends.
	color := make([]int, n) // 0 unvisited, 1 on the stack, 2 done
	backEdges := map[[2]int]bool{}
	iterPos := make([]int, n)
	var stack []int
	for s := range n {
		if color[s] != 0 {
			continue
		}
		stack = append(stack, s)
		color[s] = 1
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			if iterPos[u] < len(adj[u]) {
				v := adj[u][iterPos[u]].to
				iterPos[u]++
				if color[v] == 1 {
					backEdges[[2]int{u, v}] = true
				} else if color[v] == 0 {
					color[v] = 1
					stack = append(stack, v)
				}
			} else {
				color[u] = 2
				stack = stack[:len(stack)-1]
			}
		}
	}

	// Longest-path ranking over what is left, in Kahn's order.
	rank := make([]int, n)
	indeg := make([]int, n)
	fadj := make([][]arc, n)
	for u := range n {
		for _, a := range adj[u] {
			if !backEdges[[2]int{u, a.to}] {
				fadj[u] = append(fadj[u], a)
				indeg[a.to]++
			}
		}
	}
	var queue []int
	for i := range n {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}
	for qh := 0; qh < len(queue); qh++ {
		u := queue[qh]
		for _, a := range fadj[u] {
			rank[a.to] = max(rank[a.to], rank[u]+a.minLen)
			indeg[a.to]--
			if indeg[a.to] == 0 {
				queue = append(queue, a.to)
			}
		}
	}
	maxRank := slices.Max(rank)

	// ---- placeholders for edges that span more than one rank ----
	// Such an edge crosses every rank between its ends. A slot of its own in
	// each of them keeps it, and its label, out of the boxes standing there:
	// the placeholders order alongside real nodes and take room across the
	// flow, so the ranks open up to let the edge past. They also let a long
	// edge take part in crossing reduction, which it cannot do while it is
	// invisible to the ranks it passes over.
	edgeSlots := make([][]int, len(edges))
	for ei, e := range edges {
		if !usable(e) {
			continue
		}
		ru, rv := rank[e.U], rank[e.V]
		if abs(ru-rv) < 2 {
			continue
		}
		step := 1
		if ru > rv {
			step = -1
		}
		for r := ru + step; r != rv; r += step {
			edgeSlots[ei] = append(edgeSlots[ei], len(size))
			size = append(size, Size{laneWidth, laneWidth})
			rank = append(rank, r)
		}
	}
	m := len(size)
	center := make([]Point, m)

	// ---- order within ranks (crossing reduction) ----
	layers := make([][]int, maxRank+1)
	for i := range m {
		layers[rank[i]] = append(layers[rank[i]], i)
	}
	// Each node's neighbours in the rank above it and in the rank below. A
	// split edge joins its ends through its placeholders rather than end to
	// end, so each rank it crosses sees it.
	above := make([][]int, m)
	below := make([][]int, m)
	link := func(a, b int) {
		switch rank[b] - rank[a] {
		case 1:
			below[a] = append(below[a], b)
			above[b] = append(above[b], a)
		case -1:
			above[a] = append(above[a], b)
			below[b] = append(below[b], a)
		}
	}
	for ei, e := range edges {
		if !usable(e) {
			continue
		}
		lane := edgeSlots[ei]
		if len(lane) == 0 {
			link(e.U, e.V)
			continue
		}
		link(e.U, lane[0])
		for k := 0; k+1 < len(lane); k++ {
			link(lane[k], lane[k+1])
		}
		link(lane[len(lane)-1], e.V)
	}
	pos := make([]int, m)
	refresh := func(l int) {
		for k, node := range layers[l] {
			pos[node] = k
		}
	}
	for l := range layers {
		refresh(l)
	}

	// crossings counts the pairs of edges that cross between each rank and
	// the next: listed by where they leave the upper rank, two edges cross
	// when they reach the lower rank in the other order.
	crossings := func() int {
		total := 0
		var ends [][2]int
		var lower []int
		for l := 0; l < maxRank; l++ {
			ends = ends[:0]
			for _, u := range layers[l] {
				for _, v := range below[u] {
					ends = append(ends, [2]int{pos[u], pos[v]})
				}
			}
			slices.SortFunc(ends, func(a, b [2]int) int {
				if a[0] != b[0] {
					return a[0] - b[0]
				}
				return a[1] - b[1]
			})
			lower = lower[:0]
			for _, e := range ends {
				lower = append(lower, e[1])
			}
			total += inversions(lower)
		}
		return total
	}

	// sortBy orders rank l by the mean place of each node's neighbours in
	// ref, the rank above or the one below. A node with no neighbour there
	// keeps its slot, and a tie keeps the order the rank already has.
	key := make([]float64, m)
	sortBy := func(l int, ref [][]int) {
		layer := layers[l]
		var movable []int
		for _, node := range layer {
			if nb := ref[node]; len(nb) > 0 {
				var sum float64
				for _, o := range nb {
					sum += float64(pos[o])
				}
				key[node] = sum / float64(len(nb))
				movable = append(movable, node)
			}
		}
		slices.SortStableFunc(movable, func(a, b int) int {
			if !fuzzyCompare(key[a], key[b]) {
				if key[a] < key[b] {
					return -1
				}
				return 1
			}
			return pos[a] - pos[b]
		})
		j := 0
		for k, node := range layer {
			if len(ref[node]) > 0 {
				layer[k] = movable[j]
				j++
			}
		}
		refresh(l)
	}

	// transpose swaps two neighbours in a rank wherever the swap leaves
	// fewer crossings among their own edges, above and below, until no swap
	// helps or eight rounds have passed.
	pairCrossings := func(v, w int) int {
		c := 0
		for _, nb := range [2][][]int{above, below} {
			for _, a := range nb[v] {
				for _, b := range nb[w] {
					if pos[a] > pos[b] {
						c++
					}
				}
			}
		}
		return c
	}
	transpose := func() {
		for range 8 {
			swapped := false
			for _, layer := range layers {
				for k := 0; k+1 < len(layer); k++ {
					v, w := layer[k], layer[k+1]
					if pairCrossings(v, w) > pairCrossings(w, v) {
						layer[k], layer[k+1] = w, v
						pos[v], pos[w] = k+1, k
						swapped = true
					}
				}
			}
			if !swapped {
				return
			}
		}
	}

	// Sweep down the ranks and back up in turn, each rank following the one
	// just placed, swap neighbours after each sweep, and keep the order with
	// the fewest crossings. It stops at none, or after four sweeps that do
	// not improve on the best.
	clone := func(ls [][]int) [][]int {
		c := make([][]int, len(ls))
		for l := range ls {
			c[l] = slices.Clone(ls[l])
		}
		return c
	}
	best, bestCount := clone(layers), crossings()
	for pass, stale := 0, 0; pass < 24 && bestCount > 0 && stale < 4; pass++ {
		if pass%2 == 0 {
			for l := 1; l <= maxRank; l++ {
				sortBy(l, above)
			}
		} else {
			for l := maxRank - 1; l >= 0; l-- {
				sortBy(l, below)
			}
		}
		transpose()
		if c := crossings(); c < bestCount {
			best, bestCount, stale = clone(layers), c, 0
		} else {
			stale++
		}
	}
	layers = best

	// ---- coordinate assignment ----
	across := horizontal(direction)
	mainSize := func(i int) float64 {
		if across {
			return size[i].W
		}
		return size[i].H
	}
	crossSize := func(i int) float64 {
		if across {
			return size[i].H
		}
		return size[i].W
	}

	// Where each rank sits along the flow. Each gap opens wide enough for
	// the labels of the edges crossing it.
	gapAfter := make([]float64, maxRank+1)
	for l := range gapAfter {
		gapAfter[l] = rankGap
	}
	for _, e := range edges {
		if !usable(e) || e.LabelMain <= 0 {
			continue
		}
		lo, hi := min(rank[e.U], rank[e.V]), max(rank[e.U], rank[e.V])
		for l := lo; l < hi; l++ {
			gapAfter[l] = max(gapAfter[l], e.LabelMain+labelGapPad)
		}
	}
	layerMainStart := make([]float64, maxRank+1)
	layerMainExtent := make([]float64, maxRank+1)
	var mainCursor float64
	for l := 0; l <= maxRank; l++ {
		var extent float64
		for _, i := range layers[l] {
			extent = max(extent, mainSize(i))
		}
		layerMainStart[l] = mainCursor
		layerMainExtent[l] = extent
		mainCursor += extent + gapAfter[l]
	}
	var totalMain float64
	if mainCursor > 0 {
		totalMain = mainCursor - gapAfter[maxRank]
	}

	// Across the flow, each rank is centred against the widest.
	layerCrossTotal := make([]float64, maxRank+1)
	var maxCross float64
	for l := 0; l <= maxRank; l++ {
		var c float64
		for k, i := range layers[l] {
			c += crossSize(i)
			if k+1 < len(layers[l]) {
				c += nodeGap
			}
		}
		layerCrossTotal[l] = c
		maxCross = max(maxCross, c)
	}
	// place is the point at a place across the flow and along it.
	place := func(cross, main float64) Point {
		switch direction {
		case mermaid.BT:
			return Point{cross, totalMain - main}
		case mermaid.LR:
			return Point{main, cross}
		case mermaid.RL:
			return Point{totalMain - main, cross}
		}
		return Point{cross, main}
	}
	crossCenter := make([]float64, m)
	for l := 0; l <= maxRank; l++ {
		cross := (maxCross - layerCrossTotal[l]) / 2
		for _, i := range layers[l] {
			crossCenter[i] = cross + crossSize(i)/2
			center[i] = place(crossCenter[i], layerMainStart[l]+layerMainExtent[l]/2)
			cross += crossSize(i) + nodeGap
		}
	}

	copy(out.Centers, center[:n])
	for ei, e := range edges {
		forward := len(edgeSlots[ei]) > 0 && rank[e.U] < rank[e.V]
		for _, slot := range edgeSlots[ei] {
			l := rank[slot]
			near, far := layerMainStart[l], layerMainStart[l]+layerMainExtent[l]
			if !forward {
				near, far = far, near
			}
			out.EdgeBends[ei] = append(out.EdgeBends[ei],
				place(crossCenter[slot], near), place(crossCenter[slot], far))
		}
	}
	return out
}

// LayeredCenters is PlaceLayered's centres alone, for a caller that routes
// its own edges.
func LayeredCenters(sizes []Size, edges []LayeredEdge, direction mermaid.Direction, rankGap, nodeGap float64) []Point {
	return PlaceLayered(sizes, edges, direction, rankGap, nodeGap).Centers
}

// inversions counts the pairs i < j with s[i] > s[j], sorting s on the way.
func inversions(s []int) int {
	if len(s) < 2 {
		return 0
	}
	left, right := slices.Clone(s[:len(s)/2]), slices.Clone(s[len(s)/2:])
	n := inversions(left) + inversions(right)
	i, j := 0, 0
	for k := range s {
		if j >= len(right) || (i < len(left) && left[i] <= right[j]) {
			s[k] = left[i]
			i++
		} else {
			s[k] = right[j]
			j++
			n += len(left) - i
		}
	}
	return n
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// PlaceEdgeLabel is where an edge label of the given size goes: on path, in
// open space. The middle of the path is preferred, because that is where a
// reader looks. When something is there already, the label slides along the
// path, and then steps sideways off it, until it clears every rectangle in
// obstacles; pass the node boxes and the labels placed so far, so labels do
// not stack either. When nothing clears, in a diagram with no room anywhere,
// the middle of the path is returned.
func PlaceEdgeLabel(path Outline, size Size, obstacles []Rect) Rect {
	clear := func(r Rect) bool {
		for _, o := range obstacles {
			if r.Intersects(o) {
				return false
			}
		}
		return true
	}
	if path.Empty() {
		return rectAround(Point{}, size)
	}
	preferred := rectAround(path.PointAtPercent(0.5), size)
	if clear(preferred) {
		return preferred
	}

	// Slide along the path, either side of the middle in turn, keeping clear
	// of the ends so the label never sits under an arrowhead.
	for step := 1; step <= 8; step++ {
		d := float64(step) * 0.05
		for _, t := range []float64{0.5 - d, 0.5 + d} {
			if t < 0.12 || t > 0.88 {
				continue
			}
			if r := rectAround(path.PointAtPercent(t), size); clear(r) {
				return r
			}
		}
	}

	// Still nothing: step sideways off the line, which keeps the label
	// beside its own edge rather than on a box.
	mid := path.PointAtPercent(0.5)
	angle := path.AngleAtPercent(0.5) * math.Pi / 180
	perp := Point{-math.Sin(angle), -math.Cos(angle)}
	for step := 1; step <= 4; step++ {
		d := float64(step) * (size.H + 4)
		for _, s := range []float64{1, -1} {
			if r := rectAround(mid.Add(perp.Mul(d*s)), size); clear(r) {
				return r
			}
		}
	}
	return preferred
}

// PlaceEndLabel is where a label belonging to one end of an edge goes, such
// as a UML cardinality, which means nothing unless the reader can tell which
// end it is on. tip is that end and dir points from it along the edge. The
// label sits beside the line past the markerLength the end's marker covers,
// so it is on neither the marker nor the line, and moves further out until
// it clears obstacles. When nothing clears, the first place tried is
// returned.
func PlaceEndLabel(tip, dir Point, markerLength float64, size Size, obstacles []Rect) Rect {
	d := Point{1, 0}
	if l := dir.Len(); l > 0.001 {
		d = dir.Div(l)
	}
	perp := Point{-d.Y, d.X}
	// The label's reach along and across the line, so the clearances hold
	// whichever way the edge runs.
	halfAlong := (math.Abs(d.X)*size.W + math.Abs(d.Y)*size.H) / 2
	halfAcross := (math.Abs(perp.X)*size.W + math.Abs(perp.Y)*size.H) / 2
	const pad = 3.0
	across := halfAcross + pad
	clear := func(r Rect) bool {
		for _, o := range obstacles {
			if r.Intersects(o) {
				return false
			}
		}
		return true
	}
	along0 := markerLength + halfAlong + pad
	var first Rect
	haveFirst := false
	for step := 0; step <= 6; step++ {
		along := along0 + float64(step)*7
		for _, side := range []float64{1, -1} {
			r := rectAround(tip.Add(d.Mul(along)).Add(perp.Mul(across*side)), size)
			if !haveFirst {
				first, haveFirst = r, true
			}
			if clear(r) {
				return r
			}
		}
	}
	return first
}

// FinalizeSceneBounds moves everything in the scene so that it starts at
// (margin, margin), and sets Bounds to it plus the margin on every side.
func FinalizeSceneBounds(scene *Scene, margin float64) {
	var bounds Rect
	grow := func(r Rect) {
		if bounds.IsNull() {
			bounds = r
		} else {
			bounds = bounds.United(r)
		}
	}
	for _, g := range scene.Groups {
		grow(g.Rect)
	}
	for _, s := range scene.Shapes {
		grow(s.Rect)
	}
	for _, t := range scene.Texts {
		grow(t.Rect)
	}
	for _, p := range scene.Paths {
		grow(p.Outline.Bounds())
	}

	shift := Point{margin - bounds.X, margin - bounds.Y}
	for i := range scene.Groups {
		scene.Groups[i].Rect = scene.Groups[i].Rect.Translated(shift)
	}
	for i := range scene.Shapes {
		scene.Shapes[i].Rect = scene.Shapes[i].Rect.Translated(shift)
	}
	for i := range scene.Texts {
		scene.Texts[i].Rect = scene.Texts[i].Rect.Translated(shift)
	}
	for i := range scene.Paths {
		p := &scene.Paths[i]
		p.Outline = p.Outline.Translated(shift)
		p.StartPoint = p.StartPoint.Add(shift)
		p.EndPoint = p.EndPoint.Add(shift)
	}
	scene.Bounds = Rect{0, 0, bounds.W + 2*margin, bounds.H + 2*margin}
}

// borderPoint is where the line from the centre of r towards toward leaves
// r's rectangle, which is near enough the outline for every shape.
func borderPoint(r Rect, toward Point) Point {
	c := r.Center()
	d := toward.Sub(c)
	if fuzzyIsNull(d.X) && fuzzyIsNull(d.Y) {
		return c
	}
	tx, ty := 1e9, 1e9
	if !fuzzyIsNull(d.X) {
		tx = r.W / 2 / math.Abs(d.X)
	}
	if !fuzzyIsNull(d.Y) {
		ty = r.H / 2 / math.Abs(d.Y)
	}
	return c.Add(d.Mul(min(tx, ty)))
}

// exitPoint is where a ray from inside shape s, starting at from and
// running along dir, leaves the shape as it is drawn (ShapeOutline): the
// furthest place along the ray where it crosses the outline, so a line
// starting there meets a diamond's slanted side, a circle's curve or a
// hexagon's point rather than the rectangle around it. ok is false when the
// ray meets no outline, as for a shape drawn without one.
func exitPoint(s Shape, from, dir Point) (Point, bool) {
	l := dir.Len()
	if l < 1e-9 {
		return from, false
	}
	d := dir.Div(l)
	best, found := 0.0, false
	for _, poly := range ShapeOutline(s).Flatten(0.25) {
		for i := range poly {
			a, b := poly[i], poly[(i+1)%len(poly)]
			// from + t*d = a + u*(b-a), solved for t >= 0 and u in [0, 1].
			e := b.Sub(a)
			den := d.X*e.Y - d.Y*e.X
			if math.Abs(den) < 1e-12 {
				continue
			}
			w := a.Sub(from)
			t := (w.X*e.Y - w.Y*e.X) / den
			u := (w.X*d.Y - w.Y*d.X) / den
			if t >= 0 && u >= -1e-9 && u <= 1+1e-9 && (!found || t > best) {
				best, found = t, true
			}
		}
	}
	return from.Add(d.Mul(best)), found
}

// shapeBorder is where the line from the centre of s towards toward leaves
// the shape as it is drawn, and borderPoint's place on its rectangle when
// the line meets no outline.
func shapeBorder(s Shape, toward Point) Point {
	c := s.Rect.Center()
	if p, ok := exitPoint(s, c, toward.Sub(c)); ok {
		return p
	}
	return borderPoint(s.Rect, toward)
}

// sidePoint is where a line leaving s along dir, from the point of its
// rectangle's side at at, meets the shape as it is drawn: at moved back
// inside to the centre line and out again to the outline. It keeps at when
// the shape has no outline there.
func sidePoint(s Shape, at, dir Point) Point {
	c := s.Rect.Center()
	from := at
	if math.Abs(dir.X) > math.Abs(dir.Y) {
		from.X = c.X
	} else {
		from.Y = c.Y
	}
	if p, ok := exitPoint(s, from, dir); ok {
		return p
	}
	return at
}

// laneCorner is the radius of a bend in a route through an edge's lane. The
// line strays no further than this from the lane at a bend, which is less
// than the gap between a lane and the box beside it in every family (30
// pixels in a flowchart, the narrowest).
const laneCorner = 10.0

// laneRoute is the route from a to b through the points of an edge's lane
// (LayeredLayout.EdgeBends): straight lines from point to point, so the line
// keeps to its lane beside the boxes of each rank it crosses, with each bend
// rounded by a quadratic curve within laneCorner of its point.
func laneRoute(a, b Point, way []Point) Outline {
	pts := make([]Point, 0, len(way)+2)
	pts = append(append(append(pts, a), way...), b)
	var o Outline
	o.MoveTo(a)
	for k := 1; k+1 < len(pts); k++ {
		w := pts[k]
		in, out := w.Sub(pts[k-1]), pts[k+1].Sub(w)
		li, lo := in.Len(), out.Len()
		r := min(laneCorner, li/2, lo/2)
		if r < 0.01 {
			o.LineTo(w)
			continue
		}
		o.LineTo(w.Sub(in.Mul(r / li)))
		o.QuadTo(w, w.Add(out.Mul(r/lo)))
	}
	o.LineTo(b)
	return o
}

// selfLoop is the small loop an edge from a node to itself makes off the
// node's right side, bulging out by bulge.
func selfLoop(a, b Point, bulge float64) Outline {
	var o Outline
	o.MoveTo(a)
	o.CubicTo(a.Add(Point{bulge, -bulge * 0.3}), b.Add(Point{bulge, bulge * 0.3}), b)
	return o
}

// straight is the line from a to b.
func straight(a, b Point) Outline {
	var o Outline
	o.MoveTo(a)
	o.LineTo(b)
	return o
}

// estimateMeasurer measures text when LayoutOptions.Measure is not set, with
// an average advance per character and a line height typical of a sans-serif
// font. A caller that shows the diagram always sets Measure.
type estimateMeasurer struct{ size float64 }

func (m estimateMeasurer) Advance(s string) float64 {
	return float64(utf8.RuneCountInString(s)) * m.size * 0.55
}

func (m estimateMeasurer) Height() float64 { return m.size * 1.2 }

// prepared is the options with the defaults filled in: a font size of 14
// and a measurer.
func prepared(opts LayoutOptions) LayoutOptions {
	if opts.FontSize <= 0 {
		opts.FontSize = 14
	}
	if opts.Measure == nil {
		opts.Measure = estimateMeasurer{opts.FontSize}
	}
	return opts
}

// newShape is a Shape with the default node colours, a 1.5-pixel stroke
// and no source span.
func newShape(kind ShapeKind, r Rect) Shape {
	return Shape{
		Kind: kind, Rect: r,
		FillRole: RoleNodeFill, StrokeRole: RoleNodeStroke, StrokeWidth: 1.5,
		Src: mermaid.NoSpan,
	}
}

// newPath is a Path with the default edge colour, a 1.5-pixel solid
// stroke, not selectable and no source span.
func newPath(o Outline) Path {
	return Path{Outline: o, StrokeRole: RoleEdgeStroke, StrokeWidth: 1.5, EdgeIndex: -1, Src: mermaid.NoSpan}
}

// newText is a Text with the default label colour at 14 pixels,
// centred.
func newText(text string, r Rect) Text {
	return Text{Text: text, Rect: r, Role: RoleLabel, FontSize: 14}
}
