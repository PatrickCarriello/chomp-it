package levels_test

import (
	"testing"

	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
	"github.com/PatrickCarriello/chomp-it/levels"
)

// Every shipped level must parse and be winnable.
func TestShippedLevelsAreSolvable(t *testing.T) {
	all, err := level.LoadAll(levels.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, lv := range all {
		if solver.Solve(lv.Board) == nil {
			t.Errorf("%s has no solution", lv.ID)
		} else {
			t.Logf("%s: %d+ solutions", lv.ID, solver.Count(lv.Board, 1000))
		}
	}
}
