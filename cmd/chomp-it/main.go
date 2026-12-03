// Command chomp-it is a turn-based puzzle game for the terminal: cross every
// cell of the board, knowing that each cell turns to stone once you leave it.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/PatrickCarriello/chomp-it/internal/level"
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

	all, err := level.LoadAll(levels.FS)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chomp-it: loading levels:", err)
		os.Exit(1)
	}
	if err := ui.Run(all); err != nil {
		fmt.Fprintln(os.Stderr, "chomp-it:", err)
		os.Exit(1)
	}
}
