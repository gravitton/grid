package grid

import (
	"iter"
)

// Steps is a path held as its first index and the steps between its indices, each the place of
// a neighbor among the neighbors of the index before it: two bits a step on a square grid moving
// in four directions and three on any other, where a path of indices takes sixteen bytes an
// index. It is read back through the neighbor rule of the grid it was found on. The zero value is
// the empty path.
type Steps struct {
	topology *topology
	start    Index
	end      Index
	length   int
	words    []uint64
}

// Start returns the first index of the path, and the zero index for the empty path.
func (s Steps) Start() Index {
	return s.start
}

// End returns the last index of the path, and the zero index for the empty path.
func (s Steps) End() Index {
	return s.end
}

// Len returns the number of indices of the path, both ends included.
func (s Steps) Len() int {
	return s.length
}

// All returns an iterator over the indices of the path, from its start to its end.
func (s Steps) All() iter.Seq[Index] {
	return func(yield func(Index) bool) {
		s.walk(yield)
	}
}

// walk yields the indices of the path and reports whether it yielded them all. It reads the
// neighbor rule once, since a yield could change what the rule points to as far as the compiler
// knows, and a step would read it back.
func (s Steps) walk(yield func(Index) bool) bool {
	if s.length == 0 {
		return true
	}

	at := s.start
	if !yield(at) {
		return false
	}

	even, odd, byColumn := s.topology.steps[0], s.topology.steps[1], s.topology.byColumn
	width := s.topology.stepWidth()
	perWord, mask := 64/width, uint64(1)<<width-1
	left := s.length - 1
	for _, word := range s.words {
		for range min(perWord, left) {
			offsets, parity := even, at.Y
			if byColumn {
				parity = at.X
			}
			if parity&1 != 0 {
				offsets = odd
			}

			at = at.Add(offsets[word&mask])
			word >>= width
			if !yield(at) {
				return false
			}
		}
		left -= perWord
	}

	return true
}
