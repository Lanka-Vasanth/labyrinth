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

func (manager *RoomManager) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	select {
	case manager.connections <- struct{}{}:
		defer func() {
			<-manager.connections
		}()

	default:
		http.Error(
			w,
			"Server is at connection capacity",
			http.StatusServiceUnavailable,
		)

		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()

	conn.SetReadLimit(4096)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	var request protocol.ClientMessage

	readCtx, stopRead := context.WithTimeout(ctx, 30*time.Second)

	err = wsjson.Read(readCtx, conn, &request)
	stopRead()

	if err != nil {
		return
	}

	var room *Room
	var result joinResult

	switch request.Type {
	case protocol.TypeCreateRoom:
		room, result, err = manager.Create(
			request.Username,
			request.MaxPlayers,
			cancel,
		)

	case protocol.TypeJoinRoom:
		room, result, err = manager.Join(
			ctx,
			request.RoomCode,
			request.Username,
			cancel,
		)

	default:
		sendConnectionError(
			ctx,
			conn,
			"expected create_room or join_room",
		)
		return
	}

	if err != nil {
		sendConnectionError(ctx, conn, err.Error())
		return
	}

	playerID := result.playerID

	defer func() {
		room.submit(
			context.Background(),
			leaveCommand{playerID: playerID},
		)

		log.Printf("Player %d disconnected from room: %s", playerID, room.code)
	}()

	log.Printf("Player %d connected room: %s", playerID, room.code)

	writerDone := make(chan struct{})

	go func() {
		defer close(writerDone)
		defer cancel()

		writeLoop(ctx, conn, result.messages)
	}()

	go monitorConnection(ctx, conn, cancel)
	room.readLoop(ctx, conn, playerID)

	cancel()
	<-writerDone
}

func (room *Room) readLoop(ctx context.Context, conn *websocket.Conn, playerID int) {
	const (
		messagesPerSecond = 60.0
		messageBurst      = 120.0
	)

	tokens := messageBurst
	lastRefill := time.Now()

	for {
		var message protocol.ClientMessage

		if err := wsjson.Read(ctx, conn, &message); err != nil {
			return
		}

		now := time.Now()
		tokens = min(
			messageBurst,
			tokens+now.Sub(lastRefill).Seconds()*messagesPerSecond,
		)

		lastRefill = now

		if tokens < 1 {
			log.Printf(
				"Message rate limit exceeded: room=%s player=%d",
				room.code,
				playerID,
			)
			return
		}

		tokens--

		switch message.Type {
		case protocol.TypeStartMatch,
			protocol.TypeReturnToLobby,
			protocol.TypeInput,
			protocol.TypeInteract,
			protocol.TypePlaceMarker,
			protocol.TypeRotate:
			if !room.submit(ctx, inputCommand{
				playerID: playerID,
				message:  message,
			}) {
				return
			}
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

func sendConnectionError(ctx context.Context, conn *websocket.Conn, message string) {
	writeCtx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	wsjson.Write(
		writeCtx,
		conn,
		protocol.ServerMessage{
			Type:  protocol.TypeError,
			Error: message,
		},
	)
}

func monitorConnection(
	ctx context.Context,
	conn *websocket.Conn,
	cancel context.CancelFunc,
) {
	const (
		heartbeatInterval = 20 * time.Second
		heartbeatTimeout  = 10 * time.Second
	)

	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			pingCtx, stopPing := context.WithTimeout(
				ctx,
				heartbeatTimeout,
			)

			err := conn.Ping(pingCtx)

			stopPing()

			if err != nil {
				cancel()
				return
			}
		}
	}
}
