// Package solver searches a level for solutions. It is used to check that
// every shipped level can be won and to measure how hard it is.
package solver

import "github.com/PatrickCarriello/chomp-it/internal/game"

// Solve returns one winning sequence of moves for b, or nil if there is none.
func Solve(b *game.Board) []game.Dir {
	var path []game.Dir
	var found []game.Dir
	walk(game.NewState(b), &path, func() bool {
		found = append([]game.Dir(nil), path...)
		return true
	})
	if found == nil && game.NewState(b).Status() == game.Won {
		return []game.Dir{}
	}
	return found
}

// Count returns how many distinct winning move sequences b has, stopping
// once limit is reached. Fewer solutions usually means a harder level.
func Count(b *game.Board, limit int) int {
	if game.NewState(b).Status() == game.Won {
		return 1
	}
	n := 0
	var path []game.Dir
	walk(game.NewState(b), &path, func() bool {
		n++
		return n >= limit
	})
	return n
}

// walk does a depth-first search, calling onWin for each won state; it stops
// when onWin returns true. It returns whether the search was stopped.
func walk(s *game.State, path *[]game.Dir, onWin func() bool) bool {
	for _, d := range game.Dirs {
		if !s.CanMove(d) {
			continue
		}
		next := s.Clone()
		next.Move(d)
		*path = append(*path, d)
		switch next.Status() {
		case game.Won:
			if onWin() {
				return true
			}
		case game.Playing:
			if walk(next, path, onWin) {
				return true
			}
		}
		*path = (*path)[:len(*path)-1]
	}
	return false
}
