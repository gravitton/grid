package grid

import (
	"fmt"

	geom "github.com/gravitton/geometry"
	hex "github.com/gravitton/hexagon"
)

// kind is the rectangular, isometric or hexagonal choice of a layout, a hexagonal one counted
// twice: with its odd columns or rows shifted, and with its even ones. The zero value is the
// rectangular one.
type kind int

const (
	kindRect kind = iota
	kindIsometric
	kindHexFlatTop
	kindHexFlatTopEven
	kindHexPointyTop
	kindHexPointyTopEven
)

// kinds returns every kind in order.
func kinds() [6]kind {
	return [6]kind{kindRect, kindIsometric, kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven}
}

// parseKind returns the kind with the name String prints, and an error for any other string.
func parseKind(name string) (kind, error) {
	for _, candidate := range kinds() {
		if candidate.String() == name {
			return candidate, nil
		}
	}

	return kindRect, fmt.Errorf("grid: unknown kind %q", name)
}

// sides returns the number of sides of a cell of the kind.
func (k kind) sides() int {
	switch k {
	case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
		return 6
	default:
		return 4
	}
}

// orientation returns how the polygon of a cell of the kind is turned.
func (k kind) orientation() geom.Orientation {
	switch k {
	case kindIsometric, kindHexPointyTop, kindHexPointyTopEven:
		return geom.OrientationPointyTop
	default:
		return geom.OrientationFlatTop
	}
}

// system returns the offset coordinate system the indices of a hexagonal kind are in, and none
// for a square kind, whose indices reach its lattice with no conversion.
func (k kind) system() hex.CoordinateSystem {
	switch k {
	case kindHexFlatTop:
		return hex.OffsetOddQ
	case kindHexFlatTopEven:
		return hex.OffsetEvenQ
	case kindHexPointyTop:
		return hex.OffsetOddR
	case kindHexPointyTopEven:
		return hex.OffsetEvenR
	default:
		return hex.CoordinateSystemNone
	}
}

// drawColumns returns the walk of a row of the kind back to front: by the given step, from the
// columns of the given parity on a flat-top grid, whose columns of that parity are drawn higher.
func (k kind) drawColumns() (step, parity int) {
	switch k {
	case kindHexFlatTop:
		return 2, 0
	case kindHexFlatTopEven:
		return 2, 1
	default:
		return 1, 0
	}
}

// cellRadius returns the circumradius of the polygon of a cell of the kind, in the world, for
// a cell of unit scale: half the diagonal of a square, half the width of a diamond, and the
// scale itself for a hexagon, which is sized by its radius.
func (k kind) cellRadius() float64 {
	switch k {
	case kindIsometric:
		return 0.5
	case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
		return 1
	default:
		return geom.Sqrt2 / 2
	}
}

// cellPolygon returns the polygon a cell of the kind is drawn as at the given scale, centered
// on the world origin, for a cell to move to its own center.
func (k kind) cellPolygon(cellScale geom.Size[float64]) geom.RegularPolygon[float64] {
	return geom.RegularPolygonWithOrientation(geom.Point[float64]{}, cellScale.Scale(k.cellRadius()), k.sides(), k.orientation())
}

// sizeSteps returns the size of the box around a cell of the kind, in steps of the lattice. It
// is even along each axis, so the box reaches a whole number of steps from the center of the
// cell.
func (k kind) sizeSteps() geom.Vector[int] {
	switch k {
	case kindHexFlatTop, kindHexFlatTopEven:
		return geom.Vec(4, 2)
	case kindHexPointyTop, kindHexPointyTopEven:
		return geom.Vec(2, 4)
	default:
		return geom.Vec(2, 2)
	}
}

// spacingSteps returns how far the centers of two adjacent cells of the kind are apart along
// each axis, in steps of the lattice.
func (k kind) spacingSteps() geom.Vector[int] {
	switch k {
	case kindIsometric:
		return geom.Vec(1, 1)
	case kindHexFlatTop, kindHexFlatTopEven:
		return geom.Vec(3, 2)
	case kindHexPointyTop, kindHexPointyTopEven:
		return geom.Vec(2, 3)
	default:
		return geom.Vec(2, 2)
	}
}

// latticeStep returns the distance between two points of the lattice of the kind along each
// axis, in the world, for a cell of unit scale. A step is short enough for the corners of the
// box around a cell to be points of the lattice, as its center is: half a square or a diamond,
// and for a hexagon half its height and a quarter of its width, or the other way for a
// pointy-top one.
func (k kind) latticeStep() geom.Size[float64] {
	switch k {
	case kindHexFlatTop, kindHexFlatTopEven:
		return geom.Sz(0.5, geom.Sqrt3/2)
	case kindHexPointyTop, kindHexPointyTopEven:
		return geom.Sz(geom.Sqrt3/2, 0.5)
	default:
		return geom.Sz(0.5, 0.5)
	}
}

// latticeBounds returns the box around every cell of a grid of the kind and the given size in
// cells, on its lattice, in whole steps from the center of the first cell. Only the first two
// and the last of the columns and of the rows can reach an edge, the second where every other
// one is shifted. A grid of no cells has an empty box.
func (k kind) latticeBounds(size geom.Size[int]) geom.Box[int] {
	w, h := size.XY()
	if w <= 0 || h <= 0 {
		return geom.Box[int]{}
	}

	var low, high Index
	for _, x := range [3]int{0, min(1, w-1), w - 1} {
		for _, y := range [3]int{0, min(1, h-1), h - 1} {
			center := k.toLattice(geom.Pt(x, y))
			low = geom.Pt(min(low.X, center.X), min(low.Y, center.Y))
			high = geom.Pt(max(high.X, center.X), max(high.Y, center.Y))
		}
	}

	sizeSteps := k.sizeSteps()
	half := geom.Vec(sizeSteps.X/2, sizeSteps.Y/2)

	return geom.BoxFromMinMax(low.Add(half.Negate()), high.Add(half))
}

// fromLattice returns the index of the cell a position on the lattice of the kind falls in,
// the inverse of toLattice for a position between the points of the lattice too. A square and
// a diamond own the edges that round up to them, and a hexagon the ones
// hex.FractionalHex.Round gives it.
func (k kind) fromLattice(position geom.Point[float64]) Index {
	switch k {
	case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
		return k.system().To(k.hexFromLattice(position).Round())
	default:
		square := k.squareFromLattice(position)

		return geom.Pt(geom.Cast[int](geom.RoundHalfUp(square.X)), geom.Cast[int](geom.RoundHalfUp(square.Y)))
	}
}

// toLattice returns where the center of the cell at the index is on the lattice of the kind,
// in whole steps from the center of the first cell: the index doubled for a square, the
// diagonals through it for a diamond, and the lattice position of its hex for a hexagon.
func (k kind) toLattice(index Index) Index {
	x, y := index.XY()

	switch k {
	case kindIsometric:
		return geom.Pt(x-y, x+y)
	case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
		return k.hexToLattice(k.system().From(index))
	default:
		return geom.Pt(2*x, 2*y)
	}
}

// squareFromLattice returns the fractional index at a position on the lattice of a square or a
// diamond kind, whose cell is the index each coordinate rounds to, its edges half an index either
// side: the position halved for a square, the diagonals through it halved for a diamond.
func (k kind) squareFromLattice(position geom.Point[float64]) geom.Point[float64] {
	x, y := position.XY()

	switch k {
	case kindIsometric:
		return geom.Pt((x+y)/2, (y-x)/2)
	default:
		return geom.Pt(x/2, y/2)
	}
}

// hexFromLattice returns the fractional hex at a position on the lattice of a hexagonal kind,
// the inverse of hexToLattice, which rounds to the hex the position falls in.
func (k kind) hexFromLattice(position geom.Point[float64]) hex.FractionalHex {
	x, y := position.XY()

	if k.orientation() == geom.OrientationFlatTop {
		q := x / 3

		return hex.FracPt(q, (y-q)/2)
	}

	r := y / 3

	return hex.FracPt((x-r)/2, r)
}

// hexToLattice returns where the center of a hex is on the lattice of a hexagonal kind, in whole
// steps from the center of hex zero: three steps a column with half a row more for each on a
// flat-top one, three steps a row with half a column more for each on a pointy-top one.
func (k kind) hexToLattice(h hex.Hex) Index {
	if k.orientation() == geom.OrientationFlatTop {
		return geom.Pt(3*h.Q, 2*h.R+h.Q)
	}

	return geom.Pt(2*h.Q+h.R, 3*h.R)
}

// String returns the name of the kind.
func (k kind) String() string {
	switch k {
	case kindIsometric:
		return "Isometric"
	case kindHexFlatTop:
		return "HexFlatTop"
	case kindHexFlatTopEven:
		return "HexFlatTopEven"
	case kindHexPointyTop:
		return "HexPointyTop"
	case kindHexPointyTopEven:
		return "HexPointyTopEven"
	default:
		return "Rect"
	}
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (k kind) MarshalText() ([]byte, error) {
	return []byte(k.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through parseKind.
func (k *kind) UnmarshalText(text []byte) error {
	parsed, err := parseKind(string(text))
	if err != nil {
		return err
	}

	*k = parsed

	return nil
}
