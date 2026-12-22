package grid

import (
	"fmt"
	"iter"
	"math"
	"slices"

	geom "github.com/gravitton/geometry"
)

// Square is an index of a square grid, with the lattice queries [geom.Point] does not have: the
// neighbors, ranges, rings and lines around it and the sight from it. A method whose answer
// depends on which cells are adjacent takes the [Movement].
type Square geom.Point[int]

// Sq is shorthand for Square{x, y}.
func Sq(x, y int) Square {
	return Square{X: x, Y: y}
}

// SqFromChunkIndex returns the square within radius of the origin under the movement whose
// ChunkIndex is index, so it undoes ChunkIndex on a square ChunkLocal returns. An index outside
// [0, RangeLen(radius, movement)) wraps into it. It panics for a negative radius and for a
// movement outside the constants.
func SqFromChunkIndex(index, radius int, movement Movement) Square {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	side, slot := 2*radius+1, geom.FloorMod(index, RangeLen(radius, movement))

	return Square{X: slot % side, Y: slot / side}.ChunkLocal(radius, movement)
}

// ParseSquare returns the square in the form String prints, and an error for any other string.
// Each coordinate is an integer geom.Parse accepts; a fractional one is an error, not rounded.
func ParseSquare(s string) (Square, error) {
	point, err := geom.ParsePoint[int](s)
	if err != nil {
		return Square{}, fmt.Errorf("grid: invalid square: %w", err)
	}

	return Square(point), nil
}

// RangeLen returns the length of Square.Range for the radius under the movement
// (1+2r(r+1) cardinal, (2r+1)² diagonal), one for a movement outside the constants and zero
// for a negative radius.
func RangeLen(radius int, movement Movement) int {
	count := movement.neighborsLen()
	if radius < 0 {
		return 0
	}

	return 1 + count*radius*(radius+1)/2
}

// RingLen returns the length of Square.Ring for the radius under the movement (4r cardinal, 8r
// diagonal), one for a zero radius, and zero for a negative one and for a movement outside the
// constants past zero.
func RingLen(radius int, movement Movement) int {
	count := movement.neighborsLen()

	switch {
	case radius < 0:
		return 0
	case radius == 0:
		return 1
	default:
		return count * radius
	}
}

// SectorLen returns the length of Sector for the radius, the turns and the movement, of n
// directions (r+t·r(r+1)/2, less ⌈r/2⌉ for odd t, and n·r(r+1)/2 from n turns on), and zero for a
// negative radius or negative turns and for a movement outside the constants.
func SectorLen(radius, turns int, movement Movement) int {
	count := movement.neighborsLen()
	if radius < 0 || turns < 0 || count == 0 {
		return 0
	}
	if turns >= count {
		return count * radius * (radius + 1) / 2
	}

	length := radius + turns*radius*(radius+1)/2
	if turns%2 == 1 {
		return length - (radius+1)/2
	}

	return length
}

// Length returns the number of steps from the origin to s under the movement. It panics for a
// movement outside the constants.
func (s Square) Length(movement Movement) int {
	return movement.Distance(geom.Point[int]{}, s.Point())
}

// Turn returns s turned about the origin by steps quarter-turns of increasing angle; negative
// steps go the other way.
func (s Square) Turn(steps int) Square {
	switch ((steps % 4) + 4) % 4 {
	case 1:
		return Square{X: -s.Y, Y: s.X}
	case 2:
		return Square{X: -s.X, Y: -s.Y}
	case 3:
		return Square{X: s.Y, Y: -s.X}
	default:
		return s
	}
}

// TurnAround returns s turned about pivot by steps quarter-turns of increasing angle; negative
// steps go the other way.
func (s Square) TurnAround(pivot Index, steps int) Square {
	turned := Square{X: s.X - pivot.X, Y: s.Y - pivot.Y}.Turn(steps)

	return Square{X: turned.X + pivot.X, Y: turned.Y + pivot.Y}
}

// ReflectX returns s reflected across the x-axis, its row negated.
func (s Square) ReflectX() Square {
	return Square{X: s.X, Y: -s.Y}
}

// ReflectY returns s reflected across the y-axis, its column negated.
func (s Square) ReflectY() Square {
	return Square{X: -s.X, Y: s.Y}
}

// Chunk returns the chunk of radius holding s under the movement, as a square of the coarser grid
// that tiles this one with the ranges of radius around the centers ChunkCenter returns. Every
// square lies in exactly one chunk, and a zero radius returns s itself. It panics for a negative
// radius and for a movement outside the constants.
func (s Square) Chunk(radius int, movement Movement) Square {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	switch movement {
	case MovementCardinal:
		area := RangeLen(radius, movement)
		x, y := (radius+1)*s.X+radius*s.Y, (radius+1)*s.Y-radius*s.X

		return Square{X: geom.FloorDiv(2*x+area, 2*area), Y: geom.FloorDiv(2*y+area, 2*area)}
	case MovementDiagonal:
		side := 2*radius + 1

		return Square{X: geom.FloorDiv(s.X+radius, side), Y: geom.FloorDiv(s.Y+radius, side)}
	default:
		panic(movement.unknown())
	}
}

// ChunkCenter returns the center of the chunk s stands for in the coarser grid of radius under the
// movement, as a square of this grid, so Chunk of the result is s. The centers are the sums of
// whole multiples of (r+1, r) and its quarter-turn under MovementCardinal, and of (2r+1, 0) and its
// quarter-turn under MovementDiagonal, and a zero radius returns s itself. It panics for a negative
// radius and for a movement outside the constants.
func (s Square) ChunkCenter(radius int, movement Movement) Square {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	switch movement {
	case MovementCardinal:
		return Square{X: s.X*(radius+1) - s.Y*radius, Y: s.X*radius + s.Y*(radius+1)}
	case MovementDiagonal:
		side := 2*radius + 1

		return Square{X: s.X * side, Y: s.Y * side}
	default:
		panic(movement.unknown())
	}
}

// ChunkLocal returns s relative to the center of its chunk of radius under the movement, a square
// within radius of the origin, so it wraps a square into the range of a map that wraps around. It
// panics for a negative radius and for a movement outside the constants.
func (s Square) ChunkLocal(radius int, movement Movement) Square {
	center := s.Chunk(radius, movement).ChunkCenter(radius, movement)

	return Square{X: s.X - center.X, Y: s.Y - center.Y}
}

// ChunkIndex returns the index of s within its chunk of radius under the movement, in
// [0, RangeLen(radius, movement)) and zero at the center, every square of a chunk a different one,
// so a chunk or a map that wraps around stores its squares in a slice of RangeLen(radius,
// movement). It is the same for every square with the same ChunkLocal. It panics for a negative
// radius and for a movement outside the constants.
func (s Square) ChunkIndex(radius int, movement Movement) int {
	if radius < 0 {
		panic(fmt.Errorf("%w %d", ErrNegativeChunkRadius, radius))
	}

	side := 2*radius + 1

	switch movement {
	case MovementCardinal:
		return geom.FloorMod(s.X+side*s.Y, RangeLen(radius, movement))
	case MovementDiagonal:
		return geom.FloorMod(s.X, side) + side*geom.FloorMod(s.Y, side)
	default:
		panic(movement.unknown())
	}
}

// Neighbor returns the index one step from s in the direction, and s itself for
// geom.DirectionNone.
func (s Square) Neighbor(direction geom.Direction) Square {
	return Square(s.Point().Add(direction.Offset[int]()))
}

// Neighbors returns the indices adjacent to s under the movement, by increasing angle from the
// one to the right, and nil for a movement outside the constants.
func (s Square) Neighbors(movement Movement) []Index {
	count := movement.neighborsLen()
	if count == 0 {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, count), s.NeighborsSeq(movement))
}

// NeighborsSeq returns an iterator over the indices of Neighbors, in the same order.
func (s Square) NeighborsSeq(movement Movement) iter.Seq[Index] {
	return s.RingSeq(1, movement)
}

// Range returns the indices within radius of s under the movement, s included, in the order of
// a region: a diamond for MovementCardinal, a square for MovementDiagonal and s alone for a
// movement outside the constants. It returns nil for a negative radius.
func (s Square) Range(radius int, movement Movement) []Index {
	size := RangeLen(radius, movement)
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, size), s.RangeSeq(radius, movement))
}

// RangeSeq returns an iterator over the indices of Range, in the same order.
func (s Square) RangeSeq(radius int, movement Movement) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.within(radius, movement, geom.Pt(math.MinInt, math.MinInt), geom.Pt(math.MaxInt, math.MaxInt), yield)
	}
}

// within yields the indices within radius of s that lie from low to high on both axes, column
// by column, each as far up and down as the movement reaches, and reports whether it yielded
// them all. Without a movement it reaches s alone.
func (s Square) within(radius int, movement Movement, low, high Index, yield func(Index) bool) bool {
	if movement.IsNone() {
		radius = min(radius, 0)
	}

	for x := max(s.X-radius, low.X); x <= min(s.X+radius, high.X); x++ {
		reach := radius
		if movement == MovementCardinal {
			reach -= geom.Abs(x - s.X)
		}

		for y := max(s.Y-reach, low.Y); y <= min(s.Y+reach, high.Y); y++ {
			if !yield(geom.Pt(x, y)) {
				return false
			}
		}
	}

	return true
}

// Ring returns the indices at exactly radius steps from s under the movement, by increasing
// angle from the one to the right, so the ring of radius one is Neighbors. It returns nil for a
// negative radius, s alone for a zero one, and none past zero for a movement outside the
// constants.
func (s Square) Ring(radius int, movement Movement) []Index {
	size := RingLen(radius, movement)
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, size), s.RingSeq(radius, movement))
}

// RingSeq returns an iterator over the indices of Ring, in the same order.
func (s Square) RingSeq(radius int, movement Movement) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.ring(radius, movement, yield)
	}
}

// ring yields the indices at radius steps from s, walking from each neighbor step scaled by
// radius toward the next, and reports whether it yielded them all.
func (s Square) ring(radius int, movement Movement, yield func(Index) bool) bool {
	if radius < 0 {
		return true
	}
	if radius == 0 {
		return yield(s.Point())
	}

	corners, count := movement.corners(), movement.neighborsLen()
	offsets := corners[:count]

	for i, corner := range offsets {
		next := offsets[(i+1)%len(offsets)]

		for j := range radius {
			if !yield(geom.Pt(s.X+corner.X*radius+(next.X-corner.X)*j, s.Y+corner.Y*radius+(next.Y-corner.Y)*j)) {
				return false
			}
		}
	}

	return true
}

// Spiral returns the indices within radius of s along both axes as one line of steps, each an edge
// neighbor of the one before: s, then square ring by square ring outward from the index to the
// right, by increasing angle. It holds the indices of the diagonal Range, so by the steps of the
// cardinal movement it is not nearest first. It returns nil for a negative radius.
func (s Square) Spiral(radius int) []Index {
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, RangeLen(radius, MovementDiagonal)), s.SpiralSeq(radius))
}

// SpiralSeq returns an iterator over the indices of Spiral, in the same order.
func (s Square) SpiralSeq(radius int) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.spiral(radius, yield)
	}
}

// spiral yields the indices of Spiral and reports whether it yielded them all. Every ring is
// entered by a step to the right from the up-right corner of the one before, and ends on its own.
func (s Square) spiral(radius int, yield func(Index) bool) bool {
	if radius < 0 {
		return true
	}

	at := s.Point()
	if !yield(at) {
		return false
	}

	for distance := 1; distance <= radius; distance++ {
		side := 2 * distance
		for _, run := range [...]struct {
			direction geom.Direction
			steps     int
		}{
			{geom.DirectionRight, 1},
			{geom.DirectionDown, side - 1},
			{geom.DirectionLeft, side},
			{geom.DirectionUp, side},
			{geom.DirectionRight, side},
		} {
			step := run.direction.Offset[int]()
			for range run.steps {
				at = at.Add(step)
				if !yield(at) {
					return false
				}
			}
		}
	}

	return true
}

// Circle returns the indices whose centers lie within radius of the center of s, s included, in
// the order of a region. The radius is Euclidean, in the units where neighbors across an edge are
// one apart, and an index is in when the square root of its squared distance, as math.Sqrt rounds
// it, is at most the radius. It returns nil for a negative radius, and panics for a NaN or
// infinite one.
func (s Square) Circle(radius float64) []Index {
	limit := circleLimit(radius)
	if limit < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, circleLen(limit)), s.CircleSeq(radius))
}

// CircleSeq returns an iterator over the indices of Circle, in the same order. It panics for a
// NaN or infinite radius when the walk starts.
func (s Square) CircleSeq(radius float64) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.circle(radius, yield)
	}
}

// circle yields the indices of Circle column by column and reports whether it yielded them all.
func (s Square) circle(radius float64, yield func(Index) bool) bool {
	limit := circleLimit(radius)
	if limit < 0 {
		return true
	}

	width := circleReach(limit, 0)
	for x := -width; x <= width; x++ {
		reach := circleReach(limit, x)
		for y := -reach; y <= reach; y++ {
			if !yield(geom.Pt(s.X+x, s.Y+y)) {
				return false
			}
		}
	}

	return true
}

// Sector returns the indices within radius of s and within turns steps between the directions of
// the movement about the direction, half of them either side, both borders included, ring by ring
// outward, by increasing angle in each ring. Zero turns is the ray along the direction, and as
// many turns as the movement has directions the whole range, each ring from the index opposite
// the direction. Two sectors of one turn about neighboring directions share the indices on their
// border. s itself is left out, so it returns nil for a radius under one, for negative turns and
// for a direction that is not one of the movement.
func (s Square) Sector(radius int, direction geom.Direction, turns int, movement Movement) []Index {
	if radius < 1 || turns < 0 || !movement.Contains(direction) {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, SectorLen(radius, turns, movement)), s.SectorSeq(radius, direction, turns, movement))
}

// SectorSeq returns an iterator over the indices of Sector, in the same order.
func (s Square) SectorSeq(radius int, direction geom.Direction, turns int, movement Movement) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.sector(radius, direction, turns, movement, yield)
	}
}

// sector yields the indices of Sector and reports whether it yielded them all. A ring holds ring
// indices between two corners, so it walks turns·ring/2 of them either side of the corner of the
// direction, as hex.Hex.SectorSeq does around a ring of hexes.
func (s Square) sector(radius int, direction geom.Direction, turns int, movement Movement, yield func(Index) bool) bool {
	if turns < 0 || !movement.Contains(direction) {
		return true
	}

	corners, count, axis := movement.corners(), movement.neighborsLen(), movement.side(direction)

	turns = min(turns, count)
	for ring := 1; ring <= radius; ring++ {
		reach, length := turns*ring/2, count*ring
		start := (axis*ring - reach + length) % length
		side, step := start/ring, start%ring

		for range min(2*reach+1, length) {
			corner, next := corners[side], corners[(side+1)%count]
			if !yield(geom.Pt(s.X+corner.X*ring+(next.X-corner.X)*step, s.Y+corner.Y*ring+(next.Y-corner.Y)*step)) {
				return false
			}

			step++
			if step == ring {
				side, step = (side+1)%count, 0
			}
		}
	}

	return true
}

// SectorContains reports whether the index is in Sector of the same radius, direction, turns and
// movement, without walking it.
func (s Square) SectorContains(radius int, direction geom.Direction, turns int, movement Movement, index Index) bool {
	if turns < 0 || !movement.Contains(direction) {
		return false
	}

	ring := s.DistanceTo(index, movement)
	if ring < 1 || ring > radius {
		return false
	}

	count := movement.neighborsLen()
	length, offset := count*ring, Square{X: index.X - s.X, Y: index.Y - s.Y}
	from := geom.FloorMod(offset.alongRing(ring, movement)-movement.side(direction)*ring, length)

	return min(from, length-from) <= min(turns, count)*ring/2
}

// alongRing returns how many steps of Ring from the index to the right of the origin the offset s
// lies, s being at radius ring under the movement, one of the constants.
func (s Square) alongRing(ring int, movement Movement) int {
	if movement == MovementCardinal {
		switch {
		case s.X > 0 && s.Y >= 0:
			return s.Y
		case s.Y > 0:
			return ring - s.X
		case s.X < 0:
			return 2*ring - s.Y
		default:
			return 3*ring + s.X
		}
	}

	switch {
	case s.X == ring && s.Y >= 0:
		return s.Y
	case s.Y == ring:
		return 2*ring - s.X
	case s.X == -ring:
		return 4*ring - s.Y
	case s.Y == -ring:
		return 6*ring + s.X
	default:
		return 8*ring + s.Y
	}
}

// circleLimit returns the largest squared distance an index of Circle may have, x²+y² of its
// offset, and -1 for a negative radius. One below the rounded square of the radius is surely
// within it, so the search only climbs to the rounded square root Circle promises.
func circleLimit(radius float64) int {
	if !geom.IsFinite(radius) {
		panic(fmt.Errorf("grid: %w %v", geom.ErrNonFinite, radius))
	}
	if radius < 0 {
		return -1
	}

	limit := max(int(radius*radius)-1, 0)
	for math.Sqrt(float64(limit+1)) <= radius {
		limit++
	}

	return limit
}

// circleLen returns the length of Circle for the limit of circleLimit, column by column.
func circleLen(limit int) int {
	length := 0
	width := circleReach(limit, 0)
	for x := -width; x <= width; x++ {
		length += 2*circleReach(limit, x) + 1
	}

	return length
}

// circleReach returns the largest |y| of the offsets in column x within the limit, the integer
// square root of limit-x². The square root of an integer this small floors exactly.
func circleReach(limit, x int) int {
	return int(math.Sqrt(float64(limit - x*x)))
}

// DistanceTo returns the number of steps from s to the index under the movement: the Manhattan
// distance for MovementCardinal, the Chebyshev distance for MovementDiagonal. It panics for a
// movement outside the constants.
func (s Square) DistanceTo(index Index, movement Movement) int {
	return movement.Distance(s.Point(), index)
}

// DirectionTo returns the direction of the movement nearest to the one from s to the index, and
// geom.DirectionNone for s itself and for a movement outside the constants. Under
// MovementCardinal an index on a diagonal answers the horizontal direction.
func (s Square) DirectionTo(index Index, movement Movement) geom.Direction {
	dx, dy := index.X-s.X, index.Y-s.Y

	switch {
	case dx == 0 && dy == 0, movement.IsNone():
		return geom.DirectionNone
	case movement == MovementDiagonal:
		return geom.DirectionFromAngle(math.Atan2(float64(dy), float64(dx)))
	case geom.Abs(dx) >= geom.Abs(dy) && dx > 0:
		return geom.DirectionRight
	case geom.Abs(dx) >= geom.Abs(dy):
		return geom.DirectionLeft
	case dy > 0:
		return geom.DirectionDown
	default:
		return geom.DirectionUp
	}
}

// LineTo returns the indices of the straight line from s to the index, both included, each a
// neighbor of the one before under the movement. It panics for a movement outside the constants.
func (s Square) LineTo(index Index, movement Movement) []Index {
	return slices.AppendSeq(make([]Index, 0, s.DistanceTo(index, movement)+1), s.LineToSeq(index, movement))
}

// LineToSeq returns an iterator over the indices of LineTo, in the same order. It panics, once
// ranged, for a movement outside the constants.
func (s Square) LineToSeq(index Index, movement Movement) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.line(index, movement, yield)
	}
}

// line yields the indices from s to the index and reports whether it yielded them all. Under a
// cardinal movement each step goes along the axis further behind the line, i and j counting the
// steps along each; under a diagonal one it is the Bresenham walk.
func (s Square) line(index Index, movement Movement, yield func(Index) bool) bool {
	if movement.IsNone() {
		panic(movement.unknown())
	}

	x, y := s.X, s.Y
	dx, dy := geom.Abs(index.X-x), geom.Abs(index.Y-y)
	sx, sy := geom.Sign(index.X-x), geom.Sign(index.Y-y)

	if !yield(geom.Pt(x, y)) {
		return false
	}

	if movement == MovementCardinal {
		for i, j := 0, 0; i < dx || j < dy; {
			if (1+2*i)*dy < (1+2*j)*dx {
				x += sx
				i++
			} else {
				y += sy
				j++
			}

			if !yield(geom.Pt(x, y)) {
				return false
			}
		}

		return true
	}

	for err := dx - dy; x != index.X || y != index.Y; {
		doubled := 2 * err
		if doubled > -dy {
			err -= dy
			x += sx
		}
		if doubled < dx {
			err += dx
			y += sy
		}

		if !yield(geom.Pt(x, y)) {
			return false
		}
	}

	return true
}

// HasLineOfSight reports whether s sees target past the indices blocked reports, asking it only
// about the indices the line passes and the two beside each corner it crosses. Where it crosses a
// corner it is stopped only when both cells beside it block, so a diagonal run of blockers is
// opaque and a single one is not. It differs from LineTo: a cell off the line can block it.
func (s Square) HasLineOfSight(target Index, blocked func(Index) bool) bool {
	return blocked == nil || s.hasLineOfSight(target, blocked)
}

// FieldOfView returns the indices of Range that HasLineOfSight sees past the indices blocked
// reports, ring by ring outward in the order of Ring, asking it about each index at most once. It
// returns nil for a negative radius.
func (s Square) FieldOfView(radius int, movement Movement, blocked func(Index) bool) []Index {
	if radius < 0 {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, RangeLen(radius, movement)), s.FieldOfViewSeq(radius, movement, blocked))
}

// FieldOfViewSeq returns an iterator over the indices of FieldOfView, in the same order.
func (s Square) FieldOfViewSeq(radius int, movement Movement, blocked func(Index) bool) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.fieldOfView(radius, movement, blocked, yield)
	}
}

// FieldOfViewSector returns the indices of Sector that HasLineOfSight sees past the indices blocked
// reports, in that order, asking it about each index at most once. It returns nil where Sector
// does.
func (s Square) FieldOfViewSector(radius int, direction geom.Direction, turns int, movement Movement, blocked func(Index) bool) []Index {
	if radius < 1 || turns < 0 || !movement.Contains(direction) {
		return nil
	}

	return slices.AppendSeq(make([]Index, 0, SectorLen(radius, turns, movement)), s.FieldOfViewSectorSeq(radius, direction, turns, movement, blocked))
}

// FieldOfViewSectorSeq returns an iterator over the indices of FieldOfViewSector, in the same
// order.
func (s Square) FieldOfViewSectorSeq(radius int, direction geom.Direction, turns int, movement Movement, blocked func(Index) bool) iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.fieldOfViewSector(radius, direction, turns, movement, blocked, yield)
	}
}

// fieldOfView yields the indices of FieldOfView as it walks them, asking about an index the
// first time a line passes it, and reports whether it yielded them all. Until a ring holds a
// refusal it asks about the ring whole and traces no line to it, since a line asks about no square
// beyond the ring of its end.
func (s Square) fieldOfView(radius int, movement Movement, blocked func(Index) bool, yield func(Index) bool) bool {
	if blocked == nil {
		for distance := 0; distance <= radius; distance++ {
			if !s.ring(distance, movement, yield) {
				return false
			}
		}

		return true
	}
	if radius < 0 || !yield(s.Point()) {
		return radius < 0
	}

	memo := newSightMemo(s.Point(), radius, blocked)
	refused := false

	for distance := 1; distance <= radius; distance++ {
		if !refused {
			s.ring(distance, movement, func(index Index) bool {
				refused = memo.has(index) || refused
				return true
			})
		}

		seen := s.ring(distance, movement, func(index Index) bool {
			return refused && !s.hasLineOfSight(index, memo.has) || yield(index)
		})
		if !seen {
			return false
		}
	}

	return true
}

// fieldOfViewSector yields the indices of Sector s sees as it walks them, asking about an index
// the first time a line passes it, and reports whether it yielded them all. Its memo covers the
// box of the sector alone, walked first.
func (s Square) fieldOfViewSector(radius int, direction geom.Direction, turns int, movement Movement, blocked func(Index) bool, yield func(Index) bool) bool {
	if blocked == nil || radius < 1 || turns < 0 || !movement.Contains(direction) {
		return s.sector(radius, direction, turns, movement, yield)
	}

	low, high := s.Point(), s.Point()
	s.sector(radius, direction, turns, movement, func(index Index) bool {
		low, high = geom.Pt(min(low.X, index.X), min(low.Y, index.Y)), geom.Pt(max(high.X, index.X), max(high.Y, index.Y))
		return true
	})

	// A line asks about no square outside the box of its ends.
	memo := newSightMemoOver(low, high, blocked)

	return s.sector(radius, direction, turns, movement, func(index Index) bool {
		return !s.hasLineOfSight(index, memo.has) || yield(index)
	})
}

// markSeen marks the candidates s sees past the cells the marks block.
func (s Square) markSeen(candidates []Index, marks *sightMarks) {
	for _, candidate := range candidates {
		if s.hasLineOfSight(candidate, marks.blocks) {
			marks.see(candidate)
		}
	}
}

// hasLineOfSight is the sight rule every form shares, asking blocked about the cells the line
// from s to target passes.
func (s Square) hasLineOfSight(target Index, blocked func(Index) bool) bool {
	// A Bresenham walk is not mirror-symmetric, so it always starts at the lower end; neither end
	// is asked about, so the swap changes nothing else.
	from, to := s.Point(), target
	if to.Compare(from) < 0 {
		from, to = to, from
	}

	x0, y0 := from.XY()
	x1, y1 := to.XY()

	// Starting at the lower end, the walk never steps back along x.
	dx, dy := x1-x0, geom.Abs(y1-y0)
	sy := geom.Sign(y1 - y0)

	x, y, err := x0, y0, dx-dy

	for {
		if x == x1 && y == y1 {
			return true
		}

		doubled := 2 * err
		stepX := doubled > -dy
		stepY := doubled < dx

		// Crossing a corner is stopped only when both cells beside it block.
		if stepX && stepY && blocked(geom.Pt(x+1, y)) && blocked(geom.Pt(x, y+sy)) {
			return false
		}

		if stepX {
			err -= dy
			x++
		}
		if stepY {
			err += dx
			y += sy
		}

		if x == x1 && y == y1 {
			return true
		}
		if blocked(geom.Pt(x, y)) {
			return false
		}
	}
}

// Point returns s as the geom.Point it is.
func (s Square) Point() geom.Point[int] {
	return geom.Point[int](s)
}

// String returns s as its coordinates: (x,y).
func (s Square) String() string {
	return s.Point().String()
}
