// Command levelgen proposes level drafts for a designer to pick from and
// polish. It is not used by the game: levels stay hand-picked and are
// shipped as fixed files.
//
// Each draft is built from a random walk that never crosses itself (except
// through double cells), so it always has at least one solution. With
// teleports, the walk steps onto a fresh cell and jumps to another fresh
// cell elsewhere: the pair of cells becomes a teleport. Ice goes only where
// the walk still works with sliding: where it goes straight on, or where it
// turns because the cell ahead is a wall or already used up. Keys and doors
// go on the walk so that it always reaches a door holding a key; each gate
// starts open or closed so that it is open when the walk gets there. With
// jumps, the walk may leap two cells in a straight line (at random, or
// when stuck), and a jump item is put on the walk before each leap. With
// breaks, the walk may step back onto a used-up cell next to it (at random,
// or when stuck), and a break item is put on the walk before each such step;
// cells crossed twice that way get nothing else. Cells off
// the walk become walls. Arrows are placed on straight stretches of the
// walk, pointing the way it goes, so the walk stays a solution. Drafts are
// ranked hardest first: those that need a power (with -jumps or -breaks), then fewest
// solutions, then most junctions (cells with three or more ways out, where
// a wrong turn is possible).
//
//	go run ./tools/levelgen -w 7 -h 6 -n 3
//	go run ./tools/levelgen -w 8 -h 6 -arrows 3 -n 3
//	go run ./tools/levelgen -w 6 -h 6 -doubles 2 -n 3
//	go run ./tools/levelgen -w 7 -h 6 -teleports 1 -n 3
//	go run ./tools/levelgen -w 7 -h 6 -ice 4 -n 3
//	go run ./tools/levelgen -w 7 -h 6 -keys 2 -n 3
//	go run ./tools/levelgen -w 7 -h 6 -buttons 2 -gates 3 -n 3
//	go run ./tools/levelgen -w 7 -h 6 -jumps 2 -n 3
//	go run ./tools/levelgen -w 7 -h 6 -breaks 2 -fill 0.55 -max-fill 0.65 -n 3
package main

import (
	"flag"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/score"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
)

type config struct {
	w, h, arrows, doubles, teleports, ice, keys, buttons, gates, jumps, breaks int
	fill, maxFill                                                              float64
	minSolutions                                                               int
	// limit and maxNodes bound the search that measures each draft.
	limit, maxNodes int
}

func main() {
	var c config
	flag.IntVar(&c.w, "w", 7, "board width inside the outer wall")
	flag.IntVar(&c.h, "h", 6, "board height inside the outer wall")
	flag.Float64Var(&c.fill, "fill", 0.8, "least share of the board the walk must cover")
	flag.Float64Var(&c.maxFill, "max-fill", 1, "share of the board at which the walk stops (breaks let it go on for ever)")
	flag.IntVar(&c.arrows, "arrows", 0, "arrows to place")
	flag.IntVar(&c.doubles, "doubles", 0, "double cells to allow (the walk crosses itself there)")
	flag.IntVar(&c.ice, "ice", 0, "ice cells to place")
	flag.IntVar(&c.keys, "keys", 0, "keys to place, with as many doors")
	flag.IntVar(&c.buttons, "buttons", 0, "buttons to place")
	flag.IntVar(&c.gates, "gates", 0, "gates to place (needs -buttons)")
	flag.IntVar(&c.jumps, "jumps", 0, "jumps the walk makes, each with a jump item before it")
	flag.IntVar(&c.breaks, "breaks", 0, "steps back onto used-up cells the walk makes, each with a break item before it")
	flag.IntVar(&c.teleports, "teleports", 0, fmt.Sprintf("teleport pairs to place (at most %d)", game.Teleports))
	flag.IntVar(&c.minSolutions, "min-solutions", 1, "skip drafts with fewer solutions")
	flag.IntVar(&c.limit, "limit", 200, "stop counting a draft's solutions at this many")
	flag.IntVar(&c.maxNodes, "max-nodes", 1_000_000, "search budget per draft; drafts that need more are skipped")
	n := flag.Int("n", 5, "drafts to print")
	tries := flag.Int("tries", 3000, "walks to generate")
	seed := flag.Uint64("seed", 1, "random seed (same seed, same drafts)")
	flag.Parse()

	if c.teleports > game.Teleports {
		fmt.Fprintf(os.Stderr, "levelgen: at most %d teleport pairs\n", game.Teleports)
		os.Exit(2)
	}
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
		if c.jumps > 0 {
			fmt.Printf(", %d solutions without jumping", d.withoutJumps)
		}
		if c.breaks > 0 {
			fmt.Printf(", %d solutions without breaking", d.withoutBreaks)
		}
		fmt.Printf("\nid: draft-%d\ntarget_time: %d\n---\n%s\n", i+1, targetTime(d.grid), d.grid)
	}
	if len(drafts) == 0 {
		fmt.Fprintln(os.Stderr, "levelgen: no draft found; lower -fill or raise -tries")
		os.Exit(1)
	}
}

type draft struct {
	grid                                       string
	cells, solutions, junctions, withoutArrows int
	// withoutJumps counts the solutions when the jump items are plain
	// cells: 0 means a jump is needed.
	withoutJumps int
	// withoutBreaks is the same for the break items.
	withoutBreaks int
}

// generate makes up to tries walks and returns the distinct usable drafts,
// hardest first. The walks are made in order, so a seed always gives the
// same drafts; measuring them, the slow part, runs on every CPU.
func generate(rng *rand.Rand, c config, tries int) []draft {
	seen := map[string]bool{}
	var texts []string
	for range tries {
		g, ok := walk(rng, c)
		if !ok {
			continue
		}
		if text := g.String(); !seen[text] {
			seen[text] = true
			texts = append(texts, text)
		}
	}

	results := make([]*draft, len(texts))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if d, ok := evaluate(texts[i], c); ok {
					results[i] = &d
				}
			}
		}()
	}
	for i := range texts {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	var out []draft
	for _, d := range results {
		if d != nil {
			out = append(out, *d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		// Drafts that cannot be won without their powers come first.
		if ni, nj := out[i].needsPowers(c), out[j].needsPowers(c); ni != nj {
			return ni
		}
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
	var teleports [][2]game.Pos
	leaps := map[int]bool{}  // steps (indexes in dirs) that are jumps
	breaks := map[int]bool{} // steps (indexes in dirs) that are breaks
	broken := map[game.Pos]bool{}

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
			return doubles < c.doubles && !broken[p] && crossesStraight(path, dirs, p, d) && in(p.Add(d)) && visits[p.Add(d).Y][p.Add(d).X] == 0
		}
		return false
	}
	for c.maxFill <= 0 || float64(distinct(visits)) < c.maxFill*float64(c.w*c.h) {
		cur := path[len(path)-1]
		var options []game.Dir
		for _, d := range game.Dirs {
			if canEnter(cur.Add(d), d) {
				options = append(options, d)
			}
		}
		if len(leaps) < c.jumps && len(path) > 3 && (len(options) == 0 || rng.IntN(8) == 0) {
			if d, ok := leapDir(rng, in, visits, cur); ok {
				land := cur.Add(d).Add(d)
				visits[land.Y][land.X] = 1
				leaps[len(dirs)] = true
				path = append(path, land)
				dirs = append(dirs, d)
				continue
			}
		}
		if len(breaks) < c.breaks && len(path) > 3 && (len(options) == 0 || rng.IntN(8) == 0) {
			if d, ok := breakDir(rng, in, visits, cur); ok {
				p := cur.Add(d)
				broken[p] = true
				breaks[len(dirs)] = true
				path = append(path, p)
				dirs = append(dirs, d)
				continue
			}
		}
		if len(options) == 0 {
			break
		}
		if len(teleports) < c.teleports && len(path) > 2 && rng.IntN(6) == 0 {
			if t, u, ok := teleportJump(rng, visits, cur, options); ok {
				visits[t.Y][t.X], visits[u.Y][u.X] = 1, 1
				path = append(path, t, u)
				dirs = append(dirs, dirTo(cur, t), warp)
				teleports = append(teleports, [2]game.Pos{t, u})
				continue
			}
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

	if doubles < c.doubles || len(teleports) < c.teleports || len(leaps) < c.jumps || len(breaks) < c.breaks || float64(distinct(visits)) < c.fill*float64(c.w*c.h) {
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
	for k, pair := range teleports {
		for _, p := range pair {
			g.cells[p.Y][p.X] = rune('a' + k)
		}
	}
	special := maps.Clone(leaps)
	maps.Copy(special, breaks)
	if placeIce(rng, g, path, dirs, special, c.ice) < c.ice ||
		!placeItems(rng, g, path, leaps, 'j') || !placeItems(rng, g, path, breaks, 'x') ||
		!placeKeys(rng, g, path, c.keys) ||
		!placeGates(rng, g, path, c.buttons, c.gates) {
		return grid{}, false
	}
	placeArrows(rng, g, path, dirs, c.arrows)
	return g, true
}

// warp stands in dirs for the move from a teleport to its partner, which is
// not a step in any direction.
const warp game.Dir = 255

// teleportJump picks a fresh cell t next to cur (among options) and a fresh
// cell u away from it, with somewhere to go next: entering t lands on u.
func teleportJump(rng *rand.Rand, visits [][]int, cur game.Pos, options []game.Dir) (t, u game.Pos, ok bool) {
	h, w := len(visits), len(visits[0])
	fresh := func(p game.Pos) bool { return p.X >= 0 && p.Y >= 0 && p.X < w && p.Y < h && visits[p.Y][p.X] == 0 }
	var ts []game.Pos
	for _, d := range options {
		if p := cur.Add(d); fresh(p) {
			ts = append(ts, p)
		}
	}
	if len(ts) == 0 {
		return t, u, false
	}
	t = ts[rng.IntN(len(ts))]
	var us []game.Pos
	for y := range h {
		for x := range w {
			p := game.Pos{X: x, Y: y}
			if !fresh(p) || abs(p.X-t.X)+abs(p.Y-t.Y) < 3 {
				continue // too close to t: the jump would mean little
			}
			for _, d := range game.Dirs {
				if q := p.Add(d); q != t && fresh(q) {
					us = append(us, p)
					break
				}
			}
		}
	}
	if len(us) == 0 {
		return t, u, false
	}
	return t, us[rng.IntN(len(us))], true
}

// dirTo returns the direction of the step from p to its neighbour q.
func dirTo(p, q game.Pos) game.Dir {
	for _, d := range game.Dirs {
		if p.Add(d) == q {
			return d
		}
	}
	panic("not neighbours")
}

func abs(n int) int { return max(n, -n) }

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

// placeIce turns up to n cells of the walk into ice, only where sliding
// keeps the walk a solution, and returns how many it placed: cells where
// the walk goes straight on (the slide carries on into its next cell) and
// cells where it stops or turns because the cell ahead is a wall or will
// not be crossed again (the slide stops there).
func placeIce(rng *rand.Rand, g grid, path []game.Pos, dirs []game.Dir, special map[int]bool, n int) int {
	visits := map[game.Pos][]int{}
	for i, p := range path {
		visits[p] = append(visits[p], i)
	}
	// usedUp reports whether the walk cannot enter p after step i.
	usedUp := func(p game.Pos, i int) bool {
		for _, j := range visits[p] { // a cell off the walk is a wall
			if j > i {
				return false
			}
		}
		return true
	}
	var spots []int
	for i := 1; i < len(path); i++ {
		p, d := path[i], dirs[i-1]
		if g.cells[p.Y][p.X] != '.' || d == warp || len(visits[p]) > 1 {
			continue
		}
		// A slide goes straight on into the next cell, but never jumps or
		// breaks.
		straight := i < len(path)-1 && dirs[i] == d && !special[i]
		if straight || usedUp(p.Add(d), i) {
			spots = append(spots, i)
		}
	}
	rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })
	spots = spots[:min(n, len(spots))]
	for _, i := range spots {
		g.cells[path[i].Y][path[i].X] = '~'
	}
	return len(spots)
}

// leapDir picks a direction to jump from cur: over any cell of the box,
// onto a fresh one.
func leapDir(rng *rand.Rand, in func(game.Pos) bool, visits [][]int, cur game.Pos) (game.Dir, bool) {
	var ds []game.Dir
	for _, d := range game.Dirs {
		land := cur.Add(d).Add(d)
		if in(cur.Add(d)) && in(land) && visits[land.Y][land.X] == 0 {
			ds = append(ds, d)
		}
	}
	if len(ds) == 0 {
		return 0, false
	}
	return ds[rng.IntN(len(ds))], true
}

// breakDir picks a direction to break from cur: onto a cell next to it that
// the walk has used up (crossed once, or a double crossed twice; a cell
// crossed once never becomes a double after it is broken onto).
func breakDir(rng *rand.Rand, in func(game.Pos) bool, visits [][]int, cur game.Pos) (game.Dir, bool) {
	var ds []game.Dir
	for _, d := range game.Dirs {
		if p := cur.Add(d); in(p) && visits[p.Y][p.X] > 0 {
			ds = append(ds, d)
		}
	}
	if len(ds) == 0 {
		return 0, false
	}
	return ds[rng.IntN(len(ds))], true
}

// placeItems puts, for each power step of the walk, an item on a plain cell
// the walk crosses before it. It returns false when there is no room.
func placeItems(rng *rand.Rand, g grid, path []game.Pos, powerSteps map[int]bool, item rune) bool {
	var steps []int
	for k := range powerSteps {
		steps = append(steps, k)
	}
	sort.Ints(steps)
	for _, k := range steps {
		var spots []int
		for _, i := range plainSpots(g, path) {
			if i <= k {
				spots = append(spots, i)
			}
		}
		if len(spots) == 0 {
			return false
		}
		p := path[spots[rng.IntN(len(spots))]]
		g.cells[p.Y][p.X] = item
	}
	return true
}

// placeKeys puts n keys and n doors on plain cells of the walk, in an
// order that always has a key in hand at each door. It returns false when
// the walk has too few plain cells.
func placeKeys(rng *rand.Rand, g grid, path []game.Pos, n int) bool {
	spots := plainSpots(g, path)
	if len(spots) < 2*n {
		return false
	}
	rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })
	spots = spots[:2*n]
	sort.Ints(spots)
	keys, doors, held := n, n, 0
	for _, i := range spots {
		p := path[i]
		if keys > 0 && (held == 0 || doors == 0 || rng.IntN(2) == 0) {
			g.cells[p.Y][p.X] = 'k'
			keys, held = keys-1, held+1
		} else {
			g.cells[p.Y][p.X] = 'D'
			doors, held = doors-1, held-1
		}
	}
	return true
}

// placeGates puts buttons and gates on plain cells of the walk. Each gate
// starts closed if an odd number of buttons comes before it on the walk,
// so the walk finds every gate open. It returns false when the walk has
// too few plain cells.
func placeGates(rng *rand.Rand, g grid, path []game.Pos, buttons, gates int) bool {
	spots := plainSpots(g, path)
	if len(spots) < buttons+gates {
		return false
	}
	rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })
	spots = spots[:buttons+gates]
	isButton := map[int]bool{}
	for _, i := range spots[:buttons] {
		isButton[i] = true
	}
	sort.Ints(spots)
	flipped := false
	for _, i := range spots {
		p := path[i]
		switch {
		case isButton[i]:
			g.cells[p.Y][p.X] = 'o'
			flipped = !flipped
		case flipped:
			g.cells[p.Y][p.X] = 'G'
		default:
			g.cells[p.Y][p.X] = 'g'
		}
	}
	return true
}

// plainSpots lists the steps of the walk, start excluded, on plain cells
// the walk crosses only once (a cell broken back onto is crossed twice, and
// the second time as stone, so it must stay plain).
func plainSpots(g grid, path []game.Pos) []int {
	count := map[game.Pos]int{}
	for _, p := range path {
		count[p]++
	}
	var spots []int
	for i := 1; i < len(path); i++ {
		if p := path[i]; g.cells[p.Y][p.X] == '.' && count[p] == 1 {
			spots = append(spots, i)
		}
	}
	return spots
}

// placeArrows puts up to n arrows on straight stretches of the walk,
// pointing the way the walk goes.
func placeArrows(rng *rand.Rand, g grid, path []game.Pos, dirs []game.Dir, n int) {
	symbol := map[game.Dir]rune{game.Up: '^', game.Down: 'v', game.Left: '<', game.Right: '>'}
	once := map[int]bool{}
	for _, i := range plainSpots(g, path) {
		once[i] = true
	}
	var spots []int
	for i := 1; i < len(path)-1; i++ {
		if dirs[i-1] == dirs[i] && once[i] {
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
	opts := solver.Options{Limit: c.limit, MaxNodes: c.maxNodes}
	r := solver.Search(b, opts)
	// A search cut short gives a count that means nothing: skip the draft.
	if !r.Solvable() || r.Solutions < c.minSolutions || !r.Complete && r.Solutions < c.limit {
		return draft{}, false
	}
	d := draft{grid: text, cells: b.Cells(), solutions: r.Solutions, junctions: junctions(b)}
	if c.arrows > 0 {
		plain := strings.NewReplacer(">", ".", "<", ".", "^", ".", "v", ".").Replace(text)
		if pl, err := level.Parse("plain", "id: d\ntarget_time: 1\n---\n"+plain); err == nil {
			d.withoutArrows = solver.Search(pl.Board, solver.Options{Limit: 500, MaxNodes: 2_000_000}).Solutions
		}
	}
	without := func(item string) int {
		pl, err := level.Parse("plain", "id: d\ntarget_time: 1\n---\n"+strings.ReplaceAll(text, item, "."))
		if err != nil {
			return 0
		}
		return solver.Search(pl.Board, opts).Solutions
	}
	if c.jumps > 0 {
		d.withoutJumps = without("j")
	}
	if c.breaks > 0 {
		d.withoutBreaks = without("x")
	}
	return d, true
}

// needsPowers reports whether the draft cannot be won without the powers
// it was asked for.
func (d draft) needsPowers(c config) bool {
	return (c.jumps == 0 || d.withoutJumps == 0) && (c.breaks == 0 || d.withoutBreaks == 0) &&
		c.jumps+c.breaks > 0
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

// targetTime is the target time of a draft, from its difficulty: the value
// levelcheck requires once the draft becomes a level.
func targetTime(grid string) int {
	lv, err := level.Parse("draft", "id: d\ntarget_time: 1\n---\n"+grid)
	if err != nil {
		return 0
	}
	d, ok := solver.Measure(lv.Board)
	if !ok {
		return 0
	}
	return score.Target(d.Moves, d.Decisions)
}
