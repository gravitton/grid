package benchmarks

import (
	"image"
	"testing"

	anaseto "codeberg.org/anaseto/gruid"
	anasetopaths "codeberg.org/anaseto/gruid/paths"
	kelindar "github.com/kelindar/tile"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

func TestNeighbors(t *testing.T) {
	testImplementations(t, []plan{openPlan(smallSide)}, neighborhoods, assertNeighbors)
}

func BenchmarkNeighbors(b *testing.B) {
	benchmarkImplementations(b, []plan{openPlan(smallSide)}, neighborhoods)
}

func assertNeighbors(t *testing.T, p plan, got, want [][]image.Point) {
	t.Helper()

	for i, at := range p.all() {
		if !assert.EqualUnordered(t, got[i], want[i], at.String()+": ") {
			return
		}
	}
}

func neighborhoods(p plan) []implementation[[][]image.Point] {
	return []implementation[[][]image.Point]{
		gridNeighbors(p),
		gridNeighborsSeq(p),
		anasetoNeighbors(p),
		kelindarNeighbors(p),
		s0rgNeighbors(p),
	}
}

func gridNeighbors(p plan) implementation[[][]image.Point] {
	g := p.grid(grid.MovementCardinal)

	return neighborhood(gravittonGrid, p, func(at image.Point, visit func(image.Point)) {
		for _, index := range g.Neighbors(geom.PointFromImage[int](at)) {
			visit(image.Point(index))
		}
	})
}

func gridNeighborsSeq(p plan) implementation[[][]image.Point] {
	g := p.grid(grid.MovementCardinal)

	return neighborhood(gravittonGridSeq, p, func(at image.Point, visit func(image.Point)) {
		for index := range g.NeighborsSeq(geom.PointFromImage[int](at)) {
			visit(image.Point(index))
		}
	})
}

func anasetoNeighbors(p plan) implementation[[][]image.Point] {
	neighbors, bounds := &anasetopaths.Neighbors{}, p.anasetoRange()
	inBounds := func(at anaseto.Point) bool {
		return at.In(bounds)
	}

	return neighborhood(anasetoGruid, p, func(at image.Point, visit func(image.Point)) {
		for _, next := range neighbors.Cardinal(toAnaseto(at), inBounds) {
			visit(fromAnaseto(next))
		}
	})
}

func kelindarNeighbors(p plan) implementation[[][]image.Point] {
	g := p.kelindar()

	return neighborhood(kelindarTile, p, func(at image.Point, visit func(image.Point)) {
		g.Neighbors(int16(at.X), int16(at.Y), func(next kelindar.Point, _ kelindar.Tile[string]) {
			visit(fromKelindar(next))
		})
	})
}

func s0rgNeighbors(p plan) implementation[[][]image.Point] {
	m := p.s0rg()

	return neighborhood(s0rgGrid, p, func(at image.Point, visit func(image.Point)) {
		m.Neighbours(at, s0rgCardinal, func(next image.Point, _ uint32) bool {
			visit(next)
			return true
		})
	})
}

func neighborhood(library string, p plan, neighbors func(at image.Point, visit func(image.Point))) implementation[[][]image.Point] {
	points := p.all()

	return implementation[[][]image.Point]{
		library: library,
		measure: func() {
			for _, at := range points {
				neighbors(at, func(image.Point) {
					sink++
				})
			}
		},
		answer: func() [][]image.Point {
			found := make([][]image.Point, len(points))
			for i, at := range points {
				neighbors(at, func(next image.Point) {
					found[i] = append(found[i], next)
				})
			}

			return found
		},
	}
}
