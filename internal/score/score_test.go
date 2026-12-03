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
