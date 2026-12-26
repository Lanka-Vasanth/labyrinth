package server

import (
	"slices"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

type matchAction struct {
	playerID int
	kind     protocol.MessageType
}

type Match struct {
	id     uint64
	state  *gameplay.State
	inputs map[int]gameplay.MoveInput
	tick   uint64

	pendingActions []matchAction
}

func NewMatch(cfg generation.Config) (*Match, error) {
	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	return &Match{
		state:  gameplay.NewState(world),
		inputs: make(map[int]gameplay.MoveInput),
	}, nil
}

func (match *Match) SetInput(playerID int, input gameplay.MoveInput) {
	if match.state.PlayerByID(playerID) == nil {
		return
	}

	match.inputs[playerID] = input
}

func (match *Match) queueAction(playerID int, kind protocol.MessageType) {
	if !match.state.Phase.Playable() {
		return
	}

	if match.state.PlayerByID(playerID) == nil {
		return
	}

	const maxActionsPerPlayer = 4

	count := 0

	for _, action := range match.pendingActions {
		if action.playerID == playerID {
			count++
		}
	}

	if count >= maxActionsPerPlayer {
		return
	}

	match.pendingActions = append(
		match.pendingActions,
		matchAction{
			playerID: playerID,
			kind:     kind,
		},
	)
}

func (match *Match) Interact(playerID int) bool {
	return match.state.Interact(playerID)
}

func (match *Match) PlaceMarker(playerID int) bool {
	return match.state.PlaceMarker(playerID)
}

func (match *Match) Rotate(playerID int) bool {
	return match.state.Rotate(playerID)
}

func (match *Match) step() {
	actions := match.pendingActions
	match.pendingActions = nil

	if match.state.Phase == gameplay.PhaseFinished {
		return
	}

	match.tick++

	phase := match.state.Phase

	match.state.Update(gameplay.TickDuration)

	if match.state.Phase != phase ||
		!match.state.Phase.Playable() {
		return
	}

	match.state.BeginMovementTick()

	for _, player := range match.state.Players {
		input := match.inputs[player.ID]

		match.state.MovePlayer(player.ID, input, gameplay.TickDuration.Seconds())
	}

	match.state.ResolveKeySnatch()

	for _, action := range actions {
		if match.state.Phase != phase {
			break
		}

		switch action.kind {
		case protocol.TypeInteract:
			match.Interact(action.playerID)

		case protocol.TypePlaceMarker:
			match.PlaceMarker(action.playerID)

		case protocol.TypeRotate:
			match.Rotate(action.playerID)
		}
	}
}

func (match *Match) snapshot() protocol.Snapshot {
	state := match.state

	snapshot := protocol.Snapshot{
		MatchID: match.id,
		Tick:    match.tick,

		Players: make(
			[]protocol.PlayerSnapshot,
			0,
			len(match.state.Players),
		),

		Switches:  slices.Clone(state.World.Switches),
		Emitters:  slices.Clone(state.World.Emitters),
		Mirrors:   slices.Clone(state.World.Mirrors),
		Batteries: slices.Clone(state.World.Batteries),
		Exit:      state.World.Exit,
		Markers:   slices.Clone(state.Markers),
		Key:       state.World.Key,

		WinnerSlot:     state.WinnerSlot,
		SnatchCooldown: state.SnatchCooldown,
		SnatchSequence: state.SnatchSequence,
		LastSnatchFrom: state.LastSnatchFrom,
		LastSnatchTo:   state.LastSnatchTo,

		Phase:              state.Phase,
		TimeRemaining:      state.TimeRemaining,
		KeyRevealRemaining: state.KeyRevealRemaining,
	}

	for _, player := range match.state.Players {
		snapshot.Players = append(
			snapshot.Players,
			protocol.PlayerSnapshot{
				ID:     player.ID,
				Slot:   player.Slot,
				X:      player.X,
				Y:      player.Y,
				Facing: player.Facing,
			},
		)
	}

	return snapshot
}
