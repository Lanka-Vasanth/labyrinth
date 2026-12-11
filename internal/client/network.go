package client

import (
	"context"
	"fmt"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Network struct {
	conn   *websocket.Conn
	ctx    context.Context
	cancel context.CancelFunc

	incoming chan protocol.Snapshot
	outgoing chan protocol.ClientMessage
}

func Connect(url string) (*Network, protocol.ServerMessage, error) {
	ctx, cancel := context.WithCancel(context.Background())

	dialCtx, stopDial := context.WithTimeout(ctx, 5*time.Second)

	conn, _, err := websocket.Dial(dialCtx, url, nil)
	stopDial()

	if err != nil {
		cancel()
		return nil, protocol.ServerMessage{}, err
	}

	conn.SetReadLimit(1024 * 1024)

	network := &Network{
		conn:   conn,
		ctx:    ctx,
		cancel: cancel,

		incoming: make(chan protocol.Snapshot, 1),
		outgoing: make(chan protocol.ClientMessage, 64),
	}

	var welcome protocol.ServerMessage

	readCtx, stopRead := context.WithTimeout(ctx, 5*time.Second)

	err = wsjson.Read(readCtx, conn, &welcome)
	stopRead()

	if err != nil {
		network.Close()
		return nil, protocol.ServerMessage{}, err
	}

	if welcome.Type != protocol.TypeWelcome ||
		welcome.PlayerID == nil ||
		welcome.World == nil ||
		welcome.Snapshot == nil {
		network.Close()

		return nil, protocol.ServerMessage{}, fmt.Errorf("INVALID WELCOME MESSAGE")
	}

	go network.readLoop()
	go network.writeLoop()

	return network, welcome, nil
}

func (network *Network) Close() {
	network.cancel()
	network.conn.CloseNow()
}

func (network *Network) Done() <-chan struct{} {
	return network.ctx.Done()
}

func (network *Network) Send(message protocol.ClientMessage) bool {
	select {
	case <-network.ctx.Done():
		return false
	default:
	}

	select {
	case network.outgoing <- message:
		return true

	default:
		network.cancel()
		return false
	}
}

func (network *Network) readLoop() {
	defer network.cancel()

	for {
		var message protocol.ServerMessage

		if err := wsjson.Read(network.ctx, network.conn, &message); err != nil {
			return
		}

		if message.Type != protocol.TypeSnapshot || message.Snapshot == nil {
			continue
		}

		snapshot := *message.Snapshot

		select {
		case network.incoming <- snapshot:

		default:
			select {
			case <-network.incoming:
			default:
			}

			select {
			case network.incoming <- snapshot:
			default:
			}
		}
	}
}

func (network *Network) writeLoop() {
	defer network.cancel()

	for {
		select {
		case <-network.ctx.Done():
			return

		case message := <-network.outgoing:
			ctx, cancel := context.WithTimeout(network.ctx, 5*time.Second)

			err := wsjson.Write(ctx, network.conn, message)

			cancel()

			if err != nil {
				return
			}
		}
	}
}
