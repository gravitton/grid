# Squares

`grid.Square` is to a square grid what [`hex.Hex`](https://github.com/gravitton/hexagon) is to a
hexagonal one: an index with the lattice math `geom.Point` does not have, and no grid around it. A
method whose answer depends on which squares are adjacent takes a `Movement`: `MovementCardinal`
steps to the four neighbors across an edge, `MovementDiagonal` to all eight.

<p align="center">
<sub>Every picture in this guide is drawn from what the package returns for the call beside it.</sub>
</p>

## Usage

### Coordinates

A square is a column and a row, `x` and `y`, the `geom.Point[int]` it converts to and from, so its
arithmetic is `geom.Point`'s. Its length is the steps from the origin under a movement: the
Manhattan distance under `MovementCardinal`, the Chebyshev distance under `MovementDiagonal`.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-coordinates-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-coordinates-light.svg">
  <img alt="A patch of squares labelled with their coordinates, and the steps from the origin to each, under cardinal and under diagonal movement" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-coordinates-light.svg">
</picture>
</p>

```go
s := grid.Sq(2, -1)

s.Point()                       // (2,-1), the geom.Point it is
s.Length(grid.MovementCardinal) // 3, steps from the origin; 2 with MovementDiagonal

s.String()                 // "(2,-1)"
grid.ParseSquare("(2,-1)") // the string back to the square
```

An index of a grid converts with `grid.Square(index)`, and back with `Point`.

### Arithmetic

A square has no arithmetic of its own: it is a `geom.Point[int]`, whose arithmetic it borrows
through `Point`, and `grid.Square` turns the result back into a square.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-arithmetic-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-arithmetic-light.svg">
  <img alt="Two squares a and b with the sum of a and b, the difference of a and b, and a multiplied by two and by minus one" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-arithmetic-light.svg">
</picture>
</p>

```go
a, b := grid.Sq(2, -1), geom.Pt(-1, 2)

a.Point().Add(b.Vector())              // (1,1)
a.Point().Subtract(b)                  // ⟨3,-3⟩, the vector from b to a
a.Point().Multiply(2)                  // (4,-2)
a.DistanceTo(b, grid.MovementCardinal) // 6, the length of the difference; 3 with MovementDiagonal
```

### Directions

The directions are `geom.Direction`'s eight, ordered by increasing angle: clockwise as drawn on a
screen with Y pointing down. A `Movement` takes four of them or all eight.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-directions-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-directions-light.svg">
  <img alt="The four directions of cardinal movement and the eight of diagonal movement around a square, each with its index and angle" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-directions-light.svg">
</picture>
</p>

```go
grid.MovementCardinal.Directions()                    // [Right Down Left Up]
grid.MovementDiagonal.Directions()                    // all 8, by increasing angle from Right
grid.MovementCardinal.Offset(geom.DirectionUp)        // ⟨0,-1⟩, the zero vector for a direction it lacks
grid.MovementCardinal.Contains(geom.DirectionUpRight) // false

geom.DirectionUp.Turn(2)         // Right, two eighth-turns of increasing angle
geom.DirectionFromAngle(math.Pi) // Left, the nearest of the eight
```

### Neighbors

Neighbors come by increasing angle from the right: clockwise as drawn on a screen with Y pointing
down. `DirectionTo` splits the plane among the directions of the movement.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-neighbors-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-neighbors-light.svg">
  <img alt="The four neighbors of a square under cardinal movement and the eight under diagonal movement, numbered in order, and every square around it coloured by the cardinal direction toward it" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-neighbors-light.svg">
</picture>
</p>

```go
s := grid.Sq(0, 0)

s.Neighbors(grid.MovementCardinal)                   // the 4 squares beside s, by increasing angle from the right; also NeighborsSeq
s.Neighbors(grid.MovementDiagonal)                   // all 8, across a corner too
s.Neighbor(geom.DirectionUp)                         // (0,-1)
s.DirectionTo(geom.Pt(2, -1), grid.MovementCardinal) // Right, the nearest of the four; UpRight of the eight
```

Under `MovementCardinal` a square exactly on a diagonal takes the horizontal direction.

### Range, ring, spiral and line

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-traversal-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-traversal-light.svg">
  <img alt="A filled cardinal range of radius 2, the diagonal ring of radius 2 numbered in order, the spiral of radius 2 numbered from the center outward, and a cardinal line between two squares" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-traversal-light.svg">
</picture>
</p>

```go
s.Range(2, grid.MovementCardinal)  // the 13 squares within two steps, a diamond; a square of 25 with MovementDiagonal
s.Ring(2, grid.MovementDiagonal)   // the 16 at exactly two steps, in order around
s.Spiral(2)                        // the 25 squares around s as one line of cardinal steps outward

a := grid.Sq(-3, 2)
a.LineTo(geom.Pt(3, -1), grid.MovementCardinal) // the 10 squares from a to (3,-1), each a neighbor of the one before
```

`Range` comes in the order of a `Region`, so `grid.Reg` takes it as it is. `Ring(1)` is exactly
`Neighbors`. A negative radius gives `nil`, a zero radius the square alone.

Each of them has a `Seq` form that walks the squares without a buffer:

```go
for near := range s.SpiralSeq(5) { // ring by square ring, stops at the break
	if occupied[near] {
		break
	}
}
```

A spiral is nearest first by the steps of `MovementDiagonal`. By those of `MovementCardinal` a corner
is farther than the rest of its ring, so walk `RingSeq` by growing radius for that order.

To reuse a buffer, collect the `Seq` form with the standard library's `slices.AppendSeq`: it
works with every one of them and allocates nothing once the buffer has room.

```go
buffer := make([]grid.Index, 0, grid.RangeLen(2, grid.MovementDiagonal)) // 25 squares within radius 2; RingLen sizes a ring
buffer = slices.AppendSeq(buffer[:0], s.RangeSeq(2, grid.MovementDiagonal))
```

### Circles

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-circles-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-circles-light.svg">
  <img alt="The circles of radius the square root of two, two and three and a half around a square, each drawn over the squares whose centers it holds: the diagonal range of one, the cardinal range of two, and a disc between the two ranges of three" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-circles-light.svg">
</picture>
</p>

```go
s.Circle(math.Sqrt2) // the 9 squares whose centers lie within √2 of s: the diagonal range of one; also CircleSeq
s.Circle(2)          // the 13 of the cardinal range of two
s.Circle(3.5)        // 37 squares, between the cardinal and the diagonal range of three
```

`Circle` is the round area beside the diamond and the square of `Range`: the squares whose centers
lie within a Euclidean radius, with neighbors across an edge one apart and the border included. It
needs no movement, and it always lies between the cardinal and the diagonal range of its radius.

### Chunks

A map too large for one grid, or one that wraps around, is cut into chunks: the ranges of one
radius tile the plane, so every square lies in exactly one chunk, and the chunks form a square grid
of their own. Under `MovementCardinal` they are diamonds:

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-chunks-cardinal-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-chunks-cardinal-light.svg">
  <img alt="A map tiled with diamond chunks of radius 2 in four colours: the chunk holding a square outlined, the square as far from the origin as from the center of its chunk, and every square numbered by its index within its chunk" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-chunks-cardinal-light.svg">
</picture>
</p>

```go
a := grid.Sq(5, 2)

c := a.Chunk(2, grid.MovementCardinal)  // (1,0), the chunk of radius 2 holding a, a square of the coarser grid
c.ChunkCenter(2, grid.MovementCardinal) // (3,2), the center of that chunk; Chunk of it is the chunk again
a.ChunkLocal(2, grid.MovementCardinal)  // (2,0), a from the center of its chunk, where a map of radius 2 wraps it
a.ChunkIndex(2, grid.MovementCardinal)  // 2, its slot in a slice of RangeLen(2, MovementCardinal), the same in every chunk
```

Under `MovementDiagonal` they are squares of 2r+1 a side:

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-chunks-diagonal-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-chunks-diagonal-light.svg">
  <img alt="A map tiled with square chunks of radius 2 in four colours: the chunk holding a square outlined, the square as far from the origin as from the center of its chunk, and every square numbered by its index within its chunk" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-chunks-diagonal-light.svg">
</picture>
</p>

```go
d := a.Chunk(2, grid.MovementDiagonal)  // (1,0)
d.ChunkCenter(2, grid.MovementDiagonal) // (5,0)
a.ChunkLocal(2, grid.MovementDiagonal)  // (0,2)
a.ChunkIndex(2, grid.MovementDiagonal)  // 10, its slot in a slice of RangeLen(2, MovementDiagonal)
```

`Neighbors` of a chunk are the chunks around it, and `c.ChunkCenter(2, movement).Range(2,
movement)` lists its squares. A map that wraps around is the chunk of its own radius repeated over
the plane: `ChunkLocal` wraps a position back onto it, and a slice of `RangeLen` indexed by
`ChunkIndex` holds its tiles, so any square, on the map or off its edge, reads its tile without a
wrap. `SqFromChunkIndex` is the square of a slot.

### Sectors

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-sectors-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-sectors-light.svg">
  <img alt="The sector of radius 3 toward up around a square, numbered ring by ring: one turn wide under cardinal movement, with one square on its border outlined, one turn wide under diagonal movement, and two turns wide under diagonal movement" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-sectors-light.svg">
</picture>
</p>

```go
s.Sector(3, geom.DirectionUp, 1, grid.MovementCardinal) // the 7 squares of the cone a quarter-turn wide, without s; also SectorSeq
s.Sector(3, geom.DirectionUp, 1, grid.MovementDiagonal) // the 7 of the cone an eighth-turn wide
s.Sector(3, geom.DirectionUp, 2, grid.MovementDiagonal) // the 15 of the cone a quarter-turn wide
grid.SectorLen(3, 1, grid.MovementCardinal)             // 7, sizes a buffer as RangeLen does

s.SectorContains(3, geom.DirectionUp, 1, grid.MovementCardinal, geom.Pt(1, -2)) // true, the outlined square, without walking the cone
```

A sector is the cone in front of a unit: the squares within a number of turns about the direction,
half either side, both borders included, so it is the same on both sides. A turn is a step between
the directions of the movement, a quarter of a full turn under `MovementCardinal` and an eighth
under `MovementDiagonal`, and the direction must be one of the movement. Zero turns is the ray
along the direction, and as many turns as the movement has directions the whole range around the
square.

`SectorContains` answers for one square in constant time and without allocating, where looking it
up in `Sector` builds the whole cone. Together with `HasLineOfSight` it asks whether a unit sees
one target in its arc:

```go
s.SectorContains(5, facing, 2, grid.MovementDiagonal, enemy) && s.HasLineOfSight(enemy, blocked)
```

### Line of sight

Sight walks from one square center to the other a square at a time, in integers. A blocker the
walk steps onto blocks it; where the walk crosses a corner, it takes both squares beside the corner
to block, so a diagonal run of walls is opaque and a single pillar is not.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-sight-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-sight-light.svg">
  <img alt="Three cases of a line of sight from a to b: a wall on the line hides b, a single wall beside the corner the line crosses does not, and two walls on both sides of the corner do" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-sight-light.svg">
</picture>
</p>

```go
a, b := grid.Sq(0, 0), geom.Pt(3, 3)

among := func(walls ...grid.Index) func(grid.Index) bool {
	return func(index grid.Index) bool {
		return slices.Contains(walls, index)
	}
}

a.HasLineOfSight(b, among(geom.Pt(1, 1)))               // false, in the way
a.HasLineOfSight(b, among(geom.Pt(1, 0)))               // true, a pillar beside the corner
a.HasLineOfSight(b, among(geom.Pt(1, 0), geom.Pt(0, 1))) // false, a diagonal wall
```

The rule reads the same from either end, so two squares always see each other or neither does, and
neither end ever blocks. It needs no movement, and it differs from `LineTo`, which picks one square
per step: a square off the line can block the sight, and one the line steps onto need not.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-walk-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-walk-light.svg">
  <img alt="Three maps with walls, the squares of the line to the target outlined and the line between the centers drawn: two walls beside the corner a diagonal line slips between hide the target from sight only, one wall beside a cardinal line hides it from neither, and the one wall the cardinal line steps onto hides it from the walk only" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-walk-light.svg">
</picture>
</p>

```go
a := grid.Sq(0, 0) // among as above

a.LineTo(geom.Pt(3, 1), grid.MovementDiagonal)                      // (0,0) (1,0) (2,1) (3,1), between (2,0) and (1,1)
a.HasLineOfSight(geom.Pt(3, 1), among(geom.Pt(2, 0), geom.Pt(1, 1))) // false, both beside the corner it crosses

a.LineTo(geom.Pt(2, 2), grid.MovementCardinal)        // (0,0) (0,1) (1,1) (1,2) (2,2), stepping beside the diagonal
a.HasLineOfSight(geom.Pt(2, 2), among(geom.Pt(1, 0))) // true, as walking the line says
a.HasLineOfSight(geom.Pt(2, 2), among(geom.Pt(0, 1))) // true, where walking the line says false
```

### Field of view

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-field-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-field-light.svg">
  <img alt="The field of view of a square among walls: every square within four steps, seen or hidden, under cardinal and under diagonal movement, and the squares of the cone two turns wide toward up, seen or hidden" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-field-light.svg">
</picture>
</p>

```go
walls := among(geom.Pt(-2, -2), geom.Pt(-1, -2), geom.Pt(2, -3), geom.Pt(3, 0), geom.Pt(2, 1), geom.Pt(2, 2), geom.Pt(-3, 1), geom.Pt(-1, 3))

s.FieldOfView(4, grid.MovementCardinal, walls) // the 38 of the 41 squares within four steps that s sees; also FieldOfViewSeq
s.FieldOfView(4, grid.MovementDiagonal, walls) // 62 of 81

s.FieldOfViewSector(4, geom.DirectionUp, 2, grid.MovementDiagonal, walls) // the 16 seen of the 24 of the sector; also FieldOfViewSectorSeq
```

`FieldOfView` gives the squares of `Range` that `HasLineOfSight` sees, ring by ring in the order of `Ring`, and
`FieldOfViewSector` those of `Sector`. Each asks `blocked` about a square at most once, the first
time a line passes it, where a line to every square would ask about the near ones again and again.
`blocked` is a `func(grid.Index) bool`: `slices.Contains` on a short list of walls is enough on a
small board; on a larger one use a lookup in a map or a grid.

### Rotation and reflection

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-transform-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-transform-light.svg">
  <img alt="A square turned around the origin in four quarter-turns, the same square turned around another square, and the square reflected across the x- and the y-axis" src="https://raw.githubusercontent.com/gravitton/grid/refs/heads/main/docs/images/square-transform-light.svg">
</picture>
</p>

```go
a, b := grid.Sq(3, -1), geom.Pt(1, 0)

a.Turn(1)          // (1,3), a quarter-turn around the origin, clockwise on a screen
a.TurnAround(b, 1) // (2,2), around b; negative steps turn the other way
a.ReflectX()       // (3,1), across the x-axis, the row negated
a.ReflectY()       // (-3,-1), across the y-axis, the column negated
```

### Coordinate systems

A square grid has one coordinate system, the column and the row, so where a hex converts between
axial, offset and doubled coordinates, a square has nothing to convert: `grid.Square(index)` and
`Point` are the whole of it.

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/gravitton/grid#Square).
