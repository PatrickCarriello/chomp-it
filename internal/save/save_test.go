package save

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var ids = []string{"a", "b", "c"}

func TestUnlockOrder(t *testing.T) {
	p := New()
	if p.HasProgress() {
		t.Error("new progress has progress")
	}
	if !p.Unlocked(ids, 0) || p.Unlocked(ids, 1) {
		t.Error("only the first level should be unlocked at start")
	}
	p.RecordWin("a", time.Second, 10, false)
	if !p.Unlocked(ids, 0) || !p.Unlocked(ids, 1) || p.Unlocked(ids, 2) {
		t.Error("after winning a: a and b unlocked, c locked")
	}
	if got := p.FirstIncomplete(ids); got != 1 {
		t.Errorf("FirstIncomplete = %d, want 1", got)
	}
	p.RecordWin("b", time.Second, 10, false)
	p.RecordWin("c", time.Second, 10, false)
	if got := p.FirstIncomplete(ids); got != len(ids) {
		t.Errorf("FirstIncomplete = %d, want %d", got, len(ids))
	}
	// A level added in a later version, appended at the end, is the next one.
	more := append(ids, "d", "e")
	if !p.Unlocked(more, 3) || p.Unlocked(more, 4) {
		t.Error("new level after an update should be the next one")
	}
}

func TestTimesAndScores(t *testing.T) {
	p := New()
	p.AddPlayTime("a", 30*time.Second) // gave up
	p.AddPlayTime("a", 20*time.Second) // restarted
	if !p.HasProgress() {
		t.Error("play time is progress")
	}

	res := p.RecordWin("a", 40*time.Second, 100, true)
	if !res.FirstClear || res.NewBestTime || res.NewBestScore {
		t.Errorf("first win flags = %+v", res)
	}
	r := p.Record("a")
	if r.FirstClear() != 90*time.Second || r.Best() != 40*time.Second || r.BestScore != 100 || r.NoUndo {
		t.Errorf("after first win: %+v", r)
	}

	p.AddPlayTime("a", time.Hour) // ignored once completed
	res = p.RecordWin("a", 50*time.Second, 90, false)
	if res.FirstClear || res.NewBestTime || res.NewBestScore {
		t.Errorf("worse win flags = %+v", res)
	}
	r = p.Record("a")
	if r.FirstClear() != 90*time.Second || r.Best() != 40*time.Second || r.BestScore != 100 || !r.NoUndo {
		t.Errorf("after worse win: %+v", r)
	}

	res = p.RecordWin("a", 20*time.Second, 150, false)
	if !res.NewBestTime || !res.NewBestScore {
		t.Errorf("better win flags = %+v", res)
	}
	if r = p.Record("a"); r.FirstClear() != 90*time.Second || r.Best() != 20*time.Second {
		t.Errorf("first clear must never change: %+v", r)
	}

	p.RecordWin("b", time.Second, 7, false)
	if got := p.TotalScore(); got != 157 {
		t.Errorf("TotalScore = %d, want 157", got)
	}

	p.Settings.Language = "pt"
	p.ResetLevels()
	if p.HasProgress() || p.Settings.Language != "pt" {
		t.Error("ResetLevels must clear levels and keep settings")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "sub", "save.json"))
	p, err := s.Load()
	if err != nil || p.HasProgress() || p.Settings.ActionKey != ActionSpace {
		t.Fatalf("Load of missing file = %+v, %v", p, err)
	}
	p.Settings = Settings{Language: "pt", ActionKey: ActionZ}
	p.RecordWin("w01-l01", 12*time.Second, 300, false)
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Settings != p.Settings || got.Record("w01-l01") != p.Record("w01-l01") {
		t.Errorf("round trip: got %+v / %+v", got.Settings, got.Record("w01-l01"))
	}
	entries, _ := os.ReadDir(filepath.Dir(s.Path()))
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}

func TestStoreCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "save.json")
	for name, content := range map[string]string{
		"garbage":     "{not json",
		"future save": `{"version": 99}`,
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := NewStore(path).Read(); err == nil {
			t.Errorf("%s: Read accepted a bad file", name)
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s: Read changed the file: %v", name, err)
		}
		p, err := NewStore(path).Load()
		var ce *CorruptError
		if !errors.As(err, &ce) || p == nil || p.HasProgress() {
			t.Errorf("%s: Load = %v, %v; want fresh progress and CorruptError", name, p, err)
			continue
		}
		if data, _ := os.ReadFile(ce.Backup); string(data) != content {
			t.Errorf("%s: backup holds %q", name, data)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: corrupt file left in place", name)
		}
	}
}
