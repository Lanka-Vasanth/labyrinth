//go:build js && wasm

package main

import (
	"flag"
	"fmt"
	"log"
	"syscall/js"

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

	game.CopyRoomCode = copyRoomCode

	defer game.Network.Close()

	ebiten.SetRunnableOnUnfocused(true)

	if err := ebiten.RunGame(game); err != nil {
		log.Print(err)
	}

	if game.LeftRoom {
		game.Network.Close()

		js.Global().
			Get("location").
			Call("reload")
	}
}

func copyRoomCode(code string) <-chan error {
	result := make(chan error, 1)

	clipboard := js.Global().
		Get("navigator").
		Get("clipboard")

	if clipboard.IsUndefined() ||
		clipboard.IsNull() {
		result <- fmt.Errorf("clipboard unavailable")
		return result
	}

	var success js.Func
	var failure js.Func

	success = js.FuncOf(
		func(this js.Value, args []js.Value) any {
			result <- nil

			success.Release()
			failure.Release()

			return nil
		},
	)

	failure = js.FuncOf(
		func(this js.Value, args []js.Value) any {
			result <- fmt.Errorf("clipboard write failed")

			success.Release()
			failure.Release()

			return nil
		},
	)

	clipboard.Call("writeText", code).
		Call("then", success, failure)

	return result
}
