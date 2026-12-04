# Benchmarks

`gravitton/grid` against the maintained grids and grid pathfinders of Go, on the queries where they
answer the same question. Every benchmark has a test beside it that checks each library gives
`gravitton/grid`'s answer on the same map, so a timing never compares different work.

```sh
cd docs/benchmarks
go test .                                                    # the answers agree
go test -run '^$' -bench . -benchmem -count 10 > bench.txt   # the timings
go run ./tables < bench.txt                                  # the tables, medians of the runs
```

`go run ./tables` writes the tables below and those of the package's README between their
`benchmarks` markers. This is its own module, so `gravitton/grid` gains no dependency. CI runs the
agreement tests, under the race detector, and never compares timings. On the maps of 3072 a side
they leave out `s0rg/grid`, whose search takes seconds and gigabytes.

## Compared

| Library                                                   | Last release | Compared on                             |
|-----------------------------------------------------------|--------------|-----------------------------------------|
| [anaseto/gruid](https://codeberg.org/anaseto/gruid)       | 2026         | paths, neighbors, field of view, fields |
| [kelindar/tile](https://github.com/kelindar/tile)         | 2025         | paths, neighbors                        |
| [quasilyte/pathing](https://github.com/quasilyte/pathing) | 2026         | paths of at most 56 steps               |
| [s0rg/grid](https://github.com/s0rg/grid)                 | 2025         | paths, neighbors, field of view         |

`anaseto/gruid` is the roguelike framework of Harmonist and Boohu, `kelindar/tile` and `s0rg/grid`
the other grids of awesome-go's game section, and `quasilyte/pathing` the fastest grid pathfinder of
Go.

## Left out

| Library                                                   | Why                                                                                   |
|-----------------------------------------------------------|---------------------------------------------------------------------------------------|
| [arl/go-detour](https://github.com/arl/go-detour)         | Paths across a navigation mesh, not a grid.                                           |
| [beefsack/go-astar](https://github.com/beefsack/go-astar) | A* over a graph interface, not a grid, and unchanged since 2022.                      |
| [fzipp/astar](https://github.com/fzipp/astar)             | A* over a graph interface, not a grid, allocating thousands of times a path.          |
| [fzipp/pathfind](https://github.com/fzipp/pathfind)       | Paths across polygons, not a grid.                                                    |
| [norendren/go-fov](https://github.com/norendren/go-fov)   | Field of view alone, its algorithm unchanged since 2020; `anaseto/gruid` covers it.   |
| [SolarLune/paths](https://github.com/SolarLune/paths)     | Unchanged since 2023, and the slowest of `quasilyte/pathing`'s own benchmarks.        |
| `s0rg/grid`'s `DijkstraMap`                               | Relaxes the whole map in sweeps until nothing changes, and moves in eight directions. |

## Inputs

`kelindar/tile` moves in four directions alone and holds a `uint32` a cell, so every grid is a
`Grid[uint32]` under `MovementCardinal`, but under `MovementDiagonal` for the field of view.
`kelindar/tile`'s sides are a multiple of three, so its grid is rounded up and the cells past the
map are walls. A `Seq` form row of `gravitton/grid` times the iterator beside its method.

## Results

Go 1.27, medians of the runs, a call each; the best of each column is in bold, and "vs fastest"
is how much longer a call takes than the fastest library's.

<!-- benchmarks -->

### Paths

A* from corner to corner, every step costing one; every library finds a path of the same length,
checked step by step. The benchmark and the test that the libraries agree are in
[path_test.go](path_test.go).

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
are in [path_test.go](path_test.go).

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

### Held paths

A path of the short paths above, held packed and walked back to its cells; both walks give a path as
long as A*'s, checked step by step. The benchmark and the test that the libraries agree are in
[steps_test.go](steps_test.go).

Both hold two bits a step. `quasilyte/pathing`'s path is 16 bytes held by value, at most 56 steps;
`gravitton/grid`'s holds any length in a header of 72 bytes and a word of 8 bytes per 32 steps.

#### No walls

Nothing in the way, 50 × 50.

| Library           |      Time | vs fastest | Memory | Allocations |
|-------------------|----------:|-----------:|-------:|------------:|
| gravitton/grid    |    104 ns |       +75% |  **0** |       **0** |
| quasilyte/pathing | **59 ns** |          – |  **0** |       **0** |

#### Simple wall

One wall down the whole map between the start and the finish, 50 × 50.

| Library           |      Time | vs fastest | Memory | Allocations |
|-------------------|----------:|-----------:|-------:|------------:|
| gravitton/grid    |     96 ns |       +78% |  **0** |       **0** |
| quasilyte/pathing | **54 ns** |          – |  **0** |       **0** |

#### Pocket wall

The start in a pocket that opens away from the finish, 50 × 50.

| Library           |      Time | vs fastest | Memory | Allocations |
|-------------------|----------:|-----------:|-------:|------------:|
| gravitton/grid    |    142 ns |       +63% |  **0** |       **0** |
| quasilyte/pathing | **87 ns** |          – |  **0** |       **0** |

#### Several walls

Walls in several directions around the start, 50 × 50.

| Library           |      Time | vs fastest | Memory | Allocations |
|-------------------|----------:|-----------:|-------:|------------:|
| gravitton/grid    |    118 ns |       +32% |  **0** |       **0** |
| quasilyte/pathing | **89 ns** |          – |  **0** |       **0** |

#### Large map

Tighter walls around the start, in the corner of a map 2050 cells wide and 50 high.

| Library           |      Time | vs fastest | Memory | Allocations |
|-------------------|----------:|-----------:|-------:|------------:|
| gravitton/grid    |    119 ns |       +33% |  **0** |       **0** |
| quasilyte/pathing | **89 ns** |          – |  **0** |       **0** |

### Neighbors

The four neighbors of every cell of the open map of 300 × 300, one call a cell. The benchmark and
the test that the libraries agree are in [neighbors_test.go](neighbors_test.go).

`anaseto/gruid` returns a slice it reuses; `gravitton/grid` allocates the slice it returns, and its
`Seq` form allocates nothing.

| Library                    |       Time | vs fastest |  Memory | Allocations |
|----------------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid             |     2.0 ms |       2.1× | 5.5 MiB |         90k |
| gravitton/grid, `Seq` form |     1.0 ms |        +8% |   **0** |       **0** |
| anaseto/gruid              |     1.2 ms |       +24% |   **0** |       **0** |
| kelindar/tile              | **949 µs** |          – |   **0** |       **0** |
| s0rg/grid                  |     1.1 ms |       +18% |   **0** |       **0** |

### Field of view

The cells in sight within 16 steps of the center, every grid moving in eight directions. The
benchmark and the test that the libraries agree are in [fieldofview_test.go](fieldofview_test.go).

`anaseto/gruid` walks only what is in sight, so it is fastest where little is seen, as in the maze,
where it also sees a few cells past the corners of a corridor, walls and open ground, that
`gravitton/grid` does not. `s0rg/grid` limits a cell by its depth in its octant plus its Euclidean
distance, so it is given twice the radius, which sees every cell within the radius and none past it
on either axis. In the maze each library follows its own rule of sight past a corner, so the test
checks the open map alone.

#### Open, 300 × 300

No walls; from the top-left corner to the cell diagonal to the bottom-right one.

| Library                    |      Time | vs fastest |  Memory | Allocations |
|----------------------------|----------:|-----------:|--------:|------------:|
| gravitton/grid             | **13 µs** |          – |  18 KiB |           1 |
| gravitton/grid, `Seq` form |     13 µs |        +7% | 1.2 KiB |           1 |
| anaseto/gruid              |     15 µs |       +20% |   **0** |       **0** |
| s0rg/grid                  |     16 µs |       +25% |   **0** |       **0** |

#### Maze, 300 × 300

A depth-first maze, its passages on the even indices; from corner to corner.

| Library                    |       Time | vs fastest |  Memory | Allocations |
|----------------------------|-----------:|-----------:|--------:|------------:|
| gravitton/grid             |      21 µs |        14× |  19 KiB |           2 |
| gravitton/grid, `Seq` form |      16 µs |        11× | 1.2 KiB |           1 |
| anaseto/gruid              | **1.5 µs** |          – |   **0** |       **0** |
| s0rg/grid                  |     9.9 µs |       6.5× |   **0** |       **0** |

### Fields

The number of steps from the top-left corner to every cell, checked cell for cell. The benchmark and
the test that the libraries agree are in [field_test.go](field_test.go).

`anaseto/gruid`'s map covers the whole map, built once and reused; `gravitton/grid` builds a field
for each call.

#### Open, 300 × 300

No walls; from the top-left corner to the cell diagonal to the bottom-right one.

| Library        |       Time | vs fastest |   Memory | Allocations |
|----------------|-----------:|-----------:|---------:|------------:|
| gravitton/grid | **1.3 ms** |          – |  376 KiB |           3 |
| anaseto/gruid  |     1.7 ms |       +38% | **96 B** |       **1** |

#### Maze, 300 × 300

A depth-first maze, its passages on the even indices; from corner to corner.

| Library        |       Time | vs fastest |   Memory | Allocations |
|----------------|-----------:|-----------:|---------:|------------:|
| gravitton/grid |     1.3 ms |        +6% |  376 KiB |           3 |
| anaseto/gruid  | **1.2 ms** |          – | **96 B** |       **1** |

### Reachable cells

The cells within 16 steps of the center and the steps to each. The benchmark and the test that the
libraries agree are in [field_test.go](field_test.go).

#### Open, 300 × 300

No walls; from the top-left corner to the cell diagonal to the bottom-right one.

| Library        |       Time | vs fastest |   Memory | Allocations |
|----------------|-----------:|-----------:|---------:|------------:|
| gravitton/grid | **8.0 µs** |          – |   11 KiB |           3 |
| anaseto/gruid  |      21 µs |       2.6× | **96 B** |       **1** |

#### Maze, 300 × 300

A depth-first maze, its passages on the even indices; from corner to corner.

| Library        |       Time | vs fastest |   Memory | Allocations |
|----------------|-----------:|-----------:|---------:|------------:|
| gravitton/grid | **934 ns** |          – |   11 KiB |           3 |
| anaseto/gruid  |      10 µs |        11× | **96 B** |       **1** |

<!-- /benchmarks -->
