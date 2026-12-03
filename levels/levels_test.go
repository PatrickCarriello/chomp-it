package levels_test

import (
	"testing"

	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
	"github.com/PatrickCarriello/chomp-it/levels"
)

// Every shipped level must parse and be proven winnable. For details on a
// failing level, run: go run ./tools/levelcheck -show levels/wNN/NN.txt
func TestShippedLevelsAreSolvable(t *testing.T) {
	all, err := level.LoadAll(levels.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, lv := range all {
		if err := solver.Check(lv.Board); err != nil {
			t.Errorf("%s (%s) is impossible: %v", lv.ID, lv.Name(), err)
			continue
		}
		r := solver.Search(lv.Board, solver.Options{MaxNodes: 5_000_000})
		switch {
		case r.Solvable():
		case r.Complete:
			t.Errorf("%s (%s) is impossible: no path crosses every cell", lv.ID, lv.Name())
		default:
			t.Errorf("%s (%s): no solution found within %d states", lv.ID, lv.Name(), r.Nodes)
		}
	}
}
