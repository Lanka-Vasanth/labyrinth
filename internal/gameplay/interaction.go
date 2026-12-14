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

	if state.pickupBattery(player) {
		return true
	}

	emitter, mirror := state.PuzzleTarget(player)

	if emitter != nil {
		return state.interactEmitter(player, emitter)
	}

	if mirror != nil {
		return false
	}

	if state.escapePlayer(player) {
		return true
	}

	return state.retrieveMarker(player)
}

func (state *State) pickupBattery(player *Player) bool {
	battery := state.World.BatteryForSlot(player.Slot)

	if battery == nil || battery.Location != world.BatteryGround {
		return false
	}

	if distanceToTile(player, battery.Position) > state.Config.InteractionRange {
		return false
	}

	battery.Location = world.BatteryCarried
	battery.Position = world.Position{}

	return true
}
