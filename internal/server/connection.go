package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func (match *Match) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()

	conn.SetReadLimit(4096)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	reply := make(chan joinResult, 1)

	if !match.submit(ctx, joinCommand{
		reply: reply,
	}) {
		return
	}

	var result joinResult

	select {
	case result = <-reply:
	case <-match.done:
		return
	}

	if !result.ok {
		conn.Close(
			websocket.StatusPolicyViolation,
			"match unavailable or full",
		)

		return
	}

	playerID := result.playerID

	defer func() {
		match.submit(
			context.Background(),
			leaveCommand{playerID: playerID},
		)

		log.Printf("Player %d disconnected", playerID)
	}()

	log.Printf("Player %d connected", playerID)

	writeCtx, stopWrite := context.WithTimeout(
		ctx,
		5*time.Second,
	)

	err = wsjson.Write(
		writeCtx,
		conn,
		protocol.ServerMessage{
			Type:     protocol.TypeWelcome,
			PlayerID: &playerID,
		},
	)

	stopWrite()

	if err != nil {
		return
	}

	writerDone := make(chan struct{})

	go func() {
		defer close(writerDone)
		defer cancel()

		writeLoop(ctx, conn, result.messages)
	}()

	match.readLoop(ctx, conn, playerID)

	cancel()
	<-writerDone
}

func (match *Match) readLoop(ctx context.Context, conn *websocket.Conn, playerID int) {
	for {
		var message protocol.ClientMessage

		if err := wsjson.Read(ctx, conn, &message); err != nil {
			return
		}

		switch message.Type {
		case protocol.TypeInput, protocol.TypeInteract, protocol.TypePlaceMarker:
			if !match.submit(ctx, inputCommand{
				playerID: playerID,
				message:  message,
			}) {
				return
			}
		default:
			// IGNORE UNSUPORTED MESAGE TYPES
		}
	}
}

func writeLoop(ctx context.Context, conn *websocket.Conn, messages <-chan protocol.ServerMessage) {
	for {
		select {
		case <-ctx.Done():
			return

		case message, ok := <-messages:
			if !ok {
				return
			}

			writeCtx, cancel := context.WithTimeout(
				ctx,
				5*time.Second,
			)

			err := wsjson.Write(
				writeCtx,
				conn,
				message,
			)

			cancel()

			if err != nil {
				return
			}
		}
	}
}
