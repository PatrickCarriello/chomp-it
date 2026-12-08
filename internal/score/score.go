// Package score computes the points of a won attempt.
//
// Every win crosses every cell, so all wins of a level have the same number of
// moves; points come from the level's size, not using the undo, and speed:
//
//	base       = cells × 10
//	no undo    = +50% of base
//	time bonus = up to +50% of base, falling linearly from 0 s to the
//	             level's target time, and 0 from then on
//
// A level's target time comes from its difficulty (see Target).
package score

import (
	"fmt"
	"time"
)

// PointsPerCell is the base value of each cell of a level.
const PointsPerCell = 10

// Compute returns the points for winning a level of cells cells in elapsed
// time, against a target time, with or without the undo.
func Compute(cells int, undoUsed bool, elapsed, target time.Duration) int {
	base := cells * PointsPerCell
	total := base
	if !undoUsed {
		total += base / 2
	}
	if target > 0 && elapsed < target {
		total += int(int64(base/2) * int64(target-elapsed) / int64(target))
	}
	return total
}

// Target is the target time of a level, in seconds, from one of its
// solutions: a second per move to play it, and two and a half seconds per
// decision (a move where another move would lose) to think, rounded up to 5 s
// and at least 10 s.
func Target(moves, decisions int) int {
	halves := 2*moves + 5*decisions
	s := (halves + 1) / 2
	return max(10, (s+4)/5*5)
}

// Format shows a duration as m:ss (or h:mm:ss), rounding down to the second.
func Format(d time.Duration) string {
	s := int(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
