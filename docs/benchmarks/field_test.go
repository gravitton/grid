package benchmarks

import (
	"image"
	"testing"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"

	"github.com/gravitton/grid"
)

const budget = 16

func TestField(t *testing.T) {
	for _, p := range plans()[:2] {
		t.Run(p.name+"/gruid agrees with grid", func(t *testing.T) {
			field := gridOf(p, grid.MovementCardinal).FieldBreadthFirst(indexOf(p.start), passable)
			testDistances(t, p, field, p.start, p.size.X*p.size.Y)
		})
	}
}

func BenchmarkField(b *testing.B) {
	for _, p := range plans()[:2] {
		g := gridOf(p, grid.MovementCardinal)
		start := indexOf(p.start)
		b.Run(p.name+"/grid", func(b *testing.B) {
			for b.Loop() {
				sink += g.FieldBreadthFirst(start, passable).Len()
			}
		})
		benchmarkGruidDistances(b, p, p.start, p.size.X*p.size.Y)
	}
}

func TestReachable(t *testing.T) {
	for _, p := range plans()[:2] {
		t.Run(p.name+"/gruid agrees with grid", func(t *testing.T) {
			field := gridOf(p, grid.MovementCardinal).Reachable(indexOf(p.center()), budget, passable, nil)
			testDistances(t, p, field, p.center(), budget)
		})
	}
}

func BenchmarkReachable(b *testing.B) {
	for _, p := range plans()[:2] {
		g := gridOf(p, grid.MovementCardinal)
		center := indexOf(p.center())
		b.Run(p.name+"/grid", func(b *testing.B) {
			for b.Loop() {
				sink += g.Reachable(center, budget, passable, nil).Len()
			}
		})
		benchmarkGruidDistances(b, p, p.center(), budget)
	}
}

func testDistances(t *testing.T, p plan, field grid.Field, start image.Point, maxCost int) {
	pathRange := paths.NewPathRange(gruidRangeOf(p))
	pathRange.BreadthFirstMap(gruidMapOf(p), []gruid.Point{gruidPointOf(start)}, maxCost)
	for _, at := range p.all() {
		want, reached := field.CostTo(indexOf(at))
		got := pathRange.BreadthFirstMapAt(gruidPointOf(at))
		if !reached && got <= maxCost || reached && float64(got) != want {
			t.Fatalf("%v: %d, grid %v %t: ", at, got, want, reached)
		}
	}
}

func benchmarkGruidDistances(b *testing.B, p plan, start image.Point, maxCost int) {
	pathRange, m := paths.NewPathRange(gruidRangeOf(p)), gruidMapOf(p)
	sources := []gruid.Point{gruidPointOf(start)}
	b.Run(p.name+"/gruid", func(b *testing.B) {
		for b.Loop() {
			sink += len(pathRange.BreadthFirstMap(m, sources, maxCost))
		}
	})
}
