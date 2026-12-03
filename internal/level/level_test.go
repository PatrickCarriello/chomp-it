package level

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/PatrickCarriello/chomp-it/internal/game"
)

const valid = `; first level
id: w01-l01
target_time: 30
---
 ###
#S.#
#.
`

func TestParse(t *testing.T) {
	lv, err := Parse("valid.txt", valid)
	if err != nil {
		t.Fatal(err)
	}
	if lv.ID != "w01-l01" || lv.TargetTime != 30 {
		t.Errorf("header = %q, %d", lv.ID, lv.TargetTime)
	}
	b := lv.Board
	if b.Width() != 4 || b.Height() != 3 {
		t.Fatalf("size = %dx%d, want 4x3", b.Width(), b.Height())
	}
	if b.Start() != (game.Pos{X: 1, Y: 1}) {
		t.Errorf("start = %v", b.Start())
	}
	checks := map[game.Pos]game.Tile{
		{X: 0, Y: 0}: game.Void,
		{X: 1, Y: 0}: game.Wall,
		{X: 2, Y: 1}: game.Floor,
		{X: 1, Y: 2}: game.Floor,
		{X: 3, Y: 2}: game.Void, // padded
	}
	for p, want := range checks {
		if got := b.At(p); got != want {
			t.Errorf("At(%v) = %v, want %v", p, got, want)
		}
	}
	if b.FloorCount() != 3 {
		t.Errorf("FloorCount = %d, want 3", b.FloorCount())
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"no separator":     "id: a\ntarget_time: 1\nS.",
		"no id":            "target_time: 1\n---\nS.",
		"no target":        "id: a\n---\nS.",
		"bad id":           "id: Bad Id\ntarget_time: 1\n---\nS.",
		"bad target":       "id: a\ntarget_time: soon\n---\nS.",
		"unknown key":      "id: a\ntarget_time: 1\ncolor: red\n---\nS.",
		"no start":         "id: a\ntarget_time: 1\n---\n..",
		"two starts":       "id: a\ntarget_time: 1\n---\nSS",
		"unknown cell":     "id: a\ntarget_time: 1\n---\nS.x",
		"empty grid":       "id: a\ntarget_time: 1\n---\n\n",
		"oversized":        "id: a\ntarget_time: 1\n---\nS" + strings.Repeat(".", game.MaxWidth),
		"header not a key": "id: a\nhello\n---\nS.",
	}
	for name, src := range cases {
		if _, err := Parse(name, src); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestLoadAllOrderAndDuplicates(t *testing.T) {
	lv := func(id string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("id: " + id + "\ntarget_time: 1\n---\nS.")}
	}
	levels, err := LoadAll(fstest.MapFS{
		"w02/01.txt":   lv("b"),
		"w01/02.txt":   lv("a2"),
		"w01/01.txt":   lv("a1"),
		"w01/notes.md": {Data: []byte("ignored")},
	})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range levels {
		ids = append(ids, l.ID)
	}
	if got := strings.Join(ids, ","); got != "a1,a2,b" {
		t.Errorf("order = %s", got)
	}
	var names []string
	for _, l := range levels {
		names = append(names, l.Name())
	}
	if got := strings.Join(names, ","); got != "1-1,1-2,2-1" {
		t.Errorf("names = %s", got)
	}

	if _, err := LoadAll(fstest.MapFS{"w01/01.txt": lv("a"), "w01/02.txt": lv("a")}); err == nil {
		t.Error("duplicate id accepted")
	}
	if _, err := LoadAll(fstest.MapFS{}); err == nil {
		t.Error("empty level set accepted")
	}
	if _, err := LoadAll(fstest.MapFS{"w01/01.txt": lv("a"), "w03/01.txt": lv("b")}); err == nil {
		t.Error("gap between worlds accepted")
	}
	if _, err := LoadAll(fstest.MapFS{"misc/01.txt": lv("a")}); err == nil {
		t.Error("level outside a world directory accepted")
	}
}
