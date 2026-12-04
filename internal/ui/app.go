// Package ui draws the game in the terminal and turns key presses into game
// actions. The App shows one view at a time (main menu, level map, play,
// options) and owns the player's progress.
package ui

import (
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/i18n"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/save"
)

// Saver persists the progress; *save.Store implements it.
type Saver interface {
	Save(*save.Progress) error
}

// view is one screen of the game.
type view interface {
	// minSize is the smallest terminal the view can be drawn in.
	minSize() (w, h int)
	draw(c *canvas)
	key(ev *tcell.EventKey)
}

// App is the whole game UI.
type App struct {
	levels   []*level.Level
	ids      []string
	progress *save.Progress
	saver    Saver
	tr       *i18n.Catalog
	now      func() time.Time

	view       view
	quit       bool
	saveFailed bool

	// reload is set when testing a single level file (--play): the level is
	// re-read from disk on every restart, and leaving the level quits.
	reload func() (*level.Level, error)
}

// NewApp builds the UI on the main menu. now is the clock (time.Now outside
// tests).
func NewApp(levels []*level.Level, progress *save.Progress, saver Saver, now func() time.Time) *App {
	a := &App{levels: levels, progress: progress, saver: saver, now: now}
	for _, lv := range levels {
		a.ids = append(a.ids, lv.ID)
	}
	a.applyLanguage()
	a.view = newMainMenu(a)
	return a
}

// NewLevelTester builds the UI for --play: it plays the level read by load,
// re-reading it on every restart, and saves nothing.
func NewLevelTester(load func() (*level.Level, error), settings save.Settings, now func() time.Time) (*App, error) {
	lv, err := load()
	if err != nil {
		return nil, err
	}
	progress := save.New()
	progress.Settings = settings
	a := NewApp([]*level.Level{lv}, progress, discard{}, now)
	a.reload = load
	a.play(0)
	return a, nil
}

type discard struct{}

func (discard) Save(*save.Progress) error { return nil }

// Run plays the whole game until the player quits.
func Run(levels []*level.Level, progress *save.Progress, saver Saver) error {
	return RunApp(NewApp(levels, progress, saver, time.Now))
}

// RunApp takes over the terminal and runs a until the player quits.
func RunApp(a *App) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()

	// Redraw a few times a second so the play clock keeps moving.
	done := make(chan struct{})
	defer close(done)
	go func() {
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				_ = screen.PostEvent(tcell.NewEventInterrupt(nil))
			}
		}
	}()

	for !a.quit {
		a.Draw(screen)
		screen.Show()
		switch ev := screen.PollEvent().(type) {
		case *tcell.EventResize:
			screen.Sync()
		case *tcell.EventKey:
			a.HandleKey(ev)
		case nil:
			a.Quit() // screen finalized
		}
	}
	return nil
}

// HandleKey sends a key press to the current view. Ctrl+C always quits.
func (a *App) HandleKey(ev *tcell.EventKey) {
	if ev.Key() == tcell.KeyCtrlC {
		a.Quit()
		return
	}
	a.view.key(ev)
}

// Draw renders the current view, or a warning if the terminal is too small.
func (a *App) Draw(screen tcell.Screen) {
	screen.Clear()
	c := &canvas{screen: screen}
	c.w, c.h = screen.Size()
	if w, h := a.view.minSize(); c.w < w || c.h < h {
		c.text(0, 0, a.tr.T("error.terminal_small", w, h, c.w, c.h), styleBad)
		return
	}
	a.view.draw(c)
	if a.saveFailed {
		c.center(c.h-1, a.tr.T("error.save_failed"), styleBad)
	}
}

// Quit leaves the game, closing any attempt in progress.
func (a *App) Quit() {
	if p, ok := a.view.(*playView); ok {
		p.leave()
	}
	a.quit = true
}

// show switches to v. When testing a single level, leaving it quits.
func (a *App) show(v view) {
	switch v.(type) {
	case *playView, *help:
	default:
		if a.reload != nil { // testing one level: leaving it quits
			a.quit = true
			return
		}
	}
	a.view = v
}

func (a *App) save() {
	a.saveFailed = a.saver.Save(a.progress) != nil
}

func (a *App) applyLanguage() {
	lang := a.progress.Settings.Language
	if lang == "" {
		lang = i18n.Detect()
	}
	a.tr = i18n.New(lang)
}

// play starts level i.
func (a *App) play(i int) { a.show(newPlayView(a, i)) }

// canvas draws text on the screen.
type canvas struct {
	screen tcell.Screen
	w, h   int
}

func (c *canvas) text(x, y int, s string, st tcell.Style) {
	c.screen.PutStrStyled(x, y, s, st)
}

// center draws s centred on row y.
func (c *canvas) center(y int, s string, st tcell.Style) {
	c.text((c.w-width(s))/2, y, s, st)
}

// width is the number of terminal columns s takes.
func width(s string) int { return uniseg.StringWidth(s) }

var (
	styleBase     = tcell.StyleDefault
	styleTitle    = styleBase.Bold(true)
	styleHint     = styleBase.Foreground(tcell.ColorGray)
	styleSelected = styleBase.Reverse(true)
	styleDisabled = styleBase.Foreground(tcell.ColorGray).Dim(true)
	styleGood     = styleBase.Foreground(tcell.ColorGreen).Bold(true)
	styleBad      = styleBase.Foreground(tcell.ColorRed).Bold(true)
	styleAccent   = styleBase.Foreground(tcell.ColorYellow)
)

// Key helpers shared by the views.

func isUp(ev *tcell.EventKey) bool {
	return ev.Key() == tcell.KeyUp || runeIs(ev, 'w')
}

func isDown(ev *tcell.EventKey) bool {
	return ev.Key() == tcell.KeyDown || runeIs(ev, 's')
}

func isLeft(ev *tcell.EventKey) bool {
	return ev.Key() == tcell.KeyLeft || runeIs(ev, 'a')
}

func isRight(ev *tcell.EventKey) bool {
	return ev.Key() == tcell.KeyRight || runeIs(ev, 'd')
}

func isConfirm(ev *tcell.EventKey) bool {
	return ev.Key() == tcell.KeyEnter || runeIs(ev, ' ')
}

func isBack(ev *tcell.EventKey) bool { return ev.Key() == tcell.KeyEscape }

// actionKeyName is the action key as shown to the player.
func (a *App) actionKeyName() string {
	switch k := a.progress.Settings.ActionKey; k {
	case save.ActionF, save.ActionZ:
		return string(k[0] - 'a' + 'A')
	}
	return a.tr.T("key.space") // the default, also for an unset key
}

// isAction reports whether ev is the action key the player chose.
func (a *App) isAction(ev *tcell.EventKey) bool {
	switch k := a.progress.Settings.ActionKey; k {
	case save.ActionF, save.ActionZ:
		return runeIs(ev, rune(k[0]))
	}
	return ev.Key() == tcell.KeyRune && ev.Rune() == ' '
}

// runeIs reports whether ev is the letter r, in either case.
func runeIs(ev *tcell.EventKey, r rune) bool {
	if ev.Key() != tcell.KeyRune {
		return false
	}
	got := ev.Rune()
	if got >= 'A' && got <= 'Z' {
		got += 'a' - 'A'
	}
	return got == r
}

// direction maps arrows and WASD to a move.
func direction(ev *tcell.EventKey) (game.Dir, bool) {
	switch {
	case isUp(ev):
		return game.Up, true
	case isDown(ev):
		return game.Down, true
	case isLeft(ev):
		return game.Left, true
	case isRight(ev):
		return game.Right, true
	}
	return 0, false
}

// menu is a vertical list of choices.
type menu struct {
	items  []menuItem
	cursor int
}

type menuItem struct {
	label    func() string
	disabled func() bool
	run      func()
}

func (m *menu) enabled(i int) bool {
	return m.items[i].disabled == nil || !m.items[i].disabled()
}

// fix moves the cursor off a disabled item.
func (m *menu) fix() {
	if !m.enabled(m.cursor) {
		m.move(1)
	}
}

func (m *menu) move(step int) {
	for i := 1; i <= len(m.items); i++ {
		next := (m.cursor + step*i + len(m.items)*i) % len(m.items)
		if m.enabled(next) {
			m.cursor = next
			return
		}
	}
}

// key handles navigation and selection; it reports whether ev was used.
func (m *menu) key(ev *tcell.EventKey) bool {
	m.fix()
	switch {
	case isUp(ev):
		m.move(-1)
	case isDown(ev):
		m.move(1)
	case isConfirm(ev):
		if m.enabled(m.cursor) {
			m.items[m.cursor].run()
		}
	default:
		return false
	}
	return true
}

// draw shows the items centred, one per row from y.
func (m *menu) draw(c *canvas, y int) {
	m.fix()
	for i, it := range m.items {
		label := "  " + it.label() + "  "
		st := styleBase
		switch {
		case !m.enabled(i):
			st = styleDisabled
		case i == m.cursor:
			st = styleSelected
		}
		c.center(y+i, label, st)
	}
}

// widest returns the widest label of the menu, for minSize.
func (m *menu) widest() int {
	w := 0
	for _, it := range m.items {
		w = max(w, width(it.label())+4)
	}
	return w
}
