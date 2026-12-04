package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	parsed, err := parseResults(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	for _, p := range pages {
		if err := p.write(parsed); err != nil {
			log.Fatal(err)
		}
	}
}

type page struct {
	path   string
	base   string
	groups []group
}

func (p page) write(r results) error {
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
		if err := g.write(&tables, r, p.base); err != nil {
			return err
		}
	}

	return os.WriteFile(p.path, []byte(before+startMarker+"\n"+tables.String()+"\n"+endMarker+after), 0o644)
}

type group struct {
	benchmark   string
	title       string
	description string
	source      string
	notes       string
}

func (g group) write(w io.Writer, r results, base string) error {
	inputs := r.inputs(g.benchmark)
	if len(inputs) == 0 {
		return nil
	}

	fmt.Fprintf(w, "\n### %s\n\n%s\n", g.title, wrap(fmt.Sprintf("%s The benchmark and the test that the libraries agree are in [%s](%s).", g.description, g.source, base+g.source)))
	if g.notes != "" {
		fmt.Fprintf(w, "\n%s\n", wrap(g.notes))
	}
	if len(inputs) == 1 {
		fmt.Fprintln(w)
		r.writeTable(w, g.benchmark, inputs[0])
		return nil
	}

	for _, input := range inputs {
		m, found := maps[input]
		if !found {
			return fmt.Errorf("tables: map %s has no title", input)
		}

		fmt.Fprintf(w, "\n#### %s\n\n%s\n\n", m.title, wrap(m.description))
		r.writeTable(w, g.benchmark, input)
	}

	return nil
}

func wrap(text string) string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > lineWidth {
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
			return cmp.Compare(a.medians[m], b.medians[m])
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
		slices.Sort(values)

		middle := len(values) / 2
		medians[m] = values[middle]
		if len(values)%2 == 0 {
			medians[m] = (values[middle-1] + values[middle]) / 2
		}
	}

	return medians, true
}

func writeCells(w io.Writer, cells [][]string) {
	widths := make([]int, len(cells[0]))
	for _, line := range cells {
		for i, cell := range line {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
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
	space := strings.Repeat(" ", width-utf8.RuneCountInString(cell))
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
	benchmarkLine = regexp.MustCompile(`^Benchmark(\w+)/([^/\s]+)/(\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op`)

	libraries = []library{
		{key: "gravitton/grid", name: "gravitton/grid"},
		{key: "gravitton/grid/Seq", name: "gravitton/grid, `Seq` form"},
		{key: "anaseto/gruid", name: "anaseto/gruid"},
		{key: "kelindar/tile", name: "kelindar/tile"},
		{key: "quasilyte/pathing", name: "quasilyte/pathing"},
		{key: "s0rg/grid", name: "s0rg/grid"},
	}

	maps = map[string]mapInfo{
		"open-300": {
			title:       "Open, 300 × 300",
			description: "No walls; from the top-left corner to the cell diagonal to the bottom-right one.",
		},
		"maze-300": {
			title:       "Maze, 300 × 300",
			description: "A depth-first maze, its passages on the even indices; from corner to corner.",
		},
		"open-3072": {
			title:       "Open, 3072 × 3072",
			description: "No walls; from corner to corner.",
		},
		"maze-3072": {
			title:       "Maze, 3072 × 3072",
			description: "A depth-first maze; from corner to corner, along a path of millions of cells.",
		},
		"no_walls": {
			title:       "No walls",
			description: "Nothing in the way, 50 × 50.",
		},
		"simple_wall": {
			title:       "Simple wall",
			description: "One wall down the whole map between the start and the finish, 50 × 50.",
		},
		"pocket_wall": {
			title:       "Pocket wall",
			description: "The start in a pocket that opens away from the finish, 50 × 50.",
		},
		"multi_wall": {
			title:       "Several walls",
			description: "Walls in several directions around the start, 50 × 50.",
		},
		"large_map": {
			title:       "Large map",
			description: "Tighter walls around the start, in the corner of a map 2050 cells wide and 50 high.",
		},
	}

	packageGroups = []group{
		{
			benchmark:   "Path",
			title:       "Paths",
			description: "A* from corner to corner, every step costing one; every library finds a path of the same length, checked step by step.",
			source:      "path_test.go",
			notes:       "`s0rg/grid` ranks a node by what its callback returns alone, with no estimate of the rest of the way, so it is given a step cost of one, a uniform-cost search; the callback of its README returns the distance to the goal, which is quicker but not the shortest, as `quasilyte/pathing`'s table times it.",
		},
		{
			benchmark:   "ShortPath",
			title:       "Short paths",
			description: "A* on the five maps of [quasilyte/pathing's own benchmarks](https://github.com/quasilyte/pathing/tree/master/_bench), from their start to their finish, so its table and these read together.",
			source:      "path_test.go",
			notes:       "`quasilyte/pathing` joins here alone: it packs a path into a fixed array of steps and a map into three bits a cell, and reuses one search state, so it allocates nothing, but caps a path at 56 steps and a map at eight kinds of cell.",
		},
	}

	moduleGroups = []group{
		{
			benchmark:   "Steps",
			title:       "Held paths",
			description: "A path of the short paths above, held packed and walked back to its cells; both walks give a path as long as A*'s, checked step by step.",
			source:      "steps_test.go",
			notes:       "Both hold two bits a step. `quasilyte/pathing`'s path is 16 bytes held by value, at most 56 steps; `gravitton/grid`'s holds any length in a header of 72 bytes and a word of 8 bytes per 32 steps.",
		},
		{
			benchmark:   "Neighbors",
			title:       "Neighbors",
			description: "The four neighbors of every cell of the open map of 300 × 300, one call a cell.",
			source:      "neighbors_test.go",
			notes:       "`anaseto/gruid` returns a slice it reuses; `gravitton/grid` allocates the slice it returns, and its `Seq` form allocates nothing.",
		},
		{
			benchmark:   "FieldOfView",
			title:       "Field of view",
			description: "The cells in sight within 16 steps of the center, every grid moving in eight directions.",
			source:      "fieldofview_test.go",
			notes:       "`anaseto/gruid` walks only what is in sight, so it is fastest where little is seen, as in the maze, where it also sees a few cells past the corners of a corridor, walls and open ground, that `gravitton/grid` does not. `s0rg/grid` limits a cell by its depth in its octant plus its Euclidean distance, so it is given twice the radius, which sees every cell within the radius and none past it on either axis. In the maze each library follows its own rule of sight past a corner, so the test checks the open map alone.",
		},
		{
			benchmark:   "Field",
			title:       "Fields",
			description: "The number of steps from the top-left corner to every cell, checked cell for cell.",
			source:      "field_test.go",
			notes:       "`anaseto/gruid`'s map covers the whole map, built once and reused; `gravitton/grid` builds a field for each call.",
		},
		{
			benchmark:   "Reachable",
			title:       "Reachable cells",
			description: "The cells within 16 steps of the center and the steps to each.",
			source:      "field_test.go",
		},
	}

	pages = []page{
		{path: "README.md", groups: slices.Concat(packageGroups, moduleGroups)},
		{path: "../../README.md", base: "docs/benchmarks/", groups: packageGroups},
	}
)
