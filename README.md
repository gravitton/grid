<div align="center" width="100%">

<a href="https://github.com/gravitton">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/logo-light.svg">
  <img alt="Gravitton grid" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/logo-light.svg" width="300">
</picture>
</a>

[![Latest Stable Version][ico-release]][link-release]
[![Build Status][ico-workflow]][link-workflow]
[![Coverage Status][ico-coverage]][link-coverage]
[![Go Dev Reference][ico-go-dev-reference]][link-go-dev-reference]
[![Go Version][ico-go-version]][link-go]
[![Software License][ico-license]][link-licence]

[![Mentioned in Awesome Go][ico-awesome-go]][link-awesome-go]

Generic 2D grids: rectangular, isometric and hexagonal, with sight and pathfinding

<hr>

</div>

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/hero-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/hero-light.svg">
  <img alt="The cost of every cell of a square grid from a start, in bands that bend around the walls and fade outward, and the cheapest path from the start to the goal" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/hero-light.svg">
</picture>
<br>
<sub>Every picture in this README is drawn from what the package returns for the call beside it.</sub>
</p>

## Features

- **Generic** – `Grid[T]` holds a value of any type per cell, in one flat array.
- **Four layouts** – rectangular, isometric, hexagonal flat-top and pointy-top, behind one API.
- **World space** – the cell under a point, the cells under a box, the cells a segment or a ray crosses, and the center, bounds and polygon of every cell.
- **Neighbors** – four or eight on a square grid, six on a hexagonal one, with range, ring, spiral and line.
- **Visibility** – line of sight and field of view on every layout, the same from either end.
- **Pathfinding** – A*, Dijkstra, greedy best-first and breadth-first, with fields for movement ranges and flow.
- **Regions** – immutable sets of cells with set operations, borders, growth and components.
- **Draw order** – the cells in view, back to front, whatever the layout.
- **Hex layout** – the world space of hexes kept outside a grid, over `gravitton/hexagon`.
- **Extras** – `Square` lattice queries, JSON, and `Seq` forms that allocate nothing.

The rules behind them are in the [package documentation][link-go-dev-reference].

## Installation

```shell
go get github.com/gravitton/grid
```

```go
import "github.com/gravitton/grid"
```

## Usage

A grid stores a value per cell, and every question it answers takes a callback reading that value.
The figures below use one tile type:

```go
type Tile struct {
	Wall bool    // blocks the way and the view
	Cost float64 // what a step onto the tile costs
}

walkable := func(cell grid.Cell[Tile]) bool {
	return !cell.Value().Wall
}

opaque := func(cell grid.Cell[Tile]) bool {
	return cell.Value().Wall
}

cost := func(current, next grid.Cell[Tile]) float64 {
	return next.Value().Cost
}
```

The map at the top, call by call:

```go
g := grid.NewIsometric[Tile](geom.Sz(40, 40), grid.IsometricPixelCellScale(40))
g.Fill(Tile{Cost: 1})
g.Cell(geom.Pt(21, 8)).Set(Tile{Wall: true}) // and the other walls; rough ground is Tile{Cost: 5}

scout, goal := geom.Pt(14, 24), geom.Pt(27, 12)
g.FieldOfView(scout, 8, opaque)     // the 116 cells the scout sees, the walls in front included
g.Path(scout, goal, walkable, cost) // 32 cells around the wall and the rough ground, at a cost of 31

view := geom.BoxFromMin(g.Bounds().Center().Add(geom.Vec(-468.0, -110.0)), geom.Sz(936.0, 280.0))
for cell := range g.DrawOrder(view) { // the cells in the window shown, back to front
	// draw cell.Polygon()
}
```

The three maps below it, painted into a `NewRect`, a `NewIsometric` and a `NewHexPointyTop` grid,
run one function:

```go
scout, goal := geom.Pt(0, 2), geom.Pt(8, 4)

explore := func(g *grid.Grid[Tile]) {
	g.FieldOfView(scout, 5, opaque)     // 23 cells on a square grid, 24 on a hexagonal one
	g.Path(scout, goal, walkable, cost) // a cost of 14 on a square grid, 12 on a hexagonal one
}
```

In every figure a wall is a solid cell, and rough ground, costing five, is green.

### Grids

Four constructors, one for each layout, return the same `*Grid[T]`, so everything below holds on
all of them. An index is a `grid.Index`, the `geom.Point[int]` of a column and a row, on every
layout. The origin, the dot, is the top-left corner of the bounds, the dashed box.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/grids-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/grids-light.svg">
  <img alt="A grid of four columns and three rows in each layout, rectangular, isometric, flat-top and pointy-top, each cell labelled with its column and row, with the bounds of each grid dashed and its origin at the top-left corner" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/grids-light.svg">
</picture>
</p>

```go
size := geom.Sz(4, 3)

grid.NewRect[Tile](size, grid.RectCellScale(48))                 // squares
grid.NewIsometric[Tile](size, grid.IsometricPixelCellScale(68))  // 2:1 diamonds, (0,0) at the top
grid.NewHexFlatTop[Tile](size, grid.HexFlatTopCellScale(54))     // odd columns shifted down
grid.NewHexPointyTop[Tile](size, grid.HexPointyTopCellScale(48)) // odd rows shifted right
```

Options are set in a callback, on [`SquareOptions`][link-go-dev-reference] for the square grids and
`HexOptions` for the hexagonal ones:

```go
grid.NewRect[Tile](size, grid.RectCellScale(48), func(options *grid.SquareOptions) {
	options.Movement = grid.MovementDiagonal // 8 neighbors
	options.Origin = geom.Pt(100.0, 50.0)    // the top-left corner of the grid in the world
})

grid.NewHexFlatTop[Tile](size, grid.HexFlatTopCellScale(54), func(options *grid.HexOptions) {
	options.EvenOffset = true // even columns shifted instead
})
```

A constructor takes the cell scale: the size of a square or a diamond, the circumradius per axis
of a hexagon. The helpers give it from the width a tile is drawn at:

| Helper                       | Tile, `w` wide                 |
|------------------------------|--------------------------------|
| `RectCellScale`              | Square, `w` tall               |
| `IsometricCellScale`         | Diamond at 30°, `w·0.577` tall |
| `IsometricPixelCellScale`    | Diamond, `w/2` tall            |
| `HexFlatTopCellScale`        | Regular hex, `w·√3/2` tall     |
| `HexPointyTopCellScale`      | Regular hex, `w·2/√3` tall     |
| `HexFlatTopPixelCellScale`   | Squashed hex, `w·3/4` tall     |
| `HexPointyTopPixelCellScale` | Squashed hex, `w` tall         |

### Cells

A `Cell` is a handle on one index of a grid, two words passed by value. What belongs to one cell
is asked of the cell; what relates cells, of the grid.

```go
g := grid.NewRect[Tile](geom.Sz(7, 7), grid.RectCellScale(20))
g.Fill(Tile{Cost: 1})

cell := g.Cell(geom.Pt(3, 4)) // Cell(3,4)
cell.Value().Cost = 5         // a pointer into the grid, nil outside it
cell.Set(Tile{Wall: true})    // a write outside the grid does nothing
cell.IsContained()            // true; also g.Contains(index)
g.Size()                      // 7x7; also Width and Height

for cell := range g.All() { // every cell, row by row
	cell.Value().Cost = 1
}

g.Select(walkable) // a Region of the cells a callback picks
g.Clone()          // a copy with storage of its own; also Fill and Clear
g.Layer[bool]()    // a grid of another type over the same cells, an index of one an index of the other
```

Outside the grid nothing panics: a read gives the zero answer, a write does nothing, and a query
from an index outside is empty.

### World space

`IndexAt` gives the cell under a point, for the cursor or a unit moving freely. Every dot below
is coloured by the cell it gives: a point on an edge goes to the same side in every cell, so the
cells tile the bounds with no gap and no overlap.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/world-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/world-light.svg">
  <img alt="Points across a grid in each of the four layouts, each coloured by the cell IndexAt gives it, with the outlines of the cells drawn over them" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/world-light.svg">
</picture>
</p>

```go
g := grid.NewRect[Tile](geom.Sz(4, 3), grid.RectCellScale(48))

g.IndexAt(geom.Pt(75.0, 60.0)) // (1,1), the cell under a point; CellAt gives it as a cell

cell := g.Cell(geom.Pt(1, 1))
cell.Center()  // (72,72)
cell.Bounds()  // (48,48)-(96,96), the geom.Box around the tile
cell.Polygon() // the square, diamond or hexagon to draw or hit-test
cell.Matrix()  // the geom.Matrix that lays a sprite of the unit square onto the tile's box

g.Bounds()      // (0,0)-(192,144)
g.CellSize()    // 48x48, one tile as drawn
g.CellSpacing() // the step between two tiles, smaller than the tile where they interlock
g.CellScale()   // what the constructor took; also Origin

g.MoveTo(geom.Pt(100.0, 50.0))    // the top-left corner of the bounds, to scroll the grid
g.Rescale(grid.RectCellScale(64)) // the scale of a tile, to zoom it
```

`CoverBox` gives the cells under a box, for a sprite or a collider: those whose square, diamond or
hexagon shares a point with it, a cell it only touches included.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-box-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-box-light.svg">
  <img alt="One box over a grid in each of the four layouts, rectangular, isometric, flat-top and pointy-top, with the cells CoverBox gives for it filled: four squares, and the diamonds and hexagons its outline reaches" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-box-light.svg">
</picture>
</p>

```go
g.CoverBox(geom.BoxFromMin(geom.Pt(60.0, 30.0), geom.Sz(54.0, 42.0))) // (1,0) (1,1) (2,0) (2,1)
```

`CoverSegment` gives the cells a segment crosses, in order along it, for a shot that stops at the
first cell that blocks it.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-segment-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-segment-light.svg">
  <img alt="One segment, a dot at each end, over a grid in each of the four layouts, rectangular, isometric, flat-top and pointy-top, with the cells CoverSegment gives for it filled and numbered in the order it crosses them" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-segment-light.svg">
</picture>
</p>

```go
g.CoverSegment(geom.Seg(geom.Pt(15.0, 15.0), geom.Pt(180.0, 75.0))) // (0,0) (1,0) (2,0) (2,1) (3,1)
```

`CoverRay` gives those a ray crosses, until it leaves the grid.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-ray-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-ray-light.svg">
  <img alt="One ray from a dotted origin over a grid in each of the four layouts, with the cells CoverRay gives for it filled and numbered in the order it crosses them, up to where it leaves the grid and goes on dashed" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cover-ray-light.svg">
</picture>
</p>

```go
g.CoverRay(geom.Ry(geom.Pt(24.0, 120.0), geom.Vec(1.0, -1.0))) // (0,2) (1,1) (2,0)
```

### Drawing

`DrawOrder` yields the cells in view back to front, in the order the layout needs, so a tile is
never drawn over one in front of it.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/draw-order-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/draw-order-light.svg">
  <img alt="A grid of four by three cells in each layout, numbered in the order DrawOrder yields them: row by row on a rectangular and a pointy-top grid, by the sum of column and row on an isometric one, and row by row with the higher columns first on a flat-top one" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/draw-order-light.svg">
</picture>
</p>

```go
for cell := range g.DrawOrder(viewport) { // a zero box walks the whole grid
	draw(cell.Polygon(), cell.Value())
}
```

| Layout         | Order                                      |
|----------------|--------------------------------------------|
| Rectangular    | Row by row, top to bottom                  |
| Isometric      | By depth, `column + row` ascending         |
| Hex flat-top   | Row by row, the columns drawn higher first |
| Hex pointy-top | Row by row                                 |

A tile partly in view is included; a cell outside the grid never is.

### Neighbors and distance

A square grid moves in four directions or eight, as its `Movement` says, and a hexagonal one in
six. Neighbors come by increasing angle, clockwise on a screen from the right, and a neighbor is
exactly a cell at distance one.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/movement-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/movement-light.svg">
  <img alt="The neighbors of a cell numbered in order, four with cardinal movement and eight with diagonal movement, and the distance from that cell to every other, Manhattan with cardinal movement and Chebyshev with diagonal movement" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/movement-light.svg">
</picture>
</p>

```go
c := geom.Pt(3, 3)

g.Neighbors(c)               // [(4,3) (3,4) (2,3) (3,2)], inside the grid; also NeighborsSeq
g.Distance(c, geom.Pt(5, 1)) // 4, Manhattan; 2 with MovementDiagonal, Chebyshev
cell.Neighbors()             // the same, from a cell; also DistanceTo
```

`Distance` alone measures between any two indices, inside the grid or not.

### Movement

`Movement` names those two ways, over the directions of [`gravitton/geometry`][link-geometry]:

```go
grid.MovementCardinal.Directions()                           // Right, Down, Left, Up
grid.MovementDiagonal.Offsets()                              // the 8 steps as vectors, by increasing angle
grid.MovementCardinal.Offset(geom.DirectionUp)               // ⟨0,-1⟩, the zero vector for a direction it lacks
grid.MovementCardinal.Contains(geom.DirectionUpRight)        // false
grid.MovementDiagonal.Distance(geom.Pt(0, 0), geom.Pt(3, 5)) // 5, Chebyshev; MovementCardinal gives 8

grid.Movements()                    // both, as a fresh array
grid.ParseMovement("Diagonal")      // the name back to the constant, "None" to MovementNone
json.Marshal(grid.MovementCardinal) // "Cardinal"
```

### Range, ring, spiral and line

`Range` is exactly the cells within a radius by `Distance`, so its shape follows the movement:
a diamond, a square, a hexagon.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/range-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/range-light.svg">
  <img alt="The range of radius 2 around a cell: a diamond with cardinal movement, a square with diagonal movement, and a hexagon on a flat-top and a pointy-top grid" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/range-light.svg">
</picture>
</p>

```go
g.Range(c, 2) // a Region of the 13 cells within two steps; 25 with MovementDiagonal, 19 on a hexagonal grid
cell.Range(2) // the same, from a cell
```

A ring, a spiral and a line walk the grid in its own indices, on every layout. On a grid with
`MovementDiagonal`:

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/traversal-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/traversal-light.svg">
  <img alt="On a grid with diagonal movement, the ring of radius 2 numbered in order, the spiral of radius 2 numbered from the center outward, and a line between two cells; and the same line on a grid with cardinal movement" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/traversal-light.svg">
</picture>
</p>

```go
g.Ring(c, 2)   // the 16 cells exactly two steps away, by increasing angle from the right
g.Spiral(c, 2) // the 25 cells of Range as one line of steps outward, each across an edge

a, b := geom.Pt(0, 5), geom.Pt(6, 1)
g.Line(a, b) // the 7 cells from a to b, each a neighbor of the last; 11 with MovementCardinal
```

A ring and a spiral keep the cells inside the grid; a line is measured between any two indices, as
`Distance` is. Each has a `Seq` form, `RangeSeq`, `RingSeq`, `SpiralSeq` and `LineSeq`, that walks
the cells without a buffer and stops where you break:

```go
for index := range g.SpiralSeq(c, 5) { // nearest first, stops at the break
	if free(index) {
		break
	}
}
```

Every step of a spiral is one the grid allows, so on squares it goes ring by square ring under either
movement. With `MovementCardinal` that is not nearest first, since a corner is farther than its ring:
walk `RingSeq` by growing radius there.

To reuse a buffer, collect a `Seq` form with the standard library's `slices.AppendSeq`.

### Line of sight

Sight runs between the centers of two cells. A wall it passes through blocks it; where it passes
exactly through a corner, it takes both cells beside the corner to block: a diagonal wall is
opaque, a single pillar is not.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/corners-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/corners-light.svg">
  <img alt="Three cases of a line of sight from a to b on a square grid: through a wall is hidden, past the corner of a single pillar is seen, through the corner between two walls is hidden" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/corners-light.svg">
</picture>
</p>

```go
a, b := geom.Pt(0, 0), geom.Pt(3, 3)

g.HasLineOfSight(a, b, opaque) // false with a wall at (1,1), in the way
                               // true with a wall at (1,0) alone, a pillar
                               // false with walls at (1,0) and (0,1), a diagonal wall
```

The rule reads the same from either end, so two cells always see each other or neither does, and
neither end blocks. A hexagonal grid uses the rule of [`gravitton/hexagon`][link-hexagon].

### Field of view

`FieldOfView` is the cells within a radius that a cell sees: what a unit sees, or what a blast
reaches. A wall is in sight and hides what lies behind it, and what lies outside the grid blocks
nothing.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/sight-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/sight-light.svg">
  <img alt="The field of view of radius 6 of a cell among walls, on a grid with cardinal movement, one with diagonal movement and a pointy-top grid: the cells it sees, and the cells within the radius it does not" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/sight-light.svg">
</picture>
</p>

```go
g.FieldOfView(c, 6, opaque) // the 76 of the 85 cells within six steps that c sees; also FieldOfViewSeq
cell.FieldOfView(6, opaque) // the same, from a cell
```

It asks `opaque` about each cell once and never about `c`. What blocks the view is apart from what
blocks the way, so each is its own callback: water is seen across, and a unit can stand where it
hides.

### Pathfinding

`Path` is the cheapest path where no step costs less than one, both ends included, or nil where
there is none.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/paths-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/paths-light.svg">
  <img alt="Two paths between a and b past a wall and a band of rough ground: breadth-first takes the fewest steps, 18, through the rough ground at a cost of 30; Path goes around it in 20 steps at a cost of 20" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/paths-light.svg">
</picture>
</p>

```go
a, b := geom.Pt(1, 4), geom.Pt(13, 4)

g.PathBreadthFirst(a, b, walkable) // 19 cells, the fewest steps, through the rough ground: a cost of 30
g.Path(a, b, walkable, cost)       // 21 cells around it, the cheapest: a cost of 20
cell.PathTo(b, walkable, cost)     // the same, from a cell
```

A nil callback means no constraint: every cell is passable, every step costs one. A cost of +Inf
is a step never taken; a negative cost or a NaN panics.

`Path` is A*. To ask for a search by name:

| Method                                         | Algorithm         | Weighted | Shortest |
|------------------------------------------------|-------------------|----------|----------|
| `PathBreadthFirst(start, goal, passable)`      | Breadth-first     | no       | in steps |
| `PathUniformCost(start, goal, passable, cost)` | Dijkstra          | yes      | yes      |
| `PathGreedyBestFirst(start, goal, passable)`   | Greedy best-first | no       | no       |
| `PathAStar(start, goal, passable, cost)`       | A*                | yes      | at ≥ 1   |

A step cheaper than one makes the guess `Path` adds overestimate the rest of the way, so it can
return a path costlier than the cheapest, where `PathUniformCost` needs no guess:

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cheap-steps-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cheap-steps-light.svg">
  <img alt="Two paths between a and b past a road of cells costing 0.1 a step: Path goes straight along the ground in 12 steps at a cost of 12; PathUniformCost takes the road in 18 steps at a cost of 2.7" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/cheap-steps-light.svg">
</picture>
</p>

```go
a, b := geom.Pt(1, 4), geom.Pt(13, 4)

g.Path(a, b, walkable, cost)            // 13 cells straight along the ground: a cost of 12
g.PathUniformCost(a, b, walkable, cost) // 19 cells along the road of 0.1 a step: a cost of 2.7
```

### Fields

A `Field` is what a search reached: every cell, the step back toward its start and the cost of
getting there. `Reachable` is where a unit can move on a budget, with the way to each cell. A field
searched from a goal serves every unit heading there, each following `Next`, where a step costs
the same both ways.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/fields-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/fields-light.svg">
  <img alt="The cells a unit reaches on a budget of 6, each labelled with its cost, and the path to one of them; an arrow in every cell pointing one step toward a goal around the walls" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/fields-light.svg">
</picture>
</p>

```go
reach := g.Reachable(u, 6, walkable, cost) // the 35 cells u reaches for 6 or less

reach.CostTo(p)  // 5, true: what it costs to get there
reach.PathTo(p)  // [(5,4) (6,4) (6,5) (7,5) (7,6) (7,7)], from u to p; also AppendPathTo
reach.StepsTo(p) // the same path in two bits a step, for a unit to keep; read back by All
reach.Next(p)    // (7,6), true: one step back toward u
reach.Region()   // the cells to highlight; also All, Len and Contains

flow := g.Field(goal, walkable, nil) // every cell with a way to the goal
flow.Next(geom.Pt(3, 3))             // (3,4), true: the step to take toward the goal

exits := g.FieldFrom(grid.Reg(west, east), walkable, nil) // every cell led to the nearer exit
```

`Field` is breadth-first with a nil cost and Dijkstra with one; `FieldBreadthFirst` and
`FieldUniformCost` ask for them by name. `FieldFrom` spreads from several starts at once, each
cell holding its way to the nearest: a Dijkstra map.

### Regions

`Region` is an immutable set of indices, held once each and sorted. Every query that returns a
set of cells returns one, and what depends on which cells are adjacent is asked of the grid:

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/regions-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/regions-light.svg">
  <img alt="A region of two pieces, one with a hole: its two components; the region grown by one step; the region shrunk by one step; and its border, around the hole as well" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/regions-light.svg">
</picture>
</p>

```go
g.Components(r)  // its 2 pieces, as regions
g.IsConnected(r) // false
g.Grow(r, 1)     // the 60 cells of r and within one step of it
g.Shrink(r, 1)   // the 6 cells of r more than one step from its outside
g.Border(r)      // the 25 cells of r with a neighbor outside it, around the hole as well
```

A region is walked in the same order whatever order it was built in, by column and then by row:

```go
r := grid.Reg(geom.Pt(4, 4), geom.Pt(1, 1), geom.Pt(5, 2), geom.Pt(2, 3), geom.Pt(1, 4),
	geom.Pt(4, 1), geom.Pt(2, 4), geom.Pt(1, 2), geom.Pt(4, 2))

r.Elements() // (1,1) (1,2) (1,4) (2,3) (2,4) (4,1) (4,2) (4,4) (5,2), however r was built
```

A region knows nothing of the grid it came from, so the set operations serve every layout:

```go
blast := g.Range(geom.Pt(9, 3), 1) // what a blast hits

r.Intersection(blast)     // the 3 cells in both; also Union, Difference and SymmetricDifference, one pass each
r.Intersects(blast)       // true, without building it; also Encloses
r.Contains(geom.Pt(3, 2)) // false, the hole; a binary search
r.Len()                   // 31; also IsEmpty and Equal

for index := range r.All() { // by x, then by y
	highlight(g.Cell(index))
}

grid.Reg(a, b, c)    // a region of the given indices, in any order, with repeats
grid.Reg(indices...) // or of a slice
json.Marshal(r)      // an array of points
```

It is `container.Set` over `grid.Index`, from [`gravitton/container`][link-container].

### Saving

A grid is written as JSON with its layout and its values, a value as its type writes it, so a save
file can hold one in a struct of its own:

```go
data, err := json.Marshal(g) // {"k":"Rect","m":"Cardinal","c":{"w":20,"h":20},"o":{"x":0,"y":0},"v":{…}}

var loaded grid.Grid[Tile]
err = json.Unmarshal(data, &loaded) // the same grid; what no constructor builds is an error

g.Snapshot(visit) // a pointer to the values, then to the layout, to hash, capture or restore them
```

### Squares

The lattice math of squares is `Square`'s, the counterpart of a `hex.Hex`, walked through in
[docs/squares.md](docs/squares.md): neighbors, ranges, circles, chunks, sectors, lines and sight,
with no grid around them. An index of a square grid is one already, with no system between them:

```go
g := grid.NewRect[Tile](size, grid.RectCellScale(32))

s := grid.Square(geom.Pt(3, 2)) // the square of a cell
g.Cell(s.Point())               // and its cell back

s.Range(2, grid.MovementCardinal) // the 13 squares g.Range(s.Point(), 2) gives, with no grid to clip them
```

A set of squares is a `Region`, which `grid.Reg` builds from any of them.

### Hexagons

The coordinate math of hexagons is [`gravitton/hexagon`][link-hexagon]'s; this package places
them in the world. An index of a hexagonal grid is the offset coordinate of its system:
`OffsetOddQ` on a flat-top grid, `OffsetOddR` on a pointy-top one, and the even systems with
`EvenOffset`. The system converts it to a `hex.Hex` and back:

```go
import hex "github.com/gravitton/hexagon"

g := grid.NewHexFlatTop[Tile](size, grid.HexFlatTopCellScale(32))

h := hex.OffsetOddQ.From(geom.Pt(3, 2)) // Hex{3, 1}, the hex of a cell
g.Cell(hex.OffsetOddQ.To(h))            // and its cell back
```

Hexes with no grid around them need no conversion: a set of them is a `container.Set` like
`Region`:

```go
seen := container.SetOf(hex.Pt(0, 0).Range(3)...) // a set of hex.Hex
seen.Intersection(container.SetOf(hex.Pt(3, -1).Range(1)...))
```

A `HexLayout` places such hexes on an unbounded plane, for a map whose data lives elsewhere: in a
`map[hex.Hex]T`, a `container.Set`, a chunked world. Its indices are in the coordinate system it
is built with, and the center of index zero is its origin.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/hex-layout-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/hex-layout-light.svg">
  <img alt="The hexes within two steps of the center, placed by a pointy-top and a flat-top layout and labelled with their axial coordinates, and by a pointy-top layout in the odd-r offset system, labelled with their offset coordinates; on the first, a point and the hex it falls in" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/hex-layout-light.svg">
</picture>
</p>

```go
layout := grid.NewHexPointyTopLayout(grid.HexPointyTopCellScale(48), hex.Axial)

h := hex.Pt(2, -1)
layout.Center(h.Point())  // (72,-41.57), from the center of index zero at the origin
layout.Polygon(h.Point()) // the hexagon to draw or hit-test
layout.Bounds(h.Point())  // the geom.Box around it

hex.Axial.From(layout.IndexAt(geom.Pt(80.0, -50.0))) // Hex{2, -1}, the hex under a point

layout.CellSize()                              // 48x55.43, one hex as drawn; also CellSpacing and CellScale
layout.MoveTo(geom.Pt(400.0, 300.0))           // the center of index zero, to scroll the map
layout.Rescale(grid.HexPointyTopCellScale(64)) // the scale of a hex, to zoom it
```

Built with another system, the same hexes keep their places and take its indices: `hex.OffsetOddR`
numbers them as a pointy-top grid does. Moved to the center of a grid's index zero, a layout of the
grid's scale and system places every cell where the grid does, and puts a point on an edge
on the same side.

Full reference: [pkg.go.dev][link-go-dev-reference].

## Showcase

A lab of the package, live, built on [`gravitton/engine`][link-engine]: a map on square, isometric
and hexagonal cells, a scout that walks the cheapest path to the cell clicked and lights what it
sees, and the tiles drawn back to front.

<p align="center">
<a href="https://gravitton.github.io/engine/showcase/grid/">
<img alt="A scout walking the cheapest path to its goal over a map of grass, forest and mountains, the cells it sees lit and the rest darkened, on a grid of each layout" src="https://gravitton.github.io/engine/showcase/grid/screencast.gif" width="640">
</a>
</p>

[Play it in the browser](https://gravitton.github.io/engine/showcase/grid/), or read
[its source][link-showcase].

## Resources

- [What a 2D game needs in Go][link-post-libraries]

## Benchmarks

`gravitton/grid` against [anaseto/gruid](https://codeberg.org/anaseto/gruid),
[kelindar/tile](https://github.com/kelindar/tile),
[quasilyte/pathing](https://github.com/quasilyte/pathing) and
[s0rg/grid](https://github.com/s0rg/grid): medians of time, memory and
allocations a call, the best of each column in bold. The other benchmarks and the libraries left out
are in [docs/benchmarks](docs/benchmarks).

<!-- benchmarks -->

### Paths

A* from corner to corner, every step costing one; every library finds a path of the same length,
checked step by step. The benchmark and the test that the libraries agree are in
[path_test.go](docs/benchmarks/path_test.go).

`s0rg/grid` ranks a node by what its callback returns alone, with no estimate of the rest of the
way, so it is given a step cost of one, a uniform-cost search; the callback of its README returns
the distance to the goal, which is quicker but not the shortest, as `quasilyte/pathing`'s table
times it.

#### Open, 300 × 300

No walls; from the top-left corner to the cell diagonal to the bottom-right one.

| Library        |      Time | vs fastest |      Memory | Allocations |
|----------------|----------:|-----------:|------------:|------------:|
| gravitton/grid | **19 µs** |          – | **9.5 KiB** |       **1** |
| anaseto/gruid  |     48 µs |       2.5× |      29 KiB |          12 |
| kelindar/tile  |    196 µs |        10× |     9.6 KiB |           5 |
| s0rg/grid      |     31 ms |      1.6k× |      23 MiB |        359k |

#### Maze, 300 × 300

A depth-first maze, its passages on the even indices; from corner to corner.

| Library        |       Time | vs fastest |      Memory | Allocations |
|----------------|-----------:|-----------:|------------:|------------:|
| gravitton/grid | **747 µs** |          – | **169 KiB** |       **1** |
| anaseto/gruid  |     896 µs |       +20% |     669 KiB |          20 |
| kelindar/tile  |     811 µs |        +9% |     205 KiB |          13 |
| s0rg/grid      |     2.9 ms |       3.9× |     4.0 MiB |         47k |

#### Open, 3072 × 3072

No walls; from corner to corner.

| Library        |       Time | vs fastest |     Memory | Allocations |
|----------------|-----------:|-----------:|-----------:|------------:|
| gravitton/grid | **204 µs** |          – | **96 KiB** |       **1** |
| anaseto/gruid  |     802 µs |       3.9× |    357 KiB |          18 |
| kelindar/tile  |      11 ms |        55× |    9.8 MiB |          11 |
| s0rg/grid      |      5.6 s |       27k× |    2.5 GiB |         38M |

#### Maze, 3072 × 3072

A depth-first maze; from corner to corner, along a path of millions of cells.

| Library        |      Time | vs fastest |     Memory | Allocations |
|----------------|----------:|-----------:|-----------:|------------:|
| gravitton/grid | **85 ms** |          – | **15 MiB** |       **4** |
| anaseto/gruid  |    157 ms |       +85% |     43 MiB |          37 |
| kelindar/tile  |    152 ms |       +79% |    156 MiB |          39 |
| s0rg/grid      |    540 ms |       6.4× |    435 MiB |        4.7M |

### Short paths

A* on the five maps of [quasilyte/pathing's own
benchmarks](https://github.com/quasilyte/pathing/tree/master/_bench), from their start to their
finish, so its table and these read together. The benchmark and the test that the libraries agree
are in [path_test.go](docs/benchmarks/path_test.go).

`quasilyte/pathing` joins here alone: it packs a path into a fixed array of steps and a map into
three bits a cell, and reuses one search state, so it allocates nothing, but caps a path at 56 steps
and a map at eight kinds of cell.

#### No walls

Nothing in the way, 50 × 50.

| Library           |       Time | vs fastest |  Memory | Allocations |
|-------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid    | **1.5 µs** |          – |   640 B |           1 |
| anaseto/gruid     |     2.7 µs |       +81% | 2.1 KiB |           8 |
| kelindar/tile     |     6.7 µs |       4.5× |   256 B |           1 |
| quasilyte/pathing |     3.2 µs |       2.2× |   **0** |       **0** |
| s0rg/grid         |     320 µs |       216× | 353 KiB |        5.2k |

#### Simple wall

One wall down the whole map between the start and the finish, 50 × 50.

| Library           |       Time | vs fastest |  Memory | Allocations |
|-------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid    |     8.5 µs |       +38% |   576 B |           1 |
| anaseto/gruid     |      12 µs |       2.0× | 2.1 KiB |           8 |
| kelindar/tile     |      18 µs |       2.9× |   256 B |           1 |
| quasilyte/pathing | **6.1 µs** |          – |   **0** |       **0** |
| s0rg/grid         |     192 µs |        31× | 217 KiB |        3.4k |

#### Pocket wall

The start in a pocket that opens away from the finish, 50 × 50.

| Library           |       Time | vs fastest |  Memory | Allocations |
|-------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid    |      16 µs |       +65% |   896 B |           1 |
| anaseto/gruid     |      22 µs |       2.4× | 2.1 KiB |           8 |
| kelindar/tile     |      55 µs |       5.8× |   258 B |           1 |
| quasilyte/pathing | **9.4 µs** |          – |   **0** |       **0** |
| s0rg/grid         |     360 µs |        38× | 387 KiB |        5.9k |

#### Several walls

Walls in several directions around the start, 50 × 50.

| Library           |       Time | vs fastest |  Memory | Allocations |
|-------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid    |      12 µs |       +65% |   768 B |           1 |
| anaseto/gruid     |      16 µs |       2.2× | 2.1 KiB |           8 |
| kelindar/tile     |      33 µs |       4.5× |   257 B |           1 |
| quasilyte/pathing | **7.3 µs** |          – |   **0** |       **0** |
| s0rg/grid         |     131 µs |        18× | 168 KiB |        2.4k |

#### Large map

Tighter walls around the start, in the corner of a map 2050 cells wide and 50 high.

| Library           |       Time | vs fastest |  Memory | Allocations |
|-------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid    |     9.7 µs |       +45% |   768 B |           1 |
| anaseto/gruid     |      13 µs |       +95% | 2.1 KiB |           8 |
| kelindar/tile     |      25 µs |       3.7× |   256 B |           1 |
| quasilyte/pathing | **6.7 µs** |          – |   **0** |       **0** |
| s0rg/grid         |     128 µs |        19× | 164 KiB |        2.3k |

<!-- /benchmarks -->

## Credits

- [Tomáš Novotný](https://github.com/tomas-novotny)
- [All Contributors][link-contributors]

## License

The MIT License (MIT). Please see [License File][link-licence] for more information.


[ico-license]:              https://img.shields.io/github/license/gravitton/grid.svg?style=flat-square&color=lightgrey
[ico-workflow]:             https://img.shields.io/github/actions/workflow/status/gravitton/grid/main.yml?branch=main&style=flat-square
[ico-release]:              https://img.shields.io/github/v/release/gravitton/grid?style=flat-square&color=e8883a
[ico-go-version]:           https://img.shields.io/github/go-mod/go-version/gravitton/grid?style=flat-square&color=007d9c
[ico-go-dev-reference]:     https://img.shields.io/badge/go.dev-reference-007d9c?style=flat-square
[ico-coverage]:             https://img.shields.io/coverallsCoverage/github/gravitton/grid?style=flat-square
[ico-awesome-go]:           https://awesome.re/mentioned-badge-flat.svg

[link-release]:             https://github.com/gravitton/grid/releases
[link-go]:                  https://go.dev/doc/devel/release
[link-contributors]:        https://github.com/gravitton/grid/contributors
[link-licence]:             ./LICENSE.md
[link-workflow]:            https://github.com/gravitton/grid/actions
[link-go-dev-reference]:    https://pkg.go.dev/github.com/gravitton/grid
[link-coverage]:            https://coveralls.io/github/gravitton/grid
[link-awesome-go]:          https://github.com/avelino/awesome-go#game-development
[link-post-libraries]:      https://gravitton.github.io/blog/posts/gravitton-libraries/
[link-container]:           https://github.com/gravitton/container
[link-engine]:              https://github.com/gravitton/engine
[link-geometry]:            https://github.com/gravitton/geometry
[link-hexagon]:             https://github.com/gravitton/hexagon
[link-showcase]:            https://github.com/gravitton/engine/tree/main/examples/showcase/grid#readme
