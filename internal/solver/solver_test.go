package solver

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
)

func board(t testing.TB, grid string) *game.Board {
	t.Helper()
	lv, err := level.Parse("test", "id: t\ntarget_time: 1\n---\n"+grid)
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
	for _, a := range sol {
		if !s.Act(a) {
			t.Fatalf("solution action %v refused", a)
		}
	}
	if s.Status() != game.Won {
		t.Errorf("solution ends in %v", s.Status())
	}
}

func TestUnsolvable(t *testing.T) {
	// A 3-way junction from the middle can never be covered in one pass.
	b := board(t, " . \n.S.")
	if r := Search(b, Options{}); r.Solvable() || !r.Complete {
		t.Errorf("Search = %+v, want complete and unsolvable", r)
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

func TestCheckExplains(t *testing.T) {
	cases := map[string]struct{ grid, want string }{
		"cut off": {"S.#.", "cut off from the start: 4,1"},
		// The double counts twice: 3 crossings on S's colour, 2 on the other.
		"parity with double": {"S.2", "parity"},
		"parity":             {"S..\n.#.\n...\n...", "parity"},
		// From the middle, both ends of the line are dead ends.
		"dead ends": {"..S..", "more than one dead end (1,1 5,1)"},
		// The pair a has one neighbour in all, so does 1,1: two dead ends.
		"teleport dead end": {".S.a\n####\n#a##", "more than one dead end (1,1 4,1)"},
		// A break leaves one dead end, but there are three.
		"dead ends and a break": {"x.S..\n  .  ", "3 dead ends (1,1 5,1 3,2) but only 1 breaks"},
		"keys":                  {"SkDD", "2 doors but only 1 keys"},
		"gates":                 {"S.G", "closed gates but no button"},
		"teleport cut off":      {"Sa#.\n####\n.a#.", "cut off from the start: 4,1 4,3"},
	}
	for name, c := range cases {
		err := Check(board(t, c.grid))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Check = %v, want %q", name, err, c.want)
		}
	}
	// "S.a#a": parity alone would reject it, but the jump keeps the colour.
	for _, grid := range []string{"S..\n...\n...", "S2.\n ..", ".2S", "S.a#a.", "Sa#.a"} {
		// ".2S": 1,1 hangs off a double, so it is not a dead end.
		if err := Check(board(t, grid)); err != nil {
			t.Errorf("%q: solvable board rejected: %v", grid, err)
		}
	}
}

// bruteCount counts solutions with no pruning at all.
func bruteCount(s *game.State) int {
	if s.Status() == game.Won {
		return 1
	}
	n := 0
	for _, a := range s.Actions() {
		next := s.Clone()
		next.Act(a)
		n += bruteCount(next)
	}
	return n
}

// The pruning must never lose a solution: on many random small boards, with
// every kind of cell, the pruned search must count exactly what
// brute force counts.
func TestPruningKeepsEverySolution(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	// Solvable boards seen with each element, to be sure the test covers it.
	solvedWith := map[string]int{"a": 0, "~": 0, "D": 0, "G": 0, "j": 0, "x": 0}
	for i := range 10000 {
		w, h := 2+rng.IntN(4), 2+rng.IntN(3)
		rows := make([]string, h)
		for y := range rows {
			var sb strings.Builder
			for range w {
				sb.WriteByte(".......#2><^v~~~kkDDooGgjjxx"[rng.IntN(28)])
			}
			rows[y] = sb.String()
		}
		set := func(x, y int, c string) { rows[y] = rows[y][:x] + c + rows[y][x+1:] }
		sx, sy := rng.IntN(w), rng.IntN(h)
		// Up to two teleport pairs, away from the start.
		var spots []int
		for _, i := range rng.Perm(w * h) {
			if i != sy*w+sx {
				spots = append(spots, i)
			}
		}
		pairs := min(rng.IntN(3), len(spots)/2)
		for i, pair := range []string{"a", "a", "b", "b"}[:2*pairs] {
			set(spots[i]%w, spots[i]/w, pair)
		}
		set(sx, sy, "S")
		grid := strings.Join(rows, "\n")
		// Many power items make the count explode, and real levels have
		// few: keep at most two.
		for strings.Count(grid, "j")+strings.Count(grid, "x") > 2 {
			grid = strings.Replace(grid, string("jx"[rng.IntN(2)]), ".", 1)
		}
		b := board(t, grid)

		want := bruteCount(game.NewState(b))
		if got := Count(b, 1<<30); got != want {
			t.Fatalf("board %d:\n%s\npruned count %d, brute force %d", i, grid, got, want)
		}
		if err := Check(b); err != nil && want > 0 {
			t.Fatalf("board %d:\n%s\nCheck rejected a solvable board: %v", i, grid, err)
		}
		for c := range solvedWith {
			if want > 0 && strings.Contains(grid, c) {
				solvedWith[c]++
			}
		}
	}
	for c, n := range solvedWith {
		if n < 100 {
			t.Errorf("only %d solvable boards with %q: the test is too weak", n, c)
		}
	}
	t.Logf("solvable boards with each element: %v", solvedWith)
}

func TestMaxNodes(t *testing.T) {
	b := board(t, strings.Repeat(strings.Repeat(".", 8)+"\n", 7)+"S"+strings.Repeat(".", 7))
	r := Search(b, Options{Limit: 1 << 30, MaxNodes: 1000})
	if r.Complete || r.Nodes > 1001 {
		t.Errorf("search not cut: %+v", r)
	}
}

// A full-size open board must be solved quickly thanks to the pruning.
func TestLargeBoard(t *testing.T) {
	row := strings.Repeat(".", game.MaxWidth)
	grid := "S" + row[1:] + strings.Repeat("\n"+row, game.MaxHeight-1)
	r := Search(board(t, grid), Options{MaxNodes: 1_000_000})
	if !r.Solvable() {
		t.Fatalf("no solution within %d nodes", r.Nodes)
	}
	t.Logf("solved %dx%d in %d nodes", game.MaxWidth, game.MaxHeight, r.Nodes)
}
