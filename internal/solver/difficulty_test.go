package solver

import "testing"

func TestMeasure(t *testing.T) {
	cases := []struct {
		name, grid string
		want       Difficulty
	}{
		// A corridor: never a choice.
		{"corridor", "S...", Difficulty{Moves: 3}},
		// Either way round the square wins: choices, but no trap.
		{"square", "S.\n..", Difficulty{Moves: 3}},
		// Going down first strands a cell; going right is the only way, and
		// every move after it is forced.
		{"one trap", "S.\n..\n.#", Difficulty{Moves: 4, Decisions: 1}},
		// One move slides over both ice cells to the last one.
		{"ice", "S~~.", Difficulty{Moves: 1}},
	}
	for _, c := range cases {
		got, ok := Measure(board(t, c.grid))
		if !ok || got != c.want {
			t.Errorf("%s: Measure = %+v, %v; want %+v", c.name, got, ok, c.want)
		}
	}
	if _, ok := Measure(board(t, ".S.")); ok {
		t.Error("an impossible board was measured")
	}
}
