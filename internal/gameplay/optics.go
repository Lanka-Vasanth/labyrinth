package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func (state *State) opticalTarget(player *Player) (*world.Emitter, *world.Mirror) {
	var emitter *world.Emitter
	var mirror *world.Mirror

	nearestDistance := math.Inf(1)

	for i := range state.World.Emitters {
		candidate := &state.World.Emitters[i]

		distance := distanceToTile(player, candidate.Position)

		if distance > state.Config.InteractionRange {
			continue
		}

		if distance < nearestDistance {
			nearestDistance = distance
			emitter = candidate
			mirror = nil
		}
	}

	for i := range state.World.Mirrors {
		candidate := &state.World.Mirrors[i]

		distance := distanceToTile(player, candidate.Position)

		if distance > state.Config.InteractionRange {
			continue
		}

		if distance < nearestDistance {
			nearestDistance = distance
			emitter = nil
			mirror = candidate
		}
	}

	return emitter, mirror
}

func (state *State) toggleEmitter(emitter *world.Emitter) {
	emitter.Active = !emitter.Active

	state.refreshOptics()
}

func (state *State) Rotate(playerID int) bool {
	if state.Phase == PhaseFinished {
		return false
	}

	player := state.PlayerByID(playerID)

	if player == nil || player.Escaped {
		return false
	}

	emitter, mirror := state.opticalTarget(player)

	switch {
	case emitter != nil:
		emitter.Rotate()

	case mirror != nil:
		mirror.Rotate()

	default:
		return false
	}

	state.refreshOptics()

	return true
}

func (state *State) refreshOptics() {
	trace := state.World.TraceActiveEmitters()

	state.Beams = trace.Segments

	if trace.HitExit {
		state.World.Exit.Unlocked = true
	}
}
