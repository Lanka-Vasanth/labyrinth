package gameplay

import (
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type State struct {
	World   *world.World
	Players []*Player

	Config Config
	Phase  Phase

	TimeRemaining time.Duration
	Markers       []Marker

	Beams []world.BeamSegment
}

func NewState(w *world.World) *State {
	config := DefaultConfig()

	state := &State{
		World:         w,
		Players:       make([]*Player, 0, len(w.Spawns)),
		Config:        config,
		Phase:         PhasePlaying,
		TimeRemaining: config.GameDuration,
	}

	for i, spawn := range w.Spawns {
		state.Players = append(
			state.Players,
			NewPlayer(i, spawn),
		)
	}

	state.refreshOptics()

	return state
}

func (state *State) EscapedPlayerCount() int {
	count := 0

	for _, player := range state.Players {
		if player.Escaped {
			count++
		}
	}

	return count
}

func (state *State) AllPlayersEscaped() bool {
	total := len(state.Players)

	return total > 0 && state.EscapedPlayerCount() == total
}

func (state *State) PlayerByID(id int) *Player {
	for _, player := range state.Players {
		if player.ID == id {
			return player
		}
	}

	return nil
}

func (state *State) finish() {
	state.Phase = PhaseFinished
}

func (state *State) Update(dt time.Duration) {
	if state.Phase != PhasePlaying || dt <= 0 {
		return
	}

	if state.AllPlayersEscaped() {
		state.finish()
		return
	}

	state.TimeRemaining -= dt

	if state.TimeRemaining <= 0 {
		state.TimeRemaining = 0
		state.finish()
	}
}

func (state *State) MovePlayer(playerID int, input MoveInput, dt float64) {
	if state.Phase == PhaseFinished {
		return
	}

	player := state.PlayerByID(playerID)

	if player == nil || player.Escaped {
		return
	}

	movePlayer(state.World, player, input, dt)
}
