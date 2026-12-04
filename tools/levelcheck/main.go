// Command levelcheck checks level files for level designers: it parses them,
// proves each one solvable (or explains why not), counts its solutions and
// can print one solution on the grid.
//
//	go run ./tools/levelcheck                  # every level in levels/
//	go run ./tools/levelcheck -show my.txt     # one file, with a solution
//
// It exits with status 1 if any level is invalid, impossible or could not
// be proven solvable within the search budget.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
)

func main() {
	limit := flag.Int("limit", 1000, "stop counting solutions at this many")
	maxNodes := flag.Int("max-nodes", 5_000_000, "search budget per level, in states visited")
	show := flag.Bool("show", false, "print one solution on the grid (step numbers)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			"Usage: levelcheck [options] [level files or world directories...]\n\n"+
				"Without arguments, checks every level in ./levels.\n\nOptions:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"levels"}
	}
	opts := solver.Options{Limit: *limit, MaxNodes: *maxNodes}
	ok := true
	for _, p := range paths {
		levels, err := load(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR", err)
			ok = false
			continue
		}
		for _, lv := range levels {
			ok = report(os.Stdout, lv, opts, *show) && ok
		}
	}
	if !ok {
		os.Exit(1)
	}
}

// load reads one level file, or every world of a levels directory.
func load(path string) ([]*level.Level, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return level.LoadAll(os.DirFS(path))
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lv, err := level.Parse(path, string(src))
	if err != nil {
		return nil, err
	}
	return []*level.Level{lv}, nil
}

// report prints the verdict on lv and returns whether it is fit to ship.
func report(w io.Writer, lv *level.Level, opts solver.Options, show bool) bool {
	b := lv.Board
	fmt.Fprintf(w, "%-10s %-6s %2dx%-2d %4d cells  target %3ds  ",
		lv.ID, lv.Name(), b.Width(), b.Height(), b.Cells(), lv.TargetTime)

	if err := solver.Check(b); err != nil {
		fmt.Fprintf(w, "IMPOSSIBLE: %v\n", err)
		return false
	}
	r := solver.Search(b, opts)
	switch {
	case r.Solvable():
		more := ""
		if r.Solutions >= opts.Limit {
			more = "+"
		}
		fmt.Fprintf(w, "ok  %d%s solutions  (%d states)\n", r.Solutions, more, r.Nodes)
	case r.Complete:
		fmt.Fprintf(w, "IMPOSSIBLE: no path crosses every cell (%d states searched)\n", r.Nodes)
		return false
	default:
		fmt.Fprintf(w, "UNKNOWN: no solution within %d states; raise -max-nodes\n", opts.MaxNodes)
		return false
	}
	if show {
		fmt.Fprint(w, drawSolution(b, r.Solution))
	}
	return true
}

// drawSolution prints the grid with the step at which each cell is first
// crossed, then every step of the cells crossed more than once (double cells
// and broken stones), and the steps that use a power. Every cell crossed by one move (both ends of a teleport, a slide on ice) shows
// that move's step.
func drawSolution(b *game.Board, actions []game.Action) string {
	steps := map[game.Pos][]int{b.Start(): {1}}
	var powers []string
	st := game.NewState(b)
	for i, a := range actions {
		st.Act(a)
		for _, p := range st.Trail() {
			steps[p] = append(steps[p], i+2)
		}
		if a.Power != game.Walk {
			powers = append(powers, fmt.Sprintf("step %d: %v", i+2, a))
		}
	}
	var sb strings.Builder
	var doubles []string
	for y := range b.Height() {
		sb.WriteString("    ")
		for x := range b.Width() {
			pos := game.Pos{X: x, Y: y}
			switch s := steps[pos]; {
			case len(s) > 0:
				fmt.Fprintf(&sb, "%4d", s[0])
				if len(s) > 1 {
					kind := "broken"
					if b.At(pos) == game.Double && len(s) == 2 {
						kind = "double"
					}
					doubles = append(doubles, fmt.Sprintf("%s %d,%d: steps %s", kind, x+1, y+1, joinSteps(s)))
				}
			case b.At(pos) == game.Wall:
				sb.WriteString("   #")
			default:
				sb.WriteString("    ")
			}
		}
		sb.WriteByte('\n')
	}
	for _, d := range doubles {
		sb.WriteString("    " + d + "\n")
	}
	for _, p := range powers {
		sb.WriteString("    " + p + "\n")
	}
	return sb.String()
}

// joinSteps lists steps as "1 and 3" or "1, 3 and 6".
func joinSteps(s []int) string {
	out := make([]string, len(s))
	for i, n := range s {
		out[i] = fmt.Sprint(n)
	}
	return strings.Join(out[:len(out)-1], ", ") + " and " + out[len(out)-1]
}
