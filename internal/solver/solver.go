// Package solver searches a level for solutions. It is used to check that
// every shipped level can be won and to measure how hard it is.
//
// The search is a depth-first walk with pruning. The pruning rules ignore the
// direction of arrows, which only removes moves, so they stay necessary
// conditions; double cells and teleports are taken into account. Ice only
// forces where a move ends: the cells crossed still form a walk from cell
// to neighbouring cell, which is all the pruning relies on. Doors only
// remove moves; a state is dropped once the keys held and left to pick up
// cannot open the doors left, or once a gate left is closed with no
// button left to open it. They must be revisited
// whenever a new kind of cell (teleports, ice...) is added to the game.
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
//
// A teleport pair is crossed by a single move, so it counts as one cell
// whose neighbours are those of both ends.
func viable(st *game.State) bool {
	b := st.Board()
	player := st.Player()
	free := func(p game.Pos) bool { return st.Left(p) > 0 }
	link := func(p game.Pos) bool { return p == player || free(p) }

	keys, doors, buttons, shut := st.Keys(), 0, 0, 0
	for _, p := range cells(b, free) {
		switch b.At(p) {
		case game.Key:
			keys++
		case game.Door:
			doors++
		case game.Button:
			buttons++
		case game.GateOpen, game.GateClosed:
			if !st.Open(p) {
				shut++
			}
		}
	}
	if keys < doors || buttons == 0 && shut > 0 {
		return false
	}

	deadEnds := 0
	for _, p := range cells(b, free) {
		q, teleport := b.Partner(p)
		if teleport && !before(p, q) {
			continue // the pair was handled at its first end
		}
		n := links(b, p, link)
		if len(n) == 0 {
			return false
		}
		single := st.Left(p) == 1 || teleport
		if single && len(n) == 1 && !canBounce(st, n[0]) {
			if deadEnds++; deadEnds > 1 {
				return false
			}
		}
	}
	// The player's own cell may still be free (a double); region leaves it out.
	others := func(p game.Pos) bool { return p != player && free(p) }
	return len(cells(b, region(b, player, free))) == len(cells(b, others))
}

// links lists the cells next to p for which ok holds; for a teleport, next
// to either end of the pair.
func links(b *game.Board, p game.Pos, ok func(game.Pos) bool) []game.Pos {
	q, teleport := b.Partner(p)
	if !teleport {
		return neighbours(p, ok)
	}
	var out []game.Pos
	seen := map[game.Pos]bool{p: true, q: true}
	for _, end := range [2]game.Pos{p, q} {
		for _, n := range neighbours(end, ok) {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	return out
}

// before orders cells row by row.
func before(p, q game.Pos) bool { return p.Y < q.Y || p.Y == q.Y && p.X < q.X }

// canBounce reports whether the path can step from q into a single-exit
// cell and come back to q: q must still accept one more crossing after that
// (two if the player is not on it yet).
func canBounce(st *game.State, q game.Pos) bool {
	if q == st.Player() {
		return st.Left(q) >= 1
	}
	return st.Left(q) >= 2
}

// neighbours lists the neighbours of p for which ok holds.
func neighbours(p game.Pos, ok func(game.Pos) bool) []game.Pos {
	var out []game.Pos
	for _, d := range game.Dirs {
		if q := p.Add(d); ok(q) {
			out = append(out, q)
		}
	}
	return out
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

// region returns a test for the cells reachable from start by stepping only
// on cells for which ok holds (start itself excluded). A teleport leads to
// its partner as well as to its neighbours.
func region(b *game.Board, start game.Pos, ok func(game.Pos) bool) func(game.Pos) bool {
	w := b.Width()
	seen := make([]bool, w*b.Height())
	seen[start.Y*w+start.X] = true
	for stack := []game.Pos{start}; len(stack) > 0; {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		next := neighbours(p, func(q game.Pos) bool { return b.In(q) })
		if q, ok := b.Partner(p); ok && p != start {
			next = append(next, q)
		}
		for _, q := range next {
			if !seen[q.Y*w+q.X] && ok(q) {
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
	cell := func(p game.Pos) bool { return b.At(p).Passes() > 0 }

	reached := region(b, start, cell)
	cutOff := cells(b, func(p game.Pos) bool { return cell(p) && p != start && !reached(p) })
	if len(cutOff) > 0 {
		return fmt.Errorf("cells cut off from the start: %s", names(cutOff))
	}

	if keys, doors := b.Count(game.Key), b.Count(game.Door); keys < doors {
		return fmt.Errorf("%d doors but only %d keys: each door uses up a key", doors, keys)
	}
	if b.Count(game.Button) == 0 && b.Count(game.GateClosed) > 0 {
		return fmt.Errorf("closed gates but no button to open them")
	}
	if err := checkParity(b); err != nil {
		return err
	}

	// A single cell whose only neighbour cannot be crossed twice must end
	// the path, so there can be only one. So must a teleport pair with a
	// single neighbour between its two ends.
	deadEnd := func(p game.Pos) bool {
		if !cell(p) || p == start || b.At(p).Passes() != 1 {
			return false
		}
		q, teleport := b.Partner(p)
		if teleport && !before(p, q) {
			return false
		}
		n := links(b, p, cell)
		return len(n) == 1 && b.At(n[0]).Passes() < 2
	}
	if deadEnds := cells(b, deadEnd); len(deadEnds) > 1 {
		return fmt.Errorf("more than one dead end (%s): the path can only finish in one", names(deadEnds))
	}
	return nil
}

// checkParity colours the board like a chessboard: every move changes
// colour, so a path makes as many crossings on each colour as on the other,
// or one more on the start's colour (a double cell counts twice). A
// teleport whose ends share a colour breaks the alternation, and then
// nothing is checked.
func checkParity(b *game.Board) error {
	start := b.Start()
	colour := func(p game.Pos) int { return (p.X + p.Y) % 2 }
	for _, p := range cells(b, func(p game.Pos) bool { _, ok := b.Partner(p); return ok }) {
		if q, _ := b.Partner(p); colour(p) == colour(q) {
			return nil
		}
	}
	same := 0
	for _, p := range cells(b, func(p game.Pos) bool { return colour(p) == colour(start) }) {
		same += b.At(p).Passes()
	}
	other := b.Passes() - same
	if same != other && same != other+1 {
		return fmt.Errorf("impossible by parity: colour the cells like a chessboard; "+
			"the path must make %d crossings on the start's colour and %d on the other, "+
			"but it needs equal numbers or one more on the start's colour", same, other)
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
