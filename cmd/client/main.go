package main

import (
	"log"

	"github.com/Lanka-Vasanth/labyrinth/internal/client"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	game, err := client.NewGame()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(960, 720)
	ebiten.SetWindowTitle("LABYRINTH")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
