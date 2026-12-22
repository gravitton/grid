package grid

import (
	"encoding/json"
	"fmt"
	"iter"
	"math"
	"slices"

	"github.com/gravitton/container"
	geom "github.com/gravitton/geometry"
)

// SquareOptions configures a grid of square cells. The zero value is the default: the four
// neighbors of [MovementCardinal], and the top-left corner of the bounds at the world origin.
type SquareOptions struct {
	// Movement chooses the neighbors of a cell.
	Movement Movement
	// Origin is where the top-left corner of the bounds of the grid is in the world.
	Origin geom.Point[float64]
}

// HexOptions configures a grid of hexagonal cells. The zero value is the default: the odd
// columns or rows shifted, and the top-left corner of the bounds at the world origin.
type HexOptions struct {
	// EvenOffset shifts the even columns of a flat-top grid, or the even rows of a pointy-top
	// one, in place of the odd ones.
	EvenOffset bool
	// Origin is where the top-left corner of the bounds of the grid is in the world.
	Origin geom.Point[float64]
}

// Grid holds a value of type T for every cell of a rectangular, isometric or hexagonal layout,
// places its cells in the world, and answers the neighbor, range, area and path queries between
// them. It is built by [NewRect], [NewIsometric], [NewHexFlatTop] or [NewHexPointyTop], or read
// back by [Grid.UnmarshalJSON]; the zero value is no grid, and no other method of it is to be
// called.
type Grid[T any] struct {
	cells    container.Array[T, int]
	layout   layout
	topology topology
}

// NewRect returns a grid of square cells of the given size in cells, each cell of the given
// cell scale in the world. Each opts function sets the fields of the [SquareOptions] it is given.
// It panics for a negative size or one of more cells than an int counts, for a movement outside
// the constants, for a cell scale that is not positive and finite on both axes, and for an
// origin with a NaN or infinite coordinate.
func NewRect[T any](size geom.Size[int], cellScale geom.Size[float64], opts ...func(*SquareOptions)) *Grid[T] {
	return newSquare[T](size, cellScale, kindRect, opts)
}

// NewIsometric returns a grid of square cells drawn as diamonds, of the given size in cells,
// each diamond of the given cell scale in the world, the first cell at the top corner. Each
// opts function sets the fields of the [SquareOptions] it is given. It panics for a negative size
// or one of more cells than an int counts, for a movement outside the constants, for a cell scale
// that is not positive and finite on both axes, and for an origin with a NaN or infinite
// coordinate.
func NewIsometric[T any](size geom.Size[int], cellScale geom.Size[float64], opts ...func(*SquareOptions)) *Grid[T] {
	return newSquare[T](size, cellScale, kindIsometric, opts)
}

// newSquare returns a grid of square cells of the kind, with the options the callbacks set.
func newSquare[T any](size geom.Size[int], cellScale geom.Size[float64], kind kind, opts []func(*SquareOptions)) *Grid[T] {
	var options SquareOptions
	for _, opt := range opts {
		opt(&options)
	}

	if options.Movement.IsNone() {
		panic(options.Movement.unknown())
	}

	return newGrid[T](size, newLayout(kind, size, cellScale, options.Origin), newTopology(kind, options.Movement))
}

// NewHexFlatTop returns a grid of flat-top hexagons of the given size in cells, each of the
// given cell scale, its circumradius per axis: a regular hexagon where the two are equal, one
// stretched along an axis where they are not. The box around a cell is twice the radius wide
// and √3 times it tall. The odd columns are shifted half a cell down, or the even ones with
// EvenOffset. Each opts function sets the fields of the [HexOptions] it is given. It panics for
// a negative size or one of more cells than an int counts, for a cell scale that is not positive
// and finite on both axes, and for an origin with a NaN or infinite coordinate.
func NewHexFlatTop[T any](size geom.Size[int], cellScale geom.Size[float64], opts ...func(*HexOptions)) *Grid[T] {
	return newHex[T](size, cellScale, kindHexFlatTop, kindHexFlatTopEven, opts)
}

// NewHexPointyTop returns a grid of pointy-top hexagons of the given size in cells, each of the
// given cell scale, its circumradius per axis: a regular hexagon where the two are equal, one
// stretched along an axis where they are not. The box around a cell is √3 times the radius wide
// and twice it tall. The odd rows are shifted half a cell right, or the even ones with
// EvenOffset. Each opts function sets the fields of the [HexOptions] it is given. It panics for
// a negative size or one of more cells than an int counts, for a cell scale that is not positive
// and finite on both axes, and for an origin with a NaN or infinite coordinate.
func NewHexPointyTop[T any](size geom.Size[int], cellScale geom.Size[float64], opts ...func(*HexOptions)) *Grid[T] {
	return newHex[T](size, cellScale, kindHexPointyTop, kindHexPointyTopEven, opts)
}

// newHex returns a grid of hexagonal cells of the odd kind, or of the even one where the
// options the callbacks set ask for it.
func newHex[T any](size geom.Size[int], cellScale geom.Size[float64], odd, even kind, opts []func(*HexOptions)) *Grid[T] {
	var options HexOptions
	for _, opt := range opts {
		opt(&options)
	}

	kind := odd
	if options.EvenOffset {
		kind = even
	}

	return newGrid[T](size, newLayout(kind, size, cellScale, options.Origin), newTopology(kind, MovementNone))
}

// newGrid returns a grid of the given size in cells, placed by the layout, with the neighbor
// rule of its kind of cell.
func newGrid[T any](size geom.Size[int], layout layout, topology topology) *Grid[T] {
	return &Grid[T]{
		cells:    container.Arr[T](size),
		layout:   layout,
		topology: topology,
	}
}

// RectCellScale returns the cell scale of NewRect for a square of the given width.
func RectCellScale(width float64) geom.Size[float64] {
	return geom.SzU(width)
}

// IsometricCellScale returns the cell scale of NewIsometric for a diamond of the given width
// whose edges rise at 30°, the angle of a true isometric projection.
func IsometricCellScale(width float64) geom.Size[float64] {
	return geom.Sz(width, width*geom.Sqrt3/3)
}

// IsometricPixelCellScale returns the cell scale of NewIsometric for a diamond of the given
// width and half of it tall, whose edges step two pixels across for each one up.
func IsometricPixelCellScale(width float64) geom.Size[float64] {
	return geom.Sz(width, width*0.5)
}

// HexFlatTopCellScale returns the cell scale of NewHexFlatTop for a hexagon of the given width
// and √3/2 of it tall.
func HexFlatTopCellScale(width float64) geom.Size[float64] {
	return geom.SzU(width).Scale(0.5)
}

// HexPointyTopCellScale returns the cell scale of NewHexPointyTop for a hexagon of the given
// width and 2/√3 of it tall.
func HexPointyTopCellScale(width float64) geom.Size[float64] {
	return geom.SzU(width * 2 / geom.Sqrt3).Scale(0.5)
}

// HexFlatTopPixelCellScale returns the cell scale of NewHexFlatTop for a hexagon of the given
// width and three quarters of it tall, the hexagon of pixel-art isometry.
func HexFlatTopPixelCellScale(width float64) geom.Size[float64] {
	return geom.Sz(width, width*geom.Sqrt3/2).Scale(0.5)
}

// HexPointyTopPixelCellScale returns the cell scale of NewHexPointyTop for a hexagon as tall as
// the given width, the hexagon of pixel-art isometry.
func HexPointyTopPixelCellScale(width float64) geom.Size[float64] {
	return geom.Sz(width*2/geom.Sqrt3, width).Scale(0.5)
}

// Size returns the number of columns and rows of the grid.
func (g *Grid[T]) Size() geom.Size[int] {
	return g.cells.Size()
}

// Width returns the number of columns of the grid.
func (g *Grid[T]) Width() int {
	return g.cells.Width()
}

// Height returns the number of rows of the grid.
func (g *Grid[T]) Height() int {
	return g.cells.Height()
}

// Origin returns where the top-left corner of the bounds of the grid is in the world.
func (g *Grid[T]) Origin() geom.Point[float64] {
	return g.layout.origin
}

// Bounds returns the box around every cell of the grid in the world, its top-left corner the
// origin of the grid, and an empty box at the origin for a grid of no cells.
func (g *Grid[T]) Bounds() geom.Box[float64] {
	return g.layout.bounds
}

// CellScale returns the cell scale the constructor or Rescale took.
func (g *Grid[T]) CellScale() geom.Size[float64] {
	return g.layout.cellScale
}

// CellSize returns the size of a cell as drawn, the width and height of the box around it.
func (g *Grid[T]) CellSize() geom.Size[float64] {
	return g.layout.cellSize
}

// CellSpacing returns the distance between the centers of adjacent cells along each axis.
func (g *Grid[T]) CellSpacing() geom.Size[float64] {
	return g.layout.cellSpacing
}

// CellWidth returns the width of CellSize.
func (g *Grid[T]) CellWidth() float64 {
	return g.layout.cellSize.Width
}

// CellHeight returns the height of CellSize.
func (g *Grid[T]) CellHeight() float64 {
	return g.layout.cellSize.Height
}

// Cell returns the cell at the index, a handle on its value and its place in the world.
func (g *Grid[T]) Cell(index Index) Cell[T] {
	return Cell[T]{g, index}
}

// CellAt returns the cell at the index of IndexAt. It panics for a point with a NaN or infinite
// coordinate.
func (g *Grid[T]) CellAt(point geom.Point[float64]) Cell[T] {
	return g.Cell(g.IndexAt(point))
}

// IndexAt returns the index of the cell the point of the world lies in, an index outside the
// grid for a point outside it. A point on an edge goes to the same side in every cell. It
// panics for a point with a NaN or infinite coordinate.
func (g *Grid[T]) IndexAt(point geom.Point[float64]) Index {
	return g.layout.fromWorld(point)
}

// Fill sets every cell to value.
func (g *Grid[T]) Fill(value T) {
	g.cells.Fill(value)
}

// Clear resets every cell to the zero value.
func (g *Grid[T]) Clear() {
	g.cells.Clear()
}

// Clone returns a copy of the grid with storage of its own, in the same place, its values
// copied as an assignment copies them.
func (g *Grid[T]) Clone() *Grid[T] {
	clone := *g
	clone.cells = g.cells.Clone()

	return &clone
}

// Layer returns a grid of zero values of type U over the same cells: of the size, the layout and
// the neighbor rule of the grid, in the same place, an index of one an index of the other. It
// moves and rescales apart from the grid.
func (g *Grid[T]) Layer[U any]() *Grid[U] {
	return newGrid[U](g.Size(), g.layout, g.topology)
}

// All returns an iterator over every cell of the grid, row by row.
func (g *Grid[T]) All() iter.Seq[Cell[T]] {
	return func(yield func(Cell[T]) bool) {
		for index := range g.cells.Keys() {
			if !yield(g.Cell(index)) {
				return
			}
		}
	}
}

// Select returns the cells of the grid selected reports.
func (g *Grid[T]) Select(selected func(Cell[T]) bool) Region {
	selected = orAny(selected)

	points := make([]Index, 0, g.cells.Len())
	for x := range g.Width() {
		for y := range g.Height() {
			if cell := g.Cell(geom.Pt(x, y)); selected(cell) {
				points = append(points, cell.index)
			}
		}
	}

	return container.SetFrom(points)
}

// DrawOrder returns an iterator over the cells of the grid in view of bounds, back to front, so
// a cell is never drawn over one in front of it: row by row on a rectangular or pointy-top grid,
// by the sum of column and row on an isometric one, and on a flat-top one row by row with the
// columns drawn higher of each row first. A zero bounds is the bounds of the grid. Cells just
// beyond the edge of bounds are included where one may be partly in view. It panics, once
// ranged, for bounds with a NaN or infinite coordinate.
func (g *Grid[T]) DrawOrder(bounds geom.Box[float64]) iter.Seq[Cell[T]] {
	if bounds.IsZero() {
		bounds = g.Bounds()
	}

	return func(yield func(Cell[T]) bool) {
		if !bounds.Min.IsFinite() || !bounds.Max.IsFinite() {
			panic(fmt.Errorf("%w in bounds %s", ErrNonFinite, bounds))
		}

		switch g.layout.kind {
		case kindIsometric:
			g.drawIsometric(bounds, yield)
		case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
			g.drawHex(bounds, yield)
		default:
			g.drawRect(bounds, yield)
		}
	}
}

// drawRect yields the cells of a rectangular grid row by row, from the cell at one corner of
// bounds to the cell at the other.
func (g *Grid[T]) drawRect(bounds geom.Box[float64], yield func(Cell[T]) bool) {
	first, last := g.cornerSpan(bounds, 0)

	for row := first.Y; row <= last.Y; row++ {
		for column := first.X; column <= last.X; column++ {
			if !yield(g.Cell(geom.Pt(column, row))) {
				return
			}
		}
	}
}

// drawIsometric yields the cells of an isometric grid in view of bounds by depth, the sum of
// column and row, which every cell of one screen row shares. A cell of depth d and column c is
// centered at (2c-d) spacings across and d spacings down from the center of the first cell.
func (g *Grid[T]) drawIsometric(bounds geom.Box[float64], yield func(Cell[T]) bool) {
	origin := g.Cell(geom.Pt(0, 0)).Center()
	spacing := g.CellSpacing()
	halfHeight := float64(g.CellSize().Height * 0.5)

	first := max(int(math.Floor((bounds.Min.Y-origin.Y)/spacing.Height))-1, 0)
	last := min(int(math.Ceil((bounds.Max.Y-origin.Y)/spacing.Height))+1, g.Width()+g.Height()-2)

	for depth := first; depth <= last; depth++ {
		y := float64(float64(depth)*spacing.Height) + origin.Y
		if y+halfHeight <= bounds.Min.Y || y-halfHeight >= bounds.Max.Y {
			continue
		}

		// The column centered at x is (x-origin.X)/(2·spacing) plus half the depth.
		left := int(math.Floor((bounds.Min.X-origin.X)/(2*spacing.Width)+float64(float64(depth)*0.5))) - 1
		right := int(math.Ceil((bounds.Max.X-origin.X)/(2*spacing.Width)+float64(float64(depth)*0.5))) + 1

		for column := max(left, 0, depth-g.Height()+1); column <= min(right, depth, g.Width()-1); column++ {
			cell := g.Cell(geom.Pt(column, depth-column))
			if !cell.Bounds().IntersectsBox(bounds) {
				continue
			}
			if !yield(cell) {
				return
			}
		}
	}
}

// drawHex yields the cells of a hexagonal grid in view of bounds row by row, one cell beyond
// the corners of bounds, since a cell in view can start in the row or column beside the one a
// corner is in. Where the columns are staggered, two cells of one screen row differ in parity,
// so a row is walked in a pass per parity, the one its kind draws higher first.
func (g *Grid[T]) drawHex(bounds geom.Box[float64], yield func(Cell[T]) bool) {
	first, last := g.cornerSpan(bounds, 1)
	step, parity := g.layout.kind.drawColumns()

	for row := first.Y; row <= last.Y; row++ {
		for pass := range step {
			for column := first.X + (first.X+parity+pass)%step; column <= last.X; column += step {
				cell := g.Cell(geom.Pt(column, row))
				if !cell.Bounds().IntersectsBox(bounds) {
					continue
				}
				if !yield(cell) {
					return
				}
			}
		}
	}
}

// cornerSpan returns the indices of the cells at the corners of bounds, widened by margin and cut
// to the grid.
func (g *Grid[T]) cornerSpan(bounds geom.Box[float64], margin int) (first, last Index) {
	first, last = g.IndexAt(bounds.Min), g.IndexAt(bounds.Max)

	return geom.Pt(max(first.X-margin, 0), max(first.Y-margin, 0)),
		geom.Pt(min(last.X+margin, g.Width()-1), min(last.Y+margin, g.Height()-1))
}

// CoverBox returns the cells that share a point with the box, a cell it only touches included: the
// box of a square cell, the polygon of a diamond or a hexagon. It panics for a box with a NaN or
// infinite coordinate.
func (g *Grid[T]) CoverBox(box geom.Box[float64]) Region {
	return container.SetFrom(gatherCover(func() int {
		return g.coverBoxBound(box)
	}, func(yield func(Index) bool) {
		g.walkCoverBox(box, yield)
	}))
}

// CoverBoxSeq returns an iterator over the indices of CoverBox, in the order of a region. It
// panics, once ranged, for a box with a NaN or infinite coordinate.
func (g *Grid[T]) CoverBoxSeq(box geom.Box[float64]) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkCoverBox(box, yield)
	}
}

// walkCoverBox yields the indices of CoverBox column by column, one cell beyond the corners of the
// box, since a cell it only touches can lie in the row or column beside the one a corner is in.
func (g *Grid[T]) walkCoverBox(box geom.Box[float64], yield func(Index) bool) {
	if !box.Min.IsFinite() || !box.Max.IsFinite() {
		panic(fmt.Errorf("%w in box %s", ErrNonFinite, box))
	}

	if g.layout.kind == kindIsometric {
		g.coverBoxIsometric(box, yield)

		return
	}

	first, last := g.cornerSpan(box, 1)
	for column := first.X; column <= last.X; column++ {
		for row := first.Y; row <= last.Y; row++ {
			if cell := g.Cell(geom.Pt(column, row)); cell.touches(box) && !yield(cell.index) {
				return
			}
		}
	}
}

// coverBoxIsometric yields the indices of CoverBox on an isometric grid column by column, where the
// corners of the box do not bound the rows.
func (g *Grid[T]) coverBoxIsometric(box geom.Box[float64], yield func(Index) bool) {
	reach := g.isometricReach(box)

	for column, last := g.isometricColumns(reach); column <= last; column++ {
		for row, bottom := g.isometricRows(column, reach); row <= bottom; row++ {
			if cell := g.Cell(geom.Pt(column, row)); cell.touches(box) && !yield(cell.index) {
				return
			}
		}
	}
}

// isometricReach returns the box around the cells of an isometric grid that can touch the box,
// in spacings from the center of the first cell. A cell of column c and row r is centered at c-r
// spacings across and c+r spacings down from it, and one touching the box lies within a spacing of
// it on both axes.
func (g *Grid[T]) isometricReach(box geom.Box[float64]) geom.Box[int] {
	origin := g.Cell(geom.Pt(0, 0)).Center()
	spacing := g.CellSpacing()

	return geom.BoxFromMinMax(
		geom.Pt(int(math.Floor((box.Min.X-origin.X)/spacing.Width))-1, int(math.Floor((box.Min.Y-origin.Y)/spacing.Height))-1),
		geom.Pt(int(math.Ceil((box.Max.X-origin.X)/spacing.Width))+1, int(math.Ceil((box.Max.Y-origin.Y)/spacing.Height))+1),
	)
}

// isometricColumns returns the first and the last column of the grid with a cell within the reach.
func (g *Grid[T]) isometricColumns(reach geom.Box[int]) (first, last int) {
	return max((reach.Min.X+reach.Min.Y)/2, 0), min((reach.Max.X+reach.Max.Y)/2, g.Width()-1)
}

// isometricRows returns the first and the last row of the column with a cell within the reach.
func (g *Grid[T]) isometricRows(column int, reach geom.Box[int]) (first, last int) {
	return max(reach.Min.Y-column, column-reach.Max.X, 0), min(reach.Max.Y-column, column-reach.Min.X, g.Height()-1)
}

// coverBoxBound returns the number of cells walkCoverBox asks about, the most CoverBox can hold.
func (g *Grid[T]) coverBoxBound(box geom.Box[float64]) int {
	if g.layout.kind == kindIsometric {
		reach, size := g.isometricReach(box), 0
		for column, last := g.isometricColumns(reach); column <= last; column++ {
			top, bottom := g.isometricRows(column, reach)
			size += max(bottom-top+1, 0)
		}

		return size
	}

	first, last := g.cornerSpan(box, 1)

	return max(last.X-first.X+1, 0) * max(last.Y-first.Y+1, 0)
}

// CoverSegment returns the cells the segment crosses, in order from its start to its end, those
// outside the grid left out: first the cell IndexAt gives its start, or where the start is outside
// the one the segment enters by, and last the one IndexAt gives its end, or where the end is
// outside the one it leaves by. Along an edge it keeps to the cells on one side, those that own
// the edge, and through a corner it goes to the cell across, never to one it only touches there.
// It returns nil for a segment that misses the grid, and panics for one with a NaN or infinite
// coordinate.
func (g *Grid[T]) CoverSegment(segment geom.Segment[float64]) []Index {
	walk, ok := g.segmentCover(segment)
	if !ok {
		return nil
	}

	return gatherCover(walk.bound, func(yield func(Index) bool) {
		g.walkCover(walk, yield)
	})
}

// CoverSegmentSeq returns an iterator over the indices of CoverSegment, in the same order. It
// panics, once ranged, for a segment with a NaN or infinite coordinate.
func (g *Grid[T]) CoverSegmentSeq(segment geom.Segment[float64]) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkCoverSegment(segment, yield)
	}
}

// CoverRay returns the cells the ray crosses, in order from its origin to where it leaves the
// grid, by the rules of CoverSegment. A ray of zero Vector gives the cell of its origin, where
// that is in the grid. It returns nil for a ray that misses the grid, and panics for one with a
// NaN or infinite coordinate.
func (g *Grid[T]) CoverRay(ray geom.Ray[float64]) []Index {
	walk, ok := g.rayCover(ray)
	if !ok {
		return nil
	}

	return gatherCover(walk.bound, func(yield func(Index) bool) {
		g.walkCover(walk, yield)
	})
}

// CoverRaySeq returns an iterator over the indices of CoverRay, in the same order. It panics, once
// ranged, for a ray with a NaN or infinite coordinate.
func (g *Grid[T]) CoverRaySeq(ray geom.Ray[float64]) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkCoverRay(ray, yield)
	}
}

// walkCoverSegment yields the indices of CoverSegment.
func (g *Grid[T]) walkCoverSegment(segment geom.Segment[float64], yield func(Index) bool) {
	if walk, ok := g.segmentCover(segment); ok {
		g.walkCover(walk, yield)
	}
}

// segmentCover returns the walk over the part of the segment in the bounds, closed where the
// segment ends inside them, and false where it misses them.
func (g *Grid[T]) segmentCover(segment geom.Segment[float64]) (cover, bool) {
	if !segment.Start.IsFinite() || !segment.End.IsFinite() {
		panic(fmt.Errorf("%w in segment %s", ErrNonFinite, segment))
	}

	clipped, ok := segment.ClipBox(g.Bounds())

	return cover{&g.layout, clipped, g.Bounds().Contains(segment.End)}, ok
}

// walkCoverRay yields the indices of CoverRay.
func (g *Grid[T]) walkCoverRay(ray geom.Ray[float64], yield func(Index) bool) {
	if walk, ok := g.rayCover(ray); ok {
		g.walkCover(walk, yield)
	}
}

// rayCover returns the walk over the part of the ray in the bounds, which they always cut off,
// and false where it misses them.
func (g *Grid[T]) rayCover(ray geom.Ray[float64]) (cover, bool) {
	if !ray.Origin.IsFinite() || !ray.Vector.IsFinite() {
		panic(fmt.Errorf("%w in ray %s", ErrNonFinite, ray))
	}

	clipped, ok := ray.ClipBox(g.Bounds())

	return cover{&g.layout, clipped, false}, ok
}

// walkCover yields the indices of the cells of the grid the walk crosses.
func (g *Grid[T]) walkCover(walk cover, yield func(Index) bool) {
	walk.walk(func(index Index) bool {
		return !g.Contains(index) || yield(index)
	})
}

// gatherCover returns the indices the walk yields, in a slice made at the bound once the first
// is found, so a walk that yields none allocates nothing, and clipped to those it yields.
func gatherCover(bound func() int, walk func(yield func(Index) bool)) []Index {
	var indices []Index
	walk(func(index Index) bool {
		if indices == nil {
			indices = make([]Index, 0, bound())
		}

		indices = append(indices, index)

		return true
	})

	return slices.Clip(indices)
}

// MoveTo places the top-left corner of the bounds of the grid at origin, every cell keeping its
// value and its size. It panics for an origin with a NaN or infinite coordinate.
func (g *Grid[T]) MoveTo(origin geom.Point[float64]) {
	g.layout.moveTo(origin)
}

// Rescale replaces the cell scale the constructor of the grid took, the origin staying where it
// is and every cell keeping its value. It panics for a cell scale that is not positive and
// finite on both axes.
func (g *Grid[T]) Rescale(cellScale geom.Size[float64]) {
	g.layout.rescale(cellScale)
}

// Neighbors returns the indices adjacent to the index that lie in the grid, by increasing
// angle.
func (g *Grid[T]) Neighbors(index Index) []Index {
	if !g.Contains(index) {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, len(g.topology.offsets(index))), g.NeighborsSeq(index))
}

// NeighborsSeq returns an iterator over the indices of Neighbors, in the same order.
func (g *Grid[T]) NeighborsSeq(index Index) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkNeighbors(index, yield)
	}
}

// walkNeighbors yields the indices of Neighbors and reports whether it yielded them all. It checks
// the index itself, so NeighborsSeq only builds its closure and stays small enough to inline.
func (g *Grid[T]) walkNeighbors(index Index, yield func(Index) bool) bool {
	if !g.Contains(index) {
		return true
	}

	for _, offset := range g.topology.offsets(index) {
		if next := index.Add(offset); g.Contains(next) && !yield(next) {
			return false
		}
	}

	return true
}

// Range returns the cells within radius of the index. It is empty for a negative radius.
func (g *Grid[T]) Range(index Index, radius int) Region {
	if radius < 0 || !g.Contains(index) {
		return Region{}
	}

	return container.SetFrom(g.gatherRange(index, g.clampRadius(index, radius)))
}

// RangeSeq returns an iterator over the indices of Range, in the order of a region.
func (g *Grid[T]) RangeSeq(index Index, radius int) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkRange(index, radius, yield)
	}
}

// gatherRange returns the indices in range of an index the caller knows to be inside the grid,
// at a radius it knows to be cut to the grid.
func (g *Grid[T]) gatherRange(index Index, radius int) []Index {
	return slices.AppendSeq(make([]Index, 0, g.topology.rangeLenIn(index, radius, g.Size())), g.RangeSeq(index, radius))
}

// walkRange yields the indices of Range and reports whether it yielded them all.
func (g *Grid[T]) walkRange(index Index, radius int, yield func(Index) bool) bool {
	if radius < 0 || !g.Contains(index) {
		return true
	}

	return g.topology.walkWithin(index, g.clampRadius(index, radius), g.Size(), yield)
}

// clampRadius returns the radius cut to the distance from the index to the farthest cell of
// the grid, one of its corners, since a range and its count step through every line of the
// lattice within the radius. A radius short of the nearest edge needs no cut.
func (g *Grid[T]) clampRadius(index Index, radius int) int {
	x, y := index.XY()
	right, bottom := g.Width()-1, g.Height()-1
	if radius <= min(x, y, right-x, bottom-y) {
		return radius
	}

	return min(radius, max(
		g.topology.distance(index, geom.Pt(0, 0)),
		g.topology.distance(index, geom.Pt(right, 0)),
		g.topology.distance(index, geom.Pt(0, bottom)),
		g.topology.distance(index, geom.Pt(right, bottom)),
	))
}

// Ring returns the indices at exactly radius steps from the index that lie in the grid, by
// increasing angle around it, and the index alone for a zero radius. It returns nil for a
// negative radius and for one past every cell of the grid.
func (g *Grid[T]) Ring(index Index, radius int) []Index {
	if !g.hasRing(index, radius) {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, g.topology.ringLen(radius)), g.RingSeq(index, radius))
}

// RingSeq returns an iterator over the indices of Ring, in the same order.
func (g *Grid[T]) RingSeq(index Index, radius int) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkRing(index, radius, yield)
	}
}

// walkRing yields the indices of Ring and reports whether it yielded them all.
func (g *Grid[T]) walkRing(index Index, radius int, yield func(Index) bool) bool {
	if !g.hasRing(index, radius) {
		return true
	}

	return g.topology.walkRing(index, radius, func(found Index) bool {
		return !g.Contains(found) || yield(found)
	})
}

// hasRing reports whether the index is inside the grid and a cell of it can be at radius steps
// from the index: none is past the farthest cell.
func (g *Grid[T]) hasRing(index Index, radius int) bool {
	return radius >= 0 && g.Contains(index) && g.clampRadius(index, radius) == radius
}

// Spiral returns the indices around the index that lie in the grid as one line of steps, each a
// neighbor across an edge of the one before unless the line left the grid between them: the index,
// then ring by ring outward to radius, by increasing angle. The rings are those of Ring on
// hexagonal grids, and squares on the others whatever the movement, so on a grid with
// MovementCardinal it holds more than Range and is not nearest first. It returns nil for a negative
// radius.
func (g *Grid[T]) Spiral(index Index, radius int) []Index {
	if radius < 0 || !g.Contains(index) {
		return nil
	}

	size := g.topology.spiralLenIn(index, g.clampSpiral(index, radius), g.Size())

	return slices.AppendSeq(make([]Index, 0, size), g.SpiralSeq(index, radius))
}

// SpiralSeq returns an iterator over the indices of Spiral, in the same order.
func (g *Grid[T]) SpiralSeq(index Index, radius int) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkSpiral(index, radius, yield)
	}
}

// walkSpiral yields the indices of Spiral and reports whether it yielded them all.
func (g *Grid[T]) walkSpiral(index Index, radius int, yield func(Index) bool) bool {
	if radius < 0 || !g.Contains(index) {
		return true
	}

	return g.topology.walkSpiral(index, g.clampSpiral(index, radius), func(found Index) bool {
		return !g.Contains(found) || yield(found)
	})
}

// clampSpiral returns the radius cut to the last ring of the spiral around the index that reaches
// the grid.
func (g *Grid[T]) clampSpiral(index Index, radius int) int {
	if g.topology.isHex() {
		return g.clampRadius(index, radius)
	}

	x, y := index.XY()

	return min(radius, max(x, y, g.Width()-1-x, g.Height()-1-y))
}

// Border returns the indices of the region with a neighbor outside it: its outline, around a
// hole as well. Beyond the edge of the grid is outside every region, so a region reaching the
// edge has its border there.
func (g *Grid[T]) Border(region Region) Region {
	size := 0
	g.walkBorder(region, func(Index) {
		size++
	})
	if size == 0 {
		return Region{}
	}

	points := make([]Index, 0, size)
	g.walkBorder(region, func(index Index) {
		points = append(points, index)
	})

	return container.SetFrom(points)
}

// Grow returns the region widened by n steps: the region with every cell of the grid within n
// steps of one of its indices. It returns the region itself for an n of zero or less.
func (g *Grid[T]) Grow(region Region, n int) Region {
	if n <= 0 || region.IsEmpty() {
		return region
	}

	size := g.Size()
	n = min(n, size.Width+size.Height)

	// held marks the cells of the grid already in the result, so each is added once.
	held := make([]bool, g.cells.Len())
	points := make([]Index, 0, g.growLen(region, n))
	for index := range region.All() {
		if g.Contains(index) {
			held[g.slot(index)] = true
		}

		points = append(points, index)
	}

	// Each step grows from the indices the step before it added, the region itself at first.
	for ring, step := points, 0; step < n && len(ring) > 0; step++ {
		added := len(points)

		for _, index := range ring {
			for _, offset := range g.topology.offsets(index) {
				next := index.Add(offset)
				if !g.Contains(next) || held[g.slot(next)] {
					continue
				}

				held[g.slot(next)] = true
				points = append(points, next)
			}
		}

		ring = points[added:]
	}

	return container.SetFrom(points)
}

// growLen returns how many indices Grow can gather at most, so it allocates once: the region and
// the cells of the grid in its bounds widened by n, a step moving an index by at most one in each
// coordinate, or the range of n around each index where that is fewer.
func (g *Grid[T]) growLen(region Region, n int) int {
	low, high := region.At(0), region.At(region.Len()-1)
	outside := 0
	for index := range region.All() {
		low.Y, high.Y = min(low.Y, index.Y), max(high.Y, index.Y)
		if !g.Contains(index) {
			outside++
		}
	}

	size := g.Size()
	width := min(min(high.X, size.Width-1)+n, size.Width-1) - max(max(low.X, 0)-n, 0) + 1
	height := min(min(high.Y, size.Height-1)+n, size.Height-1) - max(max(low.Y, 0)-n, 0) + 1

	return min(outside+max(width, 0)*max(height, 0), region.Len()*g.topology.rangeLen(n))
}

// Shrink returns the region worn away by n steps, its border removed n times over. It returns
// the region itself for an n of zero or less.
func (g *Grid[T]) Shrink(region Region, n int) Region {
	for step := 0; step < n && !region.IsEmpty(); step++ {
		region = region.Difference(g.Border(region))
	}

	return region
}

// IsConnected reports whether every index of the region is reached from every other by steps
// between neighbors inside it. The empty region is connected.
func (g *Grid[T]) IsConnected(region Region) bool {
	if region.Len() <= 1 {
		return true
	}

	return len(g.component(region, 0, make([]bool, region.Len()), make([]int, 0, region.Len()))) == region.Len()
}

// Components returns the connected pieces of the region, none adjacent to another, ordered by
// their first index, and nil for the empty region.
func (g *Grid[T]) Components(region Region) []Region {
	var components []Region

	visited := make([]bool, region.Len())
	members := make([]int, 0, region.Len())
	for i := range region.Len() {
		if visited[i] {
			continue
		}

		members = g.component(region, i, visited, members[:0])
		slices.Sort(members)

		points := make([]Index, len(members))
		for j, member := range members {
			points[j] = region.At(member)
		}

		components = append(components, container.SetFrom(points))
	}

	return components
}

// walkBorder visits the indices of the region with a neighbor outside it, in order. The
// neighbors at one step of indices of one parity come in order as the indices do, so a cursor for
// each step and parity only moves forward and no neighbor is searched for.
func (g *Grid[T]) walkBorder(region Region, visit func(Index)) {
	var cursors [2][8]int

	for i := range region.Len() {
		index := region.At(i)
		parity := &cursors[g.topology.parity(index)]

		for step, offset := range g.topology.offsets(index) {
			next := index.Add(offset)
			if !g.Contains(next) {
				visit(index)

				break
			}

			parity[step] = seek(region, parity[step], next)
			if parity[step] == region.Len() || region.At(parity[step]) != next {
				visit(index)

				break
			}
		}
	}
}

// seek returns the first place from the given one whose index of the region does not come
// before the index, or the length of the region where every one does.
func seek(region Region, from int, index Index) int {
	for from < region.Len() && region.At(from).Compare(index) < 0 {
		from++
	}

	return from
}

// component appends to members the places, among the sorted indices of the region, of the
// indices connected to the one at the given place, marking each in visited.
func (g *Grid[T]) component(region Region, from int, visited []bool, members []int) []int {
	members = append(members, from)
	visited[from] = true

	for next := 0; next < len(members); next++ {
		index := region.At(members[next])

		for _, offset := range g.topology.offsets(index) {
			if neighbor, found := region.Index(index.Add(offset)); found && !visited[neighbor] {
				visited[neighbor] = true
				members = append(members, neighbor)
			}
		}
	}

	return members
}

// slot returns the place of an index inside the grid among its cells, row by row.
func (g *Grid[T]) slot(index Index) int {
	return index.X + index.Y*g.Width()
}

// Distance returns the number of steps between two indices, whether or not they lie in the
// grid.
func (g *Grid[T]) Distance(from, to Index) int {
	return g.topology.distance(from, to)
}

// Line returns the indices of the straight line from one index to the other, both included,
// each a neighbor of the one before. Unlike Ring and Spiral it is measured between any two
// indices, whether or not they lie in the grid, and between two cells on a zigzag edge of a
// hexagonal grid it may pass through an index outside it.
func (g *Grid[T]) Line(from, to Index) []Index {
	return slices.AppendSeq(make([]Index, 0, g.topology.distance(from, to)+1), g.LineSeq(from, to))
}

// LineSeq returns an iterator over the indices of Line, in the same order.
func (g *Grid[T]) LineSeq(from, to Index) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.topology.walkLine(from, to, yield)
	}
}

// HasLineOfSight reports whether from sees to past the cells blocked reports, asking it only
// about cells of the grid.
func (g *Grid[T]) HasLineOfSight(from, to Index, blocked func(Cell[T]) bool) bool {
	return g.Contains(from) && g.Contains(to) && g.topology.sees(from, to, g.blockedIndex(blocked))
}

// FieldOfView returns the cells of Range the index sees past the cells blocked reports, asking it
// about each cell at most once. A blocked cell in sight is in the result, and the cell of the
// index is never asked about.
func (g *Grid[T]) FieldOfView(index Index, radius int, blocked func(Cell[T]) bool) Region {
	if radius < 0 || !g.Contains(index) {
		return Region{}
	}

	radius = g.clampRadius(index, radius)
	points := g.gatherRange(index, radius)

	// Only where a cell was refused can anything be hidden, so only then is sight looked for.
	marks := askSight(index, radius, points, g.blockedIndex(blocked))
	if marks.isEmpty() {
		return container.SetFrom(points)
	}

	return container.SetFrom(g.keepInSight(points, index, radius, marks))
}

// FieldOfViewSeq returns an iterator over the indices of FieldOfView, in no order to rely on.
func (g *Grid[T]) FieldOfViewSeq(index Index, radius int, blocked func(Cell[T]) bool) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		g.walkFieldOfView(index, radius, blocked, yield)
	}
}

// keepInSight returns the indices center sees. It takes the marks by value, so only a range
// refused a cell puts them on the heap.
func (g *Grid[T]) keepInSight(indices []Index, center Index, radius int, marks sightMarks) []Index {
	g.topology.sight(center, radius, indices, &marks)

	return marks.keepSeen(indices)
}

// walkFieldOfView yields the indices of FieldOfView as it finds them and reports whether it
// yielded them all.
func (g *Grid[T]) walkFieldOfView(index Index, radius int, blocked func(Cell[T]) bool, yield func(Index) bool) bool {
	if radius < 0 || !g.Contains(index) {
		return true
	}

	return g.topology.walkFieldOfView(index, g.clampRadius(index, radius), g.blockedIndex(blocked), func(found Index) bool {
		return !g.Contains(found) || yield(found)
	})
}

// blockedIndex returns blocked over indices, nil where it is nil. What lies outside the grid
// blocks nothing, since nothing stands there.
func (g *Grid[T]) blockedIndex(blocked func(Cell[T]) bool) func(Index) bool {
	if blocked == nil {
		return nil
	}

	return func(index Index) bool {
		return g.Contains(index) && blocked(g.Cell(index))
	}
}

// Path returns the path of PathAStar from start to goal, both included, or nil where none is
// found. A cost below one per step can make the path costlier than the cheapest. It panics for a
// cost that is negative or NaN.
func (g *Grid[T]) Path(start, goal Index, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) []Index {
	work := takeScratch()
	defer work.release()

	return work.pathTo(g.astar(work, start, goal, passable, cost), goal)
}

// PathBreadthFirst returns the path of the fewest steps from start to goal, both included,
// or nil where none is found.
func (g *Grid[T]) PathBreadthFirst(start, goal Index, passable func(Cell[T]) bool) []Index {
	work := takeScratch()
	defer work.release()

	return work.pathTo(g.breadthFirstSearch(work, []Index{start}, &goal, math.Inf(1), passable), goal)
}

// PathUniformCost returns the cheapest path from start to goal, both included, or nil where
// none is found. Uniform cost search is also known as Dijkstra's algorithm. It panics for a
// cost that is negative or NaN.
func (g *Grid[T]) PathUniformCost(start, goal Index, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) []Index {
	work := takeScratch()
	defer work.release()

	return work.pathTo(g.uniformCostSearch(work, []Index{start}, &goal, math.Inf(1), passable, cost), goal)
}

// PathGreedyBestFirst returns a path from start to goal, both included, or nil where none is
// found, heading for the cell nearest to the goal at every step. The path is not always the
// shortest.
func (g *Grid[T]) PathGreedyBestFirst(start, goal Index, passable func(Cell[T]) bool) []Index {
	work := takeScratch()
	defer work.release()

	return work.pathTo(g.greedyBestFirstSearch(work, start, goal, passable), goal)
}

// PathAStar returns a path from start to goal, both included, or nil where none is found. The
// path is the cheapest where every step costs at least one; a cheaper step can make it costlier.
// It panics for a cost that is negative or NaN.
func (g *Grid[T]) PathAStar(start, goal Index, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) []Index {
	work := takeScratch()
	defer work.release()

	return work.pathTo(g.astar(work, start, goal, passable, cost), goal)
}

// Field returns the field of every cell reached from start, with the cheapest way to each. It
// panics for a cost that is negative or NaN.
func (g *Grid[T]) Field(start Index, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) Field {
	work := takeScratch()
	defer work.release()

	if cost == nil {
		return g.breadthFirstSearch(work, []Index{start}, nil, math.Inf(1), passable)
	}

	return g.uniformCostSearch(work, []Index{start}, nil, math.Inf(1), passable, cost)
}

// FieldBreadthFirst returns the field of every cell reached from start, with the fewest
// steps to each, whatever a step costs.
func (g *Grid[T]) FieldBreadthFirst(start Index, passable func(Cell[T]) bool) Field {
	work := takeScratch()
	defer work.release()

	return g.breadthFirstSearch(work, []Index{start}, nil, math.Inf(1), passable)
}

// FieldUniformCost returns the field of every cell reached from start, with the cheapest
// way to each. Uniform cost search is also known as Dijkstra's algorithm. It panics for a cost
// that is negative or NaN.
func (g *Grid[T]) FieldUniformCost(start Index, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) Field {
	work := takeScratch()
	defer work.release()

	return g.uniformCostSearch(work, []Index{start}, nil, math.Inf(1), passable, cost)
}

// FieldFrom returns the field of every cell reached from the starts, with the cheapest way to
// each from the nearest of them; of several as near, any one. A start outside the grid or not
// passable is left out. It panics for a cost that is negative or NaN.
func (g *Grid[T]) FieldFrom(starts Region, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) Field {
	work := takeScratch()
	defer work.release()

	if cost == nil {
		return g.breadthFirstSearch(work, starts.Elements(), nil, math.Inf(1), passable)
	}

	return g.uniformCostSearch(work, starts.Elements(), nil, math.Inf(1), passable, cost)
}

// Reachable returns the field of the cells reached from start for at most budget, the search
// walking no further, with the cheapest way to each. A nil cost makes the budget a number of
// steps. It is empty for a negative budget or a NaN, and it panics for a cost that is negative
// or NaN.
func (g *Grid[T]) Reachable(start Index, budget float64, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) Field {
	if budget < 0 || math.IsNaN(budget) {
		return Field{}
	}

	work := takeScratch()
	defer work.release()

	if cost == nil {
		return g.breadthFirstSearch(work, []Index{start}, nil, budget, passable)
	}

	return g.uniformCostSearch(work, []Index{start}, nil, budget, passable, cost)
}

// breadthFirstSearch walks outward from the starts a ring at a time, to the goal where one is
// given and no more steps than the budget. Its queue holds the nodes of the ring it walks and of
// the next, never every node reached.
func (g *Grid[T]) breadthFirstSearch(work *scratch, starts []Index, goal *Index, budget float64, passable func(Cell[T]) bool) Field {
	passable = orAny(passable)

	if goal != nil && !g.admits(*goal, passable) {
		return Field{}
	}

	queue := work.queue()
	field := g.seedField(work, starts, goal, budget, false, goal != nil, passable, queue)
	if queue.IsEmpty() || (goal != nil && field.Contains(*goal)) {
		return field
	}

	for steps := 1; !queue.IsEmpty() && float64(steps) <= budget; steps++ {
		for range queue.Len() {
			current, _ := queue.PopFront()

			for _, offset := range g.topology.offsets(current.index) {
				next := current.index.Add(offset)
				if !g.Contains(next) {
					continue
				}

				reached, beside := field.slotBeside(next, current)
				if !beside {
					reached = field.claim(next)
				}
				if field.reaches(reached) || !passable(g.Cell(next)) {
					continue
				}

				field.reach(reached, current.slot)
				if goal != nil && next == *goal {
					return field
				}

				queue.PushBack(node{next, reached})
			}
		}
	}

	return field
}

// uniformCostSearch expands the cheapest cell reached so far from the starts, to the goal where
// one is given and no further than the budget.
func (g *Grid[T]) uniformCostSearch(work *scratch, starts []Index, goal *Index, budget float64, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) Field {
	passable = orAny(passable)

	if goal != nil && !g.admits(*goal, passable) {
		return Field{}
	}

	seeded := work.queue()
	field := g.seedField(work, starts, goal, budget, cost != nil, true, passable, seeded)

	open := work.frontier(cost == nil, 0)
	for _, start := range seeded.All() {
		open.push(start.slot, 0, 0)
	}

	for open.len() > 0 {
		item := open.pop()
		slot := item.slot
		paid := field.cost(slot)
		if item.priority > paid {
			continue
		}

		current := field.index(slot)
		if goal != nil && current == *goal {
			break
		}

		for _, offset := range g.topology.offsets(current) {
			next := current.Add(offset)
			if !g.Contains(next) || !passable(g.Cell(next)) {
				continue
			}
			to, beside := field.slotBeside(next, node{current, slot})
			if !beside {
				to = field.claim(next)
			}

			reached := paid + g.stepCost(cost, current, next)
			if reached <= budget && field.improve(to, slot, reached) {
				open.push(to, reached, 0)
			}
		}
	}

	return field
}

// greedyBestFirstSearch expands the cell reached so far that is nearest to the goal.
func (g *Grid[T]) greedyBestFirstSearch(work *scratch, start, goal Index, passable func(Cell[T]) bool) Field {
	passable = orAny(passable)

	if !g.checkPath(start, goal, passable) {
		return Field{}
	}

	field := work.field(g.Size(), g.topology, start, false, true, g.searchRoom(start, &goal, math.Inf(1)))
	slot := field.seed(start)
	if start == goal {
		return field
	}

	open := work.frontier(false, 0)
	open.push(slot, 0, 0)

	for open.len() > 0 {
		slot := open.pop().slot
		current := field.index(slot)

		for _, offset := range g.topology.offsets(current) {
			next := current.Add(offset)
			if !g.Contains(next) {
				continue
			}

			reached, beside := field.slotBeside(next, node{current, slot})
			if !beside {
				reached = field.claim(next)
			}
			if field.reaches(reached) || !passable(g.Cell(next)) {
				continue
			}

			field.reach(reached, slot)
			if next == goal {
				return field
			}

			open.push(reached, g.heuristic(next, goal), 0)
		}
	}

	return field
}

// astar expands the cell whose cost so far and distance to the goal sum to the least.
func (g *Grid[T]) astar(work *scratch, start, goal Index, passable func(Cell[T]) bool, cost func(current, next Cell[T]) float64) Field {
	passable = orAny(passable)

	if !g.checkPath(start, goal, passable) {
		return Field{}
	}

	field := work.field(g.Size(), g.topology, start, cost != nil, true, g.searchRoom(start, &goal, math.Inf(1)))

	remaining, square := g.Distance(start, goal), !g.topology.isHex()
	open := work.frontier(cost == nil, float64(remaining))
	open.push(field.seed(start), float64(remaining), int32(remaining))

	for open.len() > 0 {
		item := open.pop()
		slot := item.slot
		paid := field.cost(slot)
		if item.priority > paid+float64(item.tie) {
			continue
		}

		current := field.index(slot)
		if current == goal {
			break
		}

		for _, offset := range g.topology.offsets(current) {
			next := current.Add(offset)
			if !g.Contains(next) || !passable(g.Cell(next)) {
				continue
			}
			to, beside := field.slotBeside(next, node{current, slot})
			if !beside {
				to = field.claim(next)
			}

			reached := paid + g.stepCost(cost, current, next)
			if field.improve(to, slot, reached) {
				remaining := g.heuristicSteps(next, goal, square)
				open.push(to, reached+float64(remaining), int32(remaining))
			}
		}
	}

	return field
}

// stepCost returns what a step from current to next costs, one where cost is nil.
func (g *Grid[T]) stepCost(cost func(current, next Cell[T]) float64, current, next Index) float64 {
	if cost == nil {
		return 1
	}

	return g.weighStep(cost, current, next)
}

// weighStep returns what cost charges for a step from current to next, apart from stepCost so
// that stepCost is small enough to inline.
func (g *Grid[T]) weighStep(cost func(current, next Cell[T]) float64, current, next Index) float64 {
	return checkedCost(cost, g.Cell(current), g.Cell(next))
}

// seedField returns a field holding the starts inside the grid that passable admits, with their
// nodes pushed to the back of queue, and the empty field where it admits none. The field makes room at
// first around the first of them.
func (g *Grid[T]) seedField(work *scratch, starts []Index, goal *Index, budget float64, weighted, linked bool, passable func(Cell[T]) bool, queue *container.Deque[node]) Field {
	var field Field
	for _, start := range starts {
		if !g.admits(start, passable) {
			continue
		}
		if field.IsEmpty() {
			field = work.field(g.Size(), g.topology, start, weighted, linked, g.searchRoom(start, goal, budget))
		}

		queue.PushBack(node{start, field.seed(start)})
	}

	return field
}

// searchRoom returns the number of chunks a search from start is expected to touch, for the
// room its field makes at first: those within the budget where it is finite, twice those a
// straight way to the goal crosses where one is given, and every chunk of the grid otherwise. A
// search to a goal mostly walks a band toward it, so room for the whole grid would be zeroed and
// never used; one that strays further grows its field.
func (g *Grid[T]) searchRoom(start Index, goal *Index, budget float64) int {
	if !math.IsInf(budget, 1) {
		radius := int(min(budget, float64(g.Width()+g.Height())))
		across := (min(start.X+radius, g.Width()-1) >> chunkShift) - (max(start.X-radius, 0) >> chunkShift) + 1
		down := (min(start.Y+radius, g.Height()-1) >> chunkShift) - (max(start.Y-radius, 0) >> chunkShift) + 1

		return across * down
	}
	if goal != nil {
		return 2 * (geom.Abs(goal.X>>chunkShift-start.X>>chunkShift) + geom.Abs(goal.Y>>chunkShift-start.Y>>chunkShift) + 1)
	}

	return math.MaxInt
}

// heuristicSteps returns the steps from current to goal, measured inline where the cells are
// square, since A* measures them at every cell it reaches.
func (g *Grid[T]) heuristicSteps(current, goal Index, square bool) int {
	if square {
		return g.topology.squareDistance(current, goal)
	}

	return g.Distance(current, goal)
}

// heuristic returns the least a path from current to goal can cost at one per step.
func (g *Grid[T]) heuristic(current, goal Index) float64 {
	return float64(g.Distance(current, goal))
}

// checkPath reports whether a search can start: the start and the goal are inside the grid and
// passable.
func (g *Grid[T]) checkPath(start, goal Index, passable func(Cell[T]) bool) bool {
	return g.admits(start, passable) && g.admits(goal, passable)
}

// admits reports whether the index is that of a cell of the grid that passable admits.
func (g *Grid[T]) admits(index Index, passable func(Cell[T]) bool) bool {
	return g.Contains(index) && passable(g.Cell(index))
}

// Contains reports whether the index is that of a cell of the grid.
func (g *Grid[T]) Contains(index Index) bool {
	return g.cells.Contains(index)
}

// MarshalJSON implements json.Marshaler with the kind of the grid, the movement of a square one,
// its cell scale and origin, and its size and values.
func (g Grid[T]) MarshalJSON() ([]byte, error) {
	var movement *Movement
	if !g.topology.isHex() {
		movement = &g.topology.movement
	}

	return json.Marshal(struct {
		Kind      kind                    `json:"k"`
		Movement  *Movement               `json:"m,omitempty"`
		CellScale geom.Size[float64]      `json:"c"`
		Origin    geom.Point[float64]     `json:"o"`
		Cells     container.Array[T, int] `json:"v"`
	}{g.layout.kind, movement, g.layout.cellScale, g.layout.origin, g.cells})
}

// UnmarshalJSON implements json.Unmarshaler, replacing the grid, a zero one too, with the one
// MarshalJSON wrote, and reading null as nothing. It returns an error for what no constructor
// builds, and leaves the grid as it was on an error.
func (g *Grid[T]) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var decoded struct {
		Kind      kind                    `json:"k"`
		Movement  Movement                `json:"m"`
		CellScale geom.Size[float64]      `json:"c"`
		Origin    geom.Point[float64]     `json:"o"`
		Cells     container.Array[T, int] `json:"v"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	if decoded.Kind.sides() == 4 && decoded.Movement.IsNone() {
		return fmt.Errorf("%w %s for square cells", ErrUnknownMovement, decoded.Movement)
	}

	if err := checkCellScale(decoded.CellScale); err != nil {
		return err
	}

	*g = Grid[T]{
		cells:    decoded.Cells,
		layout:   newLayout(decoded.Kind, decoded.Cells.Size(), decoded.CellScale, decoded.Origin),
		topology: newTopology(decoded.Kind, decoded.Movement),
	}

	return nil
}

// Snapshot passes the state of the grid to visit, as the package doc says: the values of its
// cells, then its layout, which MoveTo and Rescale change.
func (g *Grid[T]) Snapshot(visit func(pointer any)) {
	g.cells.Snapshot(visit)
	visit(&g.layout)
}
