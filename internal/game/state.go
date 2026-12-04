package game

// Status is the outcome of the current attempt.
type Status uint8

const (
	// Playing: there are passes left and at least one legal move.
	Playing Status = iota
	// Won: every cell has been crossed as many times as it requires.
	Won
	// Stuck: passes are left but no move is possible. Lost, unless undone.
	Stuck
)

// Power is a special move, granted by items picked up in the level.
type Power uint8

const (
	// Walk is the ordinary move, which needs no power.
	Walk Power = iota
	// Jump goes over the next cell, whatever it is (but not off the
	// board), and lands on the one after it.
	Jump
	// Break steps onto a neighbouring stone, crossing it once more. A
	// broken stone stays stone: it has no effect and is left any way.
	Break
	powerKinds
)

// Action is one move of the player: a walk or the use of a power, in a
// direction.
type Action struct {
	Power Power
	Dir   Dir
}

func (a Action) String() string {
	switch a.Power {
	case Jump:
		return "jump " + a.Dir.String()
	case Break:
		return "break " + a.Dir.String()
	}
	return a.Dir.String()
}

// snapshot is the mutable part of a State, kept to support undo. Copying it
// whole keeps undo correct as new tile kinds add more state.
type snapshot struct {
	player Pos
	// left is the number of crossings still owed by each cell.
	left      []uint8
	remaining int
	moves     int
	status    Status
	// keys is how many keys the player holds.
	keys int
	// powers counts the uses of each power the player holds.
	powers [powerKinds]int
	// flipped is true when the gates are the other way round from the
	// start (an odd number of buttons pressed).
	flipped bool
	// onStone is true while the player stands on a stone it broke.
	onStone bool
	// trail lists the cells crossed by the last move, in order.
	trail []Pos
}

func (s snapshot) clone() snapshot {
	s.left = append([]uint8(nil), s.left...)
	return s
}

// State is one attempt at a level. Restarting a level means creating a new
// State, which also gives the player a fresh undo.
type State struct {
	board    *Board
	cur      snapshot
	prev     *snapshot // state before the last move, if it can still be undone
	undoUsed bool
}

// NewState starts an attempt on b, with the player on the start cell.
func NewState(b *Board) *State {
	s := &State{
		board: b,
		cur: snapshot{
			player:    b.start,
			left:      make([]uint8, len(b.tiles)),
			remaining: b.Passes(),
		},
	}
	for i, t := range b.tiles {
		s.cur.left[i] = uint8(t.Passes())
	}
	s.enter(b.start)
	s.cur.trail = nil
	s.updateStatus()
	return s
}

// Board returns the layout being played.
func (s *State) Board() *Board { return s.board }

// Player returns the player's cell.
func (s *State) Player() Pos { return s.cur.player }

// Left returns how many more times the cell at p must be crossed. A
// crossable cell with nothing left is stone.
func (s *State) Left(p Pos) int {
	if !s.board.In(p) {
		return 0
	}
	return int(s.cur.left[p.Y*s.board.w+p.X])
}

// Visited reports whether the cell at p has been crossed at least once.
func (s *State) Visited(p Pos) bool {
	return s.Left(p) < s.board.At(p).Passes()
}

// Remaining returns how many crossings are still to be made.
func (s *State) Remaining() int { return s.cur.remaining }

// Moves returns how many moves were made in this attempt (undone moves are
// not counted).
func (s *State) Moves() int { return s.cur.moves }

// Status returns the outcome of the attempt so far.
func (s *State) Status() Status { return s.cur.status }

// UndoUsed reports whether the undo was spent in this attempt. It is part of
// the attempt's result and lowers its score.
func (s *State) UndoUsed() bool { return s.undoUsed }

// CanMove reports whether moving in d is legal right now.
func (s *State) CanMove(d Dir) bool { return s.CanAct(Action{Walk, d}) }

// Move walks one cell in d: see Act.
func (s *State) Move(d Dir) bool { return s.Act(Action{Walk, d}) }

// Powers returns how many uses of power p the player holds.
func (s *State) Powers(p Power) int { return s.cur.powers[p] }

// CanAct reports whether a is legal right now.
func (s *State) CanAct(a Action) bool {
	return s.cur.status == Playing && s.allowed(a)
}

// allowed applies the rules for a, whatever the status.
func (s *State) allowed(a Action) bool {
	switch a.Power {
	case Walk:
		return s.legal(a.Dir)
	case Jump:
		over := s.cur.player.Add(a.Dir)
		return s.cur.powers[Jump] > 0 && s.canLeave(a.Dir) && s.board.At(over) != Void &&
			s.canEnter(over.Add(a.Dir), a.Dir)
	case Break:
		return s.cur.powers[Break] > 0 && s.canLeave(a.Dir) && s.Stone(s.cur.player.Add(a.Dir))
	}
	return false
}

// Actions lists the actions legal right now.
func (s *State) Actions() []Action {
	if s.cur.status != Playing {
		return nil
	}
	return s.allowedActions()
}

func (s *State) allowedActions() []Action {
	var out []Action
	for p := range powerKinds {
		if p != Walk && s.cur.powers[p] == 0 {
			continue
		}
		for _, d := range Dirs {
			if a := (Action{p, d}); s.allowed(a) {
				out = append(out, a)
			}
		}
	}
	return out
}

// Act plays a: it moves the player one cell in a.Dir, or two with a jump,
// which uses up one jump and does not cross the cell jumped over. A cell
// turns to stone once crossed as many times as it requires. Entering a
// teleport moves the player on to the other end of the pair, which is
// crossed too. On ice the player keeps sliding in the same direction,
// crossing each cell, until the next cell cannot be entered or the player
// reaches a cell that is not ice; the whole slide is one move. A break uses
// up one break and steps onto a neighbouring stone, which does nothing else.
// It returns false, changing nothing, if a is not legal.
func (s *State) Act(a Action) bool {
	if !s.CanAct(a) {
		return false
	}
	prev := s.cur.clone()
	s.prev = &prev
	s.cur.trail = nil
	s.cur.onStone = false
	d := a.Dir
	switch a.Power {
	case Break:
		// A stone is not entered as a cell: it owes nothing and does
		// nothing.
		s.cur.powers[Break]--
		s.cur.player = s.cur.player.Add(d)
		s.cur.trail = append(s.cur.trail, s.cur.player)
		s.cur.onStone = true
	case Jump:
		s.cur.powers[Jump]--
		s.cur.player = s.cur.player.Add(d)
		fallthrough
	default:
		for {
			s.step(d)
			if s.board.At(s.cur.player) != Ice || !s.legal(d) {
				break
			}
		}
	}
	s.cur.moves++
	s.updateStatus()
	return true
}

// step moves the player into the next cell in d, and through it if it is a
// teleport.
func (s *State) step(d Dir) {
	s.cur.player = s.cur.player.Add(d)
	s.enter(s.cur.player)
	if q, ok := s.board.Partner(s.cur.player); ok {
		s.cur.player = q
		s.enter(q)
	}
}

// Open reports whether the gate at p is open right now; false for any
// other cell.
func (s *State) Open(p Pos) bool {
	switch s.board.At(p) {
	case GateOpen:
		return !s.cur.flipped
	case GateClosed:
		return s.cur.flipped
	}
	return false
}

// Stone reports whether p is a cell that has been crossed as many times as
// it requires.
func (s *State) Stone(p Pos) bool {
	return s.board.At(p).Passes() > 0 && s.Left(p) == 0
}

// Keys returns how many keys the player holds.
func (s *State) Keys() int { return s.cur.keys }

// Trail returns the cells crossed by the last move, in order: more than one
// after a teleport or a slide on ice. It is empty before the first move.
func (s *State) Trail() []Pos { return append([]Pos(nil), s.cur.trail...) }

// CanUndo reports whether the single undo is available: not yet used, there
// is a move to take back and the level is not already won.
func (s *State) CanUndo() bool {
	return !s.undoUsed && s.prev != nil && s.cur.status != Won
}

// Undo takes back the last move. It works once per attempt, and also rescues
// a Stuck attempt.
func (s *State) Undo() bool {
	if !s.CanUndo() {
		return false
	}
	s.cur = *s.prev
	s.prev = nil
	s.undoUsed = true
	return true
}

// Clone returns an independent copy of s, e.g. for a solver to explore.
func (s *State) Clone() *State {
	c := *s
	c.cur = s.cur.clone()
	if s.prev != nil {
		p := s.prev.clone()
		c.prev = &p
	}
	return &c
}

// legal applies the walking rules, whatever the status.
func (s *State) legal(d Dir) bool {
	return s.canLeave(d) && s.canEnter(s.cur.player.Add(d), d)
}

// canLeave reports whether the player may leave its cell going d: an arrow
// is left only in its direction, a broken stone any way.
func (s *State) canLeave(d Dir) bool {
	if s.cur.onStone {
		return true
	}
	a, ok := s.board.At(s.cur.player).Arrow()
	return !ok || a == d
}

// canEnter reports whether the cell to may be entered going d.
func (s *State) canEnter(to Pos, d Dir) bool {
	if a, ok := s.board.At(to).Arrow(); ok && a != d {
		return false // an arrow is entered only in its direction
	}
	switch s.board.At(to) {
	case Door:
		if s.cur.keys == 0 {
			return false
		}
	case GateOpen, GateClosed:
		if !s.Open(to) {
			return false
		}
	}
	return s.Left(to) > 0
}

func (s *State) enter(p Pos) {
	s.cur.trail = append(s.cur.trail, p)
	switch s.board.At(p) {
	case Key:
		s.cur.keys++
	case Door:
		s.cur.keys--
	case Button:
		s.cur.flipped = !s.cur.flipped
	case JumpItem:
		s.cur.powers[Jump]++
	case BreakItem:
		s.cur.powers[Break]++
	}
	s.cur.left[p.Y*s.board.w+p.X]--
	s.cur.remaining--
}

func (s *State) updateStatus() {
	switch {
	case s.cur.remaining == 0:
		s.cur.status = Won
	case !s.hasMove():
		s.cur.status = Stuck
	default:
		s.cur.status = Playing
	}
}

func (s *State) hasMove() bool {
	for _, d := range Dirs {
		if s.legal(d) {
			return true
		}
	}
	return len(s.allowedActions()) > 0
}
