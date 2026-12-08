package solver

import "github.com/PatrickCarriello/chomp-it/internal/game"

// trapBudget bounds the search from each alternative move. A move whose
// outcome is not settled within it is taken as a trap: it is not obvious.
const trapBudget = 200_000

// Difficulty describes how much a level asks of the player, along one of its
// solutions.
type Difficulty struct {
	// Moves is the number of actions of the solution: key presses, not
	// cells (an ice slide is one move, a double cell two).
	Moves int
	// Decisions counts the moves where the player has a choice and at
	// least one of the other moves can no longer win: the moments that need
	// thought.
	Decisions int
}

// Measure follows the first solution of b and measures its difficulty. ok is
// false if b has no solution.
func Measure(b *game.Board) (d Difficulty, ok bool) {
	solution := Solve(b)
	if solution == nil {
		return Difficulty{}, false
	}
	st := game.NewState(b)
	for _, a := range solution {
		if hasTrap(st, a) {
			d.Decisions++
		}
		st.Act(a)
	}
	d.Moves = len(solution)
	return d, true
}

// hasTrap reports whether, in st, some action other than the winning one
// loses.
func hasTrap(st *game.State, winning game.Action) bool {
	for _, a := range st.Actions() {
		if a == winning {
			continue
		}
		next := st.Clone()
		next.Act(a)
		r := SearchFrom(next, Options{MaxNodes: trapBudget})
		if !r.Solvable() {
			return true
		}
	}
	return false
}
