package score

import (
	"testing"
	"time"
)

func TestCompute(t *testing.T) {
	const s = time.Second
	cases := []struct {
		name            string
		cells           int
		undo            bool
		elapsed, target time.Duration
		want            int
	}{
		{"instant, no undo", 10, false, 0, 60 * s, 100 + 50 + 50},
		{"half time, no undo", 10, false, 30 * s, 60 * s, 100 + 50 + 25},
		{"at target, no undo", 10, false, 60 * s, 60 * s, 150},
		{"slow, no undo", 10, false, 10 * time.Minute, 60 * s, 150},
		{"slow, undo", 10, true, 10 * time.Minute, 60 * s, 100},
		{"half time, undo", 10, true, 30 * s, 60 * s, 125},
		{"no target", 10, false, 0, 0, 150},
	}
	for _, c := range cases {
		if got := Compute(c.cells, c.undo, c.elapsed, c.target); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestFormat(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0:                               "0:00",
		999 * time.Millisecond:          "0:00",
		9 * time.Second:                 "0:09",
		75 * time.Second:                "1:15",
		59*time.Minute + 59*time.Second: "59:59",
		time.Hour + 2*time.Minute + 3e9: "1:02:03",
		25*time.Hour + 10*time.Second:   "25:00:10",
	} {
		if got := Format(d); got != want {
			t.Errorf("Format(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestTarget(t *testing.T) {
	cases := []struct{ moves, decisions, want int }{
		{0, 0, 10},   // at least 10 s
		{3, 0, 10},   // 3 s
		{12, 0, 15},  // 12 s, rounded up to 15
		{42, 17, 85}, // 42 + 42.5 = 84.5 s
		{40, 15, 80}, // 40 + 37.5 = 77.5 s
		{20, 4, 30},  // 20 + 10 = 30 s
	}
	for _, c := range cases {
		if got := Target(c.moves, c.decisions); got != c.want {
			t.Errorf("Target(%d, %d) = %d, want %d", c.moves, c.decisions, got, c.want)
		}
	}
}
