// Command levelcheck checks level files for level designers: it parses them,
// proves each one solvable (or explains why not), counts its solutions,
// measures its difficulty, checks its target time and can print one solution
// on the grid.
//
//	go run ./tools/levelcheck                  # every level in levels/
//	go run ./tools/levelcheck -show my.txt     # one file, with a solution
//	go run ./tools/levelcheck -fix-targets     # rewrite wrong target times
//
// A level's target_time must be the one its difficulty gives (score.Target).
// It exits with status 1 if any level is invalid, impossible, could not be
// proven solvable within the search budget, or has a wrong target time.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/score"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
)

func main() {
	limit := flag.Int("limit", 1000, "stop counting solutions at this many")
	maxNodes := flag.Int("max-nodes", 5_000_000, "search budget per level, in states visited")
	show := flag.Bool("show", false, "print one solution on the grid (step numbers)")
	fix := flag.Bool("fix-targets", false, "rewrite each wrong target_time in its file")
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
		entries, err := load(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR", err)
			ok = false
			continue
		}
		for _, e := range entries {
			v := report(os.Stdout, e.level, opts, *show)
			ok = v.ok && ok
			if v.target == 0 || v.target == e.level.TargetTime {
				continue
			}
			if !*fix {
				fmt.Printf("  TARGET: target_time is %ds, should be %ds (-fix-targets rewrites it)\n",
					e.level.TargetTime, v.target)
				ok = false
				continue
			}
			if err := setTarget(e.path, v.target); err != nil {
				fmt.Fprintln(os.Stderr, "ERROR", err)
				ok = false
				continue
			}
			fmt.Printf("  fixed: target_time %ds -> %ds in %s\n", e.level.TargetTime, v.target, e.path)
		}
	}
	if !ok {
		os.Exit(1)
	}
}

// entry is a level and the file it was read from.
type entry struct {
	path  string
	level *level.Level
}

// load reads one level file, or every world of a levels directory.
func load(path string) ([]entry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		lv, err := parseFile(path)
		if err != nil {
			return nil, err
		}
		return []entry{{path, lv}}, nil
	}
	// LoadAll checks the levels as a set and numbers them; the files are
	// matched to them by id.
	levels, err := level.LoadAll(os.DirFS(path))
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	err = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".txt" {
			return err
		}
		lv, err := parseFile(p)
		if err != nil {
			return err
		}
		files[lv.ID] = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	entries := make([]entry, len(levels))
	for i, lv := range levels {
		entries[i] = entry{files[lv.ID], lv}
	}
	return entries, nil
}

func parseFile(path string) (*level.Level, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return level.Parse(path, string(src))
}

var targetLine = regexp.MustCompile(`(?m)^target_time:[ \t]*\d+[ \t]*$`)

// setTarget rewrites the target_time line of the level file at path.
func setTarget(path string, seconds int) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(targetLine.FindAllIndex(src, -1)) != 1 {
		return fmt.Errorf("%s: no single target_time line to rewrite", path)
	}
	out := targetLine.ReplaceAll(src, []byte(fmt.Sprintf("target_time: %d", seconds)))
	return os.WriteFile(path, out, 0o644)
}

// verdict is the outcome of report.
type verdict struct {
	// ok is whether the level is solvable, as proven by the search.
	ok bool
	// target is the target time the level's difficulty gives, 0 if unknown.
	target int
}

// report prints the verdict on lv: whether it is fit to ship, and its
// difficulty.
func report(w io.Writer, lv *level.Level, opts solver.Options, show bool) verdict {
	b := lv.Board
	fmt.Fprintf(w, "%-10s %-6s %2dx%-2d %4d cells  target %3ds  ",
		lv.ID, lv.Name(), b.Width(), b.Height(), b.Cells(), lv.TargetTime)

	if err := solver.Check(b); err != nil {
		fmt.Fprintf(w, "IMPOSSIBLE: %v\n", err)
		return verdict{}
	}
	r := solver.Search(b, opts)
	switch {
	case r.Solvable():
		more := ""
		if r.Solutions >= opts.Limit {
			more = "+"
		}
		fmt.Fprintf(w, "ok  %d%s solutions  (%d states)", r.Solutions, more, r.Nodes)
	case r.Complete:
		fmt.Fprintf(w, "IMPOSSIBLE: no path crosses every cell (%d states searched)\n", r.Nodes)
		return verdict{}
	default:
		fmt.Fprintf(w, "UNKNOWN: no solution within %d states; raise -max-nodes\n", opts.MaxNodes)
		return verdict{}
	}
	v := verdict{ok: true}
	if d, ok := solver.Measure(b); ok {
		v.target = score.Target(d.Moves, d.Decisions)
		fmt.Fprintf(w, "  %d moves  %d decisions", d.Moves, d.Decisions)
	}
	fmt.Fprintln(w)
	if show {
		fmt.Fprint(w, drawSolution(b, r.Solution))
	}
	return v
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
