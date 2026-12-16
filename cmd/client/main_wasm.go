//go:build js && wasm

package main

import (
	"log"

	"github.com/Lanka-Vasanth/labyrinth/internal/client"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	game, err := client.NewGame()
	if err != nil {
		log.Print(err)
		return
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Print(err)
	}
}
