// Command levelgen proposes level drafts for a designer to pick from and
// polish. It is not used by the game: levels stay hand-picked and are
// shipped as fixed files.
//
// Each draft is built from a random walk that never crosses itself (except
// through double cells), so it always has at least one solution. Cells off
// the walk become walls. Arrows are placed on straight stretches of the
// walk, pointing the way it goes, so the walk stays a solution. Drafts are
// ranked hardest first: fewest solutions, then most junctions (cells with
// three or more ways out, where a wrong turn is possible).
//
//	go run ./tools/levelgen -w 7 -h 6 -n 3
//	go run ./tools/levelgen -w 8 -h 6 -arrows 3 -n 3
//	go run ./tools/levelgen -w 6 -h 6 -doubles 2 -n 3
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strings"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
)

type config struct {
	w, h, arrows, doubles int
	fill                  float64
	minSolutions          int
}

func main() {
	var c config
	flag.IntVar(&c.w, "w", 7, "board width inside the outer wall")
	flag.IntVar(&c.h, "h", 6, "board height inside the outer wall")
	flag.Float64Var(&c.fill, "fill", 0.8, "least share of the board the walk must cover")
	flag.IntVar(&c.arrows, "arrows", 0, "arrows to place")
	flag.IntVar(&c.doubles, "doubles", 0, "double cells to allow (the walk crosses itself there)")
	flag.IntVar(&c.minSolutions, "min-solutions", 1, "skip drafts with fewer solutions")
	n := flag.Int("n", 5, "drafts to print")
	tries := flag.Int("tries", 3000, "walks to generate")
	seed := flag.Uint64("seed", 1, "random seed (same seed, same drafts)")
	flag.Parse()

	if c.w+2 > game.MaxWidth || c.h+2 > game.MaxHeight {
		fmt.Fprintf(os.Stderr, "levelgen: board too big, max %dx%d inside the wall\n", game.MaxWidth-2, game.MaxHeight-2)
		os.Exit(2)
	}
	rng := rand.New(rand.NewPCG(*seed, 0))
	drafts := generate(rng, c, *tries)
	for i, d := range drafts {
		if i == *n {
			break
		}
		fmt.Printf("; draft %d: %d cells, %d solutions, %d junctions", i+1, d.cells, d.solutions, d.junctions)
		if c.arrows > 0 {
			fmt.Printf(", %d solutions without the arrows", d.withoutArrows)
		}
		fmt.Printf("\nid: draft-%d\ntarget_time: %d\n---\n%s\n", i+1, suggestTime(d.cells), d.grid)
	}
	if len(drafts) == 0 {
		fmt.Fprintln(os.Stderr, "levelgen: no draft found; lower -fill or raise -tries")
		os.Exit(1)
	}
}

type draft struct {
	grid                                       string
	cells, solutions, junctions, withoutArrows int
}

// generate makes up to tries walks and returns the distinct usable drafts,
// hardest first.
func generate(rng *rand.Rand, c config, tries int) []draft {
	seen := map[string]bool{}
	var out []draft
	for range tries {
		g, ok := walk(rng, c)
		if !ok {
			continue
		}
		text := g.String()
		if seen[text] {
			continue
		}
		seen[text] = true
		d, ok := evaluate(text, c)
		if ok {
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].solutions != out[j].solutions {
			return out[i].solutions < out[j].solutions
		}
		return out[i].junctions > out[j].junctions
	})
	return out
}

// grid is a draft board: the box inside the outer wall.
type grid struct {
	w, h  int
	cells [][]rune
}

// String draws the board with its outer wall. Walls that touch no cell,
// not even diagonally, become void, so the level's shape reads clearly.
func (g grid) String() string {
	at := func(x, y int) rune { // in outer-wall coordinates
		if x <= 0 || y <= 0 || x > g.w || y > g.h {
			return '#'
		}
		return g.cells[y-1][x-1]
	}
	lines := make([]string, g.h+2)
	for y := range g.h + 2 {
		row := make([]rune, g.w+2)
		for x := range g.w + 2 {
			row[x] = at(x, y)
			if row[x] != '#' {
				continue
			}
			touches := false
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if c := at(x+dx, y+dy); c != '#' && x+dx >= 0 && y+dy >= 0 && x+dx <= g.w+1 && y+dy <= g.h+1 {
						touches = true
					}
				}
			}
			if !touches {
				row[x] = ' '
			}
		}
		lines[y] = strings.TrimRight(string(row), " ")
	}
	return strings.Join(lines, "\n")
}

// walk makes one random self-avoiding walk and turns it into a grid; ok is
// false when the walk is too short.
func walk(rng *rand.Rand, c config) (grid, bool) {
	visits := make([][]int, c.h)
	for y := range visits {
		visits[y] = make([]int, c.w)
	}
	in := func(p game.Pos) bool { return p.X >= 0 && p.Y >= 0 && p.X < c.w && p.Y < c.h }
	start := game.Pos{X: rng.IntN(c.w), Y: rng.IntN(c.h)}
	path := []game.Pos{start}
	dirs := []game.Dir{}
	visits[start.Y][start.X] = 1
	doubles := 0

	// canEnter: a fresh cell, or (to make a double) a cell crossed once,
	// straight through and across the first crossing.
	canEnter := func(p game.Pos, d game.Dir) bool {
		if !in(p) {
			return false
		}
		switch visits[p.Y][p.X] {
		case 0:
			return true
		case 1:
			return doubles < c.doubles && crossesStraight(path, dirs, p, d) && in(p.Add(d)) && visits[p.Add(d).Y][p.Add(d).X] == 0
		}
		return false
	}
	for {
		cur := path[len(path)-1]
		var options []game.Dir
		for _, d := range game.Dirs {
			if canEnter(cur.Add(d), d) {
				options = append(options, d)
			}
		}
		if len(options) == 0 {
			break
		}
		// Prefer cells with fewer onward options (Warnsdorff's rule) to fill
		// the box, with some randomness for variety.
		rng.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
		best := options[0]
		if rng.IntN(4) > 0 {
			bestScore := 99
			for _, d := range options {
				score := 0
				for _, e := range game.Dirs {
					if q := cur.Add(d).Add(e); in(q) && visits[q.Y][q.X] == 0 {
						score++
					}
				}
				if score < bestScore {
					best, bestScore = d, score
				}
			}
		}
		next := cur.Add(best)
		if visits[next.Y][next.X] == 1 {
			doubles++
		}
		visits[next.Y][next.X]++
		path = append(path, next)
		dirs = append(dirs, best)
	}

	if doubles < c.doubles || float64(distinct(visits)) < c.fill*float64(c.w*c.h) {
		return grid{}, false
	}
	// A walk must not end on a double's second crossing: it would leave a
	// half-crossed cell. canEnter already forces a step past the crossing.
	g := grid{w: c.w, h: c.h, cells: make([][]rune, c.h)}
	for y := range g.cells {
		g.cells[y] = make([]rune, c.w)
		for x := range g.cells[y] {
			switch visits[y][x] {
			case 0:
				g.cells[y][x] = '#'
			case 1:
				g.cells[y][x] = '.'
			default:
				g.cells[y][x] = '2'
			}
		}
	}
	g.cells[start.Y][start.X] = 'S'
	placeArrows(rng, g, path, dirs, c.arrows)
	return g, true
}

// crossesStraight reports whether entering p moving d (and going on in d)
// crosses its first crossing at a right angle, as a double cell requires
// for the drawing to read clearly.
func crossesStraight(path []game.Pos, dirs []game.Dir, p game.Pos, d game.Dir) bool {
	for i, q := range path {
		if q != p {
			continue
		}
		if i == 0 || i == len(path)-1 {
			return false // the start, or the cell the walk is on
		}
		in, out := dirs[i-1], dirs[i]
		return in == out && horizontal(in) != horizontal(d)
	}
	return false
}

func horizontal(d game.Dir) bool { return d == game.Left || d == game.Right }

// placeArrows puts up to n arrows on straight stretches of the walk,
// pointing the way the walk goes.
func placeArrows(rng *rand.Rand, g grid, path []game.Pos, dirs []game.Dir, n int) {
	symbol := map[game.Dir]rune{game.Up: '^', game.Down: 'v', game.Left: '<', game.Right: '>'}
	var spots []int
	for i := 1; i < len(path)-1; i++ {
		p := path[i]
		if dirs[i-1] == dirs[i] && g.cells[p.Y][p.X] == '.' {
			spots = append(spots, i)
		}
	}
	rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })
	for _, i := range spots[:min(n, len(spots))] {
		p := path[i]
		g.cells[p.Y][p.X] = symbol[dirs[i]]
	}
}

func distinct(visits [][]int) int {
	n := 0
	for _, row := range visits {
		for _, v := range row {
			if v > 0 {
				n++
			}
		}
	}
	return n
}

// evaluate solves a draft and measures it.
func evaluate(text string, c config) (draft, bool) {
	lv, err := level.Parse("draft", "id: d\ntarget_time: 1\n---\n"+text)
	if err != nil {
		return draft{}, false
	}
	b := lv.Board
	r := solver.Search(b, solver.Options{Limit: 500, MaxNodes: 2_000_000})
	if !r.Solvable() || r.Solutions < c.minSolutions {
		return draft{}, false
	}
	d := draft{grid: text, cells: b.Cells(), solutions: r.Solutions, junctions: junctions(b)}
	if c.arrows > 0 {
		plain := strings.NewReplacer(">", ".", "<", ".", "^", ".", "v", ".").Replace(text)
		if pl, err := level.Parse("plain", "id: d\ntarget_time: 1\n---\n"+plain); err == nil {
			d.withoutArrows = solver.Search(pl.Board, solver.Options{Limit: 500, MaxNodes: 2_000_000}).Solutions
		}
	}
	return d, true
}

// junctions counts cells with three or more crossable neighbours.
func junctions(b *game.Board) int {
	n := 0
	for y := range b.Height() {
		for x := range b.Width() {
			p := game.Pos{X: x, Y: y}
			if b.At(p).Passes() == 0 {
				continue
			}
			ways := 0
			for _, d := range game.Dirs {
				if b.At(p.Add(d)).Passes() > 0 {
					ways++
				}
			}
			if ways >= 3 {
				n++
			}
		}
	}
	return n
}

// suggestTime is a rough first target time: about two seconds per cell,
// rounded up to 5 s. Tune it by playing.
func suggestTime(cells int) int {
	t := max(15, cells*2)
	return (t + 4) / 5 * 5
}
