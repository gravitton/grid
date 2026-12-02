package grid

import (
	"math"

	geom "github.com/gravitton/geometry"
	hex "github.com/gravitton/hexagon"
)

// cover is the walk over the cells a segment of the world crosses, from the cell of its start,
// inside the grid or not. Where the segment ends where it was given to end, closed, the cell of
// its end closes the walk; where it ends only where the bounds cut it off, the walk stops at the
// last cell it crosses, so a ray leaving through a corner takes no cell it only touches there.
type cover struct {
	layout  *layout
	segment geom.Segment[float64]
	closed  bool
}

// walk yields the indices of the cells the segment crosses, in order along it.
func (c cover) walk(yield func(Index) bool) {
	switch c.layout.kind {
	case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
		c.hexes(yield)
	default:
		c.squares(yield)
	}
}

// bound returns the most cells the walk can yield. It steps only ahead along the segment, so
// between the cells of the two ends it takes at most a step along each axis per index of a
// square or a diamond, and on a hexagon a step per unit of the offset along the direction most
// ahead, whose two neighbors are the other directions the walk takes.
func (c cover) bound() int {
	first, last := c.layout.fromWorld(c.segment.Start), c.layout.fromWorld(c.segment.End)

	switch c.layout.kind {
	case kindHexFlatTop, kindHexFlatTopEven, kindHexPointyTop, kindHexPointyTopEven:
		system := c.layout.kind.system()
		delta := c.layout.hexFromWorld(c.segment.End).Subtract(c.layout.hexFromWorld(c.segment.Start))

		var ahead geom.Vector[int]
		best := math.Inf(-1)
		for _, step := range hex.DirectionOffsets() {
			if toward := cubeDot(delta, step); toward > best {
				ahead, best = step, toward
			}
		}

		return int(cubeDot(system.From(last).Subtract(system.From(first)).Float(), ahead)) + 1
	default:
		return geom.Abs(last.X-first.X) + geom.Abs(last.Y-first.Y) + 1
	}
}

// squares is walk for square and diamond cells, Amanatides and Woo's traversal of the fractional
// indices: each step crosses the edge the segment reaches first, both where it reaches a corner.
// Along an axis the segment leaves the cell at an index through the edge half an index past it,
// at a fraction of +Inf where it does not move along the axis.
func (c cover) squares(yield func(Index) bool) {
	start, end := c.layout.squareFromWorld(c.segment.Start), c.layout.squareFromWorld(c.segment.End)
	delta := end.Subtract(start)
	sign := geom.Vec(int(geom.Sign(delta.X)), int(geom.Sign(delta.Y)))
	last := c.layout.fromWorld(c.segment.End)

	for index := c.layout.fromWorld(c.segment.Start); ; {
		if !yield(index) || index == last {
			return
		}

		x, y := math.Inf(1), math.Inf(1)
		if sign.X != 0 {
			x = (float64(index.X) + math.Copysign(0.5, delta.X) - start.X) / delta.X
		}
		if sign.Y != 0 {
			y = (float64(index.Y) + math.Copysign(0.5, delta.Y) - start.Y) / delta.Y
		}

		if min(x, y) >= 1 {
			if !c.closed {
				return
			}

			index = last

			continue
		}

		if x <= y {
			index.X += sign.X
		}
		if y <= x {
			index.Y += sign.Y
		}
	}
}

// hexes is walk for hexagonal cells. A hex is where a point lies within half a step of its center
// toward every neighbor, a dot product of one in cube coordinates, so each step leaves a hex
// across the first such edge the segment reaches. Through a corner it enters the neighbor it heads
// into the faster, and along the edge between two the one that owns the middle of the edge.
func (c cover) hexes(yield func(Index) bool) {
	system := c.layout.kind.system()
	start, end := c.layout.hexFromWorld(c.segment.Start), c.layout.hexFromWorld(c.segment.End)
	delta := end.Subtract(start)
	last := end.Round()

	for current := start.Round(); ; {
		if !yield(system.To(current)) || current == last {
			return
		}

		offset := start.Subtract(current.Float())

		var first, second geom.Vector[int]
		crossing, speed, along := math.Inf(1), 0.0, false
		for _, step := range hex.DirectionOffsets() {
			toward := cubeDot(delta, step)
			if toward <= 0 {
				continue
			}

			switch at := (1 - cubeDot(offset, step)) / toward; {
			case at < crossing, at == crossing && toward > speed:
				first, crossing, speed, along = step, at, toward, false
			case at == crossing && toward == speed:
				second, along = step, true
			}
		}

		switch {
		case crossing >= 1 && !c.closed:
			return
		case crossing >= 1:
			current = last
		case along:
			current = hex.FracPt(float64(2*current.Q+first.X+second.X)/2, float64(2*current.R+first.Y+second.Y)/2).Round()
		default:
			current = current.Add(hex.Pt(first.X, first.Y))
		}
	}
}

// cubeDot returns the dot product of the fractional hex and the step in cube coordinates.
func cubeDot(h hex.FractionalHex, step geom.Vector[int]) float64 {
	return float64(h.Q*float64(step.X)) + float64(h.R*float64(step.Y)) + float64(h.S()*float64(-step.X-step.Y))
}
