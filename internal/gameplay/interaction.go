package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func distanceToTile(player *Player, pos world.Position) float64 {
	x := float64(pos.X) + 0.5
	y := float64(pos.Y) + 0.5

	return math.Hypot(
		player.X-x,
		player.Y-y,
	)
}

func (state *State) escapePlayer(player *Player) bool {
	if !state.World.Exit.Unlocked {
		return false
	}

	distance := distanceToTile(player, state.World.Exit.Position)

	if distance > state.Config.InteractionRange {
		return false
	}

	player.Escaped = true

	if state.AllPlayersEscaped() {
		state.finish()
	}

	return true
}

func (state *State) Interact(playerID int) bool {
	if state.Phase == PhaseFinished {
		return false
	}

	player := state.PlayerByID(playerID)

	if player == nil || player.Escaped {
		return false
	}

	emitter, mirror := state.OpticalTarget(player)
	if emitter != nil {
		state.toggleEmitter(emitter)
		return true
	}

	if mirror != nil {
		return false
	}

	if state.escapePlayer(player) {
		return true
	}

	return state.retrieveMarker(player)
}
