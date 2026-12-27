// Disc '83 is a German wall machine of 1983, rebuilt with play money.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/disc83/internal/sound"
	"github.com/vanvonvan/disc83/internal/speaker"
	"github.com/vanvonvan/disc83/internal/store"
	"github.com/vanvonvan/disc83/internal/ui"
)

// Version is set by the build.
var Version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v":
			fmt.Println("Disc '83", Version)
			return
		case "--help", "-h":
			fmt.Println("Disc '83: a German wall machine of 1983, with play money.")
			fmt.Println()
			fmt.Println("Run it with no options to play. Everything else is in its menu (Escape).")
			fmt.Println("  disc83 --version   show the version")
			return
		}
	}
	var st *store.Store
	var startErr error
	if path, err := store.Path(); err != nil {
		st = store.Fresh("")
		startErr = errors.New("There is no place to save your game, so nothing will be saved this time.")
	} else {
		st, startErr = store.Open(path)
	}
	ui.Version = Version
	eng := sound.New(1)
	var ears ui.Ears = eng
	if err := speaker.Start(eng, sound.Rate, "Disc '83"); err != nil {
		ears = nil // no sound device: play silently
	}
	if err := ebiten.RunGame(ui.NewApp(st, ears, startErr)); err != nil {
		fmt.Fprintln(os.Stderr, "Disc '83 stopped:", err)
		os.Exit(1)
	}
}
