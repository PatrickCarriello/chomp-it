package main

import (
	"strings"
	"testing"

	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
)

func TestReport(t *testing.T) {
	cases := []struct {
		grid, want string
		ok         bool
	}{
		{"S.\n..", "ok  2 solutions", true},
		{"..S..", "IMPOSSIBLE: more than one dead end", false},
		{"#..\n..#\nS.#", "IMPOSSIBLE: no path", false}, // passes the quick checks
	}
	for _, c := range cases {
		lv, err := level.Parse("t", "id: t\ntarget_time: 9\n---\n"+c.grid)
		if err != nil {
			t.Fatal(err)
		}
		var sb strings.Builder
		ok := report(&sb, lv, solver.Options{Limit: 100}, true)
		if ok != c.ok || !strings.Contains(sb.String(), c.want) {
			t.Errorf("%q: ok=%v output:\n%s\nwant ok=%v and %q", c.grid, ok, sb.String(), c.ok, c.want)
		}
	}
}

func TestDrawSolution(t *testing.T) {
	lv, _ := level.Parse("t", "id: t\ntarget_time: 9\n---\nS.#\n..#")
	got := drawSolution(lv.Board, solver.Solve(lv.Board))
	want := "       1   4   #\n       2   3   #\n" // the search tries down before right
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDrawSolutionThroughTeleport(t *testing.T) {
	lv, _ := level.Parse("t", "id: t\ntarget_time: 9\n---\nSa#a.")
	got := drawSolution(lv.Board, solver.Solve(lv.Board))
	want := "       1   2   #   2   3\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDrawSolutionOnIce(t *testing.T) {
	lv, _ := level.Parse("t", "id: t\ntarget_time: 9\n---\nS~~..")
	got := drawSolution(lv.Board, solver.Solve(lv.Board))
	want := "       1   2   2   2   3\n" // one slide over the ice, onto the first plain cell
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDrawSolutionWithJump(t *testing.T) {
	lv, _ := level.Parse("t", "id: t\ntarget_time: 9\n---\nSj#.")
	got := drawSolution(lv.Board, solver.Solve(lv.Board))
	want := "       1   2   #   3\n    step 3: jump right\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDrawSolutionWithBreak(t *testing.T) {
	lv, _ := level.Parse("t", "id: t\ntarget_time: 9\n---\nxS.")
	got := drawSolution(lv.Board, solver.Solve(lv.Board))
	want := "       2   1   4\n    broken 2,1: steps 1 and 3\n    step 3: break right\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestLoadShippedLevels(t *testing.T) {
	levels, err := load("../../levels")
	if err != nil || len(levels) == 0 {
		t.Fatalf("load = %d levels, %v", len(levels), err)
	}
}
