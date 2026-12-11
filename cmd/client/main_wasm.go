//go:build js && wasm

package main

import (
	"log"
	"syscall/js"

	"github.com/Lanka-Vasanth/labyrinth/internal/client"
	"github.com/hajimehoshi/ebiten/v2"
)

func serverURL() string {
	location := js.Global().Get("location")

	scheme := "ws"

	if location.Get("protocol").String() == "https:" {
		scheme = "wss"
	}

	host := location.Get("host").String()

	return scheme + "://" + host + "/ws"
}

func main() {
	game, err := client.NewOnlineGame(serverURL())
	if err != nil {
		log.Print(err)
		return
	}

	defer game.Network.Close()

	ebiten.SetRunnableOnUnfocused(true)

	if err := ebiten.RunGame(game); err != nil {
		log.Print(err)
	}
}
