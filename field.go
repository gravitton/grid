package grid

import (
	"iter"
	"math"
	"slices"

	"github.com/gravitton/container"
	geom "github.com/gravitton/geometry"
)

// Field is what a search from one index or several found: every index it reached, with the
// step back toward the nearest start and the cost of getting there. A field searched from a
// destination
// serves every unit heading there, its path running from the destination to the unit, where a
// step costs the same both ways. It does not change with the grid. The zero value is the empty
// field.
type Field struct {
	// size is the size of the grid searched.
	size geom.Size[int]
	// topology is the neighbor rule of the grid searched, which StepsTo writes its steps in.
	topology topology
	// start is the first index the search started from.
	start Index

	// columns is the number of chunks across the grid.
	columns int
	// chunks holds, for every chunk of the grid, one more than its place among the chunks the
	// search touched, so zero marks a chunk it never touched.
	chunks []int32
	// corners holds, for every chunk the search touched, the index at its top-left corner.
	corners []Index
	// steps holds, for every slot of the chunks touched, a chunk after another in the order they
	// were touched, one more than the steps from the nearest start, zero where the search did not
	// reach it, and is nil for a search that weighs its steps. Without links a path is read back
	// by the neighbors one step nearer, the one a cell was reached from among them.
	steps []int32
	// from holds, for every slot of the chunks touched, one more than the slot stepped from: zero
	// where the search did not reach it and the slot itself at a start. It is nil for a
	// breadth-first field returned rather than read for a path.
	from []int32
	// costs holds the cost of reaching every slot of from, and is nil for a search that counts
	// steps.
	costs []float64

	// reached is the number of indices the search reached.
	reached int
}

// newField returns a field over a grid of the given size and neighbor rule holding nothing yet,
// with room for links and costs where the search weighs its steps, for steps where it counts
// them and for links too where they are linked, at first for the given number of chunks, every
// chunk of the grid at most. Links and steps share one allocation, each capped where the other
// starts.
func newField(size geom.Size[int], topology topology, start Index, weighted, linked bool, room int) Field {
	columns, rows := chunkTableSize(size)
	room = min(room, columns*rows)

	f := Field{
		size:     size,
		topology: topology,
		start:    start,
		columns:  columns,
		chunks:   make([]int32, columns*rows),
		corners:  make([]Index, 0, room),
	}
	switch {
	case weighted:
		f.from, f.costs = make([]int32, 0, room*chunkCells), make([]float64, 0, room*chunkCells)
	case linked:
		slots := make([]int32, 2*room*chunkCells)
		f.from, f.steps = slots[:0:room*chunkCells], slots[room*chunkCells:room*chunkCells]
	default:
		f.steps = make([]int32, 0, room*chunkCells)
	}

	return f
}

// chunkTableSize returns the number of chunks across and down a grid of the given size.
func chunkTableSize(size geom.Size[int]) (columns, rows int) {
	return (size.Width + chunkMask) >> chunkShift, (size.Height + chunkMask) >> chunkShift
}

// seed records a start of the search, at no steps or marked as stepped from its own slot, and
// returns its slot.
func (f *Field) seed(start Index) int32 {
	if f.reached == 0 {
		f.start = start
	}

	slot := f.claim(start)
	if f.from != nil {
		f.from[slot] = slot + 1
	}
	if f.costs != nil {
		f.costs[slot] = 0
	} else {
		f.steps[slot] = 1
	}
	f.reached++

	return slot
}

// Start returns the index the search started from, the first in the order of a region where it
// started from several, and the zero index for the empty field.
func (f Field) Start() Index {
	return f.start
}

// Len returns the number of indices the search reached, the starts included.
func (f Field) Len() int {
	return f.reached
}

// Region returns the indices the search reached.
func (f Field) Region() Region {
	if f.reached == 0 {
		return Region{}
	}

	return container.SetFrom(slices.AppendSeq(make([]Index, 0, f.reached), f.All()))
}

// All returns an iterator over the indices the search reached, in the order of a region.
func (f Field) All() iter.Seq[Index] {
	return func(yield func(Index) bool) {
		if f.reached == 0 {
			return
		}

		first, last := f.touched()
		for x := first.X << chunkShift; x < min((last.X+1)<<chunkShift, f.size.Width); x++ {
			for row := first.Y; row <= last.Y; row++ {
				place := f.chunks[row*f.columns+x>>chunkShift]
				if place == 0 {
					continue
				}

				for y := row << chunkShift; y < min((row+1)<<chunkShift, f.size.Height); y++ {
					if f.reaches(f.slotIn(place, geom.Pt(x, y))) && !yield(geom.Pt(x, y)) {
						return
					}
				}
			}
		}
	}
}

// touched returns the column and row, in chunks, of the first and the last corner of the box
// around the chunks the search touched, so a walk of the field reads no chunk table beyond it.
func (f Field) touched() (first, last Index) {
	first, last = f.corners[0], f.corners[0]
	for _, corner := range f.corners[1:] {
		first = geom.Pt(min(first.X, corner.X), min(first.Y, corner.Y))
		last = geom.Pt(max(last.X, corner.X), max(last.Y, corner.Y))
	}

	return geom.Pt(first.X>>chunkShift, first.Y>>chunkShift), geom.Pt(last.X>>chunkShift, last.Y>>chunkShift)
}

// reaches reports whether the search reached the slot.
func (f *Field) reaches(slot int32) bool {
	if f.steps != nil {
		return f.steps[slot] != 0
	}

	return f.from[slot] != 0
}

// reach records that the slot, which a search counting steps had not reached, is reached from
// another.
func (f *Field) reach(slot, from int32) {
	if f.from != nil {
		f.from[slot] = from + 1
	}
	f.steps[slot] = f.steps[from] + 1
	f.reached++
}

// improve records that the slot is reached from another at the given cost, where the cost is
// finite and the search had not reached it or had paid more, and reports whether it did. A
// search that improves on what it found keeps links.
func (f *Field) improve(slot, from int32, cost float64) bool {
	if cost > math.MaxFloat64 {
		return false
	}

	switch {
	case f.from[slot] == 0:
		f.reached++
	case cost >= f.cost(slot):
		return false
	}

	f.from[slot] = from + 1
	if f.costs != nil {
		f.costs[slot] = cost
	} else {
		f.steps[slot] = int32(cost) + 1
	}

	return true
}

// cost returns what the search paid to reach the slot, the number of steps where it did not
// weigh them.
func (f *Field) cost(slot int32) float64 {
	if f.costs != nil {
		return f.costs[slot]
	}

	return float64(f.steps[slot] - 1)
}

// claim returns the slot of an index inside the grid, giving its chunk room in the slices of
// the field where the search had not touched it.
func (f *Field) claim(index Index) int32 {
	chunk := (index.Y>>chunkShift)*f.columns + index.X>>chunkShift
	if f.chunks[chunk] == 0 {
		f.corners = append(f.corners, geom.Pt(index.X&^chunkMask, index.Y&^chunkMask))
		f.chunks[chunk] = int32(len(f.corners))
		if f.from != nil {
			f.from = growChunk(f.from)
			clear(f.from[len(f.from)-chunkCells:])
		}
		if f.costs != nil {
			f.costs = growChunk(f.costs)
		} else {
			f.steps = growChunk(f.steps)
			clear(f.steps[len(f.steps)-chunkCells:])
		}
	}

	return f.slotIn(f.chunks[chunk], index)
}

// growChunk returns the slots of a field extended by a chunk, doubling the room where it has
// none left, so a search that outgrows its first guess copies what it holds a few times, not
// at every few chunks.
func growChunk[E any](slots []E) []E {
	if cap(slots)-len(slots) < chunkCells {
		slots = slices.Grow(slots, max(len(slots), chunkCells))
	}

	return slots[:len(slots)+chunkCells]
}

// slotBeside returns the slot of an index beside a node, read off the slot of the node, and
// false where the two lie in different chunks.
func (f Field) slotBeside(index Index, beside node) (int32, bool) {
	if ((index.X^beside.index.X)|(index.Y^beside.index.Y))&^chunkMask != 0 {
		return 0, false
	}

	return beside.slot&^(chunkCells-1) | f.cellIn(index), true
}

// Next returns the index one step closer to the nearest start, and false for a start itself and
// for an index the search did not reach.
func (f Field) Next(index Index) (Index, bool) {
	slot, found := f.lookup(index)
	if !found || f.isStart(slot) {
		return Index{}, false
	}

	next, _ := f.back(index, slot)

	return next, true
}

// CostTo returns what the search paid to reach the index, the number of steps where it did not
// weigh them, and false for an index it did not reach.
func (f Field) CostTo(index Index) (float64, bool) {
	slot, found := f.lookup(index)
	if !found {
		return 0, false
	}
	return f.cost(slot), true
}

// PathTo returns the path the search found from the nearest start to the index, both included,
// and nil for an index it did not reach.
func (f Field) PathTo(index Index) []Index {
	slot, found := f.lookup(index)
	if !found {
		return nil
	}

	return f.appendPath(make([]Index, 0, f.length(slot)), slot)
}

// AppendPathTo appends the indices of PathTo to dst and returns the extended slice.
func (f Field) AppendPathTo(dst []Index, index Index) []Index {
	slot, found := f.lookup(index)
	if !found {
		return dst
	}

	return f.appendPath(dst, slot)
}

// StepsTo returns the path of PathTo as the steps between its indices, and the zero Steps for an
// index the search did not reach.
func (f Field) StepsTo(index Index) Steps {
	slot, found := f.lookup(index)
	if !found {
		return Steps{}
	}

	length, width := f.length(slot), f.topology.stepWidth()
	perWord := 64 / width
	steps := Steps{topology: f.topology.shared(), end: index, length: length, words: make([]uint64, (length+perWord-2)/perWord)}

	at := index
	for i := length - 2; i >= 0; i-- {
		back, backSlot := f.back(at, slot)
		steps.words[i/perWord] |= uint64(f.topology.neighborPlace(back, at)) << (i % perWord * width)
		at, slot = back, backSlot
	}
	steps.start = at

	return steps
}

// appendPath appends the path from the nearest start to the slot of an index the search reached,
// following the links in a loop of their own where the field keeps them, since a path search
// reads every path through here.
func (f Field) appendPath(dst []Index, slot int32) []Index {
	start, length := len(dst), f.length(slot)
	dst = slices.Grow(dst, length)[:start+length]

	if f.from != nil {
		for i := len(dst) - 1; i >= start; i-- {
			dst[i] = f.index(slot)
			slot = f.from[slot] - 1
		}

		return dst
	}

	at := f.index(slot)
	for i := len(dst) - 1; i > start; i-- {
		dst[i] = at
		at, slot = f.back(at, slot)
	}
	dst[start] = at

	return dst
}

// back returns the index one step nearer the start of the path to an index the search reached,
// with its slot: the one stepped from where the field keeps links, and otherwise the first
// neighbor, in the order of the directions, one step nearer a start.
func (f Field) back(index Index, slot int32) (Index, int32) {
	if f.from != nil {
		from := f.from[slot] - 1
		return f.index(from), from
	}

	offsets := f.topology.offsets(index)
	for place := 0; ; place++ {
		neighbor := index.Add(offsets[place])
		if nearer, found := f.lookup(neighbor); found && f.steps[nearer] == f.steps[slot]-1 {
			return neighbor, nearer
		}
	}
}

// isStart reports whether the slot is that of a start of the search.
func (f Field) isStart(slot int32) bool {
	if f.steps != nil {
		return f.steps[slot] == 1
	}

	return f.from[slot]-1 == slot
}

// length returns the number of indices on the path to the slot of an index the search reached,
// its ends included, counted by walking it where the search weighed its steps.
func (f Field) length(slot int32) int {
	if f.steps != nil {
		return int(f.steps[slot])
	}

	length := 1
	for f.from[slot]-1 != slot {
		slot = f.from[slot] - 1
		length++
	}

	return length
}

// Contains reports whether the search reached the index.
func (f Field) Contains(index Index) bool {
	_, found := f.lookup(index)

	return found
}

// IsEmpty reports whether the search reached nothing, not even a start.
func (f Field) IsEmpty() bool {
	return f.reached == 0
}

// lookup returns the slot of an index the search reached, and false for any other index.
func (f Field) lookup(index Index) (int32, bool) {
	if index.X < 0 || index.X >= f.size.Width || index.Y < 0 || index.Y >= f.size.Height {
		return 0, false
	}

	place := f.chunks[(index.Y>>chunkShift)*f.columns+index.X>>chunkShift]
	if place == 0 {
		return 0, false
	}

	slot := f.slotIn(place, index)

	return slot, f.reaches(slot)
}

// slotIn returns the slot of an index in the chunk at the given place, one more than its place
// among the chunks touched.
func (f Field) slotIn(place int32, index Index) int32 {
	return (place-1)<<(2*chunkShift) | f.cellIn(index)
}

// cellIn returns the place of an index within its chunk, row by row.
func (f Field) cellIn(index Index) int32 {
	return int32((index.Y&chunkMask)<<chunkShift | index.X&chunkMask)
}

// index returns the index at a slot, the inverse of slot.
func (f Field) index(slot int32) Index {
	corner := f.corners[slot>>(2*chunkShift)]
	local := int(slot & (chunkCells - 1))

	return geom.Pt(corner.X|local&chunkMask, corner.Y|local>>chunkShift)
}
