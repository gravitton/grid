package benchmarks

import (
	"image"
	"testing"

	"codeberg.org/anaseto/gruid/paths"
	"github.com/quasilyte/pathing"
	s0rg "github.com/s0rg/grid"

	"github.com/gravitton/grid"
)

func TestPath(t *testing.T) {
	for _, p := range plans() {
		t.Run(p.name, func(t *testing.T) {
			if race && p.size.X == largeSide {
				t.Skip("s0rg searches the large maps in gigabytes, more than the race detector holds")
			}

			testSearches(t, p, searches(p))
		})
	}
}

func BenchmarkPath(b *testing.B) {
	for _, p := range plans() {
		benchmarkSearches(b, p, searches(p))
	}
}

func TestShortPath(t *testing.T) {
	for _, p := range quasilytePlans() {
		t.Run(p.name, func(t *testing.T) {
			testSearches(t, p, shortSearches(p))
		})
	}
}

func BenchmarkShortPath(b *testing.B) {
	for _, p := range quasilytePlans() {
		benchmarkSearches(b, p, shortSearches(p))
	}
}

func testSearches(t *testing.T, p plan, searches []search) {
	want := len(searches[0].find())
	for _, s := range searches {
		t.Run(s.name+" finds a shortest path", func(t *testing.T) {
			got := s.find()
			if len(got) != want {
				t.Fatalf("%d cells, grid %d: ", len(got), want)
			}
			assertPath(t, p, got)
		})
	}
}

func assertPath(t *testing.T, p plan, path []image.Point) {
	t.Helper()

	if path[0] != p.start || path[len(path)-1] != p.goal {
		t.Fatalf("from %v to %v: ", path[0], path[len(path)-1])
	}
	for i, at := range path {
		if !p.isOpen(at) {
			t.Fatalf("%v is not open: ", at)
		}
		if i > 0 && manhattan(path[i-1], at) != 1 {
			t.Fatalf("%v to %v is not a step: ", path[i-1], at)
		}
	}
}

func benchmarkSearches(b *testing.B, p plan, searches []search) {
	for _, s := range searches {
		b.Run(p.name+"/"+s.name, func(b *testing.B) {
			for b.Loop() {
				sink += s.length()
			}
		})
	}
}

type search struct {
	name   string
	length func() int
	find   func() []image.Point
}

func searches(p plan) []search {
	return []search{gridSearch(p), tileSearch(p), s0rgSearch(p), gruidSearch(p)}
}

func shortSearches(p plan) []search {
	return append(searches(p), pathingSearch(p))
}

func gridSearch(p plan) search {
	g := gridOf(p, grid.MovementCardinal)
	start, goal := indexOf(p.start), indexOf(p.goal)

	return search{
		name: "grid",
		length: func() int {
			return len(g.PathAStar(start, goal, passable, nil))
		},
		find: func() []image.Point {
			var points []image.Point
			for _, index := range g.PathAStar(start, goal, passable, nil) {
				points = append(points, pointOf(index))
			}

			return points
		},
	}
}

func tileSearch(p plan) search {
	tiles := tileOf(p)
	start, goal := tilePointOf(p.start), tilePointOf(p.goal)

	return search{
		name: "tile",
		length: func() int {
			path, _, _ := tiles.Path(start, goal, tileCost)
			return len(path)
		},
		find: func() []image.Point {
			path, _, _ := tiles.Path(start, goal, tileCost)
			var points []image.Point
			for _, at := range path {
				points = append(points, image.Pt(int(at.X), int(at.Y)))
			}

			return points
		},
	}
}

func s0rgSearch(p plan) search {
	m := s0rgOf(p)

	return search{
		name: "s0rg",
		length: func() int {
			path, _ := m.Path(p.start, p.goal, s0rgCardinal, s0rg.DistanceManhattan, s0rgCost)
			return len(path)
		},
		find: func() []image.Point {
			path, _ := m.Path(p.start, p.goal, s0rgCardinal, s0rg.DistanceManhattan, s0rgCost)
			path[0] = p.start

			return path
		},
	}
}

func gruidSearch(p plan) search {
	pathRange := paths.NewPathRange(gruidRangeOf(p))
	m := gruidMapOf(p)
	start, goal := gruidPointOf(p.start), gruidPointOf(p.goal)

	return search{
		name: "gruid",
		length: func() int {
			return len(pathRange.AstarPath(m, start, goal))
		},
		find: func() []image.Point {
			var points []image.Point
			for _, at := range pathRange.AstarPath(m, start, goal) {
				points = append(points, imagePointOf(at))
			}

			return points
		},
	}
}

func pathingSearch(p plan) search {
	g := pathing.NewGrid(pathing.GridConfig{WorldWidth: uint(p.size.X * 32), WorldHeight: uint(p.size.Y * 32)})
	for _, at := range p.all() {
		if p.isWall(at) {
			g.SetCellTile(pathing.GridCoord{X: at.X, Y: at.Y}, 1)
		}
	}
	finder := pathing.NewAStar(pathing.AStarConfig{NumCols: uint(p.size.X), NumRows: uint(p.size.Y)})
	from, to := pathing.GridCoord{X: p.start.X, Y: p.start.Y}, pathing.GridCoord{X: p.goal.X, Y: p.goal.Y}
	layer := pathing.MakeGridLayer([8]uint8{1})

	return search{
		name: "pathing",
		length: func() int {
			result := finder.BuildPath(g, from, to, layer)
			return result.Steps.Len() + 1
		},
		find: func() []image.Point {
			result := finder.BuildPath(g, from, to, layer)
			points := []image.Point{p.start}
			for result.Steps.HasNext() {
				points = append(points, points[len(points)-1].Add(pathingSteps[result.Steps.Next()]))
			}

			return points
		},
	}
}

var pathingSteps = [4]image.Point{pathing.DirRight: {1, 0}, pathing.DirDown: {0, 1}, pathing.DirLeft: {-1, 0}, pathing.DirUp: {0, -1}}
