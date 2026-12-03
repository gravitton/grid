package grid

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/gravitton/container"
	geom "github.com/gravitton/geometry"
)

// orAny returns the callback, or one admitting every cell where it is nil.
func orAny[T any](admitted func(Cell[T]) bool) func(Cell[T]) bool {
	if admitted != nil {
		return admitted
	}

	return func(Cell[T]) bool {
		return true
	}
}

// checkedCost returns the cost of the step, a cost with no meaning a panic: a negative one or a
// NaN would keep a search improving on what it found and never let it end.
func checkedCost[T any](cost func(current, next Cell[T]) float64, current, next Cell[T]) float64 {
	step := cost(current, next)
	if step < 0 || math.IsNaN(step) {
		panic(fmt.Errorf("%w %v from %s to %s", ErrInvalidCost, step, current, next))
	}

	return step
}

// A field keeps what a search found in square chunks of the grid, room made for a chunk when
// the search first reaches a cell in it, so a field holds as much as the search touched.
const (
	chunkShift = 4
	chunkSide  = 1 << chunkShift
	chunkMask  = chunkSide - 1
	chunkCells = chunkSide * chunkSide
)

// node is a cell a search reached, its index with its slot in the field.
type node struct {
	index Index
	slot  int32
}

// scratch is what a search needs only while it runs, borrowed from scratches and handed back
// when it ends, so searches from several goroutines never share one. It keeps the room of the
// fields of the paths read off them, so a path of a size searched before allocates nothing but
// itself, and hands it to a field returned to the caller.
type scratch struct {
	nodes container.Deque[node]
	open  frontier
	// chunks and corners hold the chunk table, all zero, and the corners of the last field given
	// back, and are nil where none was or they were handed out since.
	chunks  []int32
	corners []Index
	// steps, from and costs hold the slices of fields given back, each kept until a field that
	// uses it is drawn.
	steps []int32
	from  []int32
	costs []float64
}

var scratches = sync.Pool{
	New: func() any {
		return new(scratch)
	},
}

// takeScratch returns a scratch no other search holds, its slices kept from its last search.
func takeScratch() *scratch {
	return scratches.Get().(*scratch)
}

// field returns a field over a grid of the given size and neighbor rule holding nothing yet,
// with links where it is linked, in the room the scratch keeps where it has a chunk table large
// enough, and made with room for the given number of chunks otherwise.
func (s *scratch) field(size geom.Size[int], topology topology, start Index, weighted, linked bool, room int) Field {
	columns, rows := chunkTableSize(size)
	room = min(room, columns*rows)
	if cap(s.chunks) < columns*rows {
		return newField(size, topology, start, weighted, linked, room)
	}

	f := Field{size: size, topology: topology, start: start, columns: columns, chunks: s.chunks[:columns*rows], corners: s.corners[:0]}
	s.chunks, s.corners = nil, nil
	if weighted || linked {
		f.from, s.from = roomFor(s.from, room), nil
	}
	if weighted {
		f.costs, s.costs = roomFor(s.costs, room), nil
	} else {
		f.steps, s.steps = roomFor(s.steps, room), nil
	}

	return f
}

// pathTo returns the path of the field to goal and keeps the room of the field, which nothing
// reads after, for the next field the scratch is asked for.
func (s *scratch) pathTo(f Field, goal Index) []Index {
	path := f.PathTo(goal)
	if f.chunks == nil {
		return path
	}

	for _, corner := range f.corners {
		f.chunks[(corner.Y>>chunkShift)*f.columns+corner.X>>chunkShift] = 0
	}
	s.chunks, s.corners = f.chunks, f.corners
	if f.from != nil {
		s.from = f.from
	}
	if f.costs != nil {
		s.costs = f.costs
	} else {
		s.steps = f.steps
	}

	return path
}

// queue returns the queue of the scratch, emptied.
func (s *scratch) queue() *container.Deque[node] {
	s.nodes.Clear()

	return &s.nodes
}

// frontier returns the frontier of the scratch, emptied, for priorities that are whole, none
// below first, and rise by at most two from the last one taken out where whole is true, and of
// any float64 otherwise.
func (s *scratch) frontier(whole bool, first float64) *frontier {
	s.open.items = s.open.items[:0]
	for i := range s.open.levels {
		s.open.levels[i] = s.open.levels[i][:0]
	}
	s.open.level = int(first)
	s.open.count = 0
	s.open.whole = whole

	return &s.open
}

// release hands the scratch back for another search.
func (s *scratch) release() {
	scratches.Put(s)
}

// frontier is the cells a search has reached and not yet expanded, handing out the one of the
// least priority first, and of two equal ones the one of the lesser tie. It holds its items by
// value, and a cell reached again more cheaply is pushed again rather than moved.
//
// Priorities of any float64 are kept in a binary heap. Whole ones that never fall below the last
// taken out and rise from it by at most two, those of a search counting steps, are kept in three
// levels by priority, pushed and taken out in constant time: an item pushed at the level being
// taken from has a tie below all of it, the cell taken out with one step less to go, so a level
// sorted once by tie when it is reached stays sorted as a stack.
type frontier struct {
	// items is the heap of a frontier of any float64.
	items []frontierItem
	// levels holds the keys of a frontier of whole priorities, those of the priority being
	// taken from first, in the order of their ties, the least last, then of the two above it.
	levels [3][]levelKey
	// level is the priority being taken from in a frontier of whole priorities.
	level int
	// count is the number of keys in levels.
	count int
	// whole is true for a frontier of whole priorities.
	whole bool
}

// frontierItem is a slot of a field waiting in a frontier.
type frontierItem struct {
	// slot is the slot of the cell in the field.
	slot int32
	// tie decides between equal priorities, the lesser first: in A* the distance left to the
	// goal, so the heuristic of a popped cell is read back rather than measured again.
	tie int32
	// priority is what the search paid to reach the cell, plus the heuristic in A*.
	priority float64
}

func (f *frontier) len() int {
	if f.whole {
		return f.count
	}

	return len(f.items)
}

// push adds a slot with its priority and tie.
func (f *frontier) push(slot int32, priority float64, tie int32) {
	if f.whole {
		at := int(priority) - f.level
		f.levels[at] = append(f.levels[at], newLevelKey(slot, tie))
		f.count++

		return
	}

	f.items = append(f.items, frontierItem{slot, tie, priority})

	for i := len(f.items) - 1; i > 0; {
		parent := (i - 1) / 2
		if !f.before(i, parent) {
			break
		}

		f.items[parent], f.items[i] = f.items[i], f.items[parent]
		i = parent
	}
}

// pop removes the item of the least priority and returns it.
func (f *frontier) pop() frontierItem {
	if f.whole {
		return f.popWhole()
	}

	top := f.items[0]

	last := len(f.items) - 1
	f.items[0] = f.items[last]
	f.items = f.items[:last]

	for i := 0; ; {
		least := i
		for child := 2*i + 1; child <= 2*i+2 && child < last; child++ {
			if f.before(child, least) {
				least = child
			}
		}
		if least == i {
			break
		}

		f.items[i], f.items[least] = f.items[least], f.items[i]
		i = least
	}

	return top
}

// popWhole is pop for whole priorities: it moves up to the next level holding any key, sorting
// it as it is reached, and takes its last key.
func (f *frontier) popWhole() frontierItem {
	for len(f.levels[0]) == 0 {
		f.levels[0], f.levels[1], f.levels[2] = f.levels[1], f.levels[2], f.levels[0]
		f.level++
		if len(f.levels[0]) > 1 {
			slices.Sort(f.levels[0])
		}
	}

	last := len(f.levels[0]) - 1
	top := f.levels[0][last]
	f.levels[0] = f.levels[0][:last]
	f.count--

	return frontierItem{top.slot(), top.tie(), float64(f.level)}
}

// before reports whether the item at i is handed out before the one at j.
func (f *frontier) before(i, j int) bool {
	a, b := f.items[i], f.items[j]

	return a.priority < b.priority || (a.priority == b.priority && a.tie < b.tie)
}

// levelKey is an item of a level of whole priorities, its priority the level's: the tie in the
// high half, stored so that a greater tie sorts first, and the slot in the low half.
type levelKey uint64

// newLevelKey returns the key of a slot and its tie.
func newLevelKey(slot, tie int32) levelKey {
	return levelKey(uint32(math.MaxInt32-tie))<<32 | levelKey(uint32(slot))
}

// slot returns the slot of the key.
func (k levelKey) slot() int32 {
	return int32(uint32(k))
}

// tie returns the tie of the key.
func (k levelKey) tie() int32 {
	return math.MaxInt32 - int32(k>>32)
}

// roomFor returns the slots kept, emptied, where they have room for the given number of chunks,
// and new slots with that room otherwise.
func roomFor[E any](kept []E, room int) []E {
	if cap(kept) < room*chunkCells {
		return make([]E, 0, room*chunkCells)
	}

	return kept[:0]
}
