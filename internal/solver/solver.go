// Package solver searches a level for solutions. It is used to check that
// every shipped level can be won and to measure how hard it is.
//
// The search is a depth-first walk with pruning. The pruning rules assume the
// board has only plain floor cells: they must be revisited whenever a new
// kind of cell (arrows, teleports, ice...) is added to the game.
package solver

import (
	"fmt"
	"strings"

	"github.com/PatrickCarriello/chomp-it/internal/game"
)

// Options bound a search.
type Options struct {
	// Limit stops the search after this many solutions; 0 means 1.
	Limit int
	// MaxNodes stops the search after visiting this many states; 0 means no
	// limit. A stopped search has Complete == false.
	MaxNodes int
}

// Result is the outcome of a search.
type Result struct {
	// Solution is the first winning move sequence found, nil if none.
	Solution []game.Dir
	// Solutions counts the solutions found, up to Options.Limit.
	Solutions int
	// Nodes is the number of states visited.
	Nodes int
	// Complete is false when the search hit Options.MaxNodes: then "no
	// solution" means "none found yet", not "impossible".
	Complete bool
}

// Solvable reports whether a solution was found.
func (r Result) Solvable() bool { return r.Solution != nil }

// Search explores b from its start.
func Search(b *game.Board, opts Options) Result {
	if opts.Limit <= 0 {
		opts.Limit = 1
	}
	s := &search{opts: opts, res: Result{Complete: true}}
	st := game.NewState(b)
	if st.Status() == game.Won {
		s.res.Solution, s.res.Solutions = []game.Dir{}, 1
		return s.res
	}
	if Check(b) == nil {
		s.walk(st)
	}
	return s.res
}

// Solve returns one winning move sequence for b, or nil if there is none.
func Solve(b *game.Board) []game.Dir {
	return Search(b, Options{}).Solution
}

// Count returns how many distinct winning move sequences b has, stopping
// once limit is reached. Fewer solutions usually means a harder level.
func Count(b *game.Board, limit int) int {
	return Search(b, Options{Limit: limit}).Solutions
}

type search struct {
	opts Options
	res  Result
	path []game.Dir
}

// walk returns true when the search must stop.
func (s *search) walk(st *game.State) bool {
	for _, d := range game.Dirs {
		if !st.CanMove(d) {
			continue
		}
		s.res.Nodes++
		if s.opts.MaxNodes > 0 && s.res.Nodes > s.opts.MaxNodes {
			s.res.Complete = false
			return true
		}
		next := st.Clone()
		next.Move(d)
		s.path = append(s.path, d)
		if s.explore(next) {
			return true
		}
		s.path = s.path[:len(s.path)-1]
	}
	return false
}

// explore handles the state reached by the last move in s.path.
func (s *search) explore(st *game.State) (stop bool) {
	switch {
	case st.Status() == game.Won:
		if s.res.Solution == nil {
			s.res.Solution = append([]game.Dir{}, s.path...)
		}
		s.res.Solutions++
		return s.res.Solutions >= s.opts.Limit
	case st.Status() == game.Playing && viable(st):
		return s.walk(st)
	}
	return false
}

// viable is a quick necessary condition for st to still be winnable: the
// cells left are all reachable from the player, and at most one of them is a
// dead end (a dead end can only be the last cell of the path).
func viable(st *game.State) bool {
	b := st.Board()
	player := st.Player()
	free := func(p game.Pos) bool { return b.At(p) == game.Floor && !st.Visited(p) }
	freeOrPlayer := func(p game.Pos) bool { return p == player || free(p) }

	deadEnds := 0
	for _, p := range cells(b, free) {
		switch degree(p, freeOrPlayer) {
		case 0:
			return false
		case 1:
			if deadEnds++; deadEnds > 1 {
				return false
			}
		}
	}
	return len(cells(b, region(b, player, free))) == st.Remaining()
}

// cells lists the cells of b for which ok holds, row by row.
func cells(b *game.Board, ok func(game.Pos) bool) []game.Pos {
	var out []game.Pos
	for y := range b.Height() {
		for x := range b.Width() {
			if p := (game.Pos{X: x, Y: y}); ok(p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// degree counts the neighbours of p for which ok holds.
func degree(p game.Pos, ok func(game.Pos) bool) int {
	n := 0
	for _, d := range game.Dirs {
		if ok(p.Add(d)) {
			n++
		}
	}
	return n
}

// region returns a test for the cells reachable from start by stepping only
// on cells for which ok holds (start itself excluded).
func region(b *game.Board, start game.Pos, ok func(game.Pos) bool) func(game.Pos) bool {
	w := b.Width()
	seen := make([]bool, w*b.Height())
	seen[start.Y*w+start.X] = true
	for stack := []game.Pos{start}; len(stack) > 0; {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, d := range game.Dirs {
			if q := p.Add(d); b.In(q) && !seen[q.Y*w+q.X] && ok(q) {
				seen[q.Y*w+q.X] = true
				stack = append(stack, q)
			}
		}
	}
	return func(p game.Pos) bool { return p != start && b.In(p) && seen[p.Y*w+p.X] }
}

// Check finds reasons that make b impossible without searching, and explains
// them for level designers. A nil error does not mean b is solvable.
func Check(b *game.Board) error {
	start := b.Start()
	floor := func(p game.Pos) bool { return b.At(p) == game.Floor }

	reached := region(b, start, floor)
	cutOff := cells(b, func(p game.Pos) bool { return floor(p) && p != start && !reached(p) })
	if len(cutOff) > 0 {
		return fmt.Errorf("cells cut off from the start: %s", names(cutOff))
	}

	// Colour the board like a chessboard: every move changes colour, so a
	// path over all cells has as many cells of each colour as the other, or
	// one more of the start's colour.
	startColour := func(p game.Pos) bool { return floor(p) && (p.X+p.Y)%2 == (start.X+start.Y)%2 }
	same := len(cells(b, startColour))
	other := b.FloorCount() - same
	if same != other && same != other+1 {
		return fmt.Errorf("impossible by parity: colour the cells like a chessboard; "+
			"%d cells share the start's colour and %d do not, but a path needs equal "+
			"numbers or one more of the start's colour", same, other)
	}

	deadEnds := cells(b, func(p game.Pos) bool { return floor(p) && p != start && degree(p, floor) == 1 })
	if len(deadEnds) > 1 {
		return fmt.Errorf("more than one dead end (%s): the path can only finish in one", names(deadEnds))
	}
	return nil
}

// names lists cells for designers as "column,row", counting from 1 like a
// text editor.
func names(ps []game.Pos) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = fmt.Sprintf("%d,%d", p.X+1, p.Y+1)
	}
	return strings.Join(out, " ")
}
