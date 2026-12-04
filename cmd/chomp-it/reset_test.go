package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PatrickCarriello/chomp-it/internal/save"
)

func TestResetProgress(t *testing.T) {
	store := save.NewStore(filepath.Join(t.TempDir(), "save.json"))
	var out strings.Builder
	if err := resetProgress(store, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "no progress") {
		t.Errorf("no save file: %q", out.String())
	}

	p := save.New()
	p.Settings.Language = "pt"
	p.RecordWin("w01-l01", 10*time.Second, 50, false)
	if err := store.Save(p); err != nil {
		t.Fatal(err)
	}
	levels := func() int {
		t.Helper()
		got, err := store.Read()
		if err != nil {
			t.Fatal(err)
		}
		if got.Settings.Language != "pt" {
			t.Errorf("settings lost: %+v", got.Settings)
		}
		return len(got.Levels)
	}

	for _, answer := range []string{"", "n\n", "no\n", "maybe\n"} {
		out.Reset()
		if err := resetProgress(store, strings.NewReader(answer), &out); err != nil {
			t.Fatal(err)
		}
		if levels() != 1 || !strings.Contains(out.String(), "Nothing was erased") {
			t.Errorf("answer %q erased the progress: %q", answer, out.String())
		}
	}

	out.Reset()
	if err := resetProgress(store, strings.NewReader("Y\n"), &out); err != nil {
		t.Fatal(err)
	}
	if levels() != 0 || !strings.Contains(out.String(), "Progress erased") {
		t.Errorf("answer y kept the progress: %q", out.String())
	}
}
