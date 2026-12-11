//go:build !js

package main

import (
	"flag"
	"log"

	"github.com/Lanka-Vasanth/labyrinth/internal/client"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	serverURL := flag.String("server", "", "WebSocket server URL")

	flag.Parse()

	var game *client.Game
	var err error

	if *serverURL == "" {
		game, err = client.NewGame()
	} else {
		game, err = client.NewOnlineGame(*serverURL)
	}

	if err != nil {
		log.Fatal(err)
	}

	if game.Network != nil {
		defer game.Network.Close()

		ebiten.SetRunnableOnUnfocused(true)
	}

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("LABYRINTH")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
