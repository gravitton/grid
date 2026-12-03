package benchmarks

import (
	"fmt"
	"image"
	"math/rand/v2"
	"sync"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"
	"github.com/kelindar/tile"
	s0rg "github.com/s0rg/grid"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	open uint32 = iota
	wall
)

const largeSide = 3072

type plan struct {
	name        string
	size        image.Point
	walls       []bool
	start, goal image.Point
}

func openPlan(side int) plan {
	return plan{fmt.Sprintf("open-%d", side), image.Pt(side, side), make([]bool, side*side), image.Point{}, image.Pt(side-2, side-2)}
}

func mazePlan(side int) plan {
	walls := make([]bool, side*side)
	for i := range walls {
		walls[i] = true
	}

	random := rand.New(rand.NewPCG(1, 2))
	steps := [4]image.Point{{2, 0}, {0, 2}, {-2, 0}, {0, -2}}
	room := image.Rect(0, 0, side-1, side-1)
	walls[0] = false
	stack := []image.Point{{}}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		random.Shuffle(len(steps), func(i, j int) {
			steps[i], steps[j] = steps[j], steps[i]
		})

		carved := false
		for _, step := range steps {
			next := at.Add(step)
			if !next.In(room) || !walls[next.Y*side+next.X] {
				continue
			}

			between := at.Add(step.Div(2))
			walls[between.Y*side+between.X] = false
			walls[next.Y*side+next.X] = false
			stack = append(stack, next)
			carved = true
			break
		}
		if !carved {
			stack = stack[:len(stack)-1]
		}
	}

	return plan{fmt.Sprintf("maze-%d", side), image.Pt(side, side), walls, image.Point{}, image.Pt(side-2, side-2)}
}

func layoutPlan(name string, rows []string) plan {
	p := plan{name: name, size: image.Pt(len(rows[0]), len(rows))}
	p.walls = make([]bool, p.size.X*p.size.Y)
	for y, row := range rows {
		for x, mark := range row {
			switch mark {
			case 'x':
				p.walls[y*p.size.X+x] = true
			case 'S':
				p.start = image.Pt(x, y)
			case 'F':
				p.goal = image.Pt(x, y)
			}
		}
	}

	return p
}

func (p plan) isWall(at image.Point) bool {
	return p.walls[at.Y*p.size.X+at.X]
}

func (p plan) isOpen(at image.Point) bool {
	return at.In(image.Rectangle{Max: p.size}) && !p.isWall(at)
}

func (p plan) value(at image.Point) uint32 {
	if p.isWall(at) {
		return wall
	}

	return open
}

func (p plan) center() image.Point {
	return p.size.Div(2)
}

func (p plan) all() []image.Point {
	points := make([]image.Point, 0, p.size.X*p.size.Y)
	for y := range p.size.Y {
		for x := range p.size.X {
			points = append(points, image.Pt(x, y))
		}
	}

	return points
}

func gridOf(p plan, movement grid.Movement) *grid.Grid[uint32] {
	g := grid.NewRect[uint32](geom.Sz(p.size.X, p.size.Y), grid.RectCellScale(1), func(options *grid.SquareOptions) {
		options.Movement = movement
	})
	for cell := range g.All() {
		cell.Set(p.value(pointOf(cell.Index())))
	}

	return g
}

func tileOf(p plan) *tile.Grid[string] {
	size := image.Pt(roundUpToThree(p.size.X), roundUpToThree(p.size.Y))
	g := tile.NewGrid(int16(size.X), int16(size.Y))
	for y := range size.Y {
		for x := range size.X {
			if !p.isOpen(image.Pt(x, y)) {
				g.WriteAt(int16(x), int16(y), wall)
			}
		}
	}

	return g
}

func s0rgOf(p plan) *s0rg.Map[uint32] {
	g := s0rg.New[uint32](image.Rectangle{Max: p.size})
	for _, at := range p.all() {
		g.Set(at, p.value(at))
	}

	return g
}

func gruidRangeOf(p plan) gruid.Range {
	return gruid.NewRange(0, 0, p.size.X, p.size.Y)
}

type gruidMap struct {
	plan      plan
	neighbors *paths.Neighbors
}

func gruidMapOf(p plan) gruidMap {
	return gruidMap{p, &paths.Neighbors{}}
}

func (m gruidMap) Neighbors(at gruid.Point) []gruid.Point {
	return m.neighbors.Cardinal(at, m.isOpen)
}

func (m gruidMap) Cost(gruid.Point, gruid.Point) int {
	return 1
}

func (m gruidMap) Estimation(from, to gruid.Point) int {
	return paths.DistanceManhattan(from, to)
}

func (m gruidMap) isOpen(at gruid.Point) bool {
	return m.plan.isOpen(imagePointOf(at))
}

func roundUpToThree(n int) int {
	return (n + 2) / 3 * 3
}

func indexOf(at image.Point) grid.Index {
	return geom.Pt(at.X, at.Y)
}

func pointOf(index grid.Index) image.Point {
	return image.Pt(index.X, index.Y)
}

func gruidPointOf(at image.Point) gruid.Point {
	return gruid.Point{X: at.X, Y: at.Y}
}

func imagePointOf(at gruid.Point) image.Point {
	return image.Pt(at.X, at.Y)
}

func tilePointOf(at image.Point) tile.Point {
	return tile.At(int16(at.X), int16(at.Y))
}

func passable(cell grid.Cell[uint32]) bool {
	return *cell.Value() == open
}

func blocked(cell grid.Cell[uint32]) bool {
	return *cell.Value() == wall
}

func tileCost(value tile.Value) uint16 {
	if value == wall {
		return 0
	}

	return 1
}

func s0rgCost(_ image.Point, _ float64, value uint32) (float64, bool) {
	return 1, value == open
}

func s0rgTransparent(_ image.Point, _ float64, value uint32) bool {
	return value == open
}

func manhattan(a, b image.Point) int {
	return abs(a.X-b.X) + abs(a.Y-b.Y)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}

var (
	sink int

	plans = sync.OnceValue(func() []plan {
		return []plan{openPlan(300), mazePlan(300), openPlan(largeSide), mazePlan(largeSide)}
	})
	s0rgCardinal = s0rg.Points(s0rg.DirectionsCardinal...)
)
