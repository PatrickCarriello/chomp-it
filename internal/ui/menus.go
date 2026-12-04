package ui

import (
	"slices"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/i18n"
	"github.com/PatrickCarriello/chomp-it/internal/save"
)

var logo = []string{
	` ___ _                         ___ _   _ `,
	`/ __| |_  ___ _ __  _ __      |_ _| |_| |`,
	`| (__| ' \/ _ \ '  \| '_ \     | ||  _|_|`,
	` \___|_||_\___/_|_|_| .__/    |___|\__(_)`,
	`                    |_|                  `,
}

// author is the nickname shown in the corner of the title screen.
const author = "Snake"

// mainMenu: new game, continue, level map, options, help, quit.
type mainMenu struct {
	app  *App
	menu menu
}

func newMainMenu(a *App) *mainMenu {
	v := &mainMenu{app: a}
	t := func(key string) func() string { return func() string { return a.tr.T(key) } }
	noProgress := func() bool { return !a.progress.HasProgress() }
	v.menu.items = []menuItem{
		{label: t("menu.new_game"), run: v.newGame},
		{label: t("menu.continue"), disabled: noProgress, run: v.resume},
		{label: t("menu.map"), run: func() { a.show(newLevelMap(a)) }},
		{label: t("menu.options"), run: func() { a.show(newOptions(a)) }},
		{label: t("menu.help"), run: func() { a.show(newHelp(a, func() { a.show(newMainMenu(a)) })) }},
		{label: t("menu.quit"), run: a.Quit},
	}
	// Returning players land on "Continue".
	if a.progress.HasProgress() {
		v.menu.cursor = 1
	}
	return v
}

func (v *mainMenu) newGame() {
	a := v.app
	if !a.progress.HasProgress() {
		a.play(0)
		return
	}
	a.show(newConfirm(a, "confirm.new_game", func() {
		a.progress.ResetLevels()
		a.save()
		a.play(0)
	}, func() { a.show(newMainMenu(a)) }))
}

// resume plays the next level to beat, or opens the map once all are done.
func (v *mainMenu) resume() {
	a := v.app
	if i := a.progress.FirstIncomplete(a.ids); i < len(a.levels) {
		a.play(i)
		return
	}
	a.show(newLevelMap(a))
}

func (v *mainMenu) minSize() (int, int) {
	return max(width(logo[0]), width(v.app.tr.T("title.tagline")), v.menu.widest()) + 2,
		len(logo) + len(v.menu.items) + 7
}

func (v *mainMenu) draw(c *canvas) {
	h := len(logo) + 2 + len(v.menu.items) + 2
	y := (c.h - h) / 2
	for i, line := range logo {
		c.center(y+i, line, styleAccent)
	}
	y += len(logo)
	c.center(y, v.app.tr.T("title.tagline"), styleHint)
	v.menu.draw(c, y+2)
	c.center(y+2+len(v.menu.items)+1, v.app.tr.T("menu.hint"), styleHint)
	credit := v.app.tr.T("title.credit", author)
	c.text(c.w-width(credit)-1, c.h-1, credit, styleHint)
}

func (v *mainMenu) key(ev *tcell.EventKey) { v.menu.key(ev) }

// confirm asks a yes/no question.
type confirm struct {
	app      *App
	question string
	menu     menu
	no       func()
}

func newConfirm(a *App, questionKey string, yes, no func()) *confirm {
	t := func(key string) func() string { return func() string { return a.tr.T(key) } }
	return &confirm{
		app:      a,
		question: questionKey,
		no:       no,
		// "No" first, so a stray Enter does not wipe anything.
		menu: menu{items: []menuItem{
			{label: t("confirm.no"), run: no},
			{label: t("confirm.yes"), run: yes},
		}},
	}
}

func (v *confirm) minSize() (int, int) {
	return max(width(v.app.tr.T(v.question)), v.menu.widest()) + 2, 6
}

func (v *confirm) draw(c *canvas) {
	y := c.h/2 - 2
	c.center(y, v.app.tr.T(v.question), styleTitle)
	v.menu.draw(c, y+2)
}

func (v *confirm) key(ev *tcell.EventKey) {
	if isBack(ev) {
		v.no()
		return
	}
	v.menu.key(ev)
}

// options: language, action key and colours. Changes are saved at once.
type options struct {
	app    *App
	cursor int // 0 language, 1 action key, 2 back
}

func newOptions(a *App) *options { return &options{app: a} }

const optionRows = 4

func (v *options) minSize() (int, int) { return 44, 11 }

func (v *options) draw(c *canvas) {
	tr := v.app.tr
	y := c.h/2 - 4
	c.center(y, tr.T("options.title"), styleTitle)
	rows := []string{
		tr.T("options.language") + ":  ◀ " + tr.T("language.name") + " ▶",
		tr.T("options.action_key") + ":  ◀ " + v.app.actionKeyName() + " ▶",
		tr.T("options.theme") + ":  ◀ " + tr.T("theme."+themeOf(v.app.progress.Settings)) + " ▶",
		tr.T("options.back"),
	}
	for i, r := range rows {
		st := styleBase
		if i == v.cursor {
			st = styleSelected
		}
		c.center(y+2+i, "  "+r+"  ", st)
	}
	c.center(y+2+optionRows+1, tr.T("options.hint"), styleHint)
}

func (v *options) key(ev *tcell.EventKey) {
	switch {
	case isBack(ev) || (isConfirm(ev) && v.cursor == optionRows-1):
		v.app.show(newMainMenu(v.app))
	case isUp(ev):
		v.cursor = (v.cursor + optionRows - 1) % optionRows
	case isDown(ev):
		v.cursor = (v.cursor + 1) % optionRows
	case isLeft(ev):
		v.change(-1)
	case isRight(ev) || isConfirm(ev):
		v.change(1)
	}
}

func (v *options) change(step int) {
	a := v.app
	switch v.cursor {
	case 0:
		a.progress.Settings.Language = cycle(i18n.Available(), a.tr.Lang(), step)
		a.applyLanguage()
	case 1:
		a.progress.Settings.ActionKey = cycle(save.ActionKeys, a.progress.Settings.ActionKey, step)
	case 2:
		a.progress.Settings.Theme = cycle(save.Themes, themeOf(a.progress.Settings), step)
		a.applyTheme()
	default:
		return
	}
	a.save()
}

// themeOf is the theme chosen in settings, ThemeDark if none.
func themeOf(s save.Settings) string {
	if s.Theme == "" {
		return save.ThemeDark
	}
	return s.Theme
}

// cycle returns the item step places after cur in list, wrapping around.
func cycle(list []string, cur string, step int) string {
	i := slices.Index(list, cur)
	n := len(list)
	return list[((i+step)%n+n)%n]
}
