package server

import (
	"context"
	"slices"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

type joinCommand struct {
	reply chan joinResult
}

type joinResult struct {
	playerID int
	messages <-chan protocol.ServerMessage
	welcome  protocol.ServerMessage
	ok       bool
}

type leaveCommand struct {
	playerID int
}

type inputCommand struct {
	playerID int
	message  protocol.ClientMessage
}

type Match struct {
	state  *gameplay.State
	inputs map[int]gameplay.MoveInput
	tick   uint64

	commands chan any
	clients  map[int]chan protocol.ServerMessage
	done     chan struct{}
}

func NewMatch(cfg generation.Config) (*Match, error) {
	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	return &Match{
		state:    gameplay.NewState(world),
		inputs:   make(map[int]gameplay.MoveInput),
		commands: make(chan any, 64),
		clients:  make(map[int]chan protocol.ServerMessage),
		done:     make(chan struct{}),
	}, nil
}

func (match *Match) SetInput(playerID int, input gameplay.MoveInput) {
	if match.state.PlayerByID(playerID) == nil {
		return
	}

	match.inputs[playerID] = input
}

func (match *Match) Interact(playerID int) bool {
	return match.state.Interact(playerID)
}

func (match *Match) PlaceMarker(playerID int) bool {
	return match.state.PlaceMarker(playerID)
}

func (match *Match) step() {
	if match.state.Phase == gameplay.PhaseFinished {
		return
	}

	match.tick++

	match.state.Update(gameplay.TickDuration)

	if match.state.Phase == gameplay.PhaseFinished {
		return
	}

	for _, player := range match.state.Players {
		input := match.inputs[player.ID]

		match.state.MovePlayer(player.ID, input, gameplay.TickDuration.Seconds())
	}
}

func (match *Match) Run(ctx context.Context) {
	ticker := time.NewTicker(gameplay.TickDuration)
	defer ticker.Stop()

	defer func() {
		for _, messages := range match.clients {
			close(messages)
		}

		close(match.done)
	}()

	const snapshotRate = 20
	const snapshotInterval = gameplay.TickRate / snapshotRate

	for {
		select {
		case <-ctx.Done():
			return

		case command := <-match.commands:
			match.handleCommand(command)

		case <-ticker.C:
			if match.state.Phase == gameplay.PhaseFinished {
				continue
			}

			match.step()

			if match.state.Phase == gameplay.PhaseFinished {
				match.broadcastSnapshot()
				return
			}

			if match.tick%uint64(snapshotInterval) == 0 {
				match.broadcastSnapshot()
			}
		}
	}
}

func (match *Match) submit(ctx context.Context, command any) bool {
	select {
	case <-ctx.Done():
		return false
	case <-match.done:
		return false
	default:
	}

	select {
	case match.commands <- command:
		return true
	case <-ctx.Done():
		return false
	case <-match.done:
		return false
	}
}

func (match *Match) handleJoin(command joinCommand) {
	if match.state.Phase == gameplay.PhaseFinished {
		command.reply <- joinResult{}
		return
	}

	for _, player := range match.state.Players {
		if _, connected := match.clients[player.ID]; connected {
			continue
		}

		messages := make(chan protocol.ServerMessage, 8)

		match.clients[player.ID] = messages

		playerID := player.ID
		worldData := protocol.NewWorldData(match.state)
		snapshot := match.snapshot()

		command.reply <- joinResult{
			playerID: player.ID,
			messages: messages,
			ok:       true,

			welcome: protocol.ServerMessage{
				Type:     protocol.TypeWelcome,
				PlayerID: &playerID,
				World:    &worldData,
				Snapshot: &snapshot,
			},
		}

		return
	}

	command.reply <- joinResult{}
}

func (match *Match) handleLeave(command leaveCommand) {
	messages, ok := match.clients[command.playerID]

	if !ok {
		return
	}

	delete(match.inputs, command.playerID)
	delete(match.clients, command.playerID)

	close(messages)
}

func (match *Match) handleCommand(command any) {
	switch command := command.(type) {
	case joinCommand:
		match.handleJoin(command)
	case leaveCommand:
		match.handleLeave(command)

	case inputCommand:
		if _, connected := match.clients[command.playerID]; !connected {
			return
		}

		switch command.message.Type {
		case protocol.TypeInput:
			match.SetInput(
				command.playerID,
				command.message.Input,
			)
		case protocol.TypeInteract:
			match.Interact(command.playerID)
		case protocol.TypePlaceMarker:
			match.PlaceMarker(command.playerID)
		}
	}
}

func (match *Match) snapshot() protocol.Snapshot {
	state := match.state

	snapshot := protocol.Snapshot{
		Tick: match.tick,

		Players: make(
			[]protocol.PlayerSnapshot,
			0,
			len(match.state.Players),
		),

		Switches: slices.Clone(state.World.Switches),
		Exit:     state.World.Exit,
		Markers:  slices.Clone(state.Markers),

		Phase:           state.Phase,
		EscapeRemaining: state.EscapeRemaining,
	}

	for _, player := range match.state.Players {
		snapshot.Players = append(
			snapshot.Players,
			protocol.PlayerSnapshot{
				ID:      player.ID,
				X:       player.X,
				Y:       player.Y,
				Facing:  player.Facing,
				Escaped: player.Escaped,
			},
		)
	}

	return snapshot
}

func (match *Match) broadcastSnapshot() {
	snapshot := match.snapshot()

	message := protocol.ServerMessage{
		Type:     protocol.TypeSnapshot,
		Snapshot: &snapshot,
	}

	for _, messages := range match.clients {
		select {
		case messages <- message:
		default:
			select {
			case <-messages:
			default:
			}

			select {
			case messages <- message:
			default:
			}
		}
	}
}
