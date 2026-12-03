package benchmarks

import (
	"image"
	"slices"
	"testing"

	"codeberg.org/anaseto/gruid"
	"codeberg.org/anaseto/gruid/paths"
	"github.com/kelindar/tile"

	"github.com/gravitton/grid"
)

func TestNeighbors(t *testing.T) {
	p := plans()[0]
	cases := neighborhoods(p)
	for _, c := range cases[1:] {
		t.Run(c.name+" agrees with grid", func(t *testing.T) {
			for _, at := range p.all() {
				want, got := neighborsOf(cases[0], at), neighborsOf(c, at)
				if !slices.Equal(got, want) {
					t.Fatalf("%v: %v, grid %v: ", at, got, want)
				}
			}
		})
	}
}

func BenchmarkNeighbors(b *testing.B) {
	p := plans()[0]
	points := p.all()
	for _, c := range neighborhoods(p) {
		b.Run(p.name+"/"+c.name, func(b *testing.B) {
			for b.Loop() {
				for _, at := range points {
					c.visit(at, func(image.Point) {
						sink++
					})
				}
			}
		})
	}
}

type neighborhood struct {
	name  string
	visit func(at image.Point, visit func(image.Point))
}

func neighborhoods(p plan) []neighborhood {
	g := gridOf(p, grid.MovementCardinal)
	tiles := tileOf(p)
	s0rgMap := s0rgOf(p)
	gruidNeighbors, gruidRange := &paths.Neighbors{}, gruidRangeOf(p)
	inGruidRange := func(at gruid.Point) bool {
		return at.In(gruidRange)
	}

	return []neighborhood{
		{"grid", func(at image.Point, visit func(image.Point)) {
			for _, index := range g.Neighbors(indexOf(at)) {
				visit(pointOf(index))
			}
		}},
		{"grid-seq", func(at image.Point, visit func(image.Point)) {
			for index := range g.NeighborsSeq(indexOf(at)) {
				visit(pointOf(index))
			}
		}},
		{"tile", func(at image.Point, visit func(image.Point)) {
			tiles.Neighbors(int16(at.X), int16(at.Y), func(next tile.Point, _ tile.Tile[string]) {
				visit(image.Pt(int(next.X), int(next.Y)))
			})
		}},
		{"s0rg", func(at image.Point, visit func(image.Point)) {
			s0rgMap.Neighbours(at, s0rgCardinal, func(next image.Point, _ uint32) bool {
				visit(next)
				return true
			})
		}},
		{"gruid", func(at image.Point, visit func(image.Point)) {
			for _, next := range gruidNeighbors.Cardinal(gruidPointOf(at), inGruidRange) {
				visit(imagePointOf(next))
			}
		}},
	}
}

func neighborsOf(c neighborhood, at image.Point) []image.Point {
	var points []image.Point
	c.visit(at, func(next image.Point) {
		points = append(points, next)
	})

	return slices.SortedFunc(slices.Values(points), compare)
}

func compare(a, b image.Point) int {
	if a.Y != b.Y {
		return a.Y - b.Y
	}

	return a.X - b.X
}
