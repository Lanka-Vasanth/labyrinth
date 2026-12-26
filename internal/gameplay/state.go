package gameplay

import (
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type State struct {
	World   *world.World
	Players []*Player

	Config             Config
	Phase              Phase
	KeyRevealRemaining time.Duration

	WinnerSlot     int
	SnatchCooldown time.Duration
	SnatchSequence uint64
	LastSnatchFrom int
	LastSnatchTo   int

	TimeRemaining time.Duration
	Markers       []Marker

	Beams []world.BeamSegment
}

func NewState(w *world.World) *State {
	config := DefaultConfig()

	state := &State{
		World:          w,
		Players:        make([]*Player, 0, len(w.Spawns)),
		Config:         config,
		Phase:          PhasePuzzle,
		WinnerSlot:     -1,
		LastSnatchFrom: -1,
		LastSnatchTo:   -1,
		TimeRemaining:  config.GameDuration,
	}

	for i, spawn := range w.Spawns {
		state.Players = append(
			state.Players,
			NewPlayer(i, spawn),
		)
	}

	state.refreshBeams()

	return state
}

func (state *State) PlayerByID(id int) *Player {
	for _, player := range state.Players {
		if player.ID == id {
			return player
		}
	}

	return nil
}

func (state *State) finish(winnerSlot int) {
	state.WinnerSlot = winnerSlot
	state.Phase = PhaseFinished
	state.Beams = nil
}

func (state *State) Update(dt time.Duration) {
	if state.Phase == PhaseFinished || dt <= 0 {
		return
	}

	if state.Phase == PhaseKeyReveal {
		state.KeyRevealRemaining = max(0, state.KeyRevealRemaining-dt)

		if state.KeyRevealRemaining == 0 {
			state.completeKeyReveal()
		}

		return

		state.World.Exit.Unlocked = true

		state.SnatchCooldown = 0
		state.KeyRevealRemaining = 0

		state.Phase = PhaseKeyRace
	}

	state.TimeRemaining -= dt

	if state.TimeRemaining <= 0 {
		state.TimeRemaining = 0
		state.finish(-1)
		return
	}

	if state.Phase == PhasePuzzle && state.World.AllSwitchesActive() {
		state.beginKeyRace()
	}

	if state.SnatchCooldown > 0 {
		state.SnatchCooldown -= dt

		if state.SnatchCooldown < 0 {
			state.SnatchCooldown = 0
		}
	}
}

func (state *State) PlayerBySlot(slot int) *Player {
	for _, player := range state.Players {
		if player.Slot == slot {
			return player
		}
	}

	return nil
}

func (state *State) MovePlayer(playerID int, input MoveInput, dt float64) {
	if !state.Phase.Playable() {
		return
	}

	player := state.PlayerByID(playerID)

	if player == nil {
		return
	}

	movePlayer(state.World, player, input, dt)
}

func (state *State) BeginMovementTick() {
	for _, player := range state.Players {
		player.previousX = player.X
		player.previousY = player.Y
	}
}
