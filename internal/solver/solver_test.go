package solver

import (
	"testing"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
)

func board(t *testing.T, grid string) *game.Board {
	t.Helper()
	lv, err := level.Parse(t.Name(), "id: t\ntarget_time: 1\n---\n"+grid)
	if err != nil {
		t.Fatal(err)
	}
	return lv.Board
}

func TestSolveReplays(t *testing.T) {
	b := board(t, "S..\n...\n...")
	sol := Solve(b)
	if sol == nil {
		t.Fatal("no solution found")
	}
	s := game.NewState(b)
	for _, d := range sol {
		if !s.Move(d) {
			t.Fatalf("solution move %v refused", d)
		}
	}
	if s.Status() != game.Won {
		t.Errorf("solution ends in %v", s.Status())
	}
}

func TestUnsolvable(t *testing.T) {
	// A 3-way junction from the middle can never be covered in one pass.
	if sol := Solve(board(t, " . \n.S.")); sol != nil {
		t.Errorf("found impossible solution %v", sol)
	}
	if n := Count(board(t, " . \n.S."), 10); n != 0 {
		t.Errorf("Count = %d, want 0", n)
	}
}

func TestCount(t *testing.T) {
	// 2x2 from a corner: clockwise or counter-clockwise.
	if n := Count(board(t, "S.\n.."), 10); n != 2 {
		t.Errorf("Count = %d, want 2", n)
	}
	if n := Count(board(t, "S"), 10); n != 1 {
		t.Errorf("Count on trivial board = %d, want 1", n)
	}
	if n := Count(board(t, "S..\n...\n..."), 1); n != 1 {
		t.Errorf("Count with limit 1 = %d", n)
	}
}
