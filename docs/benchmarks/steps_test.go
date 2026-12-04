package benchmarks

import (
	"image"
	"testing"

	quasilyte "github.com/quasilyte/pathing"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

func TestSteps(t *testing.T) {
	testImplementations(t, shortPlans(), heldPaths, assertShortestPath)
}

func BenchmarkSteps(b *testing.B) {
	benchmarkImplementations(b, shortPlans(), heldPaths)
}

func heldPaths(p plan) []implementation[[]image.Point] {
	return []implementation[[]image.Point]{
		gridHeldPath(p),
		quasilyteHeldPath(p),
	}
}

func gridHeldPath(p plan) implementation[[]image.Point] {
	start, goal := geom.PointFromImage[int](p.start), geom.PointFromImage[int](p.goal)
	steps := p.grid(grid.MovementCardinal).FieldBreadthFirst(start, passable).StepsTo(goal)

	return implementation[[]image.Point]{
		library: gravittonGrid,
		measure: func() {
			last, length := grid.Index{}, 0
			for index := range steps.All() {
				last = index
				length++
			}
			sinkAt = image.Point(last)
			sink += length
		},
		answer: func() []image.Point {
			var points []image.Point
			for index := range steps.All() {
				points = append(points, image.Point(index))
			}

			return points
		},
	}
}

func quasilyteHeldPath(p plan) implementation[[]image.Point] {
	held := p.quasilyteAStar().BuildPath(p.quasilyteGrid(), toQuasilyte(p.start), toQuasilyte(p.goal), quasilyte.MakeGridLayer([8]uint8{1})).Steps

	return implementation[[]image.Point]{
		library: quasilytePathing,
		measure: func() {
			path, at, length := held, p.start, 1
			for path.HasNext() {
				at = at.Add(quasilyteSteps[path.Next()])
				length++
			}
			sinkAt = at
			sink += length
		},
		answer: func() []image.Point {
			return quasilytePoints(p.start, held)
		},
	}
}

var sinkAt image.Point
