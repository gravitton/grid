package grid_test

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	. "github.com/gravitton/grid"
)

func TestSquare_Constructor(t *testing.T) {
	assert.Equal(t, Sq(3, -2).Point(), geom.Pt(3, -2))
}

func TestSqFromChunkIndex(t *testing.T) {
	t.Run("the squares of the numbering", func(t *testing.T) {
		assert.Equal(t, SqFromChunkIndex(3, 1, MovementCardinal), Sq(0, 1))
		assert.Equal(t, SqFromChunkIndex(2, 1, MovementCardinal), Sq(0, -1))
		assert.Equal(t, SqFromChunkIndex(5, 1, MovementDiagonal), Sq(-1, 1))
		assert.Equal(t, SqFromChunkIndex(0, 3, MovementDiagonal), Sq(0, 0))
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("undoes ChunkIndex within the range", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, index := range Sq(0, 0).Range(radius, movement) {
						square := Square(index)
						assert.Equal(t, SqFromChunkIndex(square.ChunkIndex(radius, movement), radius, movement), square, strconv.Itoa(radius)+" "+index.String()+": ")
					}
				}
			})
			t.Run("wraps an index outside the range", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					area := RangeLen(radius, movement)
					for index := range area {
						for _, turns := range []int{-3, -1, 1, 4} {
							assert.Equal(t, SqFromChunkIndex(index+turns*area, radius, movement), SqFromChunkIndex(index, radius, movement), strconv.Itoa(radius)+" "+strconv.Itoa(index)+": ")
						}
					}
				}
			})
			t.Run("wraps the largest indices", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					area := RangeLen(radius, movement)
					for _, index := range []int{math.MaxInt, math.MinInt} {
						assert.Equal(t, SqFromChunkIndex(index, radius, movement), SqFromChunkIndex(geom.FloorMod(index, area), radius, movement), strconv.Itoa(radius)+" "+strconv.Itoa(index)+": ")
					}
				}
			})
		})
	}
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = SqFromChunkIndex(0, -1, MovementCardinal)
		}, ErrNegativeChunkRadius)
	})
	t.Run("panics for a movement outside the constants", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = SqFromChunkIndex(0, 1, MovementNone)
		}, ErrUnknownMovement)
	})
}

func TestParseSquare(t *testing.T) {
	t.Run("the form String prints", func(t *testing.T) {
		square, err := ParseSquare("(3,-2)")
		assert.NoError(t, err)
		assert.Equal(t, square, testSquare)
	})
	t.Run("rejects fractional values", func(t *testing.T) {
		_, err := ParseSquare("(1.5,2)")
		assert.ErrorContains(t, err, "grid: invalid square")
		assert.ErrorIs(t, err, strconv.ErrSyntax)
	})
	t.Run("malformed input", func(t *testing.T) {
		for _, s := range []string{"", "()", "(1)", "(1,2,3)", "1,2", "(1,2", "1,2)", "( 1,2)", "(1, 2)"} {
			_, err := ParseSquare(s)
			assert.ErrorContains(t, err, "grid: invalid square", s+": ")
		}
	})
	t.Run("round-trips with String", func(t *testing.T) {
		for _, index := range testSquare.Range(2, MovementDiagonal) {
			square, err := ParseSquare(Square(index).String())
			assert.NoError(t, err)
			assert.Equal(t, square, Square(index))
		}
	})
}

func TestRangeLen(t *testing.T) {
	t.Run("is the length of Range", func(t *testing.T) {
		for _, movement := range Movements() {
			for n := -1; n < 6; n++ {
				assert.Equal(t, RangeLen(n, movement), len(testSquare.Range(n, movement)), movement.String()+" at "+strconv.Itoa(n)+": ")
			}
		}
	})
	t.Run("counts the index alone outside the constants", func(t *testing.T) {
		assert.Equal(t, RangeLen(3, MovementNone), 1)
		assert.Equal(t, RangeLen(-1, MovementNone), 0)
	})
}

func TestRingLen(t *testing.T) {
	t.Run("is the length of Ring", func(t *testing.T) {
		for _, movement := range Movements() {
			for n := -1; n < 6; n++ {
				assert.Equal(t, RingLen(n, movement), len(testSquare.Ring(n, movement)), movement.String()+" at "+strconv.Itoa(n)+": ")
			}
		}
	})
	t.Run("counts nothing past the index itself outside the constants", func(t *testing.T) {
		assert.Equal(t, RingLen(0, MovementNone), 1)
		assert.Equal(t, RingLen(3, MovementNone), 0)
	})
}

func TestSectorLen(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("is the length of Sector", func(t *testing.T) {
				for turns := range 10 {
					for radius := range 9 {
						assert.Equal(t, SectorLen(radius, turns, movement), len(testSquare.Sector(radius, geom.DirectionUp, turns, movement)), strconv.Itoa(turns)+": ")
					}
				}
			})
			t.Run("is zero for a negative radius or negative turns", func(t *testing.T) {
				assert.Equal(t, SectorLen(-1, 1, movement), 0)
				assert.Equal(t, SectorLen(3, -1, movement), 0)
			})
		})
	}
	t.Run("is r+t·r(r+1)/2, less ⌈r/2⌉ for odd t", func(t *testing.T) {
		assert.Equal(t, SectorLen(4, 1, MovementCardinal), 12)
		assert.Equal(t, SectorLen(4, 2, MovementDiagonal), 24)
	})
	t.Run("is every ring from as many turns as directions on", func(t *testing.T) {
		assert.Equal(t, SectorLen(3, 4, MovementCardinal), RangeLen(3, MovementCardinal)-1)
		assert.Equal(t, SectorLen(3, 99, MovementDiagonal), RangeLen(3, MovementDiagonal)-1)
	})
	t.Run("is zero for a movement outside the constants", func(t *testing.T) {
		assert.Equal(t, SectorLen(3, 1, MovementNone), 0)
	})
}

func TestSquare_Length(t *testing.T) {
	t.Run("is the distance from the origin", func(t *testing.T) {
		for _, movement := range Movements() {
			assert.Equal(t, testSquare.Length(movement), Sq(0, 0).DistanceTo(testSquare.Point(), movement), movement.String()+": ")
		}
	})
	t.Run("panics for a movement outside the constants", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkInt = testSquare.Length(MovementNone)
		}, ErrUnknownMovement)
	})
}

func TestSquare_Turn(t *testing.T) {
	t.Run("a quarter turn is clockwise on a screen", func(t *testing.T) {
		assert.Equal(t, Sq(1, 0).Turn(1), Sq(0, 1))
		assert.Equal(t, Sq(3, -2).Turn(1), Sq(2, 3))
	})
	t.Run("negative steps turn the other way", func(t *testing.T) {
		assert.Equal(t, Sq(1, 0).Turn(-1), Sq(0, -1))
		assert.Equal(t, testSquare.Turn(-1), testSquare.Turn(3))
	})
	t.Run("four steps are a full turn", func(t *testing.T) {
		for steps := -8; steps <= 8; steps++ {
			assert.Equal(t, testSquare.Turn(steps).Turn(4-steps), testSquare, strconv.Itoa(steps)+": ")
		}
	})
	t.Run("turns a neighbor as geom turns its direction", func(t *testing.T) {
		for _, direction := range geom.Directions() {
			assert.Equal(t, Sq(0, 0).Neighbor(direction).Turn(1), Sq(0, 0).Neighbor(direction.Turn(2)), direction.String()+": ")
		}
	})
	t.Run("keeps the distance from the origin", func(t *testing.T) {
		for _, movement := range Movements() {
			assert.Equal(t, testSquare.Turn(1).DistanceTo(geom.Pt(0, 0), movement), testSquare.DistanceTo(geom.Pt(0, 0), movement), movement.String()+": ")
		}
	})
}

func TestSquare_TurnAround(t *testing.T) {
	center := geom.Pt(1, 1)

	t.Run("turns around the center", func(t *testing.T) {
		assert.Equal(t, Sq(3, 1).TurnAround(center, 1), Sq(1, 3))
		assert.Equal(t, Sq(3, 1).TurnAround(center, 2), Sq(-1, 1))
	})
	t.Run("the center stays", func(t *testing.T) {
		assert.Equal(t, Square(center).TurnAround(center, 3), Square(center))
	})
	t.Run("around the origin is Turn", func(t *testing.T) {
		assert.Equal(t, testSquare.TurnAround(geom.Pt(0, 0), 3), testSquare.Turn(3))
	})
}

func TestSquare_ReflectX(t *testing.T) {
	t.Run("negates the row", func(t *testing.T) {
		assert.Equal(t, Sq(3, -2).ReflectX(), Sq(3, 2))
	})
	t.Run("twice is the point", func(t *testing.T) {
		assert.Equal(t, testSquare.ReflectX().ReflectX(), testSquare)
	})
}

func TestSquare_ReflectY(t *testing.T) {
	t.Run("negates the column", func(t *testing.T) {
		assert.Equal(t, Sq(3, -2).ReflectY(), Sq(-3, -2))
	})
	t.Run("both reflections are a half turn", func(t *testing.T) {
		assert.Equal(t, testSquare.ReflectX().ReflectY(), testSquare.Turn(2))
	})
}

func TestSquare_Chunk(t *testing.T) {
	t.Run("the chunks of the tiling", func(t *testing.T) {
		assert.Equal(t, Sq(2, 1).Chunk(1, MovementCardinal), Sq(1, 0))
		assert.Equal(t, Sq(2, 0).Chunk(1, MovementCardinal), Sq(1, 0))
		assert.Equal(t, Sq(-1, 2).Chunk(1, MovementCardinal), Sq(0, 1))
		assert.Equal(t, Sq(2, -2).Chunk(1, MovementDiagonal), Sq(1, -1))
		assert.Equal(t, Sq(-3, 4).Chunk(2, MovementDiagonal), Sq(-1, 1))
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("zero radius is s itself", func(t *testing.T) {
				for _, index := range testSquare.Range(3, movement) {
					assert.Equal(t, Square(index).Chunk(0, movement), Square(index), index.String()+": ")
				}
			})
			t.Run("a chunk holds exactly the range around its center", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, chunk := range testSquare.Range(2, movement) {
						center := Square(chunk).ChunkCenter(radius, movement)
						for _, index := range center.Range(radius+1, movement) {
							assert.Equal(t, Square(index).Chunk(radius, movement) == Square(chunk), center.DistanceTo(index, movement) <= radius, strconv.Itoa(radius)+" "+index.String()+": ")
						}
					}
				}
			})
			t.Run("turns with s", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, index := range testSquare.Range(12, movement) {
						for steps := range 4 {
							assert.Equal(t, Square(index).Turn(steps).Chunk(radius, movement), Square(index).Chunk(radius, movement).Turn(steps), strconv.Itoa(radius)+" "+index.String()+": ")
						}
					}
				}
			})
			t.Run("far from the origin", func(t *testing.T) {
				far := Sq(-1000000, 999999)
				for _, radius := range testChunkRadii {
					center, local := far.Chunk(radius, movement).ChunkCenter(radius, movement), far.ChunkLocal(radius, movement)

					assert.Equal(t, Sq(center.X+local.X, center.Y+local.Y), far, strconv.Itoa(radius)+": ")
					assert.LessOrEqual(t, local.Length(movement), radius, strconv.Itoa(radius)+": ")
				}
			})
		})
	}
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = testSquare.Chunk(-1, MovementCardinal)
		}, ErrNegativeChunkRadius)
	})
	t.Run("panics for a movement outside the constants", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = testSquare.Chunk(1, MovementNone)
		}, ErrUnknownMovement)
	})
}

func BenchmarkSquare_Chunk(b *testing.B) {
	for b.Loop() {
		sinkSquare = testSquare.Chunk(8, MovementCardinal)
	}
}

func FuzzSquare_Chunk(f *testing.F) {
	f.Add(0, 0, 0, false)
	f.Add(2, 1, 1, false)
	f.Add(-1000000, 999999, 9, true)

	f.Fuzz(func(t *testing.T, x, y, radius int, diagonal bool) {
		if max(geom.Abs(x), geom.Abs(y)) > 1e6 || radius < 0 || radius > 100 {
			t.Skip()
		}

		movement := MovementCardinal
		if diagonal {
			movement = MovementDiagonal
		}

		square := Sq(x, y)
		chunk := square.Chunk(radius, movement)
		message := square.String() + " in " + strconv.Itoa(radius) + " " + movement.String() + ": "
		assert.LessOrEqual(t, chunk.ChunkCenter(radius, movement).DistanceTo(square.Point(), movement), radius, message)
		for _, neighbor := range chunk.Neighbors(movement) {
			assert.Greater(t, Square(neighbor).ChunkCenter(radius, movement).DistanceTo(square.Point(), movement), radius, message)
		}
	})
}

func TestSquare_ChunkCenter(t *testing.T) {
	t.Run("the centers of the tiling", func(t *testing.T) {
		assert.Equal(t, Sq(1, 0).ChunkCenter(1, MovementCardinal), Sq(2, 1))
		assert.Equal(t, Sq(0, 1).ChunkCenter(2, MovementCardinal), Sq(-2, 3))
		assert.Equal(t, Sq(1, -1).ChunkCenter(1, MovementDiagonal), Sq(3, -3))
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("zero radius is s itself", func(t *testing.T) {
				for _, index := range testSquare.Range(3, movement) {
					assert.Equal(t, Square(index).ChunkCenter(0, movement), Square(index), index.String()+": ")
				}
			})
			t.Run("undone by Chunk", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, chunk := range testSquare.Range(6, movement) {
						assert.Equal(t, Square(chunk).ChunkCenter(radius, movement).Chunk(radius, movement), Square(chunk), strconv.Itoa(radius)+" "+chunk.String()+": ")
					}
				}
			})
			t.Run("neighboring chunks have centers 2r+1 apart", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, neighbor := range testSquare.Neighbors(movement) {
						assert.Equal(t, testSquare.ChunkCenter(radius, movement).DistanceTo(Square(neighbor).ChunkCenter(radius, movement).Point(), movement), 2*radius+1, strconv.Itoa(radius)+" "+neighbor.String()+": ")
					}
				}
			})
		})
	}
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = testSquare.ChunkCenter(-1, MovementDiagonal)
		}, ErrNegativeChunkRadius)
	})
	t.Run("panics for a movement outside the constants", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = testSquare.ChunkCenter(1, MovementNone)
		}, ErrUnknownMovement)
	})
}

func TestSquare_ChunkLocal(t *testing.T) {
	t.Run("the local squares of the tiling", func(t *testing.T) {
		assert.Equal(t, Sq(2, 0).ChunkLocal(1, MovementCardinal), Sq(0, -1))
		assert.Equal(t, Sq(2, -2).ChunkLocal(1, MovementDiagonal), Sq(-1, 1))
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("zero radius is the origin", func(t *testing.T) {
				for _, index := range testSquare.Range(3, movement) {
					assert.Equal(t, Square(index).ChunkLocal(0, movement), Sq(0, 0), index.String()+": ")
				}
			})
			t.Run("added to the center of the chunk is s", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, index := range testSquare.Range(12, movement) {
						center, local := Square(index).Chunk(radius, movement).ChunkCenter(radius, movement), Square(index).ChunkLocal(radius, movement)

						assert.Equal(t, geom.Pt(center.X+local.X, center.Y+local.Y), index, strconv.Itoa(radius)+" "+index.String()+": ")
					}
				}
			})
			t.Run("keeps a square within the range", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, index := range Sq(0, 0).Range(radius, movement) {
						assert.Equal(t, Square(index).ChunkLocal(radius, movement), Square(index), strconv.Itoa(radius)+" "+index.String()+": ")
					}
				}
			})
			t.Run("wraps every chunk onto the range once", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, chunk := range testSquare.Range(2, movement) {
						local := make([]Index, 0, RangeLen(radius, movement))
						for _, index := range Square(chunk).ChunkCenter(radius, movement).Range(radius, movement) {
							local = append(local, Square(index).ChunkLocal(radius, movement).Point())
						}

						assertRegion(t, Reg(local...), Reg(Sq(0, 0).Range(radius, movement)...), strconv.Itoa(radius)+" "+chunk.String()+": ")
						assert.Length(t, local, RangeLen(radius, movement))
					}
				}
			})
		})
	}
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkSquare = testSquare.ChunkLocal(-1, MovementCardinal)
		}, ErrNegativeChunkRadius)
	})
}

func TestSquare_ChunkIndex(t *testing.T) {
	t.Run("the indices of the numbering", func(t *testing.T) {
		assert.Equal(t, Sq(1, 0).ChunkIndex(1, MovementCardinal), 1)
		assert.Equal(t, Sq(0, 1).ChunkIndex(1, MovementCardinal), 3)
		assert.Equal(t, Sq(-1, 0).ChunkIndex(1, MovementCardinal), 4)
		assert.Equal(t, Sq(2, -2).ChunkIndex(1, MovementDiagonal), 5)
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("zero at the center", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, chunk := range testSquare.Range(2, movement) {
						assert.Equal(t, Square(chunk).ChunkCenter(radius, movement).ChunkIndex(radius, movement), 0, strconv.Itoa(radius)+" "+chunk.String()+": ")
					}
				}
			})
			t.Run("the index of ChunkLocal", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					for _, index := range testSquare.Range(12, movement) {
						square := Square(index)
						assert.Equal(t, square.ChunkIndex(radius, movement), square.ChunkLocal(radius, movement).ChunkIndex(radius, movement), strconv.Itoa(radius)+" "+index.String()+": ")
					}
				}
			})
			t.Run("numbers every chunk from zero once", func(t *testing.T) {
				for _, radius := range testChunkRadii {
					want := make([]int, RangeLen(radius, movement))
					for index := range want {
						want[index] = index
					}
					for _, chunk := range testSquare.Range(2, movement) {
						indices := make([]int, 0, RangeLen(radius, movement))
						for _, index := range Square(chunk).ChunkCenter(radius, movement).Range(radius, movement) {
							indices = append(indices, Square(index).ChunkIndex(radius, movement))
						}
						slices.Sort(indices)
						assert.Equal(t, indices, want, strconv.Itoa(radius)+" "+chunk.String()+": ")
					}
				}
			})
		})
	}
	t.Run("panics for a negative radius", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkInt = testSquare.ChunkIndex(-1, MovementCardinal)
		}, ErrNegativeChunkRadius)
	})
	t.Run("panics for a movement outside the constants", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			sinkInt = testSquare.ChunkIndex(1, MovementNone)
		}, ErrUnknownMovement)
	})
}

func TestSquare_Neighbor(t *testing.T) {
	t.Run("steps once in the direction", func(t *testing.T) {
		assert.Equal(t, testSquare.Neighbor(geom.DirectionRight), Sq(4, -2))
		assert.Equal(t, testSquare.Neighbor(geom.DirectionUpLeft), Sq(2, -3))
	})
	t.Run("none stays", func(t *testing.T) {
		assert.Equal(t, testSquare.Neighbor(geom.DirectionNone), testSquare)
	})
}

func TestSquare_Neighbors(t *testing.T) {
	t.Run("cardinal is the four edge neighbors by increasing angle", func(t *testing.T) {
		assert.Equal(t, Sq(3, -2).Neighbors(MovementCardinal), []Index{geom.Pt(4, -2), geom.Pt(3, -1), geom.Pt(2, -2), geom.Pt(3, -3)})
	})
	t.Run("diagonal is all eight", func(t *testing.T) {
		assert.Length(t, Sq(3, -2).Neighbors(MovementDiagonal), 8)
	})
	t.Run("has none outside the constants", func(t *testing.T) {
		assert.Nil(t, testSquare.Neighbors(MovementNone))
		assert.Length(t, slices.Collect(testSquare.NeighborsSeq(Movement(99))), 0)
	})
}

func TestSquare_NeighborsSeq(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what Neighbors returns", func(t *testing.T) {
				assert.Equal(t, slices.Collect(testSquare.NeighborsSeq(movement)), testSquare.Neighbors(movement))
			})
			t.Run("allocates nothing into a buffer with room", func(t *testing.T) {
				buffer := make([]Index, 0, 8)

				assert.Allocates(t, func() {
					sinkPoints = slices.AppendSeq(buffer[:0], testSquare.NeighborsSeq(movement))
				}, 0)
			})
		})
	}
}

func TestSquare_Range(t *testing.T) {
	center := Sq(3, -2)

	t.Run("a negative radius is nil", func(t *testing.T) {
		assert.Equal(t, center.Range(-1, MovementCardinal), nil)
	})
	t.Run("a zero radius is the point alone", func(t *testing.T) {
		assert.Equal(t, center.Range(0, MovementDiagonal), []Index{geom.Pt(3, -2)})
	})
	t.Run("cardinal is the diamond of Manhattan distance", func(t *testing.T) {
		assert.Equal(t, center.Range(1, MovementCardinal), []Index{geom.Pt(2, -2), geom.Pt(3, -3), geom.Pt(3, -2), geom.Pt(3, -1), geom.Pt(4, -2)})
		assert.Length(t, center.Range(3, MovementCardinal), 25)
	})
	t.Run("diagonal is the square of Chebyshev distance", func(t *testing.T) {
		assert.Length(t, center.Range(1, MovementDiagonal), 9)
		assert.Length(t, center.Range(3, MovementDiagonal), 49)
	})
	t.Run("holds exactly the indices within the distance", func(t *testing.T) {
		for _, movement := range Movements() {
			for n := range 5 {
				indices := center.Range(n, movement)

				for _, index := range indices {
					assert.LessOrEqual(t, center.DistanceTo(index, movement), n, movement.String()+" at "+index.String()+": ")
				}
				for _, index := range center.Range(n+1, movement) {
					assert.Equal(t, Reg(indices...).Contains(index), center.DistanceTo(index, movement) <= n, movement.String()+" at "+index.String()+": ")
				}
			}
		}
	})
	t.Run("is sorted and allocated once at its length", func(t *testing.T) {
		for _, movement := range Movements() {
			indices := center.Range(4, movement)

			assert.True(t, slices.IsSortedFunc(indices, Index.Compare), movement.String()+": ")
			assert.Equal(t, cap(indices), len(indices), movement.String()+": ")
			assert.Allocates(t, func() {
				sinkPoints = center.Range(4, movement)
			}, 1, movement.String()+": ")
		}
	})
	t.Run("is the index alone outside the constants", func(t *testing.T) {
		assert.Equal(t, center.Range(3, MovementNone), []Index{center.Point()})
		assert.Nil(t, center.Range(-1, MovementNone))
	})
}

func BenchmarkSquare_Range(b *testing.B) {
	for _, movement := range Movements() {
		b.Run(movement.String(), func(b *testing.B) {
			for b.Loop() {
				sinkPoints = testSquare.Range(8, movement)
			}
		})
	}
}

func TestSquare_RangeSeq(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what Range returns", func(t *testing.T) {
				assert.Equal(t, slices.Collect(testSquare.RangeSeq(3, movement)), testSquare.Range(3, movement))
			})
			t.Run("stops at the break", func(t *testing.T) {
				count := 0
				for range testSquare.RangeSeq(3, movement) {
					count++

					break
				}

				assert.Equal(t, count, 1)
			})
			t.Run("allocates nothing", func(t *testing.T) {
				assert.Allocates(t, func() {
					for index := range testSquare.RangeSeq(3, movement) {
						sinkPoint = index
					}
				}, 0)
			})
		})
	}
}

func TestSquare_Ring(t *testing.T) {
	t.Run("a negative radius is nil", func(t *testing.T) {
		assert.Equal(t, testSquare.Ring(-1, MovementCardinal), nil)
	})
	t.Run("a zero radius is the point alone", func(t *testing.T) {
		assert.Equal(t, testSquare.Ring(0, MovementDiagonal), []Index{testSquare.Point()})
	})
	t.Run("cardinal walks the diamond by increasing angle", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).Ring(2, MovementCardinal), []Index{
			geom.Pt(2, 0), geom.Pt(1, 1), geom.Pt(0, 2), geom.Pt(-1, 1), geom.Pt(-2, 0), geom.Pt(-1, -1), geom.Pt(0, -2), geom.Pt(1, -1),
		})
	})
	t.Run("diagonal walks the square by increasing angle", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).Ring(1, MovementDiagonal), []Index{
			geom.Pt(1, 0), geom.Pt(1, 1), geom.Pt(0, 1), geom.Pt(-1, 1), geom.Pt(-1, 0), geom.Pt(-1, -1), geom.Pt(0, -1), geom.Pt(1, -1),
		})
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("a radius of one is the neighbors", func(t *testing.T) {
				assert.Equal(t, testSquare.Ring(1, movement), testSquare.Neighbors(movement))
			})
			t.Run("holds exactly the indices at the distance", func(t *testing.T) {
				for n := range 6 {
					ring := testSquare.Ring(n, movement)

					assert.Equal(t, Reg(ring...).Len(), len(ring), strconv.Itoa(n)+": ")
					for _, index := range testSquare.Range(n+1, movement) {
						assert.Equal(t, slices.Contains(ring, index), testSquare.DistanceTo(index, movement) == n, strconv.Itoa(n)+" at "+index.String()+": ")
					}
				}
			})
			t.Run("allocates once at its length", func(t *testing.T) {
				ring := testSquare.Ring(4, movement)

				assert.Equal(t, cap(ring), len(ring))
				assert.Allocates(t, func() {
					sinkPoints = testSquare.Ring(4, movement)
				}, 1)
			})
		})
	}
	t.Run("is the index alone at radius zero outside the constants, and empty beyond", func(t *testing.T) {
		assert.Equal(t, testSquare.Ring(0, MovementNone), []Index{testSquare.Point()})
		assert.Length(t, testSquare.Ring(3, MovementNone), 0)
	})
}

func TestSquare_RingSeq(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what Ring returns", func(t *testing.T) {
				for n := -1; n < 4; n++ {
					assert.Equal(t, slices.Collect(testSquare.RingSeq(n, movement)), testSquare.Ring(n, movement), strconv.Itoa(n)+": ")
				}
			})
			t.Run("stops at the break", func(t *testing.T) {
				for n := range 3 {
					count := 0
					for range testSquare.RingSeq(n, movement) {
						count++

						break
					}

					assert.Equal(t, count, 1, strconv.Itoa(n)+": ")
				}
			})
			t.Run("allocates nothing", func(t *testing.T) {
				assert.Allocates(t, func() {
					for index := range testSquare.RingSeq(3, movement) {
						sinkPoint = index
					}
				}, 0)
			})
		})
	}
}

func TestSquare_Spiral(t *testing.T) {
	t.Run("a negative radius is nil", func(t *testing.T) {
		assert.Nil(t, testSquare.Spiral(-1))
	})
	t.Run("a zero radius is the point", func(t *testing.T) {
		assert.Equal(t, testSquare.Spiral(0), []Index{testSquare.Point()})
	})
	t.Run("radius one is the point and its diagonal ring", func(t *testing.T) {
		assert.Equal(t, testSquare.Spiral(1), ringsOf(testSquare, 1, MovementDiagonal))
	})
	t.Run("holds the diagonal range", func(t *testing.T) {
		assertRegion(t, Reg(testSquare.Spiral(4)...), Reg(testSquare.Range(4, MovementDiagonal)...))
	})
	t.Run("every step is a cardinal one", func(t *testing.T) {
		spiral := testSquare.Spiral(6)
		for i := 1; i < len(spiral); i++ {
			assert.Equal(t, Square(spiral[i-1]).DistanceTo(spiral[i], MovementCardinal), 1, spiral[i].String()+": ")
		}
	})
	t.Run("never steps back to a ring before", func(t *testing.T) {
		previous := 0
		for _, index := range testSquare.Spiral(4) {
			distance := testSquare.DistanceTo(index, MovementDiagonal)
			assert.GreaterOrEqual(t, distance, previous, index.String()+": ")
			previous = distance
		}
	})
	t.Run("allocates once at its length", func(t *testing.T) {
		spiral := testSquare.Spiral(4)

		assert.Equal(t, cap(spiral), len(spiral))
		assert.Allocates(t, func() {
			sinkPoints = testSquare.Spiral(4)
		}, 1)
	})
}

func BenchmarkSquare_Spiral(b *testing.B) {
	for b.Loop() {
		sinkPoints = testSquare.Spiral(8)
	}
}

func TestSquare_SpiralSeq(t *testing.T) {
	t.Run("yields what Spiral returns", func(t *testing.T) {
		assert.Equal(t, slices.Collect(testSquare.SpiralSeq(3)), testSquare.Spiral(3))
	})
	t.Run("a negative radius yields nothing", func(t *testing.T) {
		assert.Length(t, slices.Collect(testSquare.SpiralSeq(-1)), 0)
	})
	t.Run("stops at the break, wherever it falls", func(t *testing.T) {
		for stop := 1; stop <= len(testSquare.Spiral(3)); stop++ {
			count := 0
			for range testSquare.SpiralSeq(3) {
				count++
				if count == stop {
					break
				}
			}

			assert.Equal(t, count, stop)
		}
	})
}

func TestSquare_Circle(t *testing.T) {
	t.Run("a negative radius is nil", func(t *testing.T) {
		assert.Nil(t, testSquare.Circle(-0.5))
	})
	t.Run("a radius under one is s", func(t *testing.T) {
		for _, radius := range []float64{0, 0.5, 0.99} {
			assert.Equal(t, testSquare.Circle(radius), []Index{testSquare.Point()}, strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("radius one is the cardinal range and the computed distance of a corner the diagonal one", func(t *testing.T) {
		assert.Equal(t, testSquare.Circle(1), testSquare.Range(1, MovementCardinal))
		assert.Equal(t, testSquare.Circle(math.Sqrt(2)), testSquare.Range(1, MovementDiagonal))
	})
	t.Run("holds exactly the indices within the radius", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			assert.Equal(t, testSquare.Circle(radius), circleOf(testSquare, radius), strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("lies between the cardinal range of the radius and the diagonal one", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			circle := Reg(testSquare.Circle(radius)...)
			message := strconv.FormatFloat(radius, 'g', -1, 64) + ": "

			assert.True(t, circle.Encloses(Reg(testSquare.Range(int(radius), MovementCardinal)...)), message)
			assert.True(t, Reg(testSquare.Range(int(radius), MovementDiagonal)...).Encloses(circle), message)
		}
	})
	t.Run("the same under every quarter-turn and reflection about s", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			circle := Reg(testSquare.Circle(radius)...)
			for steps := range 4 {
				var turned, reflected []Index
				for _, index := range circle.Elements() {
					turned = append(turned, Square(index).TurnAround(testSquare.Point(), steps).Point())
					reflected = append(reflected, geom.Pt(index.X, 2*testSquare.Y-index.Y))
				}

				assertRegion(t, Reg(turned...), circle, strconv.FormatFloat(radius, 'g', -1, 64)+" by "+strconv.Itoa(steps)+": ")
				assertRegion(t, Reg(reflected...), circle, strconv.FormatFloat(radius, 'g', -1, 64)+": ")
			}
		}
	})
	t.Run("is in the order of a region", func(t *testing.T) {
		assert.True(t, slices.IsSortedFunc(testSquare.Circle(6.5), Index.Compare))
	})
	t.Run("panics for a non-finite radius", func(t *testing.T) {
		for _, radius := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			assert.PanicsWith(t, func() {
				sinkPoints = testSquare.Circle(radius)
			}, geom.ErrNonFinite)
		}
	})
	t.Run("allocates once, at its length", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			circle := testSquare.Circle(radius)
			assert.Equal(t, cap(circle), len(circle), strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
		assert.Allocates(t, func() {
			sinkPoints = testSquare.Circle(6.5)
		}, 1)
	})
}

func BenchmarkSquare_Circle(b *testing.B) {
	for b.Loop() {
		sinkPoints = testSquare.Circle(10.5)
	}
}

func FuzzSquare_Circle(f *testing.F) {
	f.Add(0, 0, 0.0)
	f.Add(3, -2, 6.5)
	f.Add(40, -17, 1.4142135623730951)
	f.Add(-1000000, 999999, 23.9)

	f.Fuzz(func(t *testing.T, x, y int, radius float64) {
		if max(geom.Abs(x), geom.Abs(y)) > 1e6 || !geom.IsFinite(radius) || radius < -1 || radius > 30 {
			t.Skip()
		}

		center := Sq(x, y)
		assert.Equal(t, center.Circle(radius), circleOf(center, radius), center.String()+" within "+strconv.FormatFloat(radius, 'g', -1, 64)+": ")
	})
}

func TestSquare_CircleSeq(t *testing.T) {
	t.Run("yields what Circle returns", func(t *testing.T) {
		for _, radius := range testCircleRadii {
			assert.Equal(t, slices.Collect(testSquare.CircleSeq(radius)), testSquare.Circle(radius), strconv.FormatFloat(radius, 'g', -1, 64)+": ")
		}
	})
	t.Run("yields nothing for a negative radius", func(t *testing.T) {
		assert.Length(t, slices.Collect(testSquare.CircleSeq(-0.5)), 0)
	})
	t.Run("stops at the break wherever it comes", func(t *testing.T) {
		for stop := 1; stop <= len(testSquare.Circle(2.5)); stop++ {
			count := 0
			for range testSquare.CircleSeq(2.5) {
				count++
				if count == stop {
					break
				}
			}

			assert.Equal(t, count, stop)
		}
	})
	t.Run("panics for a non-finite radius when the walk starts", func(t *testing.T) {
		walk := testSquare.CircleSeq(math.NaN())
		assert.PanicsWith(t, func() {
			sinkPoints = slices.Collect(walk)
		}, geom.ErrNonFinite)
	})
	t.Run("allocates nothing into a buffer with room", func(t *testing.T) {
		buffer := make([]Index, 0, 256)

		assert.Allocates(t, func() {
			sinkPoints = slices.AppendSeq(buffer[:0], testSquare.CircleSeq(6.5))
		}, 0)
	})
}

func TestSquare_Sector(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("sectors of one turn cover the range but s, sharing only their borders", func(t *testing.T) {
				covered := map[Index]int{}
				for _, direction := range movement.Directions() {
					for _, index := range testSquare.Sector(6, direction, 1, movement) {
						covered[index]++
					}
				}

				for _, index := range testSquare.Range(6, movement) {
					times := covered[index]
					if index == testSquare.Point() {
						assert.Equal(t, times, 0)

						continue
					}

					assert.True(t, times == 1 || times == 2 && testSquare.DistanceTo(index, movement)%2 == 0, index.String()+": ")
				}
			})
			t.Run("zero turns is the ray along the direction", func(t *testing.T) {
				for _, direction := range movement.Directions() {
					var ray []Index
					for ring := 1; ring <= 4; ring++ {
						ray = append(ray, geom.Pt(testSquare.X+direction.Offset[int]().X*ring, testSquare.Y+direction.Offset[int]().Y*ring))
					}

					assert.Equal(t, testSquare.Sector(4, direction, 0, movement), ray, direction.String()+": ")
				}
			})
			t.Run("as many turns as directions is the range but s, each ring from the index opposite", func(t *testing.T) {
				full := testSquare.Sector(4, geom.DirectionRight, len(movement.Directions()), movement)

				assertRegion(t, Reg(full...), Reg(testSquare.Range(4, movement)...).Difference(Reg(testSquare.Point())))
				assert.Equal(t, full[0], testSquare.Neighbor(geom.DirectionLeft).Point())
				assert.Equal(t, testSquare.Sector(4, geom.DirectionRight, 99, movement), full)
			})
			t.Run("widens with its turns", func(t *testing.T) {
				for turns := range len(movement.Directions()) {
					narrow, wide := Reg(testSquare.Sector(5, geom.DirectionDown, turns, movement)...), Reg(testSquare.Sector(5, geom.DirectionDown, turns+1, movement)...)

					assert.True(t, wide.Encloses(narrow), strconv.Itoa(turns)+": ")
				}
			})
			t.Run("is ring by ring outward", func(t *testing.T) {
				previous := 0
				for _, index := range testSquare.Sector(6, geom.DirectionUp, 2, movement) {
					distance := testSquare.DistanceTo(index, movement)
					assert.GreaterOrEqual(t, distance, previous)
					previous = distance
				}
			})
			t.Run("turns with its direction", func(t *testing.T) {
				for _, direction := range movement.Directions() {
					var turned []Index
					for _, index := range Sq(0, 0).Sector(5, direction, 3, movement) {
						turned = append(turned, Square(index).Turn(1).Point())
					}

					assert.Equal(t, turned, Sq(0, 0).Sector(5, direction.Turn(2), 3, movement), direction.String()+": ")
				}
			})
			t.Run("is nil for a radius under one, negative turns and a direction not of the movement", func(t *testing.T) {
				assert.Nil(t, testSquare.Sector(0, geom.DirectionRight, 1, movement))
				assert.Nil(t, testSquare.Sector(3, geom.DirectionRight, -1, movement))
				assert.Nil(t, testSquare.Sector(3, geom.DirectionNone, 1, movement))
			})
			t.Run("allocates once, at its length", func(t *testing.T) {
				assert.Equal(t, cap(testSquare.Sector(7, geom.DirectionUp, 2, movement)), SectorLen(7, 2, movement))
				assert.Allocates(t, func() {
					sinkPoints = testSquare.Sector(7, geom.DirectionUp, 2, movement)
				}, 1)
			})
		})
	}
	t.Run("a cardinal sector of one turn is a cone by increasing angle", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).Sector(2, geom.DirectionRight, 1, MovementCardinal), []Index{geom.Pt(1, 0), geom.Pt(1, -1), geom.Pt(2, 0), geom.Pt(1, 1)})
	})
	t.Run("a diagonal sector of one turn walks around the corner of its direction", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).Sector(2, geom.DirectionDownRight, 1, MovementDiagonal), []Index{geom.Pt(1, 1), geom.Pt(2, 1), geom.Pt(2, 2), geom.Pt(1, 2)})
	})
	t.Run("is nil for a diagonal direction under MovementCardinal", func(t *testing.T) {
		assert.Nil(t, testSquare.Sector(3, geom.DirectionDownRight, 1, MovementCardinal))
	})
}

func TestSquare_SectorSeq(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what Sector returns", func(t *testing.T) {
				assert.Equal(t, slices.Collect(testSquare.SectorSeq(4, geom.DirectionLeft, 2, movement)), testSquare.Sector(4, geom.DirectionLeft, 2, movement))
			})
			t.Run("yields nothing for negative turns or a direction not of the movement", func(t *testing.T) {
				assert.Length(t, slices.Collect(testSquare.SectorSeq(4, geom.DirectionLeft, -1, movement)), 0)
				assert.Length(t, slices.Collect(testSquare.SectorSeq(4, geom.DirectionNone, 1, movement)), 0)
			})
			t.Run("stops at the break wherever it comes", func(t *testing.T) {
				for stop := 1; stop <= SectorLen(4, 3, movement); stop++ {
					count := 0
					for range testSquare.SectorSeq(4, geom.DirectionLeft, 3, movement) {
						count++
						if count == stop {
							break
						}
					}

					assert.Equal(t, count, stop)
				}
			})
			t.Run("allocates nothing into a buffer with room", func(t *testing.T) {
				buffer := make([]Index, 0, 128)

				assert.Allocates(t, func() {
					sinkPoints = slices.AppendSeq(buffer[:0], testSquare.SectorSeq(7, geom.DirectionUp, 2, movement))
				}, 0)
			})
		})
	}
}

func TestSquare_SectorContains(t *testing.T) {
	t.Run("the indices of the cone", func(t *testing.T) {
		assert.True(t, Sq(0, 0).SectorContains(2, geom.DirectionRight, 1, MovementCardinal, geom.Pt(1, -1)))
		assert.True(t, Sq(0, 0).SectorContains(2, geom.DirectionRight, 1, MovementCardinal, geom.Pt(2, 0)))
		assert.False(t, Sq(0, 0).SectorContains(2, geom.DirectionRight, 1, MovementCardinal, geom.Pt(2, 1)))
		assert.True(t, Sq(0, 0).SectorContains(2, geom.DirectionDownRight, 1, MovementDiagonal, geom.Pt(2, 1)))
		assert.False(t, Sq(0, 0).SectorContains(2, geom.DirectionDownRight, 1, MovementDiagonal, geom.Pt(2, 0)))
	})
	t.Run("leaves s out", func(t *testing.T) {
		assert.False(t, testSquare.SectorContains(3, geom.DirectionUp, 8, MovementDiagonal, testSquare.Point()))
	})
	t.Run("agrees with Sector", func(t *testing.T) {
		all := geom.Directions()
		directions := append(all[:], geom.DirectionNone)
		for _, movement := range []Movement{MovementCardinal, MovementDiagonal, MovementNone} {
			for radius := -1; radius <= 6; radius++ {
				for turns := -1; turns <= 9; turns++ {
					for _, direction := range directions {
						sector := testSquare.Sector(radius, direction, turns, movement)
						for _, index := range testSquare.Range(max(radius, 0)+1, MovementDiagonal) {
							assert.Equal(t, testSquare.SectorContains(radius, direction, turns, movement, index), slices.Contains(sector, index), movement.String()+" "+strconv.Itoa(radius)+" "+strconv.Itoa(turns)+" "+direction.String()+" at "+index.String()+": ")
						}
					}
				}
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		assert.Allocates(t, func() {
			sinkBool = testSquare.SectorContains(9, geom.DirectionUpLeft, 3, MovementDiagonal, geom.Pt(-2, -9))
		}, 0)
	})
}

func BenchmarkSquare_SectorContains(b *testing.B) {
	for b.Loop() {
		sinkBool = testSquare.SectorContains(9, geom.DirectionUpLeft, 3, MovementDiagonal, geom.Pt(-2, -9))
	}
}

func TestSquare_DistanceTo(t *testing.T) {
	t.Run("cardinal is the Manhattan distance", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).DistanceTo(geom.Pt(3, 4), MovementCardinal), 7)
	})
	t.Run("diagonal is the Chebyshev distance", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).DistanceTo(geom.Pt(3, 4), MovementDiagonal), 4)
	})
}

func TestSquare_DirectionTo(t *testing.T) {
	t.Run("the point itself has no direction", func(t *testing.T) {
		for _, movement := range Movements() {
			assert.Equal(t, testSquare.DirectionTo(testSquare.Point(), movement), geom.DirectionNone, movement.String()+": ")
		}
	})
	t.Run("a neighbor is in its own direction", func(t *testing.T) {
		for _, movement := range Movements() {
			for _, direction := range movement.Directions() {
				assert.Equal(t, testSquare.DirectionTo(testSquare.Neighbor(direction).Point(), movement), direction, movement.String()+" "+direction.String()+": ")
			}
		}
	})
	t.Run("diagonal is the nearest of the eight", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(5, 1), MovementDiagonal), geom.DirectionRight)
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(4, 3), MovementDiagonal), geom.DirectionDownRight)
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(-1, -6), MovementDiagonal), geom.DirectionUp)
	})
	t.Run("cardinal is the nearest of the four", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(4, 3), MovementCardinal), geom.DirectionRight)
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(-4, 3), MovementCardinal), geom.DirectionLeft)
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(2, 3), MovementCardinal), geom.DirectionDown)
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(2, -3), MovementCardinal), geom.DirectionUp)
	})
	t.Run("cardinal answers the horizontal on a diagonal", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(3, 3), MovementCardinal), geom.DirectionRight)
		assert.Equal(t, Sq(0, 0).DirectionTo(geom.Pt(-3, 3), MovementCardinal), geom.DirectionLeft)
	})
	t.Run("has no direction outside the constants", func(t *testing.T) {
		assert.Equal(t, testSquare.DirectionTo(geom.Pt(0, 0), MovementNone), geom.DirectionNone)
	})
}

func TestSquare_LineTo(t *testing.T) {
	t.Run("to the point itself is the point alone", func(t *testing.T) {
		for _, movement := range Movements() {
			assert.Equal(t, testSquare.LineTo(testSquare.Point(), movement), []Index{testSquare.Point()}, movement.String()+": ")
		}
	})
	t.Run("diagonal steps across corners", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).LineTo(geom.Pt(3, 3), MovementDiagonal), []Index{geom.Pt(0, 0), geom.Pt(1, 1), geom.Pt(2, 2), geom.Pt(3, 3)})
	})
	t.Run("cardinal steps along one axis at a time", func(t *testing.T) {
		assert.Equal(t, Sq(0, 0).LineTo(geom.Pt(2, 1), MovementCardinal), []Index{geom.Pt(0, 0), geom.Pt(1, 0), geom.Pt(1, 1), geom.Pt(2, 1)})
	})
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("runs from the point to the target by neighbors", func(t *testing.T) {
				for _, target := range testSquare.Range(5, MovementDiagonal) {
					line := testSquare.LineTo(target, movement)

					assert.Equal(t, line[0], testSquare.Point(), target.String()+": ")
					assert.Equal(t, line[len(line)-1], target, target.String()+": ")
					assert.Length(t, line, testSquare.DistanceTo(target, movement)+1, target.String()+": ")
					for i := 1; i < len(line); i++ {
						assert.Equal(t, Square(line[i-1]).DistanceTo(line[i], movement), 1, target.String()+": ")
					}
				}
			})
			t.Run("allocates once at its length", func(t *testing.T) {
				line := testSquare.LineTo(geom.Pt(-4, 7), movement)

				assert.Equal(t, cap(line), len(line))
				assert.Allocates(t, func() {
					sinkPoints = testSquare.LineTo(geom.Pt(-4, 7), movement)
				}, 1)
			})
		})
	}
	t.Run("panics for a movement outside the constants, which draws no line", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			testSquare.LineTo(geom.Pt(0, 0), MovementNone)
		}, ErrUnknownMovement)
		assert.PanicsWith(t, func() {
			sinkPoints = slices.Collect(testSquare.LineToSeq(geom.Pt(0, 0), Movement(99)))
		}, ErrUnknownMovement)
	})
}

func BenchmarkSquare_LineTo(b *testing.B) {
	for _, movement := range Movements() {
		b.Run(movement.String(), func(b *testing.B) {
			for b.Loop() {
				sinkPoints = testSquare.LineTo(geom.Pt(40, 17), movement)
			}
		})
	}
}

func TestSquare_LineToSeq(t *testing.T) {
	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what Line returns", func(t *testing.T) {
				assert.Equal(t, slices.Collect(testSquare.LineToSeq(geom.Pt(-4, 7), movement)), testSquare.LineTo(geom.Pt(-4, 7), movement))
			})
			t.Run("stops at the break, at the first index and after it", func(t *testing.T) {
				for stop := 1; stop <= 2; stop++ {
					count := 0
					for range testSquare.LineToSeq(geom.Pt(-4, 7), movement) {
						count++
						if count == stop {
							break
						}
					}

					assert.Equal(t, count, stop)
				}
			})
			t.Run("allocates nothing", func(t *testing.T) {
				assert.Allocates(t, func() {
					for index := range testSquare.LineToSeq(geom.Pt(-4, 7), movement) {
						sinkPoint = index
					}
				}, 0)
			})
		})
	}
}

func TestSquare_HasLineOfSight(t *testing.T) {
	origin := Sq(0, 0)

	t.Run("clear", func(t *testing.T) {
		assert.True(t, origin.HasLineOfSight(geom.Pt(3, 0), nil))
		assert.True(t, origin.HasLineOfSight(geom.Pt(3, 0), blockedBy([]Index{})))
		assert.True(t, origin.HasLineOfSight(origin.Point(), nil))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		blocked := blockedBy([]Index{geom.Pt(1, 1)})

		assert.Allocates(t, func() {
			sinkBool = origin.HasLineOfSight(geom.Pt(6, 4), blocked)
		}, 0)
	})
	t.Run("blocked mid", func(t *testing.T) {
		assert.False(t, origin.HasLineOfSight(geom.Pt(3, 0), blockedBy([]Index{geom.Pt(1, 0)})))
		assert.False(t, origin.HasLineOfSight(geom.Pt(3, 0), blockedBy([]Index{geom.Pt(2, 0)})))
	})
	t.Run("blocker beyond target", func(t *testing.T) {
		assert.True(t, origin.HasLineOfSight(geom.Pt(2, 0), blockedBy([]Index{geom.Pt(3, 0)})))
	})
	t.Run("target in blocking list", func(t *testing.T) {
		// can see into, not through
		assert.True(t, origin.HasLineOfSight(geom.Pt(3, 0), blockedBy([]Index{geom.Pt(3, 0)})))
	})
	t.Run("diagonal", func(t *testing.T) {
		assert.True(t, origin.HasLineOfSight(geom.Pt(3, 3), nil))
		assert.False(t, origin.HasLineOfSight(geom.Pt(3, 3), blockedBy([]Index{geom.Pt(1, 1)})))
	})
	t.Run("corner between two blockers is opaque", func(t *testing.T) {
		corner := []Index{geom.Pt(1, 0), geom.Pt(0, 1)}

		assert.False(t, origin.HasLineOfSight(geom.Pt(1, 1), blockedBy(corner)))
		assert.False(t, origin.HasLineOfSight(geom.Pt(2, 2), blockedBy(corner)))
	})
	t.Run("corner beside a single blocker stays open", func(t *testing.T) {
		assert.True(t, origin.HasLineOfSight(geom.Pt(1, 1), blockedBy([]Index{geom.Pt(1, 0)})))
		assert.True(t, origin.HasLineOfSight(geom.Pt(1, 1), blockedBy([]Index{geom.Pt(0, 1)})))
		assert.True(t, origin.HasLineOfSight(geom.Pt(2, 2), blockedBy([]Index{geom.Pt(2, 1)})))
	})
	t.Run("reciprocal", func(t *testing.T) {
		// a Bresenham walk traces a different chain of cells when reversed, so these
		// pairs disagreed until the endpoints were canonicalized
		blocking := []Index{geom.Pt(1, 1)}
		for _, target := range []Index{geom.Pt(1, 2), geom.Pt(2, 1), geom.Pt(2, 4), geom.Pt(4, 2)} {
			t.Run(target.String(), func(t *testing.T) {
				forward := origin.HasLineOfSight(target, blockedBy(blocking))
				backward := Sq(target.XY()).HasLineOfSight(origin.Point(), blockedBy(blocking))

				assert.Equal(t, forward, backward)
			})
		}
	})
	t.Run("reciprocal across a box", func(t *testing.T) {
		blocking := []Index{geom.Pt(1, 1), geom.Pt(-2, 1), geom.Pt(0, -2)}
		for x := -4; x <= 4; x++ {
			for y := -4; y <= 4; y++ {
				a, b := Sq(0, 0), geom.Pt(x, y)

				assert.Equal(t, a.HasLineOfSight(b, blockedBy(blocking)), Sq(x, y).HasLineOfSight(a.Point(), blockedBy(blocking)))
			}
		}
	})
	t.Run("diagonal wall hides everything behind it", func(t *testing.T) {
		var wall []Index
		for i := -3; i <= 3; i++ {
			wall = append(wall, geom.Pt(2+i, 2-i))
		}

		for x := 3; x <= 6; x++ {
			for y := 3; y <= 6; y++ {
				assert.False(t, origin.HasLineOfSight(geom.Pt(x, y), blockedBy(wall)))
			}
		}
	})
}

func BenchmarkSquare_HasLineOfSight(b *testing.B) {
	blocking := []Index{geom.Pt(10, 5), geom.Pt(20, 12), geom.Pt(-4, 3)}

	for b.Loop() {
		sinkBool = Sq(0, 0).HasLineOfSight(geom.Pt(30, 17), blockedBy(blocking))
	}
}

func FuzzSquare_HasLineOfSight(f *testing.F) {
	f.Add(int8(0), int8(0), int8(4), int8(2), uint8(3))
	f.Add(int8(-3), int8(2), int8(5), int8(-6), uint8(17))
	f.Add(int8(1), int8(1), int8(1), int8(1), uint8(0))

	f.Fuzz(func(t *testing.T, x0, y0, x1, y1 int8, seed uint8) {
		from, to := Sq(int(x0)%12, int(y0)%12), geom.Pt(int(x1)%12, int(y1)%12)
		blocked := func(index Index) bool {
			return (index.X*7+index.Y*13+int(seed))%5 == 0
		}
		seen := from.HasLineOfSight(to, blocked)

		assert.Equal(t, Square(to).HasLineOfSight(from.Point(), blocked), seen)
		assert.True(t, from.HasLineOfSight(to, nil))
	})
}

func TestSquare_FieldOfView(t *testing.T) {
	center := Sq(5, 5)
	blocked := func(index Index) bool {
		return index == geom.Pt(5, 6)
	}

	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("a nil blocked is every ring", func(t *testing.T) {
				assert.Equal(t, center.FieldOfView(3, movement, nil), ringsOf(center, 3, movement))
			})
			t.Run("a wall is in sight and hides what is behind it", func(t *testing.T) {
				seen := center.FieldOfView(3, movement, blocked)

				assert.Contains(t, seen, geom.Pt(5, 6))
				assert.NotContains(t, seen, geom.Pt(5, 7))
				assert.Equal(t, seen[0], center.Point())
			})
			t.Run("is exactly the indices of the rings HasLineOfSight sees, in order", func(t *testing.T) {
				every := func(index Index) bool {
					return (index.X*7+index.Y*13)%5 == 2
				}

				var expected []Index
				for _, index := range ringsOf(center, 4, movement) {
					if center.HasLineOfSight(index, every) {
						expected = append(expected, index)
					}
				}

				assert.Equal(t, center.FieldOfView(4, movement, every), expected)
			})
			t.Run("asks about every index at most once and never about s", func(t *testing.T) {
				asked := map[Index]int{}
				center.FieldOfView(4, movement, func(index Index) bool {
					asked[index]++

					return (index.X*7+index.Y*13)%5 == 2
				})

				assert.Equal(t, asked[center.Point()], 0)

				for index, times := range asked {
					assert.Equal(t, times, 1, index.String()+": ")
				}
			})
			t.Run("a negative radius is nil", func(t *testing.T) {
				assert.Nil(t, center.FieldOfView(-1, movement, blocked))
			})
			t.Run("allocates once more for what it asked where something can block", func(t *testing.T) {
				assert.Allocates(t, func() {
					sinkPoints = center.FieldOfView(3, movement, blocked)
				}, 2)
			})
			t.Run("allocates once, at its length, where nothing blocks", func(t *testing.T) {
				assert.Equal(t, cap(center.FieldOfView(3, movement, nil)), RangeLen(3, movement))
				assert.Allocates(t, func() {
					sinkPoints = center.FieldOfView(3, movement, nil)
				}, 1)
			})
		})
	}
}

func TestSquare_FieldOfViewSeq(t *testing.T) {
	blocked := func(index Index) bool {
		return (index.X*7+index.Y*13)%5 == 2
	}

	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what FieldOfView returns", func(t *testing.T) {
				assert.Equal(t, slices.Collect(Sq(5, 5).FieldOfViewSeq(4, movement, blocked)), Sq(5, 5).FieldOfView(4, movement, blocked))
			})
			t.Run("asks about nothing past where it is stopped", func(t *testing.T) {
				asked := 0
				for range Sq(5, 5).FieldOfViewSeq(40, movement, func(Index) bool {
					asked++

					return false
				}) {
					break
				}

				assert.Equal(t, asked, 0)
			})
			t.Run("yields no more than where it is stopped within a ring", func(t *testing.T) {
				var yielded []Index
				for index := range Sq(5, 5).FieldOfViewSeq(4, movement, blocked) {
					yielded = append(yielded, index)
					if len(yielded) == 3 {
						break
					}
				}

				assert.Equal(t, yielded, Sq(5, 5).FieldOfView(4, movement, blocked)[:3])
			})
		})
	}
}

func TestSquare_FieldOfViewSector(t *testing.T) {
	center := Sq(5, 5)
	every := func(index Index) bool {
		return (index.X*7+index.Y*13)%5 == 2
	}

	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("a nil blocked is Sector", func(t *testing.T) {
				assert.Equal(t, center.FieldOfViewSector(4, geom.DirectionDown, 2, movement, nil), center.Sector(4, geom.DirectionDown, 2, movement))
			})
			t.Run("is exactly the indices of Sector HasLineOfSight sees", func(t *testing.T) {
				for turns := range 9 {
					for _, direction := range movement.Directions() {
						expected := []Index{}
						for _, index := range center.Sector(5, direction, turns, movement) {
							if center.HasLineOfSight(index, every) {
								expected = append(expected, index)
							}
						}

						assert.Equal(t, center.FieldOfViewSector(5, direction, turns, movement, every), expected, direction.String()+" "+strconv.Itoa(turns)+": ")
					}
				}
			})
			t.Run("is the part of FieldOfView in the sector", func(t *testing.T) {
				var expected []Index
				for _, index := range center.FieldOfView(5, movement, every) {
					if center.SectorContains(5, geom.DirectionUp, 2, movement, index) {
						expected = append(expected, index)
					}
				}

				assertRegion(t, Reg(center.FieldOfViewSector(5, geom.DirectionUp, 2, movement, every)...), Reg(expected...))
			})
			t.Run("asks about every index at most once and never about s", func(t *testing.T) {
				asked := map[Index]int{}
				center.FieldOfViewSector(5, geom.DirectionLeft, 2, movement, func(index Index) bool {
					asked[index]++

					return every(index)
				})

				assert.Equal(t, asked[center.Point()], 0)

				for index, times := range asked {
					assert.Equal(t, times, 1, index.String()+": ")
				}
			})
			t.Run("is nil where Sector is", func(t *testing.T) {
				assert.Nil(t, center.FieldOfViewSector(0, geom.DirectionUp, 2, movement, every))
				assert.Nil(t, center.FieldOfViewSector(3, geom.DirectionUp, -1, movement, every))
				assert.Nil(t, center.FieldOfViewSector(3, geom.DirectionNone, 2, movement, every))
			})
			t.Run("allocates once more for what it asked where something can block", func(t *testing.T) {
				assert.Allocates(t, func() {
					sinkPoints = center.FieldOfViewSector(8, geom.DirectionUp, 2, movement, every)
				}, 2)
			})
			t.Run("allocates once, at its length, where nothing blocks", func(t *testing.T) {
				assert.Equal(t, cap(center.FieldOfViewSector(3, geom.DirectionUp, 2, movement, nil)), SectorLen(3, 2, movement))
				assert.Allocates(t, func() {
					sinkPoints = center.FieldOfViewSector(3, geom.DirectionUp, 2, movement, nil)
				}, 1)
			})
		})
	}
}

func BenchmarkSquare_FieldOfViewSector(b *testing.B) {
	blocked := func(index Index) bool {
		return (index.X*7+index.Y*13)%5 == 2
	}

	b.Run("quarter", func(b *testing.B) {
		for b.Loop() {
			sinkPoints = Sq(0, 0).FieldOfViewSector(20, geom.DirectionUp, 2, MovementDiagonal, blocked)
		}
	})
	b.Run("long ray", func(b *testing.B) {
		for b.Loop() {
			sinkPoints = Sq(0, 0).FieldOfViewSector(2000, geom.DirectionUp, 0, MovementDiagonal, blocked)
		}
	})
}

func TestSquare_FieldOfViewSectorSeq(t *testing.T) {
	blocked := func(index Index) bool {
		return (index.X*7+index.Y*13)%5 == 2
	}

	for _, movement := range Movements() {
		t.Run(movement.String(), func(t *testing.T) {
			t.Run("yields what FieldOfViewSector returns", func(t *testing.T) {
				assert.Equal(t, slices.Collect(Sq(5, 5).FieldOfViewSectorSeq(4, geom.DirectionRight, 3, movement, blocked)), Sq(5, 5).FieldOfViewSector(4, geom.DirectionRight, 3, movement, blocked))
			})
			t.Run("yields nothing, asks about nothing and allocates nothing where Sector is nil", func(t *testing.T) {
				for _, test := range []struct {
					name      string
					radius    int
					direction geom.Direction
					turns     int
				}{
					{"a radius under one", 0, geom.DirectionRight, 3},
					{"negative turns", 4, geom.DirectionRight, -1},
					{"a direction not of the movement", 4, geom.DirectionNone, 3},
				} {
					t.Run(test.name, func(t *testing.T) {
						asked := 0
						walk := Sq(5, 5).FieldOfViewSectorSeq(test.radius, test.direction, test.turns, movement, func(Index) bool {
							asked++

							return false
						})

						assert.Length(t, slices.Collect(walk), 0)
						assert.Equal(t, asked, 0)
						assert.Allocates(t, func() {
							for index := range walk {
								sinkPoint = index
							}
						}, 0)
					})
				}
			})
		})
	}
	t.Run("asks about nothing past the first index where it is stopped there", func(t *testing.T) {
		asked, needed := 0, 0
		for range Sq(5, 5).FieldOfViewSectorSeq(40, geom.DirectionUpRight, 0, MovementDiagonal, func(Index) bool {
			asked++

			return false
		}) {
			break
		}
		Sq(5, 5).HasLineOfSight(geom.Pt(6, 4), func(Index) bool {
			needed++

			return false
		})

		assert.Greater(t, needed, 0)
		assert.Equal(t, asked, needed)
	})
}

func TestSquare_Point(t *testing.T) {
	assert.Equal(t, Sq(3, -2).Point(), geom.Pt(3, -2))
}

func TestSquare_String(t *testing.T) {
	assert.Equal(t, Sq(3, -2).String(), "(3,-2)")
	assert.Equal(t, fmt.Sprint(Sq(3, -2)), "(3,-2)")
}

func ExampleSquare() {
	s := Sq(2, -1)
	square, err := ParseSquare("(2,-1)")

	fmt.Println(s.Point(), s.Length(MovementCardinal), s.Length(MovementDiagonal))
	fmt.Println(s.String(), square, err)
	// Output:
	// (2,-1) 3 2
	// (2,-1) (2,-1) <nil>
}

func ExampleSquare_Turn() {
	a, b := Sq(3, -1), geom.Pt(1, 0)

	fmt.Println(a.Turn(1), a.TurnAround(b, 1), a.ReflectX(), a.ReflectY())
	// Output:
	// (1,3) (2,2) (3,1) (-3,-1)
}

func ExampleSquare_Chunk() {
	a := Sq(5, 2)

	for _, movement := range Movements() {
		c := a.Chunk(2, movement)
		fmt.Println(c, c.ChunkCenter(2, movement), a.ChunkLocal(2, movement), a.ChunkIndex(2, movement), SqFromChunkIndex(a.ChunkIndex(2, movement), 2, movement))
	}
	// Output:
	// (1,0) (3,2) (2,0) 2 (2,0)
	// (1,0) (5,0) (0,2) 10 (0,2)
}

func ExampleSquare_Neighbors() {
	s, a := Sq(0, 0), geom.Pt(2, -1)

	fmt.Println(s.Neighbors(MovementCardinal), len(s.Neighbors(MovementDiagonal)), s.Neighbor(geom.DirectionUp))
	fmt.Println(s.DirectionTo(a, MovementCardinal), s.DirectionTo(a, MovementDiagonal))
	// Output:
	// [(1,0) (0,1) (-1,0) (0,-1)] 8 (0,-1)
	// Right UpRight
}

func ExampleSquare_Range() {
	s, a := Sq(0, 0), Sq(-3, 2)

	fmt.Println(len(s.Range(2, MovementCardinal)), len(s.Range(2, MovementDiagonal)), len(s.Ring(2, MovementDiagonal)), len(s.Spiral(2)))
	fmt.Println(len(a.LineTo(geom.Pt(3, -1), MovementCardinal)), RangeLen(2, MovementDiagonal))
	// Output:
	// 13 25 16 25
	// 10 25
}

func ExampleSquare_Circle() {
	s := Sq(0, 0)

	fmt.Println(len(s.Circle(math.Sqrt2)), len(s.Circle(2)), len(s.Circle(3.5)))
	// Output:
	// 9 13 37
}

func ExampleSquare_Sector() {
	s := Sq(0, 0)

	fmt.Println(len(s.Sector(3, geom.DirectionUp, 1, MovementCardinal)), len(s.Sector(3, geom.DirectionUp, 1, MovementDiagonal)), len(s.Sector(3, geom.DirectionUp, 2, MovementDiagonal)), SectorLen(3, 1, MovementCardinal))
	fmt.Println(s.SectorContains(3, geom.DirectionUp, 1, MovementCardinal, geom.Pt(1, -2)))
	// Output:
	// 7 7 15 7
	// true
}

func ExampleSquare_HasLineOfSight() {
	a, b := Sq(0, 0), geom.Pt(3, 3)

	fmt.Println(a.HasLineOfSight(b, blockedBy([]Index{geom.Pt(1, 1)})))
	fmt.Println(a.HasLineOfSight(b, blockedBy([]Index{geom.Pt(1, 0)})))
	fmt.Println(a.HasLineOfSight(b, blockedBy([]Index{geom.Pt(1, 0), geom.Pt(0, 1)})))
	fmt.Println(a.LineTo(geom.Pt(3, 1), MovementDiagonal), a.HasLineOfSight(geom.Pt(3, 1), blockedBy([]Index{geom.Pt(2, 0), geom.Pt(1, 1)})))
	fmt.Println(a.LineTo(geom.Pt(2, 2), MovementCardinal), a.HasLineOfSight(geom.Pt(2, 2), blockedBy([]Index{geom.Pt(0, 1)})))
	// Output:
	// false
	// true
	// false
	// [(0,0) (1,0) (2,1) (3,1)] false
	// [(0,0) (0,1) (1,1) (1,2) (2,2)] true
}

func ExampleSquare_FieldOfView() {
	s := Sq(0, 0)
	walls := blockedBy([]Index{geom.Pt(-2, -2), geom.Pt(-1, -2), geom.Pt(2, -3), geom.Pt(3, 0), geom.Pt(2, 1), geom.Pt(2, 2), geom.Pt(-3, 1), geom.Pt(-1, 3)})

	fmt.Println(len(s.FieldOfView(4, MovementCardinal, walls)), len(s.FieldOfView(4, MovementDiagonal, walls)))
	fmt.Println(len(s.FieldOfViewSector(4, geom.DirectionUp, 2, MovementDiagonal, walls)), SectorLen(4, 2, MovementDiagonal))
	// Output:
	// 38 62
	// 16 24
}

func ExampleSquare_Point() {
	a, b := Sq(2, -1), geom.Pt(-1, 2)

	fmt.Println(a.Point().Add(b.Vector()), a.Point().Subtract(b), a.Point().Multiply(2), a.Point().Multiply(-1))
	fmt.Println(a.DistanceTo(b, MovementCardinal), a.DistanceTo(b, MovementDiagonal))
	fmt.Println(MovementCardinal.Directions(), len(MovementDiagonal.Directions()), MovementCardinal.Offset(geom.DirectionUp), MovementCardinal.Contains(geom.DirectionUpRight))
	fmt.Println(geom.DirectionUp.Turn(2), geom.DirectionFromAngle(math.Pi))
	// Output:
	// (1,1) ⟨3,-3⟩ (4,-2) (-2,1)
	// 6 3
	// [Right Down Left Up] 8 ⟨0,-1⟩ false
	// Right Left
}

func blockedBy(indices []Index) func(Index) bool {
	return func(index Index) bool {
		return slices.Contains(indices, index)
	}
}

// ringsOf returns the indices within radius of center, ring by ring outward in the order of Ring.
func ringsOf(center Square, radius int, movement Movement) []Index {
	var rings []Index
	for distance := range radius + 1 {
		rings = append(rings, center.Ring(distance, movement)...)
	}

	return rings
}

// circleOf returns the indices within radius of the center, by the squared distance of each to the
// center against the radius, over the box the radius reaches.
func circleOf(center Square, radius float64) []Index {
	if radius < 0 {
		return nil
	}

	var circle []Index
	reach := int(radius) + 1
	for x := -reach; x <= reach; x++ {
		for y := -reach; y <= reach; y++ {
			if math.Sqrt(float64(x*x+y*y)) <= radius {
				circle = append(circle, geom.Pt(center.X+x, center.Y+y))
			}
		}
	}

	return circle
}

var (
	sinkSquare Square

	testSquare      = Sq(3, -2)
	testChunkRadii  = []int{0, 1, 2, 5}
	testCircleRadii = []float64{0, 0.5, 1, 1.5, math.Sqrt(2), 2, 2.5, 3, 4.25, 5, 6.5, 7, 9.9}
)
