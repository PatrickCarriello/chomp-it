package ui

import (
	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/game"
)

// legendEntry is one row of the help: how a kind of cell looks and what it
// does. It is shown once the player has reached a level with one of tiles
// (always, if tiles is empty).
type legendEntry struct {
	glyphs []string
	styles []tcell.Style
	key    string
	tiles  []game.Tile
}

// legend is built when shown, with the styles of the current theme.
func legend() []legendEntry {
	return []legendEntry{
		{[]string{glyphPlayer}, []tcell.Style{stylePlayer}, "legend.player", nil},
		{[]string{glyphFloor}, []tcell.Style{styleFloor}, "legend.floor", nil},
		{[]string{glyphStone}, []tcell.Style{styleStone}, "legend.stone", nil},
		{[]string{glyphWall}, []tcell.Style{styleWall}, "legend.wall", nil},
		{[]string{glyphDouble, glyphCracked}, []tcell.Style{styleDouble, styleDouble}, "legend.double",
			[]game.Tile{game.Double}},
		{[]string{glyphArrow[game.Right], glyphArrow[game.Up]}, []tcell.Style{styleArrow, styleArrow}, "legend.arrow",
			[]game.Tile{game.ArrowUp, game.ArrowDown, game.ArrowLeft, game.ArrowRight}},
		{[]string{"A ", "A "}, []tcell.Style{styleTeleport[0], styleTeleport[0]}, "legend.teleport",
			[]game.Tile{game.TeleportA, game.TeleportB, game.TeleportC, game.TeleportD}},
		{[]string{glyphIce}, []tcell.Style{styleIce}, "legend.ice", []game.Tile{game.Ice}},
		{[]string{glyphKey}, []tcell.Style{styleKey}, "legend.key", []game.Tile{game.Key}},
		{[]string{glyphDoor}, []tcell.Style{styleKey}, "legend.door", []game.Tile{game.Door}},
		{[]string{glyphButton}, []tcell.Style{styleGate}, "legend.button", []game.Tile{game.Button}},
		{[]string{glyphShut, glyphOpen}, []tcell.Style{styleGate, styleGate}, "legend.gate",
			[]game.Tile{game.GateClosed, game.GateOpen}},
		{[]string{glyphJump}, []tcell.Style{stylePower}, "legend.jump", []game.Tile{game.JumpItem}},
		{[]string{glyphBreak}, []tcell.Style{stylePower}, "legend.break", []game.Tile{game.BreakItem}},
	}
}

// legendGlyphWidth is the room for the glyphs of a row: two cells and a gap.
const legendGlyphWidth = 2*cellWidth + 2

// help shows the legend of the cells the player has met so far.
type help struct {
	app     *App
	entries []legendEntry
	// more is true while some elements are still to be met.
	more bool
	back func()
}

func newHelp(a *App, back func()) *help {
	v := &help{app: a, back: back}
	for _, e := range legend() {
		if len(e.tiles) == 0 || a.met(e.tiles) {
			v.entries = append(v.entries, e)
		} else {
			v.more = true
		}
	}
	return v
}

// met reports whether a level the player can play holds one of tiles. When
// testing a level file, that level is the only one.
func (a *App) met(tiles []game.Tile) bool {
	for i, lv := range a.levels {
		if a.reload == nil && !a.progress.Unlocked(a.ids, i) {
			continue
		}
		for _, t := range tiles {
			if lv.Board.Count(t) > 0 {
				return true
			}
		}
	}
	return false
}

// textWidth is the width of the widest description.
func (v *help) textWidth() int {
	w := 0
	for _, e := range v.entries {
		w = max(w, width(v.app.tr.T(e.key)))
	}
	return w
}

func (v *help) minSize() (int, int) {
	tr := v.app.tr
	w := max(legendGlyphWidth+v.textWidth(), width(tr.T("help.title")), width(tr.T("help.more")),
		width(tr.T("help.hint")))
	return w + 2, len(v.entries) + 6
}

func (v *help) draw(c *canvas) {
	tr := v.app.tr
	h := len(v.entries) + 4
	y := (c.h - h) / 2
	c.center(y, tr.T("help.title"), styleTitle)
	x := (c.w - (legendGlyphWidth + v.textWidth())) / 2
	for i, e := range v.entries {
		for j, g := range e.glyphs {
			c.text(x+j*cellWidth, y+2+i, g, e.styles[j])
		}
		c.text(x+legendGlyphWidth, y+2+i, tr.T(e.key), styleBase)
	}
	y += 2 + len(v.entries)
	if v.more {
		c.center(y, tr.T("help.more"), styleAccent)
	}
	c.center(y+1, tr.T("help.hint"), styleHint)
}

func (v *help) key(ev *tcell.EventKey) {
	if isBack(ev) || isConfirm(ev) {
		v.back()
	}
}
