package game

import "testing"

// board builds a Board from rows: '#' wall, '.' floor, 'S' start, ' ' void,
// '2' double, '>' '<' '^' 'v' arrows, 'a' to 'd' teleports, '~' ice,
// 'k' key, 'D' door, 'o' button, 'G' 'g' closed and open gates,
// 'j' jump item.
func board(t *testing.T, rows ...string) *Board {
	t.Helper()
	var tiles [][]Tile
	var start Pos
	for y, r := range rows {
		var row []Tile
		for x, c := range r {
			switch c {
			case '#':
				row = append(row, Wall)
			case '.':
				row = append(row, Floor)
			case 'S':
				row = append(row, Floor)
				start = Pos{x, y}
			case '2':
				row = append(row, Double)
			case '>':
				row = append(row, ArrowRight)
			case '<':
				row = append(row, ArrowLeft)
			case '^':
				row = append(row, ArrowUp)
			case 'v':
				row = append(row, ArrowDown)
			case '~':
				row = append(row, Ice)
			case 'k':
				row = append(row, Key)
			case 'D':
				row = append(row, Door)
			case 'o':
				row = append(row, Button)
			case 'G':
				row = append(row, GateClosed)
			case 'g':
				row = append(row, GateOpen)
			case 'j':
				row = append(row, JumpItem)
			case 'x':
				row = append(row, BreakItem)
			case 'a', 'b', 'c', 'd':
				row = append(row, TeleportA+Tile(c-'a'))
			default:
				row = append(row, Void)
			}
		}
		tiles = append(tiles, row)
	}
	b, err := NewBoard(tiles, start)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}
	return b
}

func move(t *testing.T, s *State, ds ...Dir) {
	t.Helper()
	for _, d := range ds {
		if !s.Move(d) {
			t.Fatalf("move %v from %v refused", d, s.Player())
		}
	}
}

func TestNewBoardErrors(t *testing.T) {
	if _, err := NewBoard(nil, Pos{}); err == nil {
		t.Error("empty board accepted")
	}
	if _, err := NewBoard([][]Tile{{Floor, Floor}, {Floor}}, Pos{}); err == nil {
		t.Error("ragged rows accepted")
	}
	if _, err := NewBoard([][]Tile{{Wall, Floor}}, Pos{}); err == nil {
		t.Error("start on a wall accepted")
	}
	big := make([][]Tile, MaxHeight)
	for i := range big {
		big[i] = make([]Tile, MaxWidth+1)
		big[i][0] = Floor
	}
	if _, err := NewBoard(big, Pos{}); err == nil {
		t.Error("oversized board accepted")
	}
	if _, err := NewBoard([][]Tile{{Floor, TeleportA, TeleportB, TeleportA}}, Pos{}); err == nil {
		t.Error("teleport without a partner accepted")
	}
	if _, err := NewBoard([][]Tile{{Floor, TeleportA, TeleportA, TeleportA}}, Pos{}); err == nil {
		t.Error("teleport on three cells accepted")
	}
}

func TestStartCellCountsAsVisited(t *testing.T) {
	s := NewState(board(t, "S.."))
	if !s.Visited(Pos{0, 0}) {
		t.Error("start cell not visited")
	}
	if got := s.Remaining(); got != 2 {
		t.Errorf("Remaining = %d, want 2", got)
	}
	if s.Status() != Playing {
		t.Errorf("Status = %v, want Playing", s.Status())
	}
}

func TestSingleCellLevelIsWonAtOnce(t *testing.T) {
	if s := NewState(board(t, "S")); s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestMoveBlockedByWallVoidEdgeAndStone(t *testing.T) {
	s := NewState(board(t,
		"S.#",
		". .",
	))
	for _, d := range []Dir{Up, Left} { // board edge
		if s.Move(d) {
			t.Errorf("moved %v off the board", d)
		}
	}
	move(t, s, Right)
	if s.Move(Right) {
		t.Error("moved into a wall")
	}
	if s.Move(Down) {
		t.Error("moved into the void")
	}
	if s.Move(Left) {
		t.Error("moved back onto stone")
	}
	if s.Moves() != 1 {
		t.Errorf("Moves = %d, want 1", s.Moves())
	}
}

func TestWinByCrossingEveryCell(t *testing.T) {
	s := NewState(board(t,
		"S.",
		"..",
	))
	move(t, s, Right, Down, Left)
	if s.Status() != Won {
		t.Fatalf("Status = %v, want Won", s.Status())
	}
	if s.Remaining() != 0 || s.Moves() != 3 {
		t.Errorf("Remaining=%d Moves=%d, want 0 and 3", s.Remaining(), s.Moves())
	}
	if s.Move(Up) {
		t.Error("moved after winning")
	}
	if s.CanUndo() || s.Undo() {
		t.Error("undo allowed after winning")
	}
}

func TestStuckWithCellsLeft(t *testing.T) {
	// From the middle, going right leaves the left cell unreachable.
	s := NewState(board(t, ".S."))
	move(t, s, Right)
	if s.Status() != Stuck {
		t.Fatalf("Status = %v, want Stuck", s.Status())
	}
	if s.Move(Left) {
		t.Error("moved while stuck")
	}
}

func TestUndoRescuesStuckOnlyOnce(t *testing.T) {
	s := NewState(board(t, ".S."))
	move(t, s, Right)
	if !s.Undo() {
		t.Fatal("undo refused")
	}
	if s.Player() != (Pos{1, 0}) || s.Visited(Pos{2, 0}) {
		t.Errorf("undo did not restore the previous state: player %v", s.Player())
	}
	if s.Status() != Playing || s.Remaining() != 2 || s.Moves() != 0 {
		t.Errorf("after undo: Status=%v Remaining=%d Moves=%d", s.Status(), s.Remaining(), s.Moves())
	}
	if !s.UndoUsed() {
		t.Error("UndoUsed = false after undo")
	}
	move(t, s, Left)
	if s.Undo() {
		t.Error("second undo allowed")
	}
}

func TestUndoNeedsAMove(t *testing.T) {
	s := NewState(board(t, "S."))
	if s.Undo() {
		t.Error("undo allowed before any move")
	}
	if s.UndoUsed() {
		t.Error("refused undo was counted as used")
	}
}

func TestCloneIsIndependent(t *testing.T) {
	s := NewState(board(t, "S.."))
	c := s.Clone()
	move(t, c, Right)
	if s.Visited(Pos{1, 0}) || s.Player() != (Pos{0, 0}) {
		t.Error("moving the clone changed the original")
	}
	if !c.Undo() || s.UndoUsed() {
		t.Error("undo on the clone leaked into the original")
	}
}

func TestArrowEnteredAndLeftOnlyInItsDirection(t *testing.T) {
	s := NewState(board(t,
		"S>.",
		"...",
	))
	if s.Move(Right); s.Player() != (Pos{1, 0}) {
		t.Fatal("could not enter the arrow along it")
	}
	if s.CanMove(Down) {
		t.Error("left an arrow against its direction")
	}
	move(t, s, Right)

	s = NewState(board(t,
		"S.",
		"^.",
	))
	if s.Move(Down) {
		t.Error("entered an up arrow moving down")
	}
	move(t, s, Right, Down)
	if s.Move(Left) {
		t.Error("entered an up arrow moving left")
	}
	if s.Status() != Stuck {
		t.Errorf("Status = %v, want Stuck", s.Status())
	}
}

func TestArrowCanStrandThePlayer(t *testing.T) {
	// After the arrow, the wall blocks the only legal exit.
	s := NewState(board(t, "S>#"))
	move(t, s, Right)
	if s.Status() != Won {
		t.Fatalf("Status = %v, want Won (arrow was the last cell)", s.Status())
	}
	s = NewState(board(t,
		"S>#",
		"...",
	))
	move(t, s, Right)
	if s.Status() != Stuck {
		t.Fatalf("Status = %v, want Stuck", s.Status())
	}
}

func TestDoubleCellNeedsTwoCrossings(t *testing.T) {
	// A cross through the middle: the double is crossed going right, then
	// going up.
	s := NewState(board(t,
		" . ",
		"S2.",
		" . ",
	))
	if got, want := s.Remaining(), 5; got != want {
		t.Fatalf("Remaining = %d, want %d (double counts twice)", got, want)
	}
	mid := Pos{1, 1}
	move(t, s, Right)
	if s.Left(mid) != 1 || !s.Visited(mid) {
		t.Errorf("after one crossing: Left=%d Visited=%v", s.Left(mid), s.Visited(mid))
	}
	move(t, s, Right) // leave it: still open for a second pass
	if s.Left(mid) != 1 {
		t.Errorf("leaving changed Left to %d", s.Left(mid))
	}
	if !s.Undo() || s.Player() != mid || s.Left(Pos{2, 1}) != 1 {
		t.Fatal("undo did not restore the double cell")
	}
	move(t, s, Down, Up, Up) // bottom, back through the middle, top
	if s.Left(mid) != 0 {
		t.Errorf("after two crossings Left = %d", s.Left(mid))
	}
	if s.Status() != Stuck {
		t.Fatalf("Status = %v, want Stuck (right cell left behind)", s.Status())
	}
	if s.Board().Cells() != 5 || s.Board().Passes() != 6 {
		t.Errorf("Cells=%d Passes=%d, want 5 and 6", s.Board().Cells(), s.Board().Passes())
	}
}

func TestDoubleCellWin(t *testing.T) {
	// Out through the double, around the loop, and back into it.
	s := NewState(board(t,
		"S2.",
		" ..",
	))
	move(t, s, Right, Right, Down, Left, Up)
	if s.Status() != Won || s.Remaining() != 0 {
		t.Fatalf("Status = %v Remaining = %d, want Won and 0", s.Status(), s.Remaining())
	}
}

func TestTeleportMovesToItsPartner(t *testing.T) {
	b := board(t,
		"Sa#a.",
		"## ##",
	)
	s := NewState(b)
	if s.Remaining() != 3 {
		t.Fatalf("Remaining = %d, want 3", s.Remaining())
	}
	move(t, s, Right)
	if s.Player() != (Pos{3, 0}) || s.Moves() != 1 {
		t.Fatalf("after entering the teleport: at %v after %d moves, want 3,0 after 1", s.Player(), s.Moves())
	}
	if s.Left(Pos{1, 0}) != 0 || s.Left(Pos{3, 0}) != 0 || s.Remaining() != 1 {
		t.Errorf("both ends must be crossed: left %d %d, remaining %d",
			s.Left(Pos{1, 0}), s.Left(Pos{3, 0}), s.Remaining())
	}
	if s.CanMove(Left) {
		t.Error("a used teleport must be stone")
	}
	move(t, s, Right)
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestTeleportWorksBothWaysAndUndoes(t *testing.T) {
	// Entering the right end brings the player to the left one.
	s := NewState(board(t, ".a#aS"))
	move(t, s, Left)
	if s.Player() != (Pos{1, 0}) {
		t.Fatalf("at %v, want 1,0", s.Player())
	}
	if !s.Undo() || s.Player() != (Pos{4, 0}) || s.Left(Pos{1, 0}) != 1 || s.Left(Pos{3, 0}) != 1 {
		t.Errorf("undo must restore both ends: at %v", s.Player())
	}
}

func TestTeleportCanEndTheLevel(t *testing.T) {
	s := NewState(board(t, "Sa#a"))
	move(t, s, Right)
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestIceSlidesUntilBlocked(t *testing.T) {
	s := NewState(board(t,
		"S~~~#",
		"..~..",
	))
	move(t, s, Right)
	if s.Player() != (Pos{3, 0}) || s.Moves() != 1 || s.Remaining() != 5 {
		t.Fatalf("after the slide: at %v, %d moves, %d left; want 3,0, 1 and 5", s.Player(), s.Moves(), s.Remaining())
	}
	if got := s.Trail(); len(got) != 3 || got[0] != (Pos{1, 0}) || got[2] != (Pos{3, 0}) {
		t.Errorf("Trail = %v", got)
	}
	// Stopped on ice by the wall, the player can turn: down is free.
	move(t, s, Down)
	if s.Player() != (Pos{3, 1}) {
		t.Errorf("at %v, want 3,1", s.Player())
	}
}

func TestIceStopsOnTheFirstPlainCell(t *testing.T) {
	s := NewState(board(t, "S~~..."))
	move(t, s, Right)
	if s.Player() != (Pos{3, 0}) {
		t.Errorf("at %v, want 3,0 (the first cell after the ice)", s.Player())
	}
}

func TestIceSlideStopsAtStoneAndIsUndoneWhole(t *testing.T) {
	s := NewState(board(t,
		"...",
		"S~.",
		"...",
	))
	move(t, s, Up, Right, Right, Down, Down, Left)
	// From 1,2 back up into the ice at 1,1: the start above is stone.
	move(t, s, Up)
	if s.Player() != (Pos{1, 1}) {
		t.Fatalf("at %v, want 1,1", s.Player())
	}
	if !s.Undo() || s.Player() != (Pos{1, 2}) || s.Left(Pos{1, 1}) != 1 {
		t.Errorf("undo: at %v, ice left %d", s.Player(), s.Left(Pos{1, 1}))
	}
}

func TestIceIntoTeleportStops(t *testing.T) {
	s := NewState(board(t, "S~a.#a.."))
	move(t, s, Right)
	if s.Player() != (Pos{5, 0}) {
		t.Errorf("at %v, want 5,0 (out of the teleport, not sliding on)", s.Player())
	}
}

func TestDoorNeedsAKeyAndUsesItUp(t *testing.T) {
	s := NewState(board(t,
		"DSk",
		".#D",
		"...",
	))
	if s.CanMove(Left) {
		t.Fatal("door crossed without a key")
	}
	move(t, s, Right)
	if s.Keys() != 1 {
		t.Fatalf("Keys = %d after the key, want 1", s.Keys())
	}
	move(t, s, Down)
	if s.Keys() != 0 {
		t.Errorf("Keys = %d after the door, want 0", s.Keys())
	}
	move(t, s, Down, Left, Left, Up)
	if s.CanMove(Up) || s.Status() != Stuck {
		t.Errorf("second door crossed with no key left: status %v", s.Status())
	}
	if !s.Undo() || s.Keys() != 0 {
		t.Errorf("Keys = %d after undo, want 0", s.Keys())
	}
}

func TestIceStopsAtALockedDoor(t *testing.T) {
	s := NewState(board(t, "S~~D.k"))
	move(t, s, Right)
	if s.Player() != (Pos{2, 0}) {
		t.Errorf("at %v, want 2,0 (stopped by the door)", s.Player())
	}
}

func TestButtonFlipsEveryGate(t *testing.T) {
	s := NewState(board(t,
		"GSog",
		".##.",
		"....",
	))
	if s.CanMove(Left) || !s.Open(Pos{3, 0}) {
		t.Fatal("at the start the closed gate must be shut and the open one open")
	}
	move(t, s, Right)
	if !s.Open(Pos{0, 0}) || s.Open(Pos{3, 0}) || s.CanMove(Right) {
		t.Fatal("the button must open the closed gate and close the open one")
	}
	if !s.Undo() || s.Open(Pos{0, 0}) || !s.Open(Pos{3, 0}) {
		t.Error("undo must flip the gates back")
	}
}

func TestGatesWin(t *testing.T) {
	// Through the open gate, onto the button, through the gate it opened.
	s := NewState(board(t,
		"SgoG",
		"....",
	))
	move(t, s, Right, Right, Right, Down, Left, Left, Left)
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestJumpGoesOverACellAndUsesUpAJump(t *testing.T) {
	s := NewState(board(t,
		"Sj#..",
		"#####",
	))
	jump := Action{Jump, Right}
	if s.CanAct(jump) {
		t.Fatal("jumped without a jump")
	}
	move(t, s, Right)
	if s.Powers(Jump) != 1 {
		t.Fatalf("Powers(Jump) = %d, want 1", s.Powers(Jump))
	}
	if !s.Act(jump) || s.Player() != (Pos{3, 0}) || s.Powers(Jump) != 0 || s.Moves() != 2 {
		t.Fatalf("after the jump: at %v with %d jumps, %d moves", s.Player(), s.Powers(Jump), s.Moves())
	}
	if !s.Undo() || s.Player() != (Pos{1, 0}) || s.Powers(Jump) != 1 {
		t.Errorf("undo: at %v with %d jumps", s.Player(), s.Powers(Jump))
	}
}

func TestJumpRules(t *testing.T) {
	s := NewState(board(t,
		"j.S. .",
		"#.#.#.",
		"..<...",
	))
	move(t, s, Left, Left) // pick the jump up at 0,0
	cases := map[Dir]string{Up: "off the board", Right: "onto stone (the start)"}
	for d, why := range cases {
		if s.CanAct(Action{Jump, d}) {
			t.Errorf("jump %v allowed: %s", d, why)
		}
	}
	if !s.CanAct(Action{Jump, Down}) {
		t.Error("jump over a wall onto a free cell refused")
	}
}

func TestNoJumpOverTheVoid(t *testing.T) {
	s := NewState(board(t, "Sj ."))
	move(t, s, Right)
	if s.CanAct(Action{Jump, Right}) || s.Status() != Stuck {
		t.Errorf("jumped over the void (status %v)", s.Status())
	}
}

func TestJumpOnlyWayOutIsNotStuck(t *testing.T) {
	s := NewState(board(t, "Sj#."))
	move(t, s, Right)
	if s.Status() != Playing {
		t.Fatalf("Status = %v, want Playing: the jump is a way out", s.Status())
	}
	if got := s.Actions(); len(got) != 1 || got[0] != (Action{Jump, Right}) {
		t.Errorf("Actions = %v", got)
	}
	s.Act(Action{Jump, Right})
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestBreakStepsOntoAStone(t *testing.T) {
	s := NewState(board(t, "xS."))
	brk := Action{Break, Right}
	move(t, s, Left) // pick the break up; the start is stone now
	if s.Status() != Playing {
		t.Fatalf("Status = %v, want Playing: the break is a way out", s.Status())
	}
	if got := s.Actions(); len(got) != 1 || got[0] != brk {
		t.Fatalf("Actions = %v, want only %v", got, brk)
	}
	if !s.Act(brk) || s.Player() != (Pos{1, 0}) || s.Powers(Break) != 0 || s.Moves() != 2 ||
		s.Remaining() != 1 || !s.Stone(Pos{1, 0}) {
		t.Fatalf("after the break: at %v with %d breaks, %d moves, %d remaining",
			s.Player(), s.Powers(Break), s.Moves(), s.Remaining())
	}
	if got := s.Trail(); len(got) != 1 || got[0] != (Pos{1, 0}) {
		t.Errorf("Trail = %v", got)
	}
	move(t, s, Right)
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestBreakRules(t *testing.T) {
	s := NewState(board(t,
		"#Sx.",
		"..#.",
	))
	if s.CanAct(Action{Break, Left}) {
		t.Error("broke without a break")
	}
	move(t, s, Right) // pick the break up
	cases := map[Dir]string{Up: "off the board", Down: "a wall", Right: "a free cell"}
	for d, why := range cases {
		if s.CanAct(Action{Break, d}) {
			t.Errorf("break %v allowed: %s", d, why)
		}
	}
	if !s.CanAct(Action{Break, Left}) {
		t.Error("break onto the stone start refused")
	}
}

func TestABrokenStoneHasNoEffect(t *testing.T) {
	s := NewState(board(t,
		" . ",
		"S>x",
		"#..",
	))
	move(t, s, Right, Right, Down, Left)
	if !s.Act(Action{Break, Up}) {
		t.Fatal("break onto the stone arrow refused")
	}
	if !s.CanMove(Up) || s.CanMove(Right) {
		t.Fatal("a broken arrow must be left any way, onto free cells only")
	}
	move(t, s, Up)
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}

func TestABrokenItemGivesNothingAgain(t *testing.T) {
	s := NewState(board(t,
		"Sxx",
		"  .",
	))
	move(t, s, Right, Right)
	if !s.Act(Action{Break, Left}) || s.Powers(Break) != 1 {
		t.Fatalf("after breaking onto a used item: %d breaks, want 1", s.Powers(Break))
	}
	if !s.Act(Action{Break, Right}) {
		t.Fatal("second break refused")
	}
	move(t, s, Down)
	if s.Status() != Won {
		t.Errorf("Status = %v, want Won", s.Status())
	}
}
