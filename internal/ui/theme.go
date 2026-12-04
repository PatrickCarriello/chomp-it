package ui

import (
	"os"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/save"
)

// The styles of the current theme, set by setTheme. Every element can also be
// told apart by its glyph, so the game is playable without colours.
var (
	styleBase     = tcell.StyleDefault
	styleTitle    tcell.Style
	styleHint     tcell.Style
	styleSelected tcell.Style
	styleDisabled tcell.Style
	styleGood     tcell.Style
	styleBad      tcell.Style
	styleAccent   tcell.Style

	styleWall   tcell.Style
	styleFloor  tcell.Style
	styleStone  tcell.Style
	stylePlayer tcell.Style
	styleArrow  tcell.Style
	styleDouble tcell.Style
	styleIce    tcell.Style
	// Keys and doors share a colour, so they read as going together.
	styleKey tcell.Style
	// So do buttons and gates.
	styleGate  tcell.Style
	stylePower tcell.Style
	// Each teleport pair is drawn as its own letter in its own colour.
	styleTeleport [game.Teleports]tcell.Style
)

// palette is the colours of a theme. tcell.ColorDefault leaves the
// terminal's own colour.
type palette struct {
	hint, good, bad, accent                        tcell.Color
	wall, floor, stone, player, arrow, double, ice tcell.Color
	key, power                                     tcell.Color
	// gate is outside the 16 basic colours; gate16 replaces it where the
	// terminal has fewer than 256.
	gate, gate16 tcell.Color
	teleport     [game.Teleports]tcell.Color
}

var palettes = map[string]palette{
	// For a dark background.
	save.ThemeDark: {
		hint: tcell.ColorGray, good: tcell.ColorGreen, bad: tcell.ColorRed, accent: tcell.ColorYellow,
		wall: tcell.ColorBlue, floor: tcell.ColorSilver, stone: tcell.ColorGray,
		player: tcell.ColorYellow, arrow: tcell.ColorTeal, double: tcell.ColorFuchsia,
		ice: tcell.ColorWhite, key: tcell.ColorOlive, power: tcell.ColorLime,
		gate: tcell.ColorOrange, gate16: tcell.ColorMaroon,
		teleport: [game.Teleports]tcell.Color{tcell.ColorGreen, tcell.ColorAqua, tcell.ColorRed, tcell.ColorPurple},
	},
	// For a light background: no white, silver, yellow, lime or aqua text,
	// except the stone, which is meant to fade.
	save.ThemeLight: {
		hint: tcell.ColorGray, good: tcell.ColorGreen, bad: tcell.ColorRed, accent: tcell.ColorOlive,
		wall: tcell.ColorNavy, floor: tcell.ColorGray, stone: tcell.ColorSilver,
		player: tcell.ColorRed, arrow: tcell.ColorTeal, double: tcell.ColorFuchsia,
		ice: tcell.ColorBlue, key: tcell.ColorOlive, power: tcell.ColorGreen,
		gate: tcell.ColorDarkOrange, gate16: tcell.ColorMaroon,
		teleport: [game.Teleports]tcell.Color{tcell.ColorPurple, tcell.ColorTeal, tcell.ColorMaroon, tcell.ColorBlue},
	},
	// No colours: only bold and dim set things apart.
	save.ThemeMono: {},
}

// themeName is the theme in effect: the one chosen, unless NO_COLOR is set.
func themeName(chosen string) string {
	if os.Getenv("NO_COLOR") != "" {
		return save.ThemeMono
	}
	if _, ok := palettes[chosen]; !ok {
		return save.ThemeDark
	}
	return chosen
}

// setTheme sets the styles for theme. colors is the number of colours the
// terminal has (0 if unknown).
func setTheme(theme string, colors int) {
	name := themeName(theme)
	p := palettes[name]
	if colors > 0 && colors < 256 {
		p.gate = p.gate16
	}
	fg := func(c tcell.Color) tcell.Style {
		if c == 0 {
			return styleBase
		}
		return styleBase.Foreground(c)
	}
	styleTitle = styleBase.Bold(true)
	styleHint = fg(p.hint)
	styleSelected = styleBase.Reverse(true)
	styleDisabled = fg(p.hint).Dim(true)
	styleGood = fg(p.good).Bold(true)
	styleBad = fg(p.bad).Bold(true)
	styleAccent = fg(p.accent)

	styleWall = fg(p.wall)
	styleFloor = fg(p.floor)
	styleStone = fg(p.stone)
	stylePlayer = fg(p.player).Bold(true)
	styleArrow = fg(p.arrow).Bold(true)
	styleDouble = fg(p.double)
	styleIce = fg(p.ice).Bold(true)
	styleKey = fg(p.key).Bold(true)
	styleGate = fg(p.gate).Bold(true)
	stylePower = fg(p.power).Bold(true)
	for i, c := range p.teleport {
		styleTeleport[i] = fg(c).Bold(true)
	}
	if name == save.ThemeMono {
		// Faint where the colours would have been quiet.
		styleHint = styleHint.Dim(true)
		styleStone = styleStone.Dim(true)
		styleAccent = styleAccent.Bold(true)
	}
}

func init() { setTheme(save.ThemeDark, 0) }
