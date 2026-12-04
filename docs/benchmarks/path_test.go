package benchmarks

import (
	"image"
	"testing"

	anaseto "codeberg.org/anaseto/gruid/paths"
	quasilyte "github.com/quasilyte/pathing"
	s0rg "github.com/s0rg/grid"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

func TestPath(t *testing.T) {
	testImplementations(t, plans(), searches, assertShortestPath)
	testImplementations(t, largePlans(), largeSearches, assertShortestPath)
}

func BenchmarkPath(b *testing.B) {
	benchmarkImplementations(b, plans(), searches)
	benchmarkImplementations(b, largePlans(), searches)
}

func TestShortPath(t *testing.T) {
	testImplementations(t, shortPlans(), shortSearches, assertShortestPath)
}

func BenchmarkShortPath(b *testing.B) {
	benchmarkImplementations(b, shortPlans(), shortSearches)
}

func assertShortestPath(t *testing.T, p plan, got, want []image.Point) {
	t.Helper()

	assertPath(t, p, want)
	assertPath(t, p, got)
	assert.Length(t, got, len(want))
}

func assertPath(t *testing.T, p plan, path []image.Point) {
	t.Helper()

	assert.NotEmpty(t, path)
	assert.Equal(t, path[0], p.start, "start: ")
	assert.Equal(t, path[len(path)-1], p.goal, "goal: ")
	for i, at := range path {
		assert.True(t, p.isOpen(at), at.String()+" is open: ")
		if i > 0 {
			step := at.Sub(path[i-1])
			assert.Equal(t, geom.Abs(step.X)+geom.Abs(step.Y), 1, path[i-1].String()+" to "+at.String()+": ")
		}
	}
}

func searches(p plan) []implementation[[]image.Point] {
	return []implementation[[]image.Point]{
		gridSearch(p),
		anasetoSearch(p),
		kelindarSearch(p),
		s0rgSearch(p),
	}
}

// largeSearches leaves out s0rg/grid, whose search of a large map takes seconds and gigabytes, more
// than the race detector holds; it agrees with the others on the small maps, and the benchmark
// still times it.
func largeSearches(p plan) []implementation[[]image.Point] {
	return []implementation[[]image.Point]{
		gridSearch(p),
		anasetoSearch(p),
		kelindarSearch(p),
	}
}

func shortSearches(p plan) []implementation[[]image.Point] {
	return []implementation[[]image.Point]{
		gridSearch(p),
		anasetoSearch(p),
		kelindarSearch(p),
		quasilyteSearch(p),
		s0rgSearch(p),
	}
}

func gridSearch(p plan) implementation[[]image.Point] {
	g := p.grid(grid.MovementCardinal)
	start, goal := geom.PointFromImage[int](p.start), geom.PointFromImage[int](p.goal)

	return implementation[[]image.Point]{
		library: gravittonGrid,
		measure: func() {
			sink += len(g.PathAStar(start, goal, passable, nil))
		},
		answer: func() []image.Point {
			var points []image.Point
			for _, index := range g.PathAStar(start, goal, passable, nil) {
				points = append(points, image.Point(index))
			}

			return points
		},
	}
}

func anasetoSearch(p plan) implementation[[]image.Point] {
	pathRange, m := anaseto.NewPathRange(p.anasetoRange()), p.anasetoMap()
	start, goal := toAnaseto(p.start), toAnaseto(p.goal)

	return implementation[[]image.Point]{
		library: anasetoGruid,
		measure: func() {
			sink += len(pathRange.AstarPath(m, start, goal))
		},
		answer: func() []image.Point {
			var points []image.Point
			for _, at := range pathRange.AstarPath(m, start, goal) {
				points = append(points, fromAnaseto(at))
			}

			return points
		},
	}
}

func kelindarSearch(p plan) implementation[[]image.Point] {
	g := p.kelindar()
	start, goal := toKelindar(p.start), toKelindar(p.goal)

	return implementation[[]image.Point]{
		library: kelindarTile,
		measure: func() {
			path, _, _ := g.Path(start, goal, kelindarCost)
			sink += len(path)
		},
		answer: func() []image.Point {
			path, _, _ := g.Path(start, goal, kelindarCost)
			var points []image.Point
			for _, at := range path {
				points = append(points, fromKelindar(at))
			}

			return points
		},
	}
}

func quasilyteSearch(p plan) implementation[[]image.Point] {
	g, finder, layer := p.quasilyteGrid(), p.quasilyteAStar(), quasilyte.MakeGridLayer([8]uint8{1})
	start, goal := toQuasilyte(p.start), toQuasilyte(p.goal)

	return implementation[[]image.Point]{
		library: quasilytePathing,
		measure: func() {
			result := finder.BuildPath(g, start, goal, layer)
			sink += result.Steps.Len() + 1
		},
		answer: func() []image.Point {
			return quasilytePoints(p.start, finder.BuildPath(g, start, goal, layer).Steps)
		},
	}
}

func s0rgSearch(p plan) implementation[[]image.Point] {
	m := p.s0rg()

	return implementation[[]image.Point]{
		library: s0rgGrid,
		measure: func() {
			path, _ := m.Path(p.start, p.goal, s0rgCardinal, s0rg.DistanceManhattan, s0rgCost)
			sink += len(path)
		},
		answer: func() []image.Point {
			path, _ := m.Path(p.start, p.goal, s0rgCardinal, s0rg.DistanceManhattan, s0rgCost)
			path[0] = p.start

			return path
		},
	}
}

func quasilytePoints(start image.Point, path quasilyte.GridPath) []image.Point {
	points := []image.Point{start}
	for path.HasNext() {
		points = append(points, points[len(points)-1].Add(quasilyteSteps[path.Next()]))
	}

	return points
}

var quasilyteSteps = [4]image.Point{quasilyte.DirRight: {1, 0}, quasilyte.DirDown: {0, 1}, quasilyte.DirLeft: {-1, 0}, quasilyte.DirUp: {0, -1}}
