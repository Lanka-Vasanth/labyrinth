//go:build !js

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

	var game *client.Game
	var err error

	if *serverURL == "" {
		game, err = client.NewGame()
	} else {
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

		game, err = client.NewOnlineGame(*serverURL, request)
	}

	if err != nil {
		log.Fatal(err)
	}

	if game.Network != nil {
		defer game.Network.Close()

		ebiten.SetRunnableOnUnfocused(true)
	}

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("Monkey Business")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
