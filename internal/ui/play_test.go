package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/PatrickCarriello/chomp-it/internal/game"
	"github.com/PatrickCarriello/chomp-it/internal/level"
)

func testLevels(t *testing.T, grids ...string) []*level.Level {
	t.Helper()
	var out []*level.Level
	for i, g := range grids {
		lv, err := level.Parse("test", "id: w01-l0"+string(rune('1'+i))+"\ntarget_time: 9\n---\n"+g)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, lv)
	}
	return out
}

func key(k tcell.Key) *tcell.EventKey { return tcell.NewEventKey(k, 0, tcell.ModNone) }
func char(r rune) *tcell.EventKey     { return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone) }
func press(p *Play, evs ...*tcell.EventKey) {
	for _, ev := range evs {
		p.HandleKey(ev)
	}
}

func TestKeysMoveUndoRestartAndNext(t *testing.T) {
	p := NewPlay(testLevels(t, "S..", "S."))

	press(p, char('d'))
	if p.state.Player() != (game.Pos{X: 1, Y: 0}) {
		t.Fatalf("WASD move: player at %v", p.state.Player())
	}
	press(p, char('u'))
	if p.state.Player() != (game.Pos{X: 0, Y: 0}) || !p.state.UndoUsed() {
		t.Fatal("U did not undo")
	}
	press(p, char('R'))
	if p.state.UndoUsed() {
		t.Fatal("R did not restart with a fresh undo")
	}

	press(p, key(tcell.KeyEnter))
	if p.index != 0 {
		t.Fatal("Enter skipped an unfinished level")
	}
	press(p, key(tcell.KeyRight), key(tcell.KeyRight))
	if p.state.Status() != game.Won {
		t.Fatalf("Status = %v, want Won", p.state.Status())
	}
	press(p, key(tcell.KeyEnter))
	if p.index != 1 {
		t.Fatal("Enter did not go to the next level")
	}

	if !p.HandleKey(key(tcell.KeyEscape)) || !p.HandleKey(char('q')) {
		t.Error("Esc/Q did not quit")
	}
}

func screenText(s tcell.SimulationScreen) string {
	cells, w, h := s.GetContents()
	var sb strings.Builder
	for y := range h {
		for x := range w {
			if r := cells[y*w+x].Runes; len(r) > 0 {
				sb.WriteRune(r[0])
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestDraw(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()

	p := NewPlay(testLevels(t, "#S.#"))
	s.SetSize(80, 24)
	p.Draw(s)
	s.Show()
	text := screenText(s)
	for _, want := range []string{"Fase 1-1", "Casas restantes: 1", "██●", "·", "Setas/WASD"} {
		if !strings.Contains(text, want) {
			t.Errorf("screen lacks %q:\n%s", want, text)
		}
	}

	press(p, char('d'))
	p.Draw(s)
	s.Show()
	if text := screenText(s); !strings.Contains(text, "▓▓●") || !strings.Contains(text, "conclu") {
		t.Errorf("won screen wrong:\n%s", text)
	}

	s.SetSize(5, 3)
	p.Draw(s)
	s.Show()
	if text := screenText(s); !strings.Contains(text, "Aumen") {
		t.Errorf("small terminal not reported:\n%s", text)
	}
}

func TestDisplayName(t *testing.T) {
	for id, want := range map[string]string{"w01-l03": "1-3", "w10-l10": "10-10", "custom": "custom"} {
		if got := displayName(id); got != want {
			t.Errorf("displayName(%q) = %q, want %q", id, got, want)
		}
	}
}
