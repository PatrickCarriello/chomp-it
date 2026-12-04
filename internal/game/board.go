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
	// TeleportA to TeleportD are teleport pairs: each appears on exactly two
	// cells. Entering one moves the player to the other; both are crossed
	// by that single move.
	TeleportA
	TeleportB
	TeleportC
	TeleportD
	// Ice is crossed once; a player entering it keeps sliding the same way
	// while the next cell can be entered (see State.Move).
	Ice
	// Key is crossed once; crossing it gives the player a key.
	Key
	// Door is crossed once, and only by a player holding a key, which
	// crossing it uses up.
	Door
	// Button is crossed once; crossing it flips every gate, opening the
	// closed ones and closing the open ones.
	Button
	// GateClosed and GateOpen are gates, closed or open at the start. A
	// gate is crossed once, and only while open.
	GateClosed
	GateOpen
	// JumpItem is crossed once; crossing it gives the player one jump.
	JumpItem
	// BreakItem is crossed once; crossing it gives the player one break.
	BreakItem
)

// Teleports is the number of teleport pairs a board can have.
const Teleports = 4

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

// Teleport returns the pair index (0 to Teleports-1) of a teleport tile.
func (t Tile) Teleport() (int, bool) {
	if t >= TeleportA && t <= TeleportD {
		return int(t - TeleportA), true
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
	// partner maps each teleport cell to the other cell of its pair.
	partner map[Pos]Pos
}

// NewBoard builds a board from rows of tiles. All rows must have the same
// length, the size must not exceed MaxWidth x MaxHeight, start must be a
// Floor cell and each teleport kind used must appear on exactly two cells.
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
	return b, b.pairTeleports()
}

func (b *Board) pairTeleports() error {
	var ends [Teleports][]Pos
	for i, t := range b.tiles {
		if k, ok := t.Teleport(); ok {
			ends[k] = append(ends[k], Pos{i % b.w, i / b.w})
		}
	}
	b.partner = map[Pos]Pos{}
	for k, ps := range ends {
		switch len(ps) {
		case 0:
		case 2:
			b.partner[ps[0]], b.partner[ps[1]] = ps[1], ps[0]
		default:
			return fmt.Errorf("teleport %c is on %d cells, want 2", 'a'+k, len(ps))
		}
	}
	return nil
}

// Partner returns the other end of the teleport at p.
func (b *Board) Partner(p Pos) (Pos, bool) {
	q, ok := b.partner[p]
	return q, ok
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

// Count returns how many cells of b hold tile t.
func (b *Board) Count(t Tile) int {
	n := 0
	for _, u := range b.tiles {
		if u == t {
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
