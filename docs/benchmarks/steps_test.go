package benchmarks

import (
	"image"
	"testing"

	"github.com/quasilyte/pathing"

	"github.com/gravitton/grid"
)

func TestSteps(t *testing.T) {
	for _, p := range quasilytePlans() {
		t.Run(p.name, func(t *testing.T) {
			testSearches(t, p, heldPaths(p))
		})
	}
}

func BenchmarkSteps(b *testing.B) {
	for _, p := range quasilytePlans() {
		benchmarkSearches(b, p, heldPaths(p))
	}
}

func heldPaths(p plan) []search {
	return []search{gridHeldPath(p), pathingHeldPath(p)}
}

func gridHeldPath(p plan) search {
	steps := gridOf(p, grid.MovementCardinal).FieldBreadthFirst(indexOf(p.start), passable).StepsTo(indexOf(p.goal))

	return search{
		name: "grid",
		length: func() int {
			last, length := grid.Index{}, 0
			for index := range steps.All() {
				last = index
				length++
			}
			sinkAt = pointOf(last)

			return length
		},
		find: func() []image.Point {
			var points []image.Point
			for index := range steps.All() {
				points = append(points, pointOf(index))
			}

			return points
		},
	}
}

func pathingHeldPath(p plan) search {
	g := pathing.NewGrid(pathing.GridConfig{WorldWidth: uint(p.size.X * 32), WorldHeight: uint(p.size.Y * 32)})
	for _, at := range p.all() {
		if p.isWall(at) {
			g.SetCellTile(pathing.GridCoord{X: at.X, Y: at.Y}, 1)
		}
	}
	finder := pathing.NewAStar(pathing.AStarConfig{NumCols: uint(p.size.X), NumRows: uint(p.size.Y)})
	from, to := pathing.GridCoord{X: p.start.X, Y: p.start.Y}, pathing.GridCoord{X: p.goal.X, Y: p.goal.Y}
	held := finder.BuildPath(g, from, to, pathing.MakeGridLayer([8]uint8{1})).Steps

	return search{
		name: "pathing",
		length: func() int {
			path, at, length := held, p.start, 1
			for path.HasNext() {
				at = at.Add(pathingSteps[path.Next()])
				length++
			}
			sinkAt = at

			return length
		},
		find: func() []image.Point {
			path, points := held, []image.Point{p.start}
			for path.HasNext() {
				points = append(points, points[len(points)-1].Add(pathingSteps[path.Next()]))
			}

			return points
		},
	}
}

var sinkAt image.Point
