package benchmarks

import (
	"image"
	"testing"

	anaseto "codeberg.org/anaseto/gruid"
	anasetopaths "codeberg.org/anaseto/gruid/paths"
	kelindar "github.com/kelindar/tile"
	quasilyte "github.com/quasilyte/pathing"
	s0rg "github.com/s0rg/grid"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	open uint32 = iota
	wall
)

const (
	gravittonGrid    = "gravitton/grid"
	gravittonGridSeq = "gravitton/grid/Seq"
	anasetoGruid     = "anaseto/gruid"
	kelindarTile     = "kelindar/tile"
	quasilytePathing = "quasilyte/pathing"
	s0rgGrid         = "s0rg/grid"
)

func testImplementations[R any](t *testing.T, plans []plan, implementations func(p plan) []implementation[R], agrees func(t *testing.T, p plan, got, want R)) {
	for _, p := range plans {
		t.Run(p.name, func(t *testing.T) {
			all := implementations(p)
			reference := all[0]
			want := reference.answer()
			for _, i := range all[1:] {
				t.Run(i.library+" agrees with "+reference.library, func(t *testing.T) {
					check := agrees
					if i.agrees != nil {
						check = i.agrees
					}
					check(t, p, i.answer(), want)
				})
			}
		})
	}
}

func benchmarkImplementations[R any](b *testing.B, plans []plan, implementations func(p plan) []implementation[R]) {
	for _, p := range plans {
		for _, i := range implementations(p) {
			b.Run(p.name+"/"+i.library, func(b *testing.B) {
				for b.Loop() {
					i.measure()
				}
			})
		}
	}
}

type implementation[R any] struct {
	library string
	measure func()
	answer  func() R
	agrees  func(t *testing.T, p plan, got, want R)
}

type plan struct {
	name        string
	size        image.Point
	walls       []bool
	start, goal image.Point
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

func (p plan) grid(movement grid.Movement) *grid.Grid[uint32] {
	g := grid.NewRect[uint32](geom.Sz(p.size.X, p.size.Y), grid.RectCellScale(1), func(options *grid.SquareOptions) {
		options.Movement = movement
	})
	for cell := range g.All() {
		cell.Set(p.value(image.Point(cell.Index())))
	}

	return g
}

func (p plan) anasetoRange() anaseto.Range {
	return anaseto.NewRange(0, 0, p.size.X, p.size.Y)
}

func (p plan) anasetoMap() anasetoMap {
	return anasetoMap{p, &anasetopaths.Neighbors{}}
}

func (p plan) kelindar() *kelindar.Grid[string] {
	size := image.Pt(roundUpToThree(p.size.X), roundUpToThree(p.size.Y))
	g := kelindar.NewGrid(int16(size.X), int16(size.Y))
	for y := range size.Y {
		for x := range size.X {
			if !p.isOpen(image.Pt(x, y)) {
				g.WriteAt(int16(x), int16(y), wall)
			}
		}
	}

	return g
}

func (p plan) quasilyteGrid() *quasilyte.Grid {
	g := quasilyte.NewGrid(quasilyte.GridConfig{WorldWidth: uint(p.size.X * 32), WorldHeight: uint(p.size.Y * 32)})
	for _, at := range p.all() {
		if p.isWall(at) {
			g.SetCellTile(toQuasilyte(at), 1)
		}
	}

	return g
}

func (p plan) quasilyteAStar() *quasilyte.AStar {
	return quasilyte.NewAStar(quasilyte.AStarConfig{NumCols: uint(p.size.X), NumRows: uint(p.size.Y)})
}

func (p plan) s0rg() *s0rg.Map[uint32] {
	m := s0rg.New[uint32](image.Rectangle{Max: p.size})
	for _, at := range p.all() {
		m.Set(at, p.value(at))
	}

	return m
}

type anasetoMap struct {
	plan      plan
	neighbors *anasetopaths.Neighbors
}

func (m anasetoMap) Neighbors(at anaseto.Point) []anaseto.Point {
	return m.neighbors.Cardinal(at, m.isOpen)
}

func (m anasetoMap) Cost(anaseto.Point, anaseto.Point) int {
	return 1
}

func (m anasetoMap) Estimation(from, to anaseto.Point) int {
	return anasetopaths.DistanceManhattan(from, to)
}

func (m anasetoMap) isOpen(at anaseto.Point) bool {
	return m.plan.isOpen(fromAnaseto(at))
}

func roundUpToThree(n int) int {
	return (n + 2) / 3 * 3
}

func toAnaseto(point image.Point) anaseto.Point {
	return anaseto.Point{X: point.X, Y: point.Y}
}

func fromAnaseto(point anaseto.Point) image.Point {
	return image.Pt(point.X, point.Y)
}

func toKelindar(point image.Point) kelindar.Point {
	return kelindar.At(int16(point.X), int16(point.Y))
}

func fromKelindar(point kelindar.Point) image.Point {
	return image.Pt(int(point.X), int(point.Y))
}

func toQuasilyte(point image.Point) quasilyte.GridCoord {
	return quasilyte.GridCoord{X: point.X, Y: point.Y}
}

func passable(cell grid.Cell[uint32]) bool {
	return *cell.Value() == open
}

func blocked(cell grid.Cell[uint32]) bool {
	return *cell.Value() == wall
}

func kelindarCost(value kelindar.Value) uint16 {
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

var (
	sink int

	s0rgCardinal = s0rg.Points(s0rg.DirectionsCardinal...)
)
