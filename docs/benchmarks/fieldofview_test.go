package benchmarks

import (
	"image"
	"testing"

	"codeberg.org/anaseto/gruid/rl"

	"github.com/gravitton/grid"
)

const radius = 16

func TestFieldOfView(t *testing.T) {
	p := plans()[0]
	center := p.center()
	want := map[image.Point]bool{}
	for index := range gridOf(p, grid.MovementDiagonal).FieldOfView(indexOf(center), radius, blocked).All() {
		want[pointOf(index)] = true
	}

	t.Run("gruid sees what grid sees", func(t *testing.T) {
		got := map[image.Point]bool{}
		fieldOfView := rl.NewFOV(gruidRangeOf(p))
		for _, at := range fieldOfView.SSCVisionMap(gruidPointOf(center), radius, gruidMapOf(p).isOpen, false) {
			got[imagePointOf(at)] = true
		}
		assertSeen(t, got, want)
	})
	t.Run("s0rg sees every cell within the radius and nothing grid does not", func(t *testing.T) {
		got := map[image.Point]bool{}
		s0rgOf(p).CastShadow(center, 2*radius, func(at image.Point, _ float64, value uint32) bool {
			got[at] = true
			return value == open
		})
		for _, at := range p.all() {
			if euclideanSquared(at, center) <= radius*radius && !got[at] {
				t.Errorf("%v unseen: ", at)
			}
		}
		for at := range got {
			if !want[at] {
				t.Errorf("%v seen: ", at)
			}
		}
	})
}

func BenchmarkFieldOfView(b *testing.B) {
	for _, p := range plans()[:2] {
		g := gridOf(p, grid.MovementDiagonal)
		s0rgMap := s0rgOf(p)
		gruidView, gruidOpen := rl.NewFOV(gruidRangeOf(p)), gruidMapOf(p).isOpen
		center := p.center()
		gridCenter, gruidCenter := indexOf(center), gruidPointOf(center)
		b.Run(p.name+"/grid", func(b *testing.B) {
			for b.Loop() {
				sink += g.FieldOfView(gridCenter, radius, blocked).Len()
			}
		})
		b.Run(p.name+"/grid-seq", func(b *testing.B) {
			for b.Loop() {
				for range g.FieldOfViewSeq(gridCenter, radius, blocked) {
					sink++
				}
			}
		})
		b.Run(p.name+"/s0rg", func(b *testing.B) {
			for b.Loop() {
				s0rgMap.CastShadow(center, 2*radius, s0rgTransparent)
			}
		})
		b.Run(p.name+"/gruid", func(b *testing.B) {
			for b.Loop() {
				sink += len(gruidView.SSCVisionMap(gruidCenter, radius, gruidOpen, false))
			}
		})
	}
}

func assertSeen(t *testing.T, got, want map[image.Point]bool) {
	t.Helper()

	for at := range want {
		if !got[at] {
			t.Errorf("%v unseen: ", at)
		}
	}
	for at := range got {
		if !want[at] {
			t.Errorf("%v seen: ", at)
		}
	}
}

func euclideanSquared(a, b image.Point) int {
	return (a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)
}
