package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/save"
)

func fgOf(st tcell.Style) tcell.Color {
	fg, _, _ := st.Decompose()
	return fg
}

// boardStyles are the styles that must differ from each other on the board.
func boardStyles() map[string]tcell.Style {
	return map[string]tcell.Style{
		"wall": styleWall, "floor": styleFloor, "stone": styleStone, "player": stylePlayer,
		"arrow": styleArrow, "double": styleDouble, "ice": styleIce, "key": styleKey,
		"gate": styleGate, "power": stylePower,
	}
}

func TestThemesTellElementsApart(t *testing.T) {
	t.Cleanup(func() { setTheme(save.ThemeDark, 0) })
	for _, theme := range []string{save.ThemeDark, save.ThemeLight} {
		for _, colors := range []int{16, 256} {
			setTheme(theme, colors)
			seen := map[tcell.Color]string{}
			for name, st := range boardStyles() {
				c := fgOf(st)
				if c == tcell.ColorDefault {
					t.Errorf("%s/%d: %s has no colour", theme, colors, name)
				}
				if other, dup := seen[c]; dup {
					t.Errorf("%s/%d: %s and %s share %v", theme, colors, name, other, c)
				}
				seen[c] = name
				if colors == 16 && c >= tcell.ColorValid+16 {
					t.Errorf("%s/16: %s uses %v, outside the 16 basic colours", theme, name, c)
				}
			}
		}
	}
}

func TestBasicColoursStandIn(t *testing.T) {
	t.Cleanup(func() { setTheme(save.ThemeDark, 0) })
	for _, c := range []struct {
		theme      string
		colors     int
		stone, key tcell.Color
	}{
		{save.ThemeDark, 256, tcell.PaletteColor(246), tcell.ColorOlive},
		{save.ThemeDark, 16, tcell.ColorGray, tcell.ColorOlive},
		{save.ThemeLight, 256, tcell.PaletteColor(244), tcell.PaletteColor(130)},
		{save.ThemeLight, 0, tcell.PaletteColor(244), tcell.PaletteColor(130)},
		{save.ThemeLight, 8, tcell.ColorSilver, tcell.ColorOlive},
	} {
		setTheme(c.theme, c.colors)
		if got := fgOf(styleStone); got != c.stone {
			t.Errorf("%s/%d: stone = %v, want %v", c.theme, c.colors, got, c.stone)
		}
		if got := fgOf(styleKey); got != c.key {
			t.Errorf("%s/%d: key = %v, want %v", c.theme, c.colors, got, c.key)
		}
	}
}

func TestMonoTheme(t *testing.T) {
	t.Cleanup(func() { setTheme(save.ThemeDark, 0) })
	check := func(how string) {
		t.Helper()
		for name, st := range boardStyles() {
			if c := fgOf(st); c != tcell.ColorDefault {
				t.Errorf("%s: %s has colour %v", how, name, c)
			}
		}
		if _, _, attrs := stylePlayer.Decompose(); attrs&tcell.AttrBold == 0 {
			t.Errorf("%s: the player is not bold", how)
		}
	}
	setTheme(save.ThemeMono, 256)
	check("mono")

	t.Setenv("NO_COLOR", "1")
	setTheme(save.ThemeLight, 256)
	check("NO_COLOR")
}

func TestSavedThemeApplies(t *testing.T) {
	t.Cleanup(func() { setTheme(save.ThemeDark, 0) })
	p := save.New()
	p.Settings.Theme = save.ThemeLight
	newFixture(t, p)
	if c := fgOf(stylePlayer); c != tcell.ColorRed {
		t.Errorf("player colour = %v, want the light theme's red", c)
	}
}
