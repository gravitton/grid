package benchmarks

import (
	"image"
	"testing"

	anaseto "codeberg.org/anaseto/gruid/rl"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const radius = 16

func TestFieldOfView(t *testing.T) {
	testImplementations(t, []plan{openPlan(smallSide)}, fieldsOfView, assertSeen)
}

func BenchmarkFieldOfView(b *testing.B) {
	benchmarkImplementations(b, plans(), fieldsOfView)
}

func assertSeen(t *testing.T, _ plan, got, want []image.Point) {
	t.Helper()

	assert.EqualUnordered(t, got, want)
}

func assertSeenWithinRadius(t *testing.T, p plan, got, want []image.Point) {
	t.Helper()

	seen, shown := pointSet(got), pointSet(want)
	for _, at := range p.all() {
		if offset := at.Sub(p.center()); offset.X*offset.X+offset.Y*offset.Y <= radius*radius {
			assert.True(t, seen[at], at.String()+" within the radius is seen: ")
		}
	}
	for _, at := range got {
		assert.True(t, shown[at], at.String()+" is seen by the reference: ")
	}
}

func fieldsOfView(p plan) []implementation[[]image.Point] {
	return []implementation[[]image.Point]{
		gridFieldOfView(p),
		gridFieldOfViewSeq(p),
		anasetoFieldOfView(p),
		s0rgFieldOfView(p),
	}
}

func gridFieldOfView(p plan) implementation[[]image.Point] {
	g, center := p.grid(grid.MovementDiagonal), geom.PointFromImage[int](p.center())

	return implementation[[]image.Point]{
		library: gravittonGrid,
		measure: func() {
			sink += g.FieldOfView(center, radius, blocked).Len()
		},
		answer: func() []image.Point {
			var points []image.Point
			for index := range g.FieldOfView(center, radius, blocked).All() {
				points = append(points, image.Point(index))
			}

			return points
		},
	}
}

func gridFieldOfViewSeq(p plan) implementation[[]image.Point] {
	g, center := p.grid(grid.MovementDiagonal), geom.PointFromImage[int](p.center())

	return implementation[[]image.Point]{
		library: gravittonGridSeq,
		measure: func() {
			for range g.FieldOfViewSeq(center, radius, blocked) {
				sink++
			}
		},
		answer: func() []image.Point {
			var points []image.Point
			for index := range g.FieldOfViewSeq(center, radius, blocked) {
				points = append(points, image.Point(index))
			}

			return points
		},
	}
}

func anasetoFieldOfView(p plan) implementation[[]image.Point] {
	view, isOpen, center := anaseto.NewFOV(p.anasetoRange()), p.anasetoMap().isOpen, toAnaseto(p.center())

	return implementation[[]image.Point]{
		library: anasetoGruid,
		measure: func() {
			sink += len(view.SSCVisionMap(center, radius, isOpen, false))
		},
		answer: func() []image.Point {
			var points []image.Point
			for _, at := range view.SSCVisionMap(center, radius, isOpen, false) {
				points = append(points, fromAnaseto(at))
			}

			return points
		},
	}
}

func s0rgFieldOfView(p plan) implementation[[]image.Point] {
	m, center := p.s0rg(), p.center()

	return implementation[[]image.Point]{
		library: s0rgGrid,
		measure: func() {
			m.CastShadow(center, 2*radius, s0rgTransparent)
		},
		answer: func() []image.Point {
			var points []image.Point
			m.CastShadow(center, 2*radius, func(at image.Point, _ float64, value uint32) bool {
				points = append(points, at)
				return value == open
			})

			return points
		},
		agrees: assertSeenWithinRadius,
	}
}

func pointSet(points []image.Point) map[image.Point]bool {
	set := make(map[image.Point]bool, len(points))
	for _, at := range points {
		set[at] = true
	}

	return set
}
