// Package ui draws the game in the terminal and turns key presses into game
// actions.
//
// For now it has only the play screen; the menu, the level map and the
// options come next. Texts are still hard-coded in Portuguese until the i18n
// package exists.
package ui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
)

// Each board cell is drawn two columns wide so it looks roughly square.
const cellWidth = 2

var (
	styleBase   = tcell.StyleDefault
	styleWall   = styleBase.Foreground(tcell.ColorBlue)
	styleFloor  = styleBase.Foreground(tcell.ColorSilver)
	styleStone  = styleBase.Foreground(tcell.ColorGray)
	stylePlayer = styleBase.Foreground(tcell.ColorYellow).Bold(true)
	styleTitle  = styleBase.Bold(true)
	styleHint   = styleBase.Foreground(tcell.ColorGray)
	styleWin    = styleBase.Foreground(tcell.ColorGreen).Bold(true)
	styleLose   = styleBase.Foreground(tcell.ColorRed).Bold(true)
)

const (
	glyphWall   = "██"
	glyphFloor  = "· "
	glyphStone  = "▓▓"
	glyphPlayer = "● "
)

// Play is the play screen: one level at a time, in order.
type Play struct {
	levels []*level.Level
	index  int
	state  *game.State
}

// NewPlay starts on the first of levels.
func NewPlay(levels []*level.Level) *Play {
	p := &Play{levels: levels}
	p.load(0)
	return p
}

func (p *Play) load(i int) {
	p.index = i
	p.state = game.NewState(p.levels[i].Board)
}

// Run takes over the terminal until the player quits.
func Run(levels []*level.Level) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	return NewPlay(levels).Loop(screen)
}

// Loop draws the screen and handles events until the player quits.
func (p *Play) Loop(screen tcell.Screen) error {
	for {
		p.Draw(screen)
		screen.Show()
		switch ev := screen.PollEvent().(type) {
		case *tcell.EventResize:
			screen.Sync()
		case *tcell.EventKey:
			if p.HandleKey(ev) {
				return nil
			}
		case nil:
			return nil // screen finalized
		}
	}
}

// HandleKey applies one key press. It returns true when the player quits.
func (p *Play) HandleKey(ev *tcell.EventKey) (quit bool) {
	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		return true
	case tcell.KeyUp:
		p.state.Move(game.Up)
	case tcell.KeyDown:
		p.state.Move(game.Down)
	case tcell.KeyLeft:
		p.state.Move(game.Left)
	case tcell.KeyRight:
		p.state.Move(game.Right)
	case tcell.KeyBackspace:
		p.state.Undo()
	case tcell.KeyEnter:
		p.next()
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'w', 'W':
			p.state.Move(game.Up)
		case 's', 'S':
			p.state.Move(game.Down)
		case 'a', 'A':
			p.state.Move(game.Left)
		case 'd', 'D':
			p.state.Move(game.Right)
		case 'u', 'U':
			p.state.Undo()
		case 'r', 'R':
			p.load(p.index)
		case 'q', 'Q':
			return true
		}
	}
	return false
}

// next goes to the following level once the current one is won.
func (p *Play) next() {
	if p.state.Status() == game.Won && p.index+1 < len(p.levels) {
		p.load(p.index + 1)
	}
}

// Draw renders the whole screen.
func (p *Play) Draw(screen tcell.Screen) {
	screen.Clear()
	sw, sh := screen.Size()
	b := p.state.Board()
	bw, bh := b.Width()*cellWidth, b.Height()

	header := p.header()
	footer, footerStyle := p.footer()
	needW := max(bw, len([]rune(header)), len([]rune(footer)))
	needH := bh + 4 // header, blank, board, blank, footer
	if sw < needW || sh < needH {
		msg := fmt.Sprintf("Aumente o terminal: %dx%d (atual %dx%d)", needW, needH, sw, sh)
		put(screen, 0, 0, msg, styleLose)
		return
	}

	top := (sh - needH) / 2
	centered := func(y int, s string, st tcell.Style) {
		put(screen, (sw-len([]rune(s)))/2, y, s, st)
	}
	centered(top, header, styleTitle)

	ox, oy := (sw-bw)/2, top+2
	for y := range b.Height() {
		for x := range b.Width() {
			glyph, st := p.cell(game.Pos{X: x, Y: y})
			put(screen, ox+x*cellWidth, oy+y, glyph, st)
		}
	}

	centered(oy+bh+1, footer, footerStyle)
}

func (p *Play) header() string {
	undo := "disponível"
	if p.state.UndoUsed() {
		undo = "usado"
	}
	return fmt.Sprintf("Fase %s   Casas restantes: %d   Desfazer: %s",
		displayName(p.levels[p.index].ID), p.state.Remaining(), undo)
}

func (p *Play) footer() (string, tcell.Style) {
	switch p.state.Status() {
	case game.Won:
		if p.index+1 < len(p.levels) {
			return "Fase concluída!  Enter: próxima   R: repetir   Esc: sair", styleWin
		}
		return "Você concluiu todas as fases!  R: repetir   Esc: sair", styleWin
	case game.Stuck:
		if p.state.CanUndo() {
			return "Sem saída!  U: desfazer   R: reiniciar   Esc: sair", styleLose
		}
		return "Sem saída!  R: reiniciar   Esc: sair", styleLose
	}
	return "Setas/WASD: mover   U: desfazer   R: reiniciar   Esc: sair", styleHint
}

func (p *Play) cell(pos game.Pos) (string, tcell.Style) {
	if pos == p.state.Player() {
		return glyphPlayer, stylePlayer
	}
	switch p.state.Board().At(pos) {
	case game.Wall:
		return glyphWall, styleWall
	case game.Floor:
		if p.state.Visited(pos) {
			return glyphStone, styleStone
		}
		return glyphFloor, styleFloor
	}
	return strings.Repeat(" ", cellWidth), styleBase
}

// displayName turns an id like "w01-l03" into "1-3"; other ids are shown as is.
func displayName(id string) string {
	var w, l int
	if n, err := fmt.Sscanf(id, "w%d-l%d", &w, &l); err == nil && n == 2 {
		return fmt.Sprintf("%d-%d", w, l)
	}
	return id
}

func put(screen tcell.Screen, x, y int, s string, st tcell.Style) {
	screen.PutStrStyled(x, y, s, st)
}
