// Command chomp-it is a turn-based puzzle game for the terminal: cross every
// cell of the board, knowing that each cell turns to stone once you leave it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/PatrickCarriello/chomp-it/internal/level"
	"github.com/PatrickCarriello/chomp-it/internal/save"
	"github.com/PatrickCarriello/chomp-it/internal/ui"
	"github.com/PatrickCarriello/chomp-it/levels"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			"Usage: chomp-it [options]\n\n"+
				"Cross every cell of the board. Each cell turns to stone once you leave it.\n\n"+
				"Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("chomp-it", version)
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "chomp-it:", err)
		os.Exit(1)
	}
}

func run() error {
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
