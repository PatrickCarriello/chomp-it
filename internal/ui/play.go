package ui

import (
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/save"
	"github.com/PatrickCarriello/chomp-it/internal/score"
)

// Each board cell is drawn two columns wide so it looks roughly square.
const cellWidth = 2

var (
	styleWall   = styleBase.Foreground(tcell.ColorBlue)
	styleFloor  = styleBase.Foreground(tcell.ColorSilver)
	styleStone  = styleBase.Foreground(tcell.ColorGray)
	stylePlayer = styleBase.Foreground(tcell.ColorYellow).Bold(true)
	styleArrow  = styleBase.Foreground(tcell.ColorTeal).Bold(true)
	styleDouble = styleBase.Foreground(tcell.ColorFuchsia)
	styleIce    = styleBase.Foreground(tcell.ColorWhite).Bold(true)
	// Keys and doors share a colour, so they read as going together.
	styleKey = styleBase.Foreground(tcell.ColorOlive).Bold(true)
	// So do buttons and gates.
	styleGate  = styleBase.Foreground(tcell.ColorOrange).Bold(true)
	stylePower = styleBase.Foreground(tcell.ColorLime).Bold(true)
)

// Each teleport pair is drawn as its own letter in its own colour, so pairs
// can be told apart without relying on colour alone.
var styleTeleport = [game.Teleports]tcell.Style{
	styleBase.Foreground(tcell.ColorGreen).Bold(true),
	styleBase.Foreground(tcell.ColorAqua).Bold(true),
	styleBase.Foreground(tcell.ColorRed).Bold(true),
	styleBase.Foreground(tcell.ColorPurple).Bold(true),
}

const (
	glyphWall   = "██"
	glyphFloor  = "· "
	glyphStone  = "▓▓"
	glyphPlayer = "● "
	// A double cell is a diamond until first crossed, then cracked.
	glyphDouble  = "◇ "
	glyphCracked = "░░"
	glyphIce     = "≈ "
	glyphKey     = "¤ "
	glyphDoor    = "▐▌"
	glyphButton  = "⊙ "
	glyphShut    = "╪╪"
	glyphOpen    = "╎ "
	glyphJump    = "↷ "
	glyphBreak   = "╳ "
)

var glyphArrow = map[game.Dir]string{game.Up: "↑ ", game.Down: "↓ ", game.Left: "← ", game.Right: "→ "}

// Rows used around the board: header, hint, blank, board, blank, 4 rows of
// footer.
const playExtraRows = 8

// playView is one attempt at a level, with its clock, the pause menu and the
// result panel once won.
type playView struct {
	app   *App
	index int
	lv    *level.Level
	state *game.State
	clock stopwatch

	// aim is the power the player is about to use, waiting for a
	// direction; Walk when not aiming.
	aim game.Power

	paused bool
	pause  menu

	// result is set once the attempt is won and recorded.
	result *save.WinResult
	points int
	// closed is set once this attempt's time has been counted.
	closed bool
	// reloadErr is shown when re-reading a level file failed (--play).
	reloadErr string
}

func newPlayView(a *App, index int) *playView {
	v := &playView{app: a}
	t := func(key string) func() string { return func() string { return a.tr.T(key) } }
	v.pause.items = []menuItem{
		{label: t("pause.continue"), run: func() { v.setPaused(false) }},
		{label: t("pause.restart"), run: v.restart},
		// The clock stays stopped while reading the help.
		{label: t("pause.help"), run: func() { a.show(newHelp(a, func() { a.show(v) })) }},
		{label: t("pause.map"), run: func() { v.leave(); a.show(newLevelMap(a)) }},
		{label: t("pause.main_menu"), run: func() { v.leave(); a.show(newMainMenu(a)) }},
	}
	if a.reload != nil { // testing one level: no map, no menu
		v.pause.items = append(v.pause.items[:3], menuItem{label: t("menu.quit"), run: a.Quit})
	}
	v.load(index)
	return v
}

func (v *playView) load(index int) {
	v.reloadErr = ""
	if v.app.reload != nil {
		if lv, err := v.app.reload(); err != nil {
			v.reloadErr = err.Error() // keep playing the last good version
		} else {
			v.app.levels[index] = lv
		}
	}
	v.index = index
	v.lv = v.app.levels[index]
	v.state = game.NewState(v.lv.Board)
	v.clock = stopwatch{now: v.app.now}
	v.paused, v.result, v.points, v.closed = false, nil, 0, false
	v.pause.cursor = 0
	if v.state.Status() == game.Won { // a level with a single cell
		v.win()
	}
	v.syncClock()
}

// syncClock runs the clock only while the attempt is live: not paused, not
// stuck, not won.
func (v *playView) syncClock() {
	if !v.paused && v.state.Status() == game.Playing {
		v.clock.start()
	} else {
		v.clock.stop()
	}
}

func (v *playView) setPaused(p bool) {
	v.paused = p
	v.pause.cursor = 0
	v.syncClock()
}

// leave closes the attempt without a win: its time counts towards the
// level's first-clear time.
func (v *playView) leave() {
	if v.closed {
		return
	}
	v.closed = true
	v.clock.stop()
	v.app.progress.AddPlayTime(v.lv.ID, v.clock.elapsed())
	v.app.save()
}

func (v *playView) restart() {
	v.leave()
	v.load(v.index)
}

func (v *playView) win() {
	v.closed = true
	v.clock.stop()
	elapsed := v.clock.elapsed()
	v.points = score.Compute(v.lv.Board.Cells(), v.state.UndoUsed(), elapsed,
		time.Duration(v.lv.TargetTime)*time.Second)
	res := v.app.progress.RecordWin(v.lv.ID, elapsed, v.points, v.state.UndoUsed())
	v.result = &res
	v.app.save()
}

func (v *playView) key(ev *tcell.EventKey) {
	switch {
	case v.paused:
		if isBack(ev) {
			v.setPaused(false)
		} else {
			v.pause.key(ev)
		}
	case v.result != nil:
		v.keyResult(ev)
	default:
		v.keyPlaying(ev)
	}
}

func (v *playView) keyPlaying(ev *tcell.EventKey) {
	if d, ok := direction(ev); ok {
		// While aiming a power, a direction uses it; an impossible one
		// keeps the aim, so the player can pick another.
		if !v.state.Act(game.Action{Power: v.aim, Dir: d}) {
			return
		}
		v.aim = game.Walk
		if v.state.Status() == game.Won {
			v.win()
			return
		}
		v.syncClock()
		return
	}
	aiming := v.aim != game.Walk
	prev := v.aim
	v.aim = game.Walk
	switch {
	case v.app.isAction(ev):
		// Each press aims the next power held, then cancels.
		if v.state.Status() == game.Playing {
			v.aim = v.nextPower(prev)
		}
	case aiming && isBack(ev):
		// cancelled
	case isBack(ev):
		v.setPaused(true)
	case ev.Key() == tcell.KeyBackspace || runeIs(ev, 'u'):
		v.state.Undo()
		v.syncClock()
	case runeIs(ev, 'r'):
		v.restart()
	}
}

// nextPower returns the first power held after p, or Walk if there is none.
func (v *playView) nextPower(p game.Power) game.Power {
	for q := p + 1; q < game.Break+1; q++ {
		if v.state.Powers(q) > 0 {
			return q
		}
	}
	return game.Walk
}

// aimText says which power is aimed, and how to switch to another one held.
func (v *playView) aimText() string {
	tr := v.app.tr
	key := map[game.Power]string{game.Jump: "play.aim.jump", game.Break: "play.aim.break"}[v.aim]
	if v.nextPower(game.Walk) != v.aim || v.nextPower(v.aim) != game.Walk {
		return tr.T(key, tr.T("play.aim.switch", v.app.actionKeyName()))
	}
	return tr.T(key, "")
}

func (v *playView) keyResult(ev *tcell.EventKey) {
	a := v.app
	switch {
	case ev.Key() == tcell.KeyEnter && v.index+1 < len(a.levels):
		a.play(v.index + 1)
	case runeIs(ev, 'r'):
		v.load(v.index)
	case isBack(ev):
		a.show(newLevelMap(a))
	}
}

func (v *playView) minSize() (int, int) {
	tr := v.app.tr
	w := max(v.lv.Board.Width()*cellWidth, width(v.header()), width(tr.T("play.hint")),
		width(tr.T("play.hint_power", v.app.actionKeyName())), width(tr.T("play.aim.jump", tr.T("play.aim.switch", v.app.actionKeyName()))),
		width(tr.T("play.aim.break", tr.T("play.aim.switch", v.app.actionKeyName()))),
		width(tr.T("result.hint")), v.pause.widest())
	if v.lv.Hint != "" {
		w = max(w, width(tr.T(v.lv.Hint)))
	}
	return w + 2, max(v.lv.Board.Height(), len(v.pause.items)+2) + playExtraRows
}

func (v *playView) header() string {
	tr := v.app.tr
	undo := tr.T("play.undo.available")
	if v.state.UndoUsed() {
		undo = tr.T("play.undo.used")
	}
	return strings.Join([]string{
		tr.T("play.level", v.lv.Name()),
		tr.T("play.remaining", v.state.Remaining()),
		tr.T("play.time", score.Format(v.clock.elapsed())),
		undo,
	}, "   ")
}

func (v *playView) draw(c *canvas) {
	b := v.lv.Board
	bw, bh := b.Width()*cellWidth, b.Height()
	top := (c.h - (bh + playExtraRows)) / 2

	c.center(top, v.header(), styleTitle)
	if v.reloadErr != "" {
		c.center(c.h-1, v.reloadErr, styleBad)
	}
	if v.lv.Hint != "" {
		c.center(top+1, v.app.tr.T(v.lv.Hint), styleAccent)
	}
	if inv := v.inventory(); inv != "" && !v.paused {
		c.center(top+2, inv, styleAccent)
	}
	ox, oy := (c.w-bw)/2, top+3
	if v.paused {
		// The board is hidden while paused: the clock is stopped, so the
		// pause must not be a free moment to plan.
		y := oy + max(0, (bh-len(v.pause.items)-2)/2)
		c.center(y, v.app.tr.T("pause.title"), styleTitle)
		v.pause.draw(c, y+2)
		return
	}
	for y := range bh {
		for x := range b.Width() {
			glyph, st := v.cell(game.Pos{X: x, Y: y})
			c.text(ox+x*cellWidth, oy+y, glyph, st)
		}
	}

	y := oy + bh + 1
	switch {
	case v.result != nil:
		v.drawResult(c, y)
	case v.state.Status() == game.Stuck:
		c.center(y, v.app.tr.T("play.stuck"), styleBad)
		hint := "play.stuck.hint"
		if v.state.CanUndo() {
			hint = "play.stuck.hint_undo"
		}
		c.center(y+1, v.app.tr.T(hint), styleHint)
	case v.aim != game.Walk:
		c.center(y, v.aimText(), stylePower)
	case v.hasPowers():
		c.center(y, v.app.tr.T("play.hint_power", v.app.actionKeyName()), styleHint)
	default:
		c.center(y, v.app.tr.T("play.hint"), styleHint)
	}
}

// hasPowers reports whether the level has power items.
func (v *playView) hasPowers() bool {
	return v.lv.Board.Count(game.JumpItem)+v.lv.Board.Count(game.BreakItem) > 0
}

// inventory describes what the player holds, for levels with keys or
// powers; "" otherwise.
func (v *playView) inventory() string {
	b, tr := v.lv.Board, v.app.tr
	var parts []string
	if b.Count(game.Key) > 0 {
		parts = append(parts, tr.T("play.keys", v.state.Keys()))
	}
	if b.Count(game.JumpItem) > 0 {
		parts = append(parts, tr.T("play.jumps", v.state.Powers(game.Jump)))
	}
	if b.Count(game.BreakItem) > 0 {
		parts = append(parts, tr.T("play.breaks", v.state.Powers(game.Break)))
	}
	return strings.Join(parts, "   ")
}

func (v *playView) drawResult(c *canvas, y int) {
	tr, res := v.app.tr, v.result
	last := v.index+1 >= len(v.app.levels) && v.app.reload == nil
	title := tr.T("result.title")
	if last {
		title = tr.T("result.all_done")
	}
	c.center(y, title, styleGood)

	pts := tr.T("result.score", v.points)
	if !v.state.UndoUsed() {
		pts += " (" + tr.T("result.no_undo") + ")"
	}
	if res.NewBestScore {
		pts += " — " + tr.T("result.record")
	}
	c.center(y+1, pts, styleAccent)

	times := []string{tr.T("result.time", score.Format(v.clock.elapsed()))}
	if !res.FirstClear {
		times = append(times, tr.T("result.best", score.Format(res.Record.Best())))
	}
	times = append(times, tr.T("result.first", score.Format(res.Record.FirstClear())))
	c.center(y+2, strings.Join(times, "   "), styleBase)

	hint := "result.hint"
	switch {
	case v.app.reload != nil:
		hint = "result.hint_single"
	case last:
		hint = "result.hint_last"
	}
	c.center(y+3, tr.T(hint), styleHint)
}

func (v *playView) cell(pos game.Pos) (string, tcell.Style) {
	if pos == v.state.Player() {
		return glyphPlayer, stylePlayer
	}
	tile := v.lv.Board.At(pos)
	switch {
	case tile == game.Wall:
		return glyphWall, styleWall
	case tile.Passes() == 0:
		return strings.Repeat(" ", cellWidth), styleBase
	case v.state.Left(pos) == 0:
		return glyphStone, styleStone
	case tile == game.Double && v.state.Visited(pos):
		return glyphCracked, styleDouble
	case tile == game.Double:
		return glyphDouble, styleDouble
	case tile == game.Ice:
		return glyphIce, styleIce
	case tile == game.Key:
		return glyphKey, styleKey
	case tile == game.Door:
		return glyphDoor, styleKey
	case tile == game.JumpItem:
		return glyphJump, stylePower
	case tile == game.BreakItem:
		return glyphBreak, stylePower
	case tile == game.Button:
		return glyphButton, styleGate
	case tile == game.GateOpen || tile == game.GateClosed:
		if v.state.Open(pos) {
			return glyphOpen, styleGate
		}
		return glyphShut, styleGate
	}
	if d, ok := tile.Arrow(); ok {
		return glyphArrow[d], styleArrow
	}
	if k, ok := tile.Teleport(); ok {
		return string(rune('A'+k)) + " ", styleTeleport[k]
	}
	return glyphFloor, styleFloor
}

// stopwatch measures the time an attempt is actually played.
type stopwatch struct {
	now     func() time.Time
	acc     time.Duration
	since   time.Time
	running bool
}

func (s *stopwatch) start() {
	if !s.running {
		s.since, s.running = s.now(), true
	}
}

func (s *stopwatch) stop() {
	if s.running {
		s.acc += s.now().Sub(s.since)
		s.running = false
	}
}

func (s *stopwatch) elapsed() time.Duration {
	if s.running {
		return s.acc + s.now().Sub(s.since)
	}
	return s.acc
}
