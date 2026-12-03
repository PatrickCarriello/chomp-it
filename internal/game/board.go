// Package game holds the pure rules of Chomp It!: the board, the player's
// moves, the win/lose conditions and the single undo. It does no I/O.
package game

import "fmt"

// Max board size, in cells. A cell is drawn two terminal columns wide, so a
// full board fits a ~80x26 terminal with its frame and status bar.
const (
	MaxWidth  = 32
	MaxHeight = 20
)

// Tile is the fixed kind of a board cell.
type Tile uint8

const (
	// Void is outside the playable area: drawn as blank, cannot be entered.
	Void Tile = iota
	// Wall is drawn but cannot be entered.
	Wall
	// Floor is a cell that must be crossed exactly once.
	Floor
	// Double is a cell that must be crossed exactly twice.
	Double
	// ArrowUp, ArrowDown, ArrowLeft and ArrowRight are crossed once, and
	// only in their direction: entering and leaving both follow the arrow.
	ArrowUp
	ArrowDown
	ArrowLeft
	ArrowRight
)

// Passes is how many times the tile must be crossed: 0 for Void and Wall.
func (t Tile) Passes() int {
	switch t {
	case Void, Wall:
		return 0
	case Double:
		return 2
	}
	return 1
}

// Arrow returns the direction of an arrow tile.
func (t Tile) Arrow() (Dir, bool) {
	switch t {
	case ArrowUp:
		return Up, true
	case ArrowDown:
		return Down, true
	case ArrowLeft:
		return Left, true
	case ArrowRight:
		return Right, true
	}
	return 0, false
}

// Pos is a cell coordinate; X grows to the right, Y grows downwards.
type Pos struct{ X, Y int }

// Add returns p moved one cell in direction d.
func (p Pos) Add(d Dir) Pos {
	dx, dy := d.Delta()
	return Pos{p.X + dx, p.Y + dy}
}

// Dir is a movement direction.
type Dir uint8

const (
	Up Dir = iota
	Down
	Left
	Right
)

// Dirs lists every direction, in a stable order.
var Dirs = [...]Dir{Up, Down, Left, Right}

// Delta returns the (dx, dy) step of d.
func (d Dir) Delta() (int, int) {
	switch d {
	case Up:
		return 0, -1
	case Down:
		return 0, 1
	case Left:
		return -1, 0
	default:
		return 1, 0
	}
}

func (d Dir) String() string {
	return [...]string{"up", "down", "left", "right"}[d]
}

// Board is the immutable layout of a level.
type Board struct {
	w, h  int
	tiles []Tile
	start Pos
}

// NewBoard builds a board from rows of tiles. All rows must have the same
// length, the size must not exceed MaxWidth x MaxHeight and start must be a
// Floor cell.
func NewBoard(rows [][]Tile, start Pos) (*Board, error) {
	h := len(rows)
	if h == 0 {
		return nil, fmt.Errorf("board is empty")
	}
	w := len(rows[0])
	if w == 0 {
		return nil, fmt.Errorf("board is empty")
	}
	if w > MaxWidth || h > MaxHeight {
		return nil, fmt.Errorf("board is %dx%d, max is %dx%d", w, h, MaxWidth, MaxHeight)
	}
	b := &Board{w: w, h: h, tiles: make([]Tile, 0, w*h), start: start}
	for y, row := range rows {
		if len(row) != w {
			return nil, fmt.Errorf("row %d has %d cells, want %d", y, len(row), w)
		}
		b.tiles = append(b.tiles, row...)
	}
	if b.At(start) != Floor {
		return nil, fmt.Errorf("start %v is not a plain floor cell", start)
	}
	return b, nil
}

// Width returns the board width in cells.
func (b *Board) Width() int { return b.w }

// Height returns the board height in cells.
func (b *Board) Height() int { return b.h }

// Start returns the player's starting cell.
func (b *Board) Start() Pos { return b.start }

// In reports whether p is inside the board.
func (b *Board) In(p Pos) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < b.w && p.Y < b.h
}

// At returns the tile at p; cells outside the board are Void.
func (b *Board) At(p Pos) Tile {
	if !b.In(p) {
		return Void
	}
	return b.tiles[p.Y*b.w+p.X]
}

// Cells returns how many cells must be crossed to win.
func (b *Board) Cells() int {
	n := 0
	for _, t := range b.tiles {
		if t.Passes() > 0 {
			n++
		}
	}
	return n
}

// Passes returns how many cell crossings a win takes, counting double cells
// twice. Every winning path is exactly this long, start included.
func (b *Board) Passes() int {
	n := 0
	for _, t := range b.tiles {
		n += t.Passes()
	}
	return n
}
