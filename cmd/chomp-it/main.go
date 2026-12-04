// Command chomp-it is a turn-based puzzle game for the terminal: cross every
// cell of the board, knowing that each cell turns to stone once you leave it.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/save"
	"github.com/PatrickCarriello/chomp-it/internal/ui"
	"github.com/PatrickCarriello/chomp-it/levels"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// options are the command-line options. Each one must be documented in the
// man page, docs/chomp-it.6.
type options struct {
	version bool
	play    string
	reset   bool
}

func newFlags(o *options) *flag.FlagSet {
	fs := flag.NewFlagSet("chomp-it", flag.ExitOnError)
	fs.BoolVar(&o.version, "version", false, "print the version and exit")
	fs.StringVar(&o.play, "play", "", "play a single level `file` (for level designers): "+
		"R re-reads it from disk, nothing is saved")
	fs.BoolVar(&o.reset, "reset-progress", false,
		"erase the scores and times of every level, after asking (settings are kept)")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(),
			"Usage: chomp-it [options]\n\n"+
				"Cross every cell of the board. Each cell turns to stone once you leave it.\n"+
				"See chomp-it(6) for the rules and controls.\n\n"+
				"Options:\n")
		fs.PrintDefaults()
	}
	return fs
}

func main() {
	var o options
	_ = newFlags(&o).Parse(os.Args[1:]) // ExitOnError: never returns an error

	if o.version {
		fmt.Println("chomp-it", version)
		return
	}
	run := runGame
	switch {
	case o.reset:
		run = func() error {
			store, err := save.DefaultStore()
			if err != nil {
				return fmt.Errorf("finding the save directory: %w", err)
			}
			return resetProgress(store, os.Stdin, os.Stdout)
		}
	case o.play != "":
		run = func() error { return playLevel(o.play) }
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "chomp-it:", err)
		os.Exit(1)
	}
}

func runGame() error {
	all, err := level.LoadAll(levels.FS)
	if err != nil {
		return fmt.Errorf("loading levels: %w", err)
	}
	store, err := save.DefaultStore()
	if err != nil {
		return fmt.Errorf("finding the save directory: %w", err)
	}
	progress, err := store.Load()
	var corrupt *save.CorruptError
	if err != nil && !errors.As(err, &corrupt) {
		return fmt.Errorf("loading progress from %s: %w", store.Path(), err)
	}
	if err := ui.Run(all, progress, store); err != nil {
		return err
	}
	// Shown after the game, as the full-screen UI would hide it before.
	if corrupt != nil {
		fmt.Fprintln(os.Stderr, "chomp-it: warning:", corrupt)
	}
	return nil
}

// playLevel runs --play: one level file, re-read on every restart. It uses
// the player's settings (language) but never writes the save file.
func playLevel(path string) error {
	load := func() (*level.Level, error) {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return level.Parse(path, string(src))
	}
	settings := save.New().Settings
	if store, err := save.DefaultStore(); err == nil {
		if p, err := store.Read(); err == nil {
			settings = p.Settings
		}
	}
	app, err := ui.NewLevelTester(load, settings, time.Now)
	if err != nil {
		return err
	}
	return ui.RunApp(app)
}

// resetProgress runs --reset-progress: once the player answers yes on in, it
// erases the record of every level and keeps the settings.
func resetProgress(store *save.Store, in io.Reader, out io.Writer) error {
	p, err := store.Read()
	if err != nil {
		return fmt.Errorf("reading %s: %w", store.Path(), err)
	}
	if len(p.Levels) == 0 {
		fmt.Fprintln(out, "There is no progress to erase.")
		return nil
	}
	fmt.Fprintf(out, "Erase the scores and times of every level in %s?\n"+
		"Settings are kept. This cannot be undone. [y/N] ", store.Path())
	answer, _ := bufio.NewReader(in).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
	default:
		fmt.Fprintln(out, "Nothing was erased.")
		return nil
	}
	p.ResetLevels()
	if err := store.Save(p); err != nil {
		return fmt.Errorf("saving %s: %w", store.Path(), err)
	}
	fmt.Fprintln(out, "Progress erased.")
	return nil
}
