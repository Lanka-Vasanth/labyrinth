//go:build js && wasm

package main

import (
	"flag"
	"log"

	"github.com/Lanka-Vasanth/labyrinth/internal/client"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	serverURL := flag.String("server", "", "WebSocket server URL")

	username := flag.String("name", "Player", "Player username")

	roomCode := flag.String("room", "", "Room code to join")

	maxPlayers := flag.Int("players", 3, "Maximum players in a new room")

	flag.Parse()

	if *serverURL == "" {
		log.Print("WebSocket server URL is required")
		return
	}

	request := protocol.ClientMessage{
		Username: *username,
	}

	if *roomCode == "" {
		request.Type = protocol.TypeCreateRoom
		request.MaxPlayers = *maxPlayers
	} else {
		request.Type = protocol.TypeJoinRoom
		request.RoomCode = *roomCode
	}

	game, err := client.NewOnlineGame(*serverURL, request)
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
