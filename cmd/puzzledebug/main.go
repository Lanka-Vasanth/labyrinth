package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

func main() {
	players := flag.Int(
		"players",
		2,
		"number of players",
	)

	seed := flag.Int64(
		"seed",
		96,
		"world generation seed",
	)

	route := flag.Int(
		"route",
		0,
		"intended route to visualize (0 = all)",
	)

	output := flag.String(
		"out",
		"puzzle-debug.svg",
		"output SVG file",
	)

	shortcuts := flag.Int(
		"shortcuts",
		5,
		"maximum shortcut reflections (-1 disables analysis)",
	)

	flag.Parse()

	cfg := generation.ConfigForPlayers(*players)
	cfg.Seed = *seed

	data, err := generation.PuzzleDebugSVG(
		cfg,
		*route,
		*shortcuts,
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(
		*output,
		data,
		0o644,
	); err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"Puzzle visualization written to %s\n",
		*output,
	)
}
