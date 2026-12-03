package grid_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/gravitton/assert"
	geom "github.com/gravitton/geometry"
	. "github.com/gravitton/grid"
)

func TestSteps_Start(t *testing.T) {
	t.Run("is where the path starts", func(t *testing.T) {
		assert.Equal(t, walledGrid().FieldBreadthFirst(testGoal, walkable).StepsTo(testStart).Start(), testGoal)
	})
	t.Run("the empty path starts at the origin", func(t *testing.T) {
		assert.Equal(t, Steps{}.Start(), geom.Pt(0, 0))
	})
}

func TestSteps_End(t *testing.T) {
	t.Run("is where the path ends", func(t *testing.T) {
		assert.Equal(t, walledGrid().FieldBreadthFirst(testGoal, walkable).StepsTo(testStart).End(), testStart)
	})
	t.Run("the empty path ends at the origin", func(t *testing.T) {
		assert.Equal(t, Steps{}.End(), geom.Pt(0, 0))
	})
}

func TestSteps_Len(t *testing.T) {
	t.Run("counts the indices, both ends included", func(t *testing.T) {
		field := walledGrid().FieldBreadthFirst(testStart, walkable)

		assert.Equal(t, field.StepsTo(testGoal).Len(), len(field.PathTo(testGoal)))
		assert.Equal(t, field.StepsTo(testStart).Len(), 1)
	})
	t.Run("the empty path has none", func(t *testing.T) {
		assert.Equal(t, Steps{}.Len(), 0)
	})
}

func TestSteps_All(t *testing.T) {
	t.Run("yields the path from its start to its end, on every kind of grid", func(t *testing.T) {
		for name, g := range ruleGrids(geom.Sz(40, 40)) {
			for cell := range g.All() {
				if (cell.Index().X*7+cell.Index().Y*13)%5 == 2 {
					cell.Set(1)
				}
			}
			g.Cell(geom.Pt(20, 20)).Set(0)
			field := g.FieldBreadthFirst(geom.Pt(20, 20), walkable)

			for index := range field.All() {
				assert.Equal(t, slices.Collect(field.StepsTo(index).All()), field.PathTo(index), name+" to "+index.String()+": ")
			}
		}
	})
	t.Run("yields the path from its start to its end, on every layout", func(t *testing.T) {
		for name, g := range kindGrids(geom.Sz(20, 20), geom.Sz(32.0, 20.0), geom.Pt(0.0, 0.0)) {
			field := g.FieldBreadthFirst(geom.Pt(3, 17), nil)

			for index := range field.All() {
				assert.Equal(t, slices.Collect(field.StepsTo(index).All()), field.PathTo(index), name+" to "+index.String()+": ")
			}
		}
	})
	t.Run("the empty path yields nothing", func(t *testing.T) {
		assert.Length(t, slices.Collect(Steps{}.All()), 0)
	})
	t.Run("yields no more than where it is stopped", func(t *testing.T) {
		steps := walledGrid().FieldBreadthFirst(testStart, walkable).StepsTo(testGoal)

		for _, stop := range []int{1, 3} {
			var yielded []Index
			for index := range steps.All() {
				yielded = append(yielded, index)
				if len(yielded) == stop {
					break
				}
			}

			assert.Length(t, yielded, stop)
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		steps := walledGrid().FieldBreadthFirst(testStart, walkable).StepsTo(testGoal)

		assert.Allocates(t, func() {
			for index := range steps.All() {
				sinkPoint = index
			}
		}, 0)
	})
}

func BenchmarkSteps_All(b *testing.B) {
	benchmarkGrids(b, func(b *testing.B, g *Grid[int]) {
		steps := g.FieldBreadthFirst(geom.Pt(0, 0), nil).StepsTo(geom.Pt(63, 63))

		for b.Loop() {
			for index := range steps.All() {
				sinkPoint = index
			}
		}
	})
}

func ExampleSteps() {
	g := NewRect[bool](geom.Sz(5, 3), RectCellScale(32))
	g.Fill(true)
	g.Cell(geom.Pt(2, 0)).Set(false)
	g.Cell(geom.Pt(2, 1)).Set(false)

	walkable := func(cell Cell[bool]) bool {
		return *cell.Value()
	}

	steps := g.FieldBreadthFirst(geom.Pt(4, 0), walkable).StepsTo(geom.Pt(0, 0))

	fmt.Println(steps.Start(), steps.End(), steps.Len())
	fmt.Println(slices.Collect(steps.All()))
	// Output:
	// (4,0) (0,0) 9
	// [(4,0) (4,1) (4,2) (3,2) (2,2) (1,2) (1,1) (1,0) (0,0)]
}
