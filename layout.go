package grid

import (
	"fmt"

	geom "github.com/gravitton/geometry"
	hex "github.com/gravitton/hexagon"
)

// HexLayout places hexagonal cells on an unbounded plane with no grid around them: the
// center, the box and the polygon of any index, and the index under any point. An index is in
// the coordinate system the layout is built with, any of the seven of [hex.CoordinateSystem],
// so an axial layout takes [hex.Hex.Point] and gives back what [hex.Axial] turns into a hex.
// Moved to the center of index zero of a hexagonal [Grid] of its cell scale and system, it places
// every cell where the grid does. It is built by [NewHexFlatTopLayout] or
// [NewHexPointyTopLayout]; the zero value is no layout, and its methods are not to be called.
type HexLayout struct {
	layout layout
	system hex.CoordinateSystem
}

// NewHexFlatTopLayout returns a layout of flat-top hexagons of the given cell scale, indexed in
// the system, with the center of the cell at index zero at the world origin. It panics for a
// cell scale that is not positive and finite on both axes, and for a system outside the seven.
func NewHexFlatTopLayout(cellScale geom.Size[float64], system hex.CoordinateSystem) *HexLayout {
	return newHexLayout(kindHexFlatTop, cellScale, system)
}

// NewHexPointyTopLayout returns a layout of pointy-top hexagons of the given cell scale,
// indexed in the system, with the center of the cell at index zero at the world origin. It
// panics for a cell scale that is not positive and finite on both axes, and for a system
// outside the seven.
func NewHexPointyTopLayout(cellScale geom.Size[float64], system hex.CoordinateSystem) *HexLayout {
	return newHexLayout(kindHexPointyTop, cellScale, system)
}

// newHexLayout returns a layout of hexagons of the kind, indexed in the system.
func newHexLayout(kind kind, cellScale geom.Size[float64], system hex.CoordinateSystem) *HexLayout {
	if system.IsNone() {
		panic(fmt.Errorf("grid: %w %d", hex.ErrUnknownCoordinateSystem, system))
	}

	return &HexLayout{newLayout(kind, geom.Size[int]{}, cellScale, geom.Point[float64]{}), system}
}

// Origin returns where the center of the cell at index zero is in the world.
func (l *HexLayout) Origin() geom.Point[float64] {
	return l.layout.origin
}

// CellScale returns the cell scale the constructor or Rescale took.
func (l *HexLayout) CellScale() geom.Size[float64] {
	return l.layout.cellScale
}

// CellSize returns the size of a cell as drawn, the width and height of the box around it.
func (l *HexLayout) CellSize() geom.Size[float64] {
	return l.layout.cellSize
}

// CellSpacing returns the distance between the centers of adjacent cells along each axis.
func (l *HexLayout) CellSpacing() geom.Size[float64] {
	return l.layout.cellSpacing
}

// Center returns the center of the cell at the index in the world.
func (l *HexLayout) Center(index Index) geom.Point[float64] {
	return l.layout.latticeToWorld(l.position(index))
}

// Bounds returns the box around the cell at the index as drawn, in the world.
func (l *HexLayout) Bounds(index Index) geom.Box[float64] {
	return l.layout.cellBoundsAt(l.position(index))
}

// Polygon returns the hexagon of the cell at the index in the world.
func (l *HexLayout) Polygon(index Index) geom.RegularPolygon[float64] {
	polygon := l.layout.cellPolygon
	polygon.Center = l.Center(index)

	return polygon
}

// position returns where the center of the cell at the index is on the lattice.
func (l *HexLayout) position(index Index) Index {
	return l.layout.kind.hexToLattice(l.system.From(index))
}

// IndexAt returns the index of the cell the point of the world lies in. A point on an edge
// goes to the same side in every cell. It panics for a point with a NaN or infinite
// coordinate.
func (l *HexLayout) IndexAt(point geom.Point[float64]) Index {
	return l.system.To(l.layout.kind.hexFromLattice(l.layout.latticeFromWorld(point)).Round())
}

// MoveTo places the center of the cell at index zero at origin. It panics for an origin with
// a NaN or infinite coordinate.
func (l *HexLayout) MoveTo(origin geom.Point[float64]) {
	l.layout.moveTo(origin)
}

// Rescale replaces the cell scale the constructor took, the center of the cell at index zero
// staying where it is. It panics for a cell scale that is not positive and finite on both
// axes.
func (l *HexLayout) Rescale(cellScale geom.Size[float64]) {
	l.layout.rescale(cellScale)
}

// layout maps the cells of a grid to the world and back. Every center, edge and corner of
// the box around a cell is a point of one lattice, the origin plus a whole number of steps
// along each axis, so a cell goes to the world in one product and one sum per axis and comes
// back in one difference and one quotient, and the boxes of neighbors meet in the same numbers.
// Its methods take a pointer, so the grid and its cells read it in place.
type layout struct {
	kind          kind
	origin        geom.Point[float64]
	cellScale     geom.Size[float64]
	latticeStep   geom.Size[float64]
	latticeBounds geom.Box[int]

	// derived from the fields above, by moveTo and rescale
	bounds      geom.Box[float64]
	cellSize    geom.Size[float64]
	cellSpacing geom.Size[float64]
	cellPolygon geom.RegularPolygon[float64]
}

// newLayout returns the layout of a grid of the given kind and size in cells, its cells
// at the given scale and the top-left corner of its bounds at origin. It panics where
// rescale and moveTo do.
func newLayout(kind kind, size geom.Size[int], cellScale geom.Size[float64], origin geom.Point[float64]) layout {
	l := layout{
		kind:          kind,
		latticeBounds: kind.latticeBounds(size),
	}
	l.rescale(cellScale)
	l.moveTo(origin)

	return l
}

// moveTo places the top-left corner of the bounds at origin. It panics for an origin with a
// NaN or infinite coordinate.
func (l *layout) moveTo(origin geom.Point[float64]) {
	if !origin.IsFinite() {
		panic(fmt.Errorf("%w in origin %s", ErrNonFinite, origin))
	}

	l.origin = origin
	l.bounds = geom.BoxFromMinMax(origin, l.latticeToWorld(l.latticeBounds.Max))
}

// rescale replaces the scale the constructor took and leaves the origin where it is. It panics
// for a scale that is not positive and finite on both axes.
func (l *layout) rescale(cellScale geom.Size[float64]) {
	if err := checkCellScale(cellScale); err != nil {
		panic(err)
	}

	l.cellScale = cellScale
	l.latticeStep = l.kind.latticeStep().ScaleXY(cellScale.XY())
	l.bounds = geom.BoxFromMinMax(l.origin, l.latticeToWorld(l.latticeBounds.Max))
	l.cellSize = l.worldSize(l.kind.sizeSteps())
	l.cellSpacing = l.worldSize(l.kind.spacingSteps())
	l.cellPolygon = l.kind.cellPolygon(cellScale)
}

// checkCellScale returns the error of a scale no cell can be drawn at.
func checkCellScale(cellScale geom.Size[float64]) error {
	if !cellScale.IsPositive() || !cellScale.IsFinite() {
		return fmt.Errorf("%w: %s", ErrInvalidCellScale, cellScale)
	}

	return nil
}

// fromWorld returns the index of the cell the point of the world falls in. It checks nothing:
// every kind converts through geom.Cast, which panics for a point that is not finite.
func (l *layout) fromWorld(point geom.Point[float64]) Index {
	return l.kind.fromLattice(l.latticeFromWorld(point))
}

// squareFromWorld returns the fractional index of a square or a diamond kind at the point of the
// world.
func (l *layout) squareFromWorld(point geom.Point[float64]) geom.Point[float64] {
	return l.kind.squareFromLattice(l.latticeFromWorld(point))
}

// hexFromWorld returns the fractional hex of a hexagonal kind at the point of the world.
func (l *layout) hexFromWorld(point geom.Point[float64]) hex.FractionalHex {
	return l.kind.hexFromLattice(l.latticeFromWorld(point))
}

// toWorld returns the center of the cell at the index in the world.
func (l *layout) toWorld(index Index) geom.Point[float64] {
	return l.latticeToWorld(l.kind.toLattice(index))
}

// cellBounds returns the box around the cell at the index, its corners read off the lattice
// as its center is.
func (l *layout) cellBounds(index Index) geom.Box[float64] {
	return l.cellBoundsAt(l.kind.toLattice(index))
}

// cellBoundsAt returns the box around the cell centered at the position on the lattice.
func (l *layout) cellBoundsAt(position Index) geom.Box[float64] {
	sizeSteps := l.kind.sizeSteps()
	half := geom.Vec(sizeSteps.X/2, sizeSteps.Y/2)

	return geom.BoxFromMinMax(l.latticeToWorld(position.Add(half.Negate())), l.latticeToWorld(position.Add(half)))
}

// latticeFromWorld returns the position on the lattice of the point of the world, fractional
// between the points of the lattice: the inverse of latticeToWorld.
func (l *layout) latticeFromWorld(point geom.Point[float64]) geom.Point[float64] {
	return geom.Pt(
		(point.X-l.origin.X)/l.latticeStep.Width+float64(l.latticeBounds.Min.X),
		(point.Y-l.origin.Y)/l.latticeStep.Height+float64(l.latticeBounds.Min.Y),
	)
}

// latticeToWorld returns the point of the world at the position on the lattice, each product
// rounded before it is added, never fused with the sum.
func (l *layout) latticeToWorld(position Index) geom.Point[float64] {
	return geom.Pt(
		l.origin.X+float64(float64(position.X-l.latticeBounds.Min.X)*l.latticeStep.Width),
		l.origin.Y+float64(float64(position.Y-l.latticeBounds.Min.Y)*l.latticeStep.Height),
	)
}

// worldSize returns the size in the world of a number of steps of the lattice along each axis.
func (l *layout) worldSize(steps geom.Vector[int]) geom.Size[float64] {
	return l.latticeStep.ScaleXY(steps.Float().XY())
}
