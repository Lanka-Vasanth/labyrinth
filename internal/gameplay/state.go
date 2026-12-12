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

	EscapeRemaining time.Duration
	Markers         []Marker

	Beams []world.BeamSegment
}

func NewState(w *world.World) *State {
	state := &State{
		World:   w,
		Players: make([]*Player, 0, len(w.Spawns)),
		Config:  DefaultConfig(),
		Phase:   PhaseExploration,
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

func (state *State) ActivatedSwitchCount() int {
	count := 0

	for _, sw := range state.World.Switches {
		if sw.Activated {
			count++
		}
	}

	return count
}

func (state *State) AllSwitchesActivated() bool {
	total := len(state.World.Switches)

	return total > 0 && state.ActivatedSwitchCount() == total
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

func (state *State) beginEscape() {
	if state.Phase != PhaseExploration {
		return
	}

	state.World.Exit.Unlocked = true

	state.Phase = PhaseEscape

	state.EscapeRemaining = state.Config.EscapeDuration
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
	if state.Phase != PhaseEscape || dt <= 0 {
		return
	}

	if state.AllPlayersEscaped() {
		state.finish()
		return
	}

	state.EscapeRemaining -= dt

	if state.EscapeRemaining <= 0 {
		state.EscapeRemaining = 0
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
