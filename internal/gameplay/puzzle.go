package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func (state *State) PuzzleTarget(player *Player) (*world.Emitter, *world.Mirror) {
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

func (state *State) interactEmitter(player *Player, emitter *world.Emitter) bool {
	battery := state.World.BatteryForSlot(player.Slot)

	if battery == nil {
		return false
	}

	inserted := state.World.InsertedBatteryAt(emitter.Position)

	if inserted != nil && inserted.OwnerSlot == player.Slot {
		inserted.Location = world.BatteryCarried
		inserted.Position = world.Position{}

		state.refreshBeams()

		return true
	}

	if battery.Location != world.BatteryCarried {
		return false
	}

	if inserted != nil {
		inserted.Location = world.BatteryCarried
		inserted.Position = world.Position{}

		inserted.ReplacementCount++
		inserted.LastReplacedBySlot = player.Slot
	}

	battery.Location = world.BatteryInserted
	battery.Position = emitter.Position

	state.refreshBeams()

	return true
}

func (state *State) Rotate(playerID int) bool {
	if state.Phase != PhasePuzzle || state.World.AllSwitchesActive() {
		return false
	}

	player := state.PlayerByID(playerID)

	if player == nil {
		return false
	}

	emitter, mirror := state.PuzzleTarget(player)

	switch {
	case emitter != nil:
		emitter.Rotate()

	case mirror != nil:
		mirror.Rotate()

	default:
		return false
	}

	state.refreshBeams()

	return true
}

func (state *State) refreshBeams() {
	if state.Phase != PhasePuzzle {
		state.Beams = nil
		return
	}

	trace := state.World.TraceActiveEmitters()

	state.Beams = trace.Segments

	for _, hit := range trace.Hits {
		reciever := &state.World.Switches[hit.SwitchIndex]

		if reciever.OwnerSlot == hit.OwnerSlot {
			reciever.Active = true
		}
	}

	if state.World.AllSwitchesActive() {
		state.beginKeyRace()
	}
}
