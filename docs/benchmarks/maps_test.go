package benchmarks

import (
	"fmt"
	"image"
	"math/rand/v2"
	"strings"
	"sync"
)

const (
	smallSide = 300
	largeSide = 3072
)

func openPlan(side int) plan {
	return plan{name: fmt.Sprintf("open-%d", side), size: image.Pt(side, side), walls: make([]bool, side*side), goal: image.Pt(side-2, side-2)}
}

func mazePlan(side int) plan {
	walls := make([]bool, side*side)
	for i := range walls {
		walls[i] = true
	}

	random := rand.New(rand.NewPCG(1, 2))
	steps := [4]image.Point{{2, 0}, {0, 2}, {-2, 0}, {0, -2}}
	room := image.Rect(0, 0, side-1, side-1)
	walls[0] = false
	stack := []image.Point{{}}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		random.Shuffle(len(steps), func(i, j int) {
			steps[i], steps[j] = steps[j], steps[i]
		})

		carved := false
		for _, step := range steps {
			next := at.Add(step)
			if !next.In(room) || !walls[next.Y*side+next.X] {
				continue
			}

			between := at.Add(step.Div(2))
			walls[between.Y*side+between.X] = false
			walls[next.Y*side+next.X] = false
			stack = append(stack, next)
			carved = true
			break
		}
		if !carved {
			stack = stack[:len(stack)-1]
		}
	}

	return plan{name: fmt.Sprintf("maze-%d", side), size: image.Pt(side, side), walls: walls, goal: image.Pt(side-2, side-2)}
}

func layoutPlan(name string, rows []string) plan {
	p := plan{name: name, size: image.Pt(len(rows[0]), len(rows))}
	p.walls = make([]bool, p.size.X*p.size.Y)
	for y, row := range rows {
		for x, mark := range row {
			switch mark {
			case 'x':
				p.walls[y*p.size.X+x] = true
			case 'S':
				p.start = image.Pt(x, y)
			case 'F':
				p.goal = image.Pt(x, y)
			}
		}
	}

	return p
}

var (
	plans = sync.OnceValue(func() []plan {
		return []plan{openPlan(smallSide), mazePlan(smallSide)}
	})
	largePlans = sync.OnceValue(func() []plan {
		return []plan{openPlan(largeSide), mazePlan(largeSide)}
	})
	shortPlans = sync.OnceValue(func() []plan {
		return []plan{
			layoutPlan("no_walls", []string{
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"   S                                              ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                     F            ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
			}),
			layoutPlan("simple_wall", []string{
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"   S           x    F                             ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"               x                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
			}),
			layoutPlan("pocket_wall", []string{
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"  xxxxxxxxxxxxxxxxxxxxxxxxxxxxx                   ",
				"                              x                   ",
				"                              x                   ",
				"                              x                   ",
				"                              x  F                ",
				"                              x                   ",
				"                              x                   ",
				"                              x                   ",
				"        S                     x                   ",
				"                              x                   ",
				"                              x                   ",
				"                              x                   ",
				"                              x                   ",
				"                              x                   ",
				"                              x                   ",
				"  xxxxxxxxxxxxxxxxxxxxxxxxxxxxx                   ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
			}),
			layoutPlan("multi_wall", []string{
				"         x                             x          ",
				"    S    x                             x          ",
				"                                       x          ",
				"         x                             x          ",
				"xxxxx    x                             x          ",
				"         xxxxxxxxx                     x          ",
				"         x       x                     x          ",
				"  xxxxxxxx       x                     x          ",
				"         x       x                     x          ",
				"         x       xxxxxxxxxxxxxxxxxxxxxxx          ",
				"         x       x                                ",
				"         x       x                                ",
				"                 x F                              ",
				"                 x                                ",
				"                 x                                ",
				"                 x          x                     ",
				"                 x          x                     ",
				"                            x                     ",
				"         xxxxxxxxx          x                     ",
				"                 x          x                     ",
				"xxxx             x          x                     ",
				"                            x                     ",
				"                            x                     ",
				"                            x                     ",
				"                            x                     ",
				"xxxxxxxxxx                  x                     ",
				"                            x                     ",
				"                  x         x                     ",
				"                  x         x                     ",
				"                  x                               ",
				"                  x                               ",
				"                  x                               ",
				"                  x                               ",
				"                  x                               ",
				"                  x                               ",
				"                  x                               ",
				"                  x                               ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
				"                                                  ",
			}),
			layoutPlan("large_map", []string{
				"         x                             x          " + strings.Repeat(" ", 2000),
				"    S    x                             x          " + strings.Repeat(" ", 2000),
				"                                       x          " + strings.Repeat(" ", 2000),
				"         x    xxxxxxxxx                x          " + strings.Repeat(" ", 2000),
				"xxxxx    x            x                x          " + strings.Repeat(" ", 2000),
				"         xxxx xxxx    x                x          " + strings.Repeat(" ", 2000),
				"         x       x    x                x          " + strings.Repeat(" ", 2000),
				"  xxxxxxxx xxxxx xxxxxxxxxxx           x          " + strings.Repeat(" ", 2000),
				"                 x                     x          " + strings.Repeat(" ", 2000),
				"  xxxxxx xxxxxxxxxxxxxx xx xxxxxxxxxxxxx          " + strings.Repeat(" ", 2000),
				"       x x       x    x                           " + strings.Repeat(" ", 2000),
				"       xxx       x    x                           " + strings.Repeat(" ", 2000),
				"              x  x F                              " + strings.Repeat(" ", 2000),
				"    xxxxxxxxxxx  xxxx x                           " + strings.Repeat(" ", 2000),
				"              x       x                           " + strings.Repeat(" ", 2000),
				"              x  x    x     x                     " + strings.Repeat(" ", 2000),
				"              x  x          x                     " + strings.Repeat(" ", 2000),
				"                            x                     " + strings.Repeat(" ", 2000),
				"         xxxxxxxxx          x                     " + strings.Repeat(" ", 2000),
				"                 x          x                     " + strings.Repeat(" ", 2000),
				"xxxx             x          x                     " + strings.Repeat(" ", 2000),
				"                            x                     " + strings.Repeat(" ", 2000),
				"                            x                     " + strings.Repeat(" ", 2000),
				"                            x                     " + strings.Repeat(" ", 2000),
				"                            x                     " + strings.Repeat(" ", 2000),
				"xxxxxxxxxx                  x                     " + strings.Repeat(" ", 2000),
				"                            x                     " + strings.Repeat(" ", 2000),
				"                  x         x                     " + strings.Repeat(" ", 2000),
				"                  x         x                     " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                  x                               " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
				"                                                  " + strings.Repeat(" ", 2000),
			}),
		}
	})
)
