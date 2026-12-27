package server

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

const (
	maxRooms                 = 10
	maxConnections           = 80
	maxConcurrentGenerations = 2
)

type RoomManager struct {
	ctx context.Context

	mu    sync.Mutex
	rooms map[string]*Room

	connections     chan struct{}
	generationSlots chan struct{}
}

func NewRoomManager(ctx context.Context) *RoomManager {
	return &RoomManager{
		ctx:   ctx,
		rooms: make(map[string]*Room),

		connections: make(
			chan struct{},
			maxConnections,
		),

		generationSlots: make(
			chan struct{},
			maxConcurrentGenerations,
		),
	}
}

func generateRoomCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	code := make([]byte, 6)

	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}

		code[i] = alphabet[n.Int64()]
	}

	return string(code), nil
}

func (manager *RoomManager) Create(
	username string,
	maxPlayers int,
	cancel context.CancelFunc,
) (*Room, joinResult, error) {
	if maxPlayers < generation.MinPlayers ||
		maxPlayers > generation.MaxPlayers {
		return nil, joinResult{},
			fmt.Errorf("room capacity must be between 2 and 6")
	}

	manager.mu.Lock()
	defer manager.mu.Unlock()

	if err := manager.ctx.Err(); err != nil {
		return nil, joinResult{}, err
	}

	if len(manager.rooms) >= maxRooms {
		return nil, joinResult{}, fmt.Errorf(
			"Server is at room capacity. Try again later.",
		)
	}

	var code string

	for {
		generated, err := generateRoomCode()
		if err != nil {
			return nil, joinResult{}, err
		}

		if _, exists := manager.rooms[generated]; !exists {
			code = generated
			break
		}
	}

	room := newRoom(code, maxPlayers, manager.generationSlots)

	reply := make(chan joinResult, 1)

	room.handleJoin(joinCommand{
		username: username,
		cancel:   cancel,
		reply:    reply,
	})

	result := <-reply

	if result.err != nil {
		return nil, joinResult{}, result.err
	}

	manager.rooms[code] = room

	go func() {
		room.Run(manager.ctx)

		manager.mu.Lock()
		defer manager.mu.Unlock()

		if manager.rooms[code] == room {
			delete(manager.rooms, code)
		}
	}()

	return room, result, nil
}

func (manager *RoomManager) Join(
	ctx context.Context,
	code string,
	username string,
	cancel context.CancelFunc,
) (*Room, joinResult, error) {
	code = strings.ToUpper(strings.TrimSpace(code))

	manager.mu.Lock()
	room := manager.rooms[code]
	manager.mu.Unlock()

	if room == nil {
		return nil, joinResult{}, fmt.Errorf("room not found")
	}

	reply := make(chan joinResult, 1)

	if !room.submit(ctx, joinCommand{
		username: username,
		cancel:   cancel,
		reply:    reply,
	}) {
		return nil, joinResult{}, fmt.Errorf("room unavailable")
	}

	select {
	case result := <-reply:
		if result.err != nil {
			return nil, joinResult{}, result.err
		}

		return room, result, nil

	case <-room.done:
		return nil, joinResult{}, fmt.Errorf("room closed")
	}
}
