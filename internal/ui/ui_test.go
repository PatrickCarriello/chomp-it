package ui

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/save"
)

// fixture is an App over small test levels, with a fake clock and an
// in-memory save.
type fixture struct {
	t     *testing.T
	app   *App
	clock time.Time
	saves int
}

func (f *fixture) Save(*save.Progress) error { f.saves++; return nil }

func (f *fixture) advance(d time.Duration) { f.clock = f.clock.Add(d) }

// Levels: w01-l01 "S.." (win: right, right), w01-l02 "S." (win: right),
// w02-l01 ".S." (stuck after one move).
func newFixture(t *testing.T, progress *save.Progress) *fixture {
	t.Helper()
	lv := func(id, grid string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("id: " + id + "\ntarget_time: 60\n---\n" + grid)}
	}
	levels, err := level.LoadAll(fstest.MapFS{
		"w01/01.txt": lv("w01-l01", "S.."),
		"w01/02.txt": lv("w01-l02", "S."),
		"w02/01.txt": lv("w02-l01", ".S."),
	})
	if err != nil {
		t.Fatal(err)
	}
	if progress == nil {
		progress = save.New()
	}
	progress.Settings.Language = "en"
	f := &fixture{t: t, clock: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f.app = NewApp(levels, progress, f, func() time.Time { return f.clock })
	return f
}

func key(k tcell.Key) *tcell.EventKey { return tcell.NewEventKey(k, 0, tcell.ModNone) }
func char(r rune) *tcell.EventKey     { return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone) }

var (
	enter = key(tcell.KeyEnter)
	esc   = key(tcell.KeyEscape)
	up    = key(tcell.KeyUp)
	down  = key(tcell.KeyDown)
	left  = key(tcell.KeyLeft)
	right = key(tcell.KeyRight)
)

func (f *fixture) press(evs ...*tcell.EventKey) {
	for _, ev := range evs {
		f.app.HandleKey(ev)
	}
}

func (f *fixture) play() *playView {
	f.t.Helper()
	p, ok := f.app.view.(*playView)
	if !ok {
		f.t.Fatalf("view is %T, want *playView", f.app.view)
	}
	return p
}

// screen renders the current view and returns its text.
func (f *fixture) screen(w, h int) string {
	f.t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		f.t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(w, h)
	f.app.Draw(s)
	s.Show()
	cells, cw, ch := s.GetContents()
	var sb strings.Builder
	for y := range ch {
		for x := range cw {
			if r := cells[y*cw+x].Runes; len(r) > 0 {
				sb.WriteRune(r[0])
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (f *fixture) see(want ...string) {
	f.t.Helper()
	text := f.screen(100, 30)
	for _, w := range want {
		if !strings.Contains(text, w) {
			f.t.Errorf("screen lacks %q:\n%s", w, text)
		}
	}
}

func TestNewGameWinAndNext(t *testing.T) {
	f := newFixture(t, nil)
	f.see("New game", "Continue", "Options", "Made by Snake")
	f.press(enter) // New game, no progress: no confirmation
	p := f.play()
	if p.lv.ID != "w01-l01" {
		t.Fatalf("started on %s", p.lv.ID)
	}
	f.see("Level 1-1", "Cells left: 2", "Time: 0:00", "Undo: available")

	f.advance(5 * time.Second)
	f.press(char('d'))
	f.advance(5 * time.Second)
	f.see("Time: 0:10")
	f.press(right)
	if p.result == nil || !p.result.FirstClear {
		t.Fatal("win not recorded")
	}
	rec := f.app.progress.Record("w01-l01")
	if !rec.Completed || rec.Best() != 10*time.Second || rec.FirstClear() != 10*time.Second || !rec.NoUndo {
		t.Errorf("record = %+v", rec)
	}
	if f.saves == 0 {
		t.Error("win not saved")
	}
	// 3 cells: base 30, +15 no undo, +15*(50/60) time = 57
	f.see("Level complete!", "Score: 57", "no-undo bonus", "1st clear: 0:10")

	f.advance(time.Minute) // time on the result panel is not counted
	f.press(enter)
	if f.play().lv.ID != "w01-l02" {
		t.Fatalf("Enter went to %s", f.play().lv.ID)
	}
}

func TestFirstClearTimeAddsAttempts(t *testing.T) {
	f := newFixture(t, nil)
	f.press(enter)
	f.advance(20 * time.Second)
	f.press(char('r')) // restart: these 20 s count for the first clear
	f.advance(3 * time.Second)
	f.press(right, right)
	rec := f.app.progress.Record("w01-l01")
	if rec.FirstClear() != 23*time.Second || rec.Best() != 3*time.Second {
		t.Errorf("first clear %v best %v, want 23s and 3s", rec.FirstClear(), rec.Best())
	}

	// Replaying and leaving through the pause menu leaves first clear alone.
	f.press(char('r'))
	f.advance(time.Minute)
	f.press(esc, down, down, down, enter) // pause > Level map
	if _, ok := f.app.view.(*levelMap); !ok {
		t.Fatalf("view is %T, want *levelMap", f.app.view)
	}
	if got := f.app.progress.Record("w01-l01").FirstClear(); got != 23*time.Second {
		t.Errorf("first clear changed to %v", got)
	}
}

func TestPauseStopsClockAndHidesBoard(t *testing.T) {
	f := newFixture(t, nil)
	f.press(enter)
	f.advance(2 * time.Second)
	f.press(esc)
	f.see("Paused", "Restart level")
	if text := f.screen(100, 30); strings.Contains(text, "●") {
		t.Errorf("board visible while paused:\n%s", text)
	}
	f.advance(time.Hour)
	f.press(esc) // resume
	f.advance(time.Second)
	if got := f.play().clock.elapsed(); got != 3*time.Second {
		t.Errorf("elapsed = %v, want 3s", got)
	}
}

func TestStuckUndoOnce(t *testing.T) {
	p := save.New()
	p.RecordWin("w01-l01", time.Second, 1, false)
	p.RecordWin("w01-l02", time.Second, 1, false)
	f := newFixture(t, p)
	f.press(enter) // "Continue" is preselected: next level is w02-l01
	v := f.play()
	if v.lv.ID != "w02-l01" {
		t.Fatalf("continue opened %s", v.lv.ID)
	}
	f.press(right)
	if v.state.Status() != game.Stuck {
		t.Fatal("not stuck")
	}
	f.see("No way out!", "U undo")
	f.advance(time.Minute) // a stuck attempt's clock is stopped
	f.press(char('u'))
	f.press(left)
	f.press(char('u')) // second undo refused
	if !v.state.UndoUsed() || v.state.Status() != game.Stuck {
		t.Fatal("second undo should be refused")
	}
	f.see("No way out!", "R restart")
	if got := v.clock.elapsed(); got != 0 {
		t.Errorf("clock ran while stuck: %v", got)
	}
}

func TestNewGameAsksBeforeWiping(t *testing.T) {
	p := save.New()
	p.RecordWin("w01-l01", time.Second, 1, false)
	f := newFixture(t, p)
	f.press(up, enter) // New game
	f.see("Start over?")
	f.press(enter) // default answer is "No"
	if _, ok := f.app.view.(*mainMenu); !ok || !f.app.progress.HasProgress() {
		t.Fatal("'No' did not keep the progress")
	}
	f.press(up, enter, down, enter) // New game > Yes
	if f.app.progress.HasProgress() || f.play().lv.ID != "w01-l01" {
		t.Fatal("'Yes' did not restart from scratch")
	}
}

func TestLevelMapLocksFutureLevels(t *testing.T) {
	p := save.New()
	p.RecordWin("w01-l01", 12*time.Second, 99, true)
	f := newFixture(t, p)
	f.press(down, enter) // Level map
	m, ok := f.app.view.(*levelMap)
	if !ok {
		t.Fatalf("view is %T", f.app.view)
	}
	if m.world != 0 || m.cursor != 1 {
		t.Errorf("map opened on world %d row %d, want the next level", m.world, m.cursor)
	}
	f.see("World 1 of 2", "Total: 99 pts", "1-1", "0:12", "next")
	f.press(right) // world 2
	f.see("World 2 of 2", "2-1", "locked")
	f.press(enter)
	if _, ok := f.app.view.(*levelMap); !ok {
		t.Fatal("a locked level was opened")
	}
	f.press(left, enter) // back to world 1, cursor on its first row: replay 1-1
	if f.play().lv.ID != "w01-l01" {
		t.Fatal("could not replay a completed level")
	}
}

func TestOptions(t *testing.T) {
	f := newFixture(t, nil)
	f.press(down, down, enter) // Continue is disabled: down goes New game > Level map > Options
	if _, ok := f.app.view.(*options); !ok {
		t.Fatalf("view is %T, want *options", f.app.view)
	}
	f.see("Language:  ◀ English ▶", "Action key:  ◀ Space ▶")
	f.press(left) // languages cycle in code order: de comes before en
	f.see("Sprache:  ◀ Deutsch ▶")
	f.press(down, right)
	if got := f.app.progress.Settings.ActionKey; got != save.ActionF {
		t.Errorf("action key = %q", got)
	}
	f.see("Aktionstaste:  ◀ F ▶")
	t.Cleanup(func() { setTheme(save.ThemeDark, 0) })
	f.press(down, right)
	if got := f.app.progress.Settings.Theme; got != save.ThemeLight {
		t.Errorf("theme = %q", got)
	}
	f.see("Farben:  ◀ Heller Hintergrund ▶")
	if fg, _, _ := styleWall.Decompose(); fg != tcell.ColorNavy {
		t.Errorf("wall colour = %v, want the light theme's navy", fg)
	}
	if f.saves != 3 {
		t.Errorf("saves = %d, want 3", f.saves)
	}
	f.press(down, enter) // Back
	f.see("Neues Spiel")
}

func TestQuitClosesAttempt(t *testing.T) {
	f := newFixture(t, nil)
	f.press(enter)
	f.advance(7 * time.Second)
	f.press(key(tcell.KeyCtrlC))
	if !f.app.quit {
		t.Fatal("Ctrl+C did not quit")
	}
	if got := f.app.progress.Record("w01-l01").PlayedMS; got != 7000 {
		t.Errorf("played time = %d ms, want 7000", got)
	}
}

func TestTerminalTooSmall(t *testing.T) {
	f := newFixture(t, nil)
	if text := f.screen(10, 5); !strings.Contains(text, "Enlarge") {
		t.Errorf("small terminal not reported:\n%s", text)
	}
}

func TestLevelTesterReloadsAndQuits(t *testing.T) {
	grid := "S.."
	var loadErr error
	load := func() (*level.Level, error) {
		if loadErr != nil {
			return nil, loadErr
		}
		return level.Parse("my.txt", "id: my-level\ntarget_time: 9\n---\n"+grid)
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("Level my-level", "Cells left: 2")

	grid = "S...." // the designer edits the file
	f.press(char('r'))
	f.see("Cells left: 4")

	loadErr = errors.New("my.txt:4: unknown cell 'x'")
	f.press(char('r'))
	f.see("Cells left: 4", "unknown cell 'x'") // keeps the last good version

	f.press(right, right, right, right)
	f.see("Level complete!", "Esc quit")
	if f.app.progress.Record("my-level").Completed != true {
		t.Error("win not recorded in memory")
	}
	f.press(esc)
	if !f.app.quit {
		t.Error("Esc on the result did not quit")
	}
}

func TestLevelTesterPauseMenu(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("my.txt", "id: x\ntarget_time: 9\n---\nS..")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.press(esc)
	f.see("Continue", "Restart level", "Help", "Quit")
	if strings.Contains(f.screen(100, 30), "Level map") {
		t.Error("pause menu offers the level map in tester mode")
	}
	f.press(down, down, enter) // Help works in tester mode too
	f.see("What you see on the board", "Cell: cross it once")
	f.press(esc)
	f.see("Paused")
	f.press(down, enter) // the cursor stayed on Help

	if !f.app.quit {
		t.Error("Quit did not quit")
	}
}

func TestLevelTesterBadFile(t *testing.T) {
	load := func() (*level.Level, error) { return nil, errors.New("boom") }
	if _, err := NewLevelTester(load, save.Settings{}, time.Now); err == nil {
		t.Error("bad level file accepted")
	}
}

func TestDrawElementsAndHint(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("e.txt", "id: e\ntarget_time: 9\nhint: hint.double\n---\nS2>.\n.^#.")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("Diamond cells must be crossed twice.", "● ◇ → · ", "· ↑ ██· ")
	f.press(right)
	f.see("▓▓● → · ")
	f.press(right) // into the arrow, leaving the double cracked
	f.see("▓▓░░● · ")
}

func TestDrawTeleports(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("t.txt", "id: t\ntarget_time: 9\nhint: hint.teleport\n---\nSa#a.\n.bb..")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("Letter cells are teleports", "● A ██A · ", "· B B · · ")
	f.press(right)
	f.see("▓▓▓▓██● · ")
}

func TestDrawIce(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("i.txt", "id: i\ntarget_time: 9\nhint: hint.ice\n---\nS~~.\n....")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("On ice you slide", "● ≈ ≈ · ")
	f.press(right)
	f.see("▓▓▓▓▓▓● ")
}

func TestDrawKeysAndDoors(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("k.txt", "id: k\ntarget_time: 9\nhint: hint.keys\n---\nSkD.")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("Pick up a key", "Keys held: 0", "● ¤ ▐▌· ")
	f.press(right)
	f.see("Keys held: 1", "▓▓● ▐▌· ")
	f.press(right)
	f.see("Keys held: 0", "▓▓▓▓● · ")
}

func TestDrawButtonsAndGates(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("g.txt", "id: g\ntarget_time: 9\nhint: hint.buttons\n---\nSgoG\n....")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en"}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("A button opens", "● ╎ ⊙ ╪╪")
	f.press(right, right)
	f.see("▓▓▓▓● ╎ ")
}

func TestJumpWithTheActionKey(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("j.txt", "id: j\ntarget_time: 9\nhint: hint.jump\n---\nSj#..\n#####")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en", ActionKey: save.ActionF}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("Jumps: 0", "F power", "● ↷ ██· · ")
	f.press(right)
	f.see("Jumps: 1")
	f.press(char('f'))
	f.see("Jump: pick a direction")
	f.press(char('f')) // the action key again cancels
	f.see("F power")
	f.press(char('f'), left) // jumping left would leave the board: still aiming
	f.see("Jump: pick a direction")
	f.press(right)
	f.see("Jumps: 0", "▓▓▓▓██● · ")
}

func TestBreakAndSwitchPowers(t *testing.T) {
	load := func() (*level.Level, error) {
		return level.Parse("x.txt", "id: x\ntarget_time: 9\nhint: hint.break\n---\nSjx.")
	}
	f := &fixture{t: t, clock: time.Unix(0, 0)}
	app, err := NewLevelTester(load, save.Settings{Language: "en", ActionKey: save.ActionF}, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	f.app = app
	f.see("Jumps: 0   Breaks: 0", "● ↷ ╳ · ")
	f.press(right, right)
	f.see("Jumps: 1   Breaks: 1")
	f.press(char('f'))
	f.see("Jump: pick a direction   F other power   Esc cancel")
	f.press(char('f'))
	f.see("Break: pick a stone   F other power   Esc cancel")
	f.press(char('f')) // past the last power: cancelled
	f.see("F power")
	f.press(char('f'), char('f'), left)
	f.see("Jumps: 1   Breaks: 0", "▓▓● ▓▓· ")
	f.press(char('f'))
	f.see("Jump: pick a direction   Esc cancel")
	f.press(right)
	f.see("Level complete")
}

func TestHelpShowsWhatWasMet(t *testing.T) {
	f := newFixture(t, nil)
	f.press(down, down, down, enter) // New game > Level map > Options > Help
	if _, ok := f.app.view.(*help); !ok {
		t.Fatalf("view is %T, want *help", f.app.view)
	}
	f.see("What you see on the board", "You", "Cell: cross it once", "Esc back", "More appear as you go on.")
	if strings.Contains(f.screen(100, 30), "Arrow:") {
		t.Error("the fixture levels have plain cells only, but help shows arrows")
	}
	f.press(esc)
	if _, ok := f.app.view.(*mainMenu); !ok {
		t.Fatalf("Esc went to %T, want the main menu", f.app.view)
	}
}

func TestHelpHidesLockedElements(t *testing.T) {
	lv := func(id, grid string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("id: " + id + "\ntarget_time: 60\n---\n" + grid)}
	}
	levels, err := level.LoadAll(fstest.MapFS{
		"w01/01.txt": lv("a", "S~."),
		"w01/02.txt": lv("b", "Sj#."),
	})
	if err != nil {
		t.Fatal(err)
	}
	p := save.New()
	p.Settings.Language = "en"
	f := &fixture{t: t}
	f.app = NewApp(levels, p, f, func() time.Time { return f.clock })
	f.press(enter, esc, down, down, enter) // play level a, pause > Help
	f.see("Ice: you slide", "More appear as you go on.")
	if strings.Contains(f.screen(100, 30), "Jump:") {
		t.Error("help shows the jump before level b is reached")
	}
	f.press(esc)
	f.see("Paused")
	f.press(esc, right, right)             // win level a: b is unlocked
	f.press(enter, esc, down, down, enter) // next level b, pause > Help
	f.see("Jump: action key")
}
