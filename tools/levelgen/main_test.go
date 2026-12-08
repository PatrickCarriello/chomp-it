package main

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/solver"
)

func TestDraftsAreSolvable(t *testing.T) {
	for _, c := range []config{
		{w: 4, h: 4, fill: 0.7},
		{w: 5, h: 4, fill: 0.7, arrows: 2},
		{w: 5, h: 5, fill: 0.6, doubles: 1},
		{w: 6, h: 5, fill: 0.7, teleports: 2},
		{w: 6, h: 5, fill: 0.7, ice: 4},
		{w: 6, h: 5, fill: 0.7, keys: 2},
		{w: 6, h: 5, fill: 0.7, buttons: 2, gates: 3},
		{w: 6, h: 5, fill: 0.7, jumps: 2, ice: 2},
		{w: 6, h: 5, fill: 0.7, breaks: 2, ice: 2, keys: 1},
		{w: 6, h: 5, fill: 0.6, breaks: 1, doubles: 1, teleports: 1},
	} {
		c.limit, c.maxNodes = 100, 100_000
		drafts := generate(rand.New(rand.NewPCG(1, 0)), c, 200)
		if len(drafts) == 0 {
			t.Errorf("%+v: no drafts", c)
			continue
		}
		for _, d := range drafts {
			lv, err := level.Parse("draft", "id: d\ntarget_time: 1\n---\n"+d.grid)
			if err != nil {
				t.Fatalf("%+v: draft does not parse: %v\n%s", c, err, d.grid)
			}
			if solver.Solve(lv.Board) == nil {
				t.Errorf("%+v: unsolvable draft:\n%s", c, d.grid)
			}
			if c.arrows > 0 && !strings.ContainsAny(d.grid, "<>^v") {
				t.Errorf("%+v: draft without arrows:\n%s", c, d.grid)
			}
			if c.teleports == 2 && (strings.Count(d.grid, "a") != 2 || strings.Count(d.grid, "b") != 2) {
				t.Errorf("%+v: draft without two teleport pairs:\n%s", c, d.grid)
			}
			if strings.Count(d.grid, "~") != c.ice {
				t.Errorf("%+v: draft with %d ice cells:\n%s", c, strings.Count(d.grid, "~"), d.grid)
			}
			if strings.Count(d.grid, "k") != c.keys || strings.Count(d.grid, "D") != c.keys {
				t.Errorf("%+v: draft without %d keys and doors:\n%s", c, c.keys, d.grid)
			}
			if strings.Count(d.grid, "o") != c.buttons || strings.Count(d.grid, "g")+strings.Count(d.grid, "G") != c.gates {
				t.Errorf("%+v: draft without %d buttons and %d gates:\n%s", c, c.buttons, c.gates, d.grid)
			}
			if strings.Count(d.grid, "j") != c.jumps {
				t.Errorf("%+v: draft without %d jump items:\n%s", c, c.jumps, d.grid)
			}
			if strings.Count(d.grid, "x") != c.breaks {
				t.Errorf("%+v: draft without %d break items:\n%s", c, c.breaks, d.grid)
			}
			if c.doubles > 0 && !strings.Contains(d.grid, "2") {
				t.Errorf("%+v: draft without double cells:\n%s", c, d.grid)
			}
		}
	}
}

func TestTargetTime(t *testing.T) {
	for grid, want := range map[string]int{
		"S...":                        10, // 3 moves
		"S.\n..\n.#":                  10, // 4 moves, 1 decision: 6.5 s
		strings.Repeat(".", 30) + "S": 30,
	} {
		if got := targetTime(grid); got != want {
			t.Errorf("targetTime(%q) = %d, want %d", grid, got, want)
		}
	}
}
