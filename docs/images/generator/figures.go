package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
	hex "github.com/gravitton/hexagon"
)

var figures = []figure{
	{"hero", hero},
	{"grids", grids},
	{"world", world},
	{"cover-box", coverBox},
	{"cover-segment", coverSegment},
	{"cover-ray", coverRay},
	{"draw-order", drawOrder},
	{"movement", movement},
	{"range", ranges},
	{"traversal", traversal},
	{"corners", corners},
	{"sight", sight},
	{"paths", paths},
	{"cheap-steps", cheapSteps},
	{"fields", fields},
	{"regions", regions},
	{"square-coordinates", squareCoordinates},
	{"square-arithmetic", squareArithmetic},
	{"square-directions", squareDirections},
	{"square-neighbors", squareNeighbors},
	{"square-traversal", squareTraversal},
	{"square-circles", squareCircles},
	{"square-chunks-cardinal", squareChunksCardinal},
	{"square-chunks-diagonal", squareChunksDiagonal},
	{"square-sectors", squareSectors},
	{"square-sight", squareSight},
	{"square-walk", squareWalk},
	{"square-field", squareField},
	{"square-transform", squareTransform},
	{"hex-layout", hexLayout},
}

var (
	cardinal = rect(grid.MovementCardinal)
	diagonal = rect(grid.MovementDiagonal)
)

type scale struct {
	square  float64
	diamond float64
	flat    float64
	pointy  float64
}

var (
	small  = scale{square: 17, diamond: 25, flat: 19, pointy: 17}
	medium = scale{square: 28, diamond: 41, flat: 32, pointy: 28}
	large  = scale{square: 48, diamond: 68, flat: 54, pointy: 48}
)

type layout struct {
	name  string
	build builder
	width float64
}

func layouts() []layout {
	return []layout{
		{"NewRect", cardinal, large.square},
		{"NewIsometric", isometric(grid.MovementCardinal), large.diamond},
		{"NewHexFlatTop", hexFlatTop, large.flat},
		{"NewHexPointyTop", hexPointyTop, large.pointy},
	}
}

func grids(t theme) []*panel {
	panels := make([]*panel, 0, 4)
	for _, l := range layouts() {
		g := l.build(geom.Sz(4, 3), l.width)
		p := backdrop(t, g, "grid."+l.name)
		for cell := range g.All() {
			p.coordinate(cell.Index(), 9.5)
		}
		p.frame(g.Bounds(), t.muted)
		p.circle(g.Origin(), 3, style{fill: t.ink})
		panels = append(panels, p)
	}

	return panels
}

func world(t theme) []*panel {
	colors := []string{t.accent, t.cool, t.leaf, t.muted}

	panels := make([]*panel, 0, 4)
	for _, l := range layouts() {
		g := l.build(geom.Sz(4, 3), l.width)
		p := newPanel(t, g, "g.IndexAt(point)")
		p.note = l.name
		bounds := g.Bounds()
		for y := bounds.Min.Y + 3; y < bounds.Max.Y; y += 7 {
			for x := bounds.Min.X + 3; x < bounds.Max.X; x += 7 {
				at := geom.Pt(x, y)
				index := g.IndexAt(at)
				if g.Contains(index) {
					p.circle(at, 1.6, style{fill: colors[geom.FloorMod(index.X, 2)+2*geom.FloorMod(index.Y, 2)]})
				}
			}
		}
		for cell := range g.All() {
			p.outline(cell.Index(), t.edge, 1)
		}
		panels = append(panels, p)
	}

	return panels
}

func coverBox(t theme) []*panel {
	box := geom.BoxFromMin(geom.Pt(60.0, 30.0), geom.Sz(54.0, 42.0))

	panels := make([]*panel, 0, 4)
	for _, l := range layouts() {
		g := l.build(geom.Sz(4, 3), l.width)
		p := backdrop(t, g, "g.CoverBox(box)")
		p.note = l.name
		p.region(g.CoverBox(box), t.accentSoft)
		p.polygon(box.Polygon().Points, style{stroke: t.cool, width: 2})
		panels = append(panels, p)
	}

	return panels
}

func coverSegment(t theme) []*panel {
	segment := geom.Seg(geom.Pt(15.0, 15.0), geom.Pt(180.0, 75.0))

	return covered(t, "g.CoverSegment(s)", func(p *panel) []grid.Index {
		return p.grid.CoverSegment(segment)
	}, func(p *panel) {
		mark := style{stroke: t.cool, width: 2}
		p.line(segment.Start, segment.End, mark)
		p.circle(segment.Start, 3.5, style{fill: t.cool})
		p.circle(segment.End, 3.5, style{fill: t.cool})
	})
}

func coverRay(t theme) []*panel {
	ray := geom.Ry(geom.Pt(24.0, 120.0), geom.Vec(1.0, -1.0))

	return covered(t, "g.CoverRay(r)", func(p *panel) []grid.Index {
		return p.grid.CoverRay(ray)
	}, func(p *panel) {
		inside, _ := ray.ClipBox(p.grid.Bounds())
		beyond := inside.End.Add(ray.Vector.Normalize().Multiply(28))
		p.line(ray.Origin, inside.End, style{stroke: t.cool, width: 2})
		p.arrow(inside.End, beyond, style{stroke: t.cool, width: 2, dashed: true})
		p.circle(ray.Origin, 3.5, style{fill: t.cool})
	})
}

func movement(t theme) []*panel {
	center := geom.Pt(3, 3)
	movements := []struct {
		name   string
		metric string
		build  builder
	}{
		{"cardinal", "Manhattan", cardinal},
		{"diagonal", "Chebyshev", diagonal},
	}

	neighbors := make([]*panel, 0, len(movements))
	distances := make([]*panel, 0, len(movements))
	for _, m := range movements {
		g := m.build(geom.Sz(7, 7), medium.square)

		around := backdrop(t, g, "g.Neighbors(c)")
		around.note = m.name
		for i, index := range g.Neighbors(center) {
			around.cell(index, t.accentSoft)
			around.label(index, strconv.Itoa(i), t.ink)
		}
		around.cell(center, t.accent)
		around.label(center, "c", t.onAccent)
		neighbors = append(neighbors, around)

		far := backdrop(t, g, "g.Distance(c, index)")
		far.note = m.name + ", " + m.metric
		for cell := range g.All() {
			index := cell.Index()
			distance := g.Distance(center, index)
			if distance == 1 {
				far.cell(index, t.accentSoft)
			}
			far.label(index, strconv.Itoa(distance), t.ink)
		}
		far.cell(center, t.accent)
		far.label(center, "0", t.onAccent)
		distances = append(distances, far)
	}

	return append(neighbors, distances...)
}

func ranges(t theme) []*panel {
	center := geom.Pt(3, 3)
	kinds := []struct {
		note  string
		build builder
		width float64
	}{
		{"cardinal", cardinal, medium.square},
		{"diagonal", diagonal, medium.square},
		{"flat-top", hexFlatTop, medium.flat},
		{"pointy-top", hexPointyTop, medium.pointy},
	}

	panels := make([]*panel, 0, len(kinds))
	for _, k := range kinds {
		g := k.build(geom.Sz(7, 7), k.width)
		p := backdrop(t, g, "g.Range(c, 2)")
		p.note = k.note
		p.region(g.Range(center, 2), t.accentSoft)
		p.cell(center, t.accent)
		p.label(center, "c", t.onAccent)
		panels = append(panels, p)
	}

	return panels
}

func traversal(t theme) []*panel {
	center := geom.Pt(3, 3)
	g := diagonal(geom.Sz(7, 7), medium.square)

	ring := backdrop(t, g, "g.Ring(c, 2)")
	ring.cells(g.Ring(center, 2), t.accentSoft)
	ring.path(append(g.Ring(center, 2), g.Ring(center, 2)[0]), t.accent)
	for i, index := range g.Ring(center, 2) {
		ring.label(index, strconv.Itoa(i), t.ink)
	}
	ring.cell(center, t.accent)
	ring.label(center, "c", t.onAccent)

	spiral := backdrop(t, g, "g.Spiral(c, 2)")
	spiral.cells(g.Spiral(center, 2), t.accentSoft)
	spiral.path(g.Spiral(center, 2), t.accent)
	for i, index := range g.Spiral(center, 2) {
		spiral.label(index, strconv.Itoa(i), t.ink)
	}

	from, to := geom.Pt(0, 5), geom.Pt(6, 1)
	panels := []*panel{ring, spiral}
	for _, k := range []struct {
		note  string
		build builder
	}{
		{"diagonal", diagonal},
		{"cardinal", cardinal},
	} {
		lined := k.build(geom.Sz(7, 7), medium.square)
		line := backdrop(t, lined, "g.Line(a, b)")
		line.note = k.note
		line.cells(lined.Line(from, to), t.accentSoft)
		line.segment(from, to, t.ink, false)
		line.cell(from, t.accent)
		line.cell(to, t.accent)
		line.label(from, "a", t.onAccent)
		line.label(to, "b", t.onAccent)
		panels = append(panels, line)
	}

	return panels
}

func sight(t theme) []*panel {
	rows := []string{
		".............",
		".............",
		"...#.........",
		"........##...",
		".............",
		"..#..........",
		"......c...#..",
		".........#...",
		"....#........",
		"....#....#...",
		".............",
		"......##.....",
		".............",
	}
	kinds := []struct {
		note  string
		build builder
		width float64
	}{
		{"cardinal", cardinal, small.square},
		{"diagonal", diagonal, small.square},
		{"pointy-top", hexPointyTop, small.pointy},
	}

	panels := make([]*panel, 0, len(kinds))
	for _, k := range kinds {
		g, m := paint(k.build, k.width, rows...)
		center := m.at('c')
		visible := g.FieldOfView(center, 6, opaque)

		p := newPanel(t, g, "g.FieldOfView(c, 6, opaque)")
		p.note = k.note
		for cell := range g.All() {
			index := cell.Index()
			switch {
			case opaque(cell):
				p.cell(index, t.wall)
			case visible.Contains(index):
				p.cell(index, t.accentSoft)
			case g.Distance(center, index) <= 6:
				p.cell(index, t.shade)
			default:
				p.cell(index, t.cell)
			}
		}
		p.cell(center, t.accent)
		panels = append(panels, p)
	}

	return panels
}

func corners(t theme) []*panel {
	cases := []struct {
		name string
		rows []string
	}{
		{"in the way", []string{".......", ".a.....", "..#....", ".......", "....b..", ".......", "......."}},
		{"a pillar", []string{".......", ".a#....", ".......", ".......", "....b..", ".......", "......."}},
		{"a diagonal wall", []string{".......", ".a#....", ".#.....", ".......", "....b..", ".......", "......."}},
	}

	panels := make([]*panel, 0, len(cases))
	for _, c := range cases {
		g, m := paint(cardinal, medium.square, c.rows...)
		a, b := m.at('a'), m.at('b')
		seen := g.HasLineOfSight(a, b, opaque)

		p := backdrop(t, g, c.name+": "+verdict(seen))
		if seen {
			p.segment(a, b, t.accent, false)
		} else {
			p.segment(a, b, t.muted, true)
		}
		p.cell(a, t.accent)
		p.cell(b, t.accentSoft)
		p.label(a, "a", t.onAccent)
		p.label(b, "b", t.ink)
		panels = append(panels, p)
	}

	return panels
}

func paths(t theme) []*panel {
	g, m := paint(cardinal, medium.square,
		"...............",
		"........~~~....",
		"....#...~~~....",
		"....#...~~~....",
		".a..#...~~~..b.",
		"....#...~~~....",
		"....#...~~~....",
		"........~~~....",
		"...............",
	)
	start, goal := m.at('a'), m.at('b')
	searches := []struct {
		name string
		path []grid.Index
	}{
		{"g.PathBreadthFirst(a, b, walkable)", g.PathBreadthFirst(start, goal, walkable)},
		{"g.Path(a, b, walkable, cost)", g.Path(start, goal, walkable, cost)},
	}

	panels := make([]*panel, 0, len(searches))
	for _, s := range searches {
		p := backdrop(t, g, s.name)
		p.note = fmt.Sprintf("%d steps, cost %g", len(s.path)-1, total(g, s.path))
		p.path(s.path, t.accent)
		p.cell(start, t.accent)
		p.cell(goal, t.cool)
		p.label(start, "a", t.onAccent)
		p.label(goal, "b", t.onAccent)
		panels = append(panels, p)
	}

	return panels
}

func cheapSteps(t theme) []*panel {
	g, m := paint(cardinal, medium.square,
		"...............",
		".,,,,,,,,,,,,,.",
		".,...........,.",
		".,...........,.",
		".a...........b.",
		"...............",
	)
	start, goal := m.at('a'), m.at('b')
	searches := []struct {
		name string
		path []grid.Index
	}{
		{"g.Path(a, b, walkable, cost)", g.Path(start, goal, walkable, cost)},
		{"g.PathUniformCost(a, b, walkable, cost)", g.PathUniformCost(start, goal, walkable, cost)},
	}

	panels := make([]*panel, 0, len(searches))
	for _, s := range searches {
		p := backdrop(t, g, s.name)
		p.note = fmt.Sprintf("%d steps, cost %.1f", len(s.path)-1, total(g, s.path))
		p.path(s.path, t.accent)
		p.cell(start, t.accent)
		p.cell(goal, t.cool)
		p.label(start, "a", t.onAccent)
		p.label(goal, "b", t.onAccent)
		panels = append(panels, p)
	}

	return panels
}

func fields(t theme) []*panel {
	g, m := paint(cardinal, medium.square,
		"...........",
		"...........",
		"....##.....",
		"......#....",
		"..~~.u.#...",
		"..~~.......",
		"....###....",
		".......p...",
		"...........",
	)
	unit, picked := m.at('u'), m.at('p')
	reach := g.Reachable(unit, 6, walkable, cost)

	reachable := backdrop(t, g, "g.Reachable(u, 6, walkable, cost)")
	reachable.note = "field.CostTo(index) and field.PathTo(p)"
	for index := range reach.All() {
		if *g.Cell(index).Value() == ground {
			reachable.cell(index, t.accentSoft)
		}
	}
	reachable.path(reach.PathTo(picked), t.accent)
	for index := range reach.All() {
		spent, _ := reach.CostTo(index)
		reachable.label(index, strconv.FormatFloat(spent, 'f', -1, 64), t.ink)
	}
	reachable.cell(unit, t.accent)
	reachable.label(unit, "u", t.onAccent)
	reachable.outline(picked, t.accent, 2)

	h, n := paint(cardinal, medium.square,
		"...........",
		"..####.....",
		".....#.....",
		".....#..g..",
		".....#.....",
		"..####.....",
		"...........",
		"...#####...",
		"...........",
	)
	goal := n.at('g')
	toward := h.Field(goal, walkable, nil)

	flow := backdrop(t, h, "g.Field(g, walkable, nil)")
	flow.note = "field.Next(index), one step toward g"
	for index := range toward.All() {
		if next, ok := toward.Next(index); ok {
			flow.pointer(index, next, t.accent)
		}
	}
	flow.cell(goal, t.cool)
	flow.label(goal, "g", t.onAccent)

	return []*panel{reachable, flow}
}

func regions(t theme) []*panel {
	rows := []string{
		"............",
		".ooooooo....",
		".oo.oooo.oo.",
		".ooooooo.oo.",
		".ooooooo....",
		"............",
		"............",
	}
	g, m := paint(cardinal, small.square, rows...)
	region := m.region('o')

	components := backdrop(t, g, "g.Components(r)")
	colors := []string{t.accent, t.cool, t.leaf}
	for i, component := range g.Components(region) {
		components.region(component, colors[i%len(colors)])
	}

	grow := backdrop(t, g, "g.Grow(r, 1)")
	grow.region(g.Grow(region, 1), t.coolSoft)
	grow.region(region, t.accentSoft)

	shrink := backdrop(t, g, "g.Shrink(r, 1)")
	shrink.region(region, t.accentSoft)
	shrink.region(g.Shrink(region, 1), t.accent)

	border := backdrop(t, g, "g.Border(r)")
	border.region(region, t.accentSoft)
	border.region(g.Border(region), t.accent)

	return []*panel{components, grow, shrink, border}
}

func drawOrder(t theme) []*panel {
	panels := make([]*panel, 0, 4)
	for _, l := range layouts() {
		g := l.build(geom.Sz(4, 3), l.width)
		p := backdrop(t, g, "g.DrawOrder(box)")
		p.note = l.name
		order := make([]grid.Index, 0, 12)
		for cell := range g.DrawOrder(geom.Box[float64]{}) {
			order = append(order, cell.Index())
		}
		p.path(order, t.accentSoft)
		for i, index := range order {
			p.label(index, strconv.Itoa(i), t.ink)
		}
		panels = append(panels, p)
	}

	return panels
}

func verdict(seen bool) string {
	if seen {
		return "seen"
	}

	return "hidden"
}

func squareCoordinates(t theme) []*panel {
	s, origin := grid.Sq(2, -1), grid.Sq(0, 0)
	all := origin.Range(3, grid.MovementDiagonal)

	coordinates := view(t, origin, 3, medium.square, "grid.Sq(x, y)")
	coordinates.cell(s.Point(), t.accentSoft)
	for _, index := range all {
		coordinates.coordinate(index, 8)
	}
	coordinates.note = "x and y of every square"

	panels := []*panel{coordinates}
	for _, movement := range grid.Movements() {
		p := view(t, origin, 3, medium.square, "s.Length(Movement"+movement.String()+")")
		p.cell(origin.Point(), t.coolSoft)
		for _, index := range all {
			p.label(index, strconv.Itoa(grid.Square(index).Length(movement)), t.ink)
		}
		p.cell(s.Point(), t.accent)
		p.label(s.Point(), strconv.Itoa(s.Length(movement)), t.onAccent)
		p.note = "steps from the origin"
		panels = append(panels, p)
	}

	return panels
}

func squareArithmetic(t theme) []*panel {
	a, b, origin := grid.Sq(2, -1).Point(), geom.Pt(-1, 2), geom.Pt(0, 0)

	add := view(t, grid.Sq(0, 0), 4, medium.square, "a.Point().Add(b.Vector())")
	sum := a.Add(b.Vector())
	add.cell(origin, t.shade)
	add.cell(a, t.accentSoft)
	add.cell(b, t.coolSoft)
	add.cell(sum, t.leafSoft)
	add.vector(origin, a, t.accent)
	add.vector(a, sum, t.cool)
	add.label(a, "a", t.ink)
	add.label(b, "b", t.ink)
	add.label(sum, "+", t.ink)

	subtract := view(t, grid.Sq(0, 0), 4, medium.square, "a.Point().Subtract(b)")
	difference := origin.Add(a.Subtract(b))
	subtract.cell(origin, t.shade)
	subtract.cell(a, t.accentSoft)
	subtract.cell(b, t.coolSoft)
	subtract.cell(difference, t.leafSoft)
	subtract.vector(b, a, t.leaf)
	subtract.vector(origin, difference, t.leaf)
	subtract.label(a, "a", t.ink)
	subtract.label(b, "b", t.ink)
	subtract.label(difference, "−", t.ink)

	multiply := view(t, grid.Sq(0, 0), 4, medium.square, "a.Point().Multiply(2)")
	multiply.cell(origin, t.shade)
	for _, factor := range []int{2, -1} {
		product := a.Multiply(float64(factor))
		multiply.cell(product, t.leafSoft)
		multiply.vector(origin, product, t.leaf)
		multiply.label(product, "×"+strings.Replace(strconv.Itoa(factor), "-", "−", 1), t.ink)
	}
	multiply.cell(a, t.accentSoft)
	multiply.label(a, "a", t.ink)

	return []*panel{add, subtract, multiply}
}

func squareDirections(t theme) []*panel {
	s := grid.Sq(0, 0)

	panels := make([]*panel, 0, 2)
	for _, movement := range grid.Movements() {
		p := view(t, s, 1, large.square, "m.Directions()")
		p.note = "Movement" + movement.String()
		p.cell(s.Point(), t.accent)
		for i, direction := range movement.Directions() {
			index := s.Neighbor(direction).Point()
			degrees := int(math.Round(direction.Angle() * 180 / math.Pi))
			p.cell(index, directionFill(t, direction))
			p.text(index, -7, font{size: 8}, span{direction.String(), t.ink})
			p.text(index, 7, font{size: 7.5}, span{strconv.Itoa(i) + " · " + strconv.Itoa(degrees) + "°", t.muted})
		}
		panels = append(panels, p)
	}

	return panels
}

func squareNeighbors(t theme) []*panel {
	s, a := grid.Sq(0, 0), geom.Pt(2, -1)

	panels := make([]*panel, 0, 3)
	for _, movement := range grid.Movements() {
		p := view(t, s, 3, medium.square, "s.Neighbors(Movement"+movement.String()+")")
		for i, direction := range movement.Directions() {
			index := s.Neighbor(direction).Point()
			p.cell(index, directionFill(t, direction))
			p.label(index, strconv.Itoa(i), t.ink)
		}
		p.cell(s.Point(), t.accent)
		p.label(s.Point(), "s", t.onAccent)
		panels = append(panels, p)
	}

	toward := view(t, s, 3, medium.square, "s.DirectionTo(a, MovementCardinal)")
	for _, index := range s.Range(3, grid.MovementDiagonal) {
		if direction := s.DirectionTo(index, grid.MovementCardinal); !direction.IsNone() {
			toward.cell(index, directionFill(t, direction))
		}
	}
	toward.outline(a, t.accent, 2)
	toward.label(a, "a", t.ink)
	toward.cell(s.Point(), t.accent)
	toward.label(s.Point(), "s", t.onAccent)
	toward.note = s.DirectionTo(a, grid.MovementCardinal).String() + ", the nearest of the four"

	return append(panels, toward)
}

func squareTraversal(t theme) []*panel {
	s := grid.Sq(0, 0)

	area := view(t, s, 3, medium.square, "s.Range(2, MovementCardinal)")
	area.cells(s.Range(2, grid.MovementCardinal), t.accentSoft)
	area.cell(s.Point(), t.accent)
	area.label(s.Point(), "s", t.onAccent)

	ring := view(t, s, 3, medium.square, "s.Ring(2, MovementDiagonal)")
	around := s.Ring(2, grid.MovementDiagonal)
	ring.cells(around, t.accentSoft)
	ring.path(append(around, around[0]), t.accent)
	for i, index := range around {
		ring.label(index, strconv.Itoa(i), t.ink)
	}
	ring.cell(s.Point(), t.accent)
	ring.label(s.Point(), "s", t.onAccent)

	spiral := view(t, s, 3, medium.square, "s.Spiral(2, MovementCardinal)")
	outward := s.Spiral(2, grid.MovementCardinal)
	spiral.cells(outward, t.accentSoft)
	spiral.path(outward, t.accent)
	for i, index := range outward {
		spiral.label(index, strconv.Itoa(i), t.ink)
	}

	a, b := grid.Sq(-3, 2), geom.Pt(3, -1)
	line := view(t, s, 3, medium.square, "a.LineTo(b, MovementCardinal)")
	line.cells(a.LineTo(b, grid.MovementCardinal), t.accentSoft)
	line.segment(a.Point(), b, t.ink, false)
	line.cell(a.Point(), t.accent)
	line.label(a.Point(), "a", t.onAccent)
	line.cell(b, t.accent)
	line.label(b, "b", t.onAccent)

	return []*panel{area, ring, spiral, line}
}

func squareCircles(t theme) []*panel {
	exact := disc(t, math.Sqrt2, "s.Circle(math.Sqrt2)")
	exact.note = "the diagonal range of one"

	whole := disc(t, 2, "s.Circle(2)")
	whole.note = "the cardinal range of two"

	half := disc(t, 3.5, "s.Circle(3.5)")
	half.note = "between the two ranges of three"

	return []*panel{exact, whole, half}
}

func disc(t theme, radius float64, caption string) *panel {
	s := grid.Sq(0, 0)
	p := view(t, s, 4, medium.square, caption)
	p.cells(s.Circle(radius), t.accentSoft)
	p.cell(s.Point(), t.accent)
	p.label(s.Point(), "s", t.onAccent)
	p.circle(p.center(s.Point()), radius*p.size()*2, style{stroke: t.muted, width: 1.2, dashed: true})

	return p
}

func squareChunksCardinal(t theme) []*panel {
	return chunks(t, grid.MovementCardinal)
}

func squareChunksDiagonal(t theme) []*panel {
	return chunks(t, grid.MovementDiagonal)
}

func squareSectors(t theme) []*panel {
	s, target := grid.Sq(0, 0), geom.Pt(1, -2)
	cones := []struct {
		turns    int
		movement grid.Movement
	}{
		{1, grid.MovementCardinal},
		{1, grid.MovementDiagonal},
		{2, grid.MovementDiagonal},
	}

	panels := make([]*panel, 0, len(cones))
	for _, cone := range cones {
		p := view(t, s, 3, medium.square, "s.Sector(3, Up, "+strconv.Itoa(cone.turns)+", m)")
		p.note = "Movement" + cone.movement.String()
		for i, index := range s.Sector(3, geom.DirectionUp, cone.turns, cone.movement) {
			p.cell(index, t.accentSoft)
			p.label(index, strconv.Itoa(i), t.ink)
		}
		p.cell(s.Point(), t.accent)
		p.label(s.Point(), "s", t.onAccent)
		panels = append(panels, p)
	}
	if s.SectorContains(3, geom.DirectionUp, 1, grid.MovementCardinal, target) {
		panels[0].outline(target, t.accent, 2)
	}

	return panels
}

func squareSight(t theme) []*panel {
	a, b := grid.Sq(0, 0), geom.Pt(3, 3)
	cases := []struct {
		name  string
		walls []grid.Index
	}{
		{"in the way", []grid.Index{geom.Pt(1, 1)}},
		{"a pillar", []grid.Index{geom.Pt(1, 0)}},
		{"a diagonal wall", []grid.Index{geom.Pt(1, 0), geom.Pt(0, 1)}},
	}

	panels := make([]*panel, 0, len(cases))
	for _, c := range cases {
		seen := a.HasLineOfSight(b, among(c.walls))

		p := view(t, grid.Sq(2, 2), 3, medium.square, c.name+": "+verdict(seen))
		p.cells(c.walls, t.wall)
		if seen {
			p.segment(a.Point(), b, t.accent, false)
		} else {
			p.segment(a.Point(), b, t.muted, true)
		}
		p.cell(a.Point(), t.accent)
		p.label(a.Point(), "a", t.onAccent)
		p.cell(b, t.accentSoft)
		p.label(b, "b", t.ink)
		panels = append(panels, p)
	}

	return panels
}

func squareWalk(t theme) []*panel {
	a := grid.Sq(0, 0)
	cases := []struct {
		target   grid.Index
		movement grid.Movement
		walls    []grid.Index
	}{
		{geom.Pt(3, 1), grid.MovementDiagonal, []grid.Index{geom.Pt(2, 0), geom.Pt(1, 1)}},
		{geom.Pt(2, 2), grid.MovementCardinal, []grid.Index{geom.Pt(1, 0)}},
		{geom.Pt(2, 2), grid.MovementCardinal, []grid.Index{geom.Pt(0, 1)}},
	}

	panels := make([]*panel, 0, len(cases))
	for _, c := range cases {
		blocked := among(c.walls)
		line := a.LineTo(c.target, c.movement)
		walked := !slices.ContainsFunc(line[1:len(line)-1], blocked)
		seen := a.HasLineOfSight(c.target, blocked)

		p := view(t, grid.Sq(1, 1), 3, medium.square, "walking LineTo: "+verdict(walked))
		p.note = "HasLineOfSight: " + verdict(seen)
		p.cells(c.walls, t.wall)
		for _, index := range line {
			p.outline(index, t.cool, 1.5)
		}
		if seen {
			p.segment(a.Point(), c.target, t.accent, false)
		} else {
			p.segment(a.Point(), c.target, t.muted, true)
		}
		p.cell(a.Point(), t.accent)
		p.cell(c.target, t.accentSoft)
		p.label(a.Point(), "a", t.onAccent)
		p.label(c.target, "b", t.ink)
		panels = append(panels, p)
	}

	return panels
}

func squareField(t theme) []*panel {
	s := grid.Sq(0, 0)
	walls := among(squareWalls)

	cardinalView := sightOf(t, s, "s.FieldOfView(4, m, walls)", "MovementCardinal", s.Range(4, grid.MovementCardinal), s.FieldOfView(4, grid.MovementCardinal, walls))
	diagonalView := sightOf(t, s, "s.FieldOfView(4, m, walls)", "MovementDiagonal", s.Range(4, grid.MovementDiagonal), s.FieldOfView(4, grid.MovementDiagonal, walls))
	sectorView := sightOf(t, s, "s.FieldOfViewSector(4, Up, 2, m, walls)", "MovementDiagonal", s.Sector(4, geom.DirectionUp, 2, grid.MovementDiagonal), s.FieldOfViewSector(4, geom.DirectionUp, 2, grid.MovementDiagonal, walls))

	return []*panel{cardinalView, diagonalView, sectorView}
}

func sightOf(t theme, s grid.Square, caption, movement string, reach, seen []grid.Index) *panel {
	p := view(t, s, 4, medium.square, caption)
	p.cells(reach, t.shade)
	p.cells(seen, t.accentSoft)
	p.cells(squareWalls, t.wall)
	p.cell(s.Point(), t.accent)
	p.note = movement + ", " + strconv.Itoa(len(seen)) + " of " + strconv.Itoa(len(reach)) + " seen"

	return p
}

func squareTransform(t theme) []*panel {
	a, b, origin := grid.Sq(3, -1), geom.Pt(1, 0), geom.Pt(0, 0)

	turn := view(t, grid.Sq(0, 0), 3, medium.square, "a.Turn(steps)")
	turn.cell(origin, t.cool)
	turn.label(origin, "o", t.onAccent)
	for steps := range 4 {
		turned := a.Turn(steps).Point()
		turn.cell(turned, t.accentSoft)
		turn.label(turned, strconv.Itoa(steps), t.ink)
	}

	around := view(t, grid.Sq(0, 0), 3, medium.square, "a.TurnAround(b, steps)")
	around.cell(b, t.cool)
	around.label(b, "b", t.onAccent)
	for steps := range 4 {
		turned := a.TurnAround(b, steps).Point()
		around.cell(turned, t.accentSoft)
		around.label(turned, strconv.Itoa(steps), t.ink)
	}

	reflect := view(t, grid.Sq(0, 0), 3, medium.square, "a.ReflectX(), a.ReflectY()")
	reflect.cell(origin, t.cool)
	reflect.label(origin, "o", t.onAccent)
	reflect.cell(a.Point(), t.accent)
	reflect.label(a.Point(), "a", t.onAccent)
	reflect.cell(a.ReflectX().Point(), t.accentSoft)
	reflect.label(a.ReflectX().Point(), "x", t.ink)
	reflect.cell(a.ReflectY().Point(), t.accentSoft)
	reflect.label(a.ReflectY().Point(), "y", t.ink)

	return []*panel{turn, around, reflect}
}

func hexLayout(t theme) []*panel {
	views := []struct {
		build  func(cellScale geom.Size[float64], system hex.CoordinateSystem) *grid.HexLayout
		scale  geom.Size[float64]
		system hex.CoordinateSystem
		name   string
	}{
		{grid.NewHexPointyTopLayout, grid.HexPointyTopCellScale(large.pointy), hex.Axial, "NewHexPointyTopLayout"},
		{grid.NewHexFlatTopLayout, grid.HexFlatTopCellScale(large.flat), hex.Axial, "NewHexFlatTopLayout"},
		{grid.NewHexPointyTopLayout, grid.HexPointyTopCellScale(large.pointy), hex.OffsetOddR, "NewHexPointyTopLayout"},
	}

	panels := make([]*panel, 0, len(views))
	for _, v := range views {
		layout := v.build(v.scale, v.system)
		p := place(t, layout, "grid."+v.name)
		p.note = "hex." + v.system.String()
		for _, h := range hex.Pt(0, 0).Range(2) {
			index := v.system.To(h)
			if h.IsZero() {
				p.cell(index, t.accentSoft)
			} else {
				p.cell(index, t.cell)
			}
			p.coordinate(index, 10)
		}
		panels = append(panels, p)
	}

	cursor := geom.Pt(80.0, -50.0)
	first := panels[0]
	first.outline(first.place.(*grid.HexLayout).IndexAt(cursor), t.accent, 2)
	first.circle(cursor, 3.5, style{fill: t.accent})

	return panels
}

func chunks(t theme, movement grid.Movement) []*panel {
	a, origin := grid.Sq(5, 2), geom.Pt(0, 0)
	chunk, local := a.Chunk(2, movement), a.ChunkLocal(2, movement).Point()
	center := chunk.ChunkCenter(2, movement).Point()

	holding := tiling(t, "a.Chunk(2, m)", movement)
	for _, member := range grid.Square(center).Range(2, movement) {
		if holding.grid.Contains(member) {
			holding.outline(member, t.accent, 2)
		}
	}
	holding.cell(a.Point(), t.accent)
	holding.label(a.Point(), "a", t.onAccent)
	holding.note = "the chunk " + chunk.String()

	wrap := tiling(t, "a.ChunkLocal(2, m)", movement)
	wrap.segment(center, a.Point(), t.accent, false)
	wrap.segment(origin, local, t.accent, false)
	wrap.cell(center, t.cool)
	wrap.label(center, "c", t.onAccent)
	wrap.cell(origin, t.cool)
	wrap.label(origin, "o", t.onAccent)
	wrap.cell(a.Point(), t.accent)
	wrap.label(a.Point(), "a", t.onAccent)
	wrap.cell(local, t.accent)
	wrap.label(local, "a", t.onAccent)
	wrap.note = local.String() + " from c, where a wraps around o"

	slot := a.ChunkIndex(2, movement)
	index := tiling(t, "a.ChunkIndex(2, m)", movement)
	for cell := range index.grid.All() {
		at := cell.Index()
		number := grid.Square(at).ChunkIndex(2, movement)
		if number == slot {
			index.outline(at, t.accent, 2)
		}
		index.label(at, strconv.Itoa(number), t.ink)
	}
	index.cell(a.Point(), t.accent)
	index.label(a.Point(), strconv.Itoa(slot), t.onAccent)
	index.note = "the same slot in every chunk"

	return []*panel{holding, wrap, index}
}

func tiling(t theme, caption string, movement grid.Movement) *panel {
	p := newPanel(t, cardinal(geom.Sz(11, 11), small.square), caption)
	fills := [4]string{t.accentSoft, t.coolSoft, t.leafSoft, t.sectors[5]}
	for cell := range p.grid.All() {
		chunk := grid.Square(cell.Index()).Chunk(2, movement)
		p.cell(cell.Index(), fills[geom.FloorMod(chunk.X, 2)+2*geom.FloorMod(chunk.Y, 2)])
	}

	return p
}

func covered(t theme, caption string, cover func(p *panel) []grid.Index, mark func(p *panel)) []*panel {
	panels := make([]*panel, 0, 4)
	for _, l := range layouts() {
		p := backdrop(t, l.build(geom.Sz(4, 3), l.width), caption)
		p.note = l.name
		for i, index := range cover(p) {
			p.cell(index, t.accentSoft)
			p.label(index, strconv.Itoa(i), t.ink)
		}
		mark(p)
		panels = append(panels, p)
	}

	return panels
}

func directionFill(t theme, direction geom.Direction) string {
	directions := geom.Directions()

	return t.sectors[slices.Index(directions[:], direction)]
}

func among(walls []grid.Index) func(grid.Index) bool {
	return func(index grid.Index) bool {
		return slices.Contains(walls, index)
	}
}

var squareWalls = []grid.Index{
	geom.Pt(-2, -2), geom.Pt(-1, -2), geom.Pt(2, -3), geom.Pt(3, 0),
	geom.Pt(2, 1), geom.Pt(2, 2), geom.Pt(-3, 1), geom.Pt(-1, 3),
}
