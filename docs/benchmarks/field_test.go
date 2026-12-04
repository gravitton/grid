package benchmarks

import (
	"image"
	"testing"

	anaseto "codeberg.org/anaseto/gruid"
	anasetopaths "codeberg.org/anaseto/gruid/paths"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const budget = 16

func TestField(t *testing.T) {
	testImplementations(t, plans(), fields, assertDistances)
}

func BenchmarkField(b *testing.B) {
	benchmarkImplementations(b, plans(), fields)
}

func TestReachable(t *testing.T) {
	testImplementations(t, plans(), reachables, assertDistances)
}

func BenchmarkReachable(b *testing.B) {
	benchmarkImplementations(b, plans(), reachables)
}

func assertDistances(t *testing.T, _ plan, got, want map[image.Point]int) {
	t.Helper()

	assert.Equal(t, got, want)
}

func fields(p plan) []implementation[map[image.Point]int] {
	return []implementation[map[image.Point]int]{
		gridField(p),
		anasetoField(p),
	}
}

func reachables(p plan) []implementation[map[image.Point]int] {
	return []implementation[map[image.Point]int]{
		gridReachable(p),
		anasetoReachable(p),
	}
}

func gridField(p plan) implementation[map[image.Point]int] {
	g, start := p.grid(grid.MovementCardinal), geom.PointFromImage[int](p.start)

	return gridDistances(p, func() grid.Field {
		return g.FieldBreadthFirst(start, passable)
	})
}

func anasetoField(p plan) implementation[map[image.Point]int] {
	return anasetoDistances(p, p.start, p.size.X*p.size.Y)
}

func gridReachable(p plan) implementation[map[image.Point]int] {
	g, center := p.grid(grid.MovementCardinal), geom.PointFromImage[int](p.center())

	return gridDistances(p, func() grid.Field {
		return g.Reachable(center, budget, passable, nil)
	})
}

func anasetoReachable(p plan) implementation[map[image.Point]int] {
	return anasetoDistances(p, p.center(), budget)
}

func gridDistances(p plan, field func() grid.Field) implementation[map[image.Point]int] {
	return implementation[map[image.Point]int]{
		library: gravittonGrid,
		measure: func() {
			sink += field().Len()
		},
		answer: func() map[image.Point]int {
			f, distances := field(), map[image.Point]int{}
			for _, at := range p.all() {
				if cost, reached := f.CostTo(geom.PointFromImage[int](at)); reached {
					distances[at] = int(cost)
				}
			}

			return distances
		},
	}
}

func anasetoDistances(p plan, start image.Point, maxCost int) implementation[map[image.Point]int] {
	pathRange, m, sources := anasetopaths.NewPathRange(p.anasetoRange()), p.anasetoMap(), []anaseto.Point{toAnaseto(start)}

	return implementation[map[image.Point]int]{
		library: anasetoGruid,
		measure: func() {
			sink += len(pathRange.BreadthFirstMap(m, sources, maxCost))
		},
		answer: func() map[image.Point]int {
			pathRange.BreadthFirstMap(m, sources, maxCost)
			distances := map[image.Point]int{}
			for _, at := range p.all() {
				if cost := pathRange.BreadthFirstMapAt(toAnaseto(at)); cost <= maxCost {
					distances[at] = cost
				}
			}

			return distances
		},
	}
}
