package main

import (
	"math"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

const (
	heroCell  = 19.5
	heroReach = 56.0
)

var heroMap = []string{
	"...........................#....................",
	"...........................#....................",
	"...........................#....................",
	"..............#####........#...........G........",
	".....#............#........#....................",
	".....#............#........#.......#............",
	".....#............#........#.......#............",
	".....#............#........#.......#............",
	".....#......S.....#........#.......#............",
	".....#............#........#####...#............",
	".....#............#................#............",
	"..................#................#............",
	"..................#................#............",
	"..................#................#............",
	"..................#................#............",
}

func hero(t theme) []*panel {
	g, found := paint(rect(grid.MovementDiagonal), heroCell, heroMap...)
	start, goal := found.at('S'), found.at('G')
	field := g.Field(start, walkable, func(current, next grid.Cell[Tile]) float64 {
		return stride(g, current.Index(), next.Index())
	})

	p := newPanel(t, g, "field := g.Field(start, passable, cost), field.PathTo(goal)")
	p.clip(heroArea())
	for cell := range g.All() {
		index := cell.Index()
		cost, reached := field.CostTo(index)
		strength := fade(cost, heroReach)
		switch {
		case cell.Value().Wall:
			p.block(index, 0.92, style{fill: t.ink})
		case !reached || strength == 0:
			p.block(index, 0.2, style{fill: t.muted, opacity: 0.35})
		default:
			opacity := glow(strength)
			if int(cost/2)%2 == 1 {
				opacity *= 0.55
			}
			p.block(index, 0.25+float64(0.65*strength), style{fill: t.accent, opacity: opacity})
		}
	}

	var route []point
	for _, index := range field.PathTo(goal) {
		route = append(route, p.center(index))
	}
	p.polyline(route, style{stroke: t.page, width: 9})
	p.polyline(route, style{stroke: t.cool, width: 3.5})
	p.circle(p.center(goal), 10, style{fill: t.cool})
	p.block(start, 0.92, style{fill: t.ink})

	return []*panel{p}
}

func stride(g *grid.Grid[Tile], from, to grid.Index) float64 {
	if from.X == to.X || from.Y == to.Y {
		return 1
	}
	if g.Cell(geom.Pt(from.X, to.Y)).Value().Wall || g.Cell(geom.Pt(to.X, from.Y)).Value().Wall {
		return math.Inf(1)
	}

	return math.Sqrt2
}

func (p *panel) block(index grid.Index, scale float64, s style) {
	p.polygon(p.place.Polygon(index).Scale(scale).Polygon().Points, s)
}
