package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	results, err := parseResults(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	for _, p := range pages {
		if err := p.write(results); err != nil {
			log.Fatal(err)
		}
	}
}

type page struct {
	path   string
	base   string
	groups []group
}

func (p page) write(results results) error {
	text, err := os.ReadFile(p.path)
	if err != nil {
		return err
	}

	before, rest, found := strings.Cut(string(text), startMarker)
	if !found {
		return fmt.Errorf("tables: %s has no %s", p.path, startMarker)
	}
	_, after, found := strings.Cut(rest, endMarker)
	if !found {
		return fmt.Errorf("tables: %s has no %s", p.path, endMarker)
	}

	var tables strings.Builder
	for _, g := range p.groups {
		g.write(&tables, results, p.base)
	}

	return os.WriteFile(p.path, []byte(before+startMarker+"\n"+tables.String()+"\n"+endMarker+after), 0o644)
}

type group struct {
	benchmark   string
	title       string
	description string
	source      string
}

func (g group) write(w io.Writer, results results, base string) {
	inputs := results.inputs(g.benchmark)
	if len(inputs) == 0 {
		return
	}

	fmt.Fprintf(w, "\n### %s\n\n%s\n", g.title, wrap(fmt.Sprintf("%s The benchmark and the test that the libraries agree are in [%s](%s).", g.description, g.source, base+g.source)))
	if len(inputs) == 1 {
		fmt.Fprintln(w)
		results.writeTable(w, g.benchmark, inputs[0])
		return
	}

	for _, input := range inputs {
		m := mapOf(input)
		fmt.Fprintf(w, "\n#### %s\n\n%s\n\n", m.title, wrap(m.description))
		results.writeTable(w, g.benchmark, input)
	}
}

func wrap(text string) string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && len([]rune(line))+1+len([]rune(word)) > lineWidth {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}

	return strings.Join(append(lines, line), "\n")
}

type mapInfo struct {
	title       string
	description string
}

func mapOf(input string) mapInfo {
	if m, ok := maps[input]; ok {
		return m
	}

	return mapInfo{input, ""}
}

type metric int

const (
	metricTime metric = iota
	metricMemory
	metricAllocations
)

func metrics() [3]metric {
	return [3]metric{metricTime, metricMemory, metricAllocations}
}

func (m metric) format(value float64) string {
	switch m {
	case metricTime:
		return scaled(value, 1000, []string{" ns", " µs", " ms", " s"})
	case metricMemory:
		return scaled(value, 1024, []string{" B", " KiB", " MiB", " GiB"})
	case metricAllocations:
		return scaled(value, 1000, []string{"", "k", "M", "G"})
	default:
		return ""
	}
}

func (m metric) String() string {
	switch m {
	case metricTime:
		return "Time"
	case metricMemory:
		return "Memory"
	case metricAllocations:
		return "Allocations"
	default:
		return ""
	}
}

func scaled(value, base float64, units []string) string {
	if value == 0 {
		return "0"
	}

	unit := 0
	for value >= base && unit < len(units)-1 {
		value /= base
		unit++
	}
	if unit > 0 && value < 10 {
		return strconv.FormatFloat(value, 'f', 1, 64) + units[unit]
	}

	return strconv.FormatFloat(value, 'f', 0, 64) + units[unit]
}

type results struct {
	keys    []key
	samples map[key][][3]float64
}

func parseResults(r io.Reader) (results, error) {
	parsed := results{samples: map[key][][3]float64{}}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		match := benchmarkLine.FindStringSubmatch(scanner.Text())
		if match == nil {
			continue
		}

		var sample [3]float64
		for i := range sample {
			value, err := strconv.ParseFloat(match[4+i], 64)
			if err != nil {
				return results{}, err
			}
			sample[i] = value
		}

		k := key{match[1], match[2], match[3]}
		if _, seen := parsed.samples[k]; !seen {
			parsed.keys = append(parsed.keys, k)
		}
		parsed.samples[k] = append(parsed.samples[k], sample)
	}

	return parsed, scanner.Err()
}

func (r results) inputs(benchmark string) []string {
	var inputs []string
	for _, k := range r.keys {
		if k.benchmark == benchmark && !slices.Contains(inputs, k.input) {
			inputs = append(inputs, k.input)
		}
	}

	return inputs
}

func (r results) writeTable(w io.Writer, benchmark, input string) {
	var rows []row
	for _, l := range libraries {
		if medians, ok := r.medians(key{benchmark, input, l.key}); ok {
			rows = append(rows, row{l.name, medians})
		}
	}

	var best [3]float64
	for _, m := range metrics() {
		best[m] = slices.MinFunc(rows, func(a, b row) int {
			return compareFloats(a.medians[m], b.medians[m])
		}).medians[m]
	}

	cells := [][]string{{"Library"}}
	for _, m := range metrics() {
		cells[0] = append(cells[0], m.String())
		if m == metricTime {
			cells[0] = append(cells[0], "vs fastest")
		}
	}
	for _, row := range rows {
		line := []string{row.library}
		for _, m := range metrics() {
			value := m.format(row.medians[m])
			if row.medians[m] == best[m] {
				value = "**" + value + "**"
			}
			line = append(line, value)
			if m == metricTime {
				line = append(line, behind(row.medians[m], best[m]))
			}
		}
		cells = append(cells, line)
	}

	writeCells(w, cells)
}

// behind returns how much longer a time is than the fastest: a dash for the fastest, the share
// more up to twice it, and the multiple beyond, to a tenth below ten.
func behind(time, fastest float64) string {
	ratio := time / fastest
	switch {
	case ratio == 1:
		return "–"
	case ratio < 2:
		return "+" + strconv.FormatFloat((ratio-1)*100, 'f', 0, 64) + "%"
	case ratio < 10:
		return strconv.FormatFloat(ratio, 'f', 1, 64) + "×"
	default:
		return scaled(ratio, 1000, []string{"×", "k×", "M×"})
	}
}

func (r results) medians(k key) ([3]float64, bool) {
	samples := r.samples[k]
	if len(samples) == 0 {
		return [3]float64{}, false
	}

	var medians [3]float64
	for _, m := range metrics() {
		values := make([]float64, len(samples))
		for i, sample := range samples {
			values[i] = sample[m]
		}
		medians[m] = medianOf(values)
	}

	return medians, true
}

func medianOf(values []float64) float64 {
	slices.Sort(values)
	middle := len(values) / 2
	if len(values)%2 == 0 {
		return (values[middle-1] + values[middle]) / 2
	}

	return values[middle]
}

func compareFloats(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func writeCells(w io.Writer, cells [][]string) {
	widths := make([]int, len(cells[0]))
	for _, line := range cells {
		for i, cell := range line {
			widths[i] = max(widths[i], len([]rune(cell)))
		}
	}

	for i, line := range cells {
		padded := make([]string, len(line))
		for j, cell := range line {
			padded[j] = pad(cell, widths[j], j > 0)
		}
		fmt.Fprintf(w, "| %s |\n", strings.Join(padded, " | "))

		if i == 0 {
			rules := make([]string, len(line))
			for j := range line {
				rules[j] = rule(widths[j], j > 0)
			}
			fmt.Fprintf(w, "|%s|\n", strings.Join(rules, "|"))
		}
	}
}

func pad(cell string, width int, right bool) string {
	space := strings.Repeat(" ", width-len([]rune(cell)))
	if right {
		return space + cell
	}

	return cell + space
}

func rule(width int, right bool) string {
	if right {
		return strings.Repeat("-", width+1) + ":"
	}

	return strings.Repeat("-", width+2)
}

type key struct {
	benchmark string
	input     string
	library   string
}

type row struct {
	library string
	medians [3]float64
}

type library struct {
	key  string
	name string
}

const (
	lineWidth   = 100
	startMarker = "<!-- benchmarks -->"
	endMarker   = "<!-- /benchmarks -->"
)

var (
	benchmarkLine = regexp.MustCompile(`^Benchmark(\w+)/([^/\s]+)/([^/\s]+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op`)

	libraries = []library{
		{"grid", "gravitton/grid"},
		{"grid-seq", "gravitton/grid, `Seq` form"},
		{"gruid", "anaseto/gruid"},
		{"tile", "kelindar/tile"},
		{"pathing", "quasilyte/pathing"},
		{"s0rg", "s0rg/grid"},
	}

	maps = map[string]mapInfo{
		"open-300":    {"Open, 300 × 300", "No walls; from the top-left corner to the cell diagonal to the bottom-right one."},
		"maze-300":    {"Maze, 300 × 300", "A depth-first maze, its passages on the even indices; from corner to corner."},
		"open-3072":   {"Open, 3072 × 3072", "No walls; from corner to corner."},
		"maze-3072":   {"Maze, 3072 × 3072", "A depth-first maze; from corner to corner, along a path of millions of cells."},
		"no_walls":    {"No walls", "Nothing in the way, 50 × 50."},
		"simple_wall": {"Simple wall", "One wall down the whole map between the start and the finish, 50 × 50."},
		"pocket_wall": {"Pocket wall", "The start in a pocket that opens away from the finish, 50 × 50."},
		"multi_wall":  {"Several walls", "Walls in several directions around the start, 50 × 50."},
		"large_map":   {"Large map", "Tighter walls around the start, in the corner of a map 2050 cells wide and 50 high."},
	}

	groups = []group{
		{
			"Path", "Paths",
			"A* from corner to corner, every step costing one: gravitton/grid's `PathAStar`, anaseto/gruid's `AstarPath`, kelindar/tile's `Path`, and s0rg/grid's `Path` given a step cost of one. Every library finds a path of the same length, checked step by step.",
			"path_test.go",
		},
		{
			"ShortPath", "Short paths",
			"A* on the five maps of [quasilyte/pathing's own benchmarks](https://github.com/quasilyte/pathing/tree/master/_bench), from their start to their finish, so its table and these read together. quasilyte/pathing joins here with `AStar.BuildPath`, since it builds paths of at most 56 steps.",
			"path_test.go",
		},
		{
			"Steps", "Held paths",
			"A path of the short paths above held packed and walked back to its cells: gravitton/grid's `Steps.All`, read off `Field.StepsTo` in two bits a step, and quasilyte/pathing's `GridPath`, built by `AStar.BuildPath` in two bits a step. A `GridPath` is 16 bytes held by value, at most 56 steps; a `Steps` holds any length in a header of 72 bytes and a word of 8 per 32 steps. Both walks give a path as long as A*'s, checked step by step.",
			"steps_test.go",
		},
		{
			"Neighbors", "Neighbors",
			"The four neighbors of every cell of the open map of 300 × 300: gravitton/grid's `Neighbors` and `NeighborsSeq`, anaseto/gruid's `Neighbors.Cardinal`, kelindar/tile's `Neighbors` and s0rg/grid's `Neighbours`.",
			"neighbors_test.go",
		},
		{
			"FieldOfView", "Field of view",
			"The cells in sight within 16 steps of the center, every grid moving in eight directions: gravitton/grid's `FieldOfView` and `FieldOfViewSeq`, anaseto/gruid's `SSCVisionMap` and s0rg/grid's `CastShadow`.",
			"fieldofview_test.go",
		},
		{
			"Field", "Fields",
			"The number of steps from the top-left corner to every cell: gravitton/grid's `FieldBreadthFirst` and anaseto/gruid's `BreadthFirstMap`, which agree cell for cell.",
			"field_test.go",
		},
		{
			"Reachable", "Reachable cells",
			"The cells within 16 steps of the center and the steps to each: gravitton/grid's `Reachable` and anaseto/gruid's `BreadthFirstMap` given a maximal cost.",
			"field_test.go",
		},
	}

	pages = []page{
		{"README.md", "", groups},
		{"../../README.md", "docs/benchmarks/", groups[:2]},
	}
)
