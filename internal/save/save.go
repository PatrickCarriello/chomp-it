// Package save keeps the player's progress and settings between sessions.
//
// Progress refers to levels by their stable id, never by position, so a save
// stays valid when new levels are added in later versions.
package save

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Version is the current save format; bump it and migrate in Load when the
// format changes.
const Version = 1

// Action keys the player can choose for the special action.
const (
	ActionSpace = "space"
	ActionF     = "f"
	ActionZ     = "z"
)

// ActionKeys lists the choices for Settings.ActionKey, in display order.
var ActionKeys = []string{ActionSpace, ActionF, ActionZ}

// Colour themes.
const (
	ThemeDark  = "dark"
	ThemeLight = "light"
	ThemeMono  = "mono"
)

// Themes lists the choices for Settings.Theme, in display order.
var Themes = []string{ThemeDark, ThemeLight, ThemeMono}

// Settings are the player's options.
type Settings struct {
	// Language is a language code; empty means "detect from the system".
	Language  string `json:"language,omitempty"`
	ActionKey string `json:"action_key"`
	// Theme is one of Themes; empty means ThemeDark.
	Theme string `json:"theme,omitempty"`
}

// LevelRecord is what the player achieved on one level.
type LevelRecord struct {
	Completed bool `json:"completed"`
	// PlayedMS adds up the time of every attempt until the first win.
	PlayedMS int64 `json:"played_ms,omitempty"`
	// FirstClearMS is the total time it took to win the first time
	// (PlayedMS frozen at the first win). It never changes afterwards.
	FirstClearMS int64 `json:"first_clear_ms,omitempty"`
	// BestMS is the fastest single winning attempt.
	BestMS    int64 `json:"best_ms,omitempty"`
	BestScore int   `json:"best_score,omitempty"`
	// NoUndo is true once the level was won without using the undo.
	NoUndo bool `json:"no_undo,omitempty"`
}

// FirstClear returns the time of the first win.
func (r LevelRecord) FirstClear() time.Duration { return ms(r.FirstClearMS) }

// Best returns the fastest winning attempt.
func (r LevelRecord) Best() time.Duration { return ms(r.BestMS) }

func ms(n int64) time.Duration { return time.Duration(n) * time.Millisecond }

// Progress is everything that is saved.
type Progress struct {
	Version  int                     `json:"version"`
	Settings Settings                `json:"settings"`
	Levels   map[string]*LevelRecord `json:"levels"`
}

// New returns an empty progress with default settings.
func New() *Progress {
	return &Progress{
		Version:  Version,
		Settings: Settings{ActionKey: ActionSpace},
		Levels:   map[string]*LevelRecord{},
	}
}

// Record returns the record of level id (a zero record if never played).
func (p *Progress) Record(id string) LevelRecord {
	if r := p.Levels[id]; r != nil {
		return *r
	}
	return LevelRecord{}
}

func (p *Progress) record(id string) *LevelRecord {
	r := p.Levels[id]
	if r == nil {
		r = &LevelRecord{}
		p.Levels[id] = r
	}
	return r
}

// HasProgress reports whether any level was played.
func (p *Progress) HasProgress() bool {
	for _, r := range p.Levels {
		if r.Completed || r.PlayedMS > 0 {
			return true
		}
	}
	return false
}

// ResetLevels forgets every level record but keeps the settings.
func (p *Progress) ResetLevels() { p.Levels = map[string]*LevelRecord{} }

// FirstIncomplete returns the index in ids of the first level not completed,
// or len(ids) if all are.
func (p *Progress) FirstIncomplete(ids []string) int {
	for i, id := range ids {
		if !p.Record(id).Completed {
			return i
		}
	}
	return len(ids)
}

// Unlocked reports whether level ids[i] can be played: it was completed
// before, or it is the first level not completed yet.
func (p *Progress) Unlocked(ids []string, i int) bool {
	return p.Record(ids[i]).Completed || i == p.FirstIncomplete(ids)
}

// TotalScore adds up the best score of every level.
func (p *Progress) TotalScore() int {
	total := 0
	for _, r := range p.Levels {
		total += r.BestScore
	}
	return total
}

// AddPlayTime counts the time of an attempt that did not win towards the
// level's first-clear time. Once the level is completed it does nothing.
func (p *Progress) AddPlayTime(id string, d time.Duration) {
	if d <= 0 || p.Record(id).Completed {
		return
	}
	p.record(id).PlayedMS += d.Milliseconds()
}

// WinResult tells what a win changed.
type WinResult struct {
	FirstClear   bool
	NewBestTime  bool
	NewBestScore bool
	Record       LevelRecord
}

// RecordWin stores a winning attempt of d, worth points.
func (p *Progress) RecordWin(id string, d time.Duration, points int, undoUsed bool) WinResult {
	r := p.record(id)
	res := WinResult{}
	n := d.Milliseconds()
	if !r.Completed {
		r.Completed = true
		r.PlayedMS += n
		r.FirstClearMS = r.PlayedMS
		res.FirstClear = true
	}
	if r.BestMS == 0 || n < r.BestMS {
		r.BestMS = n
		res.NewBestTime = !res.FirstClear
	}
	if points > r.BestScore {
		r.BestScore = points
		res.NewBestScore = !res.FirstClear
	}
	if !undoUsed {
		r.NoUndo = true
	}
	res.Record = *r
	return res
}

// Store reads and writes the progress file.
type Store struct{ path string }

// NewStore uses the file at path.
func NewStore(path string) *Store { return &Store{path} }

// DefaultStore uses the user's config directory: ~/.config/chomp-it on
// Linux, %AppData%\chomp-it on Windows, ~/Library/Application Support/chomp-it
// on macOS.
func DefaultStore() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	return NewStore(filepath.Join(dir, "chomp-it", "save.json")), nil
}

// Path returns the file used by the store.
func (s *Store) Path() string { return s.path }

// CorruptError is returned by Load when the file could not be read as a save.
// The bad file is kept aside at Backup and a fresh progress is returned.
type CorruptError struct {
	Backup string
	Err    error
}

func (e *CorruptError) Error() string {
	return fmt.Sprintf("save file was unreadable (%v); kept a copy at %s and started over", e.Err, e.Backup)
}

func (e *CorruptError) Unwrap() error { return e.Err }

// Load reads the progress. A missing file gives a fresh progress and no
// error. An unreadable one is moved aside and gives a fresh progress with a
// *CorruptError, so the game can still start.
func (s *Store) Load() (*Progress, error) {
	p, err := s.Read()
	var bad *badFileError
	if !errors.As(err, &bad) {
		return p, err
	}
	backup := s.path + ".corrupt"
	if rerr := os.Rename(s.path, backup); rerr != nil {
		return nil, fmt.Errorf("save file is unreadable (%v) and could not be moved aside: %w", bad.err, rerr)
	}
	return New(), &CorruptError{Backup: backup, Err: bad.err}
}

// badFileError is a save file that exists but cannot be used.
type badFileError struct{ err error }

func (e *badFileError) Error() string { return "unreadable save file: " + e.err.Error() }

// Read reads the progress without changing anything on disk: a missing file
// gives a fresh progress; an unreadable one gives an error.
func (s *Store) Read() (*Progress, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return nil, err
	}
	p := New()
	if err := json.Unmarshal(data, p); err != nil {
		return nil, &badFileError{err}
	}
	if p.Version > Version {
		return nil, &badFileError{fmt.Errorf("format version %d is newer than this game (%d)", p.Version, Version)}
	}
	if p.Levels == nil {
		p.Levels = map[string]*LevelRecord{}
	}
	if p.Settings.ActionKey == "" {
		p.Settings.ActionKey = ActionSpace
	}
	p.Version = Version
	return p, nil
}

// Save writes the progress atomically: a crash never leaves a half-written
// file.
func (s *Store) Save(p *Progress) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".save-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}
