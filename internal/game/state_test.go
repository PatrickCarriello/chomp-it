package game

import "testing"

// board builds a Board from rows: '#' wall, '.' floor, 'S' start, ' ' void.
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
