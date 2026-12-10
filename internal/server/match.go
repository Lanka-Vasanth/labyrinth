package server

import (
	"context"
	"log"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

type Match struct {
	state  *gameplay.State
	inputs map[int]gameplay.MoveInput
	tick   uint64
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

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			match.step()

			if match.state.Phase == gameplay.PhaseFinished {
				return
			}
		}
	}
}
