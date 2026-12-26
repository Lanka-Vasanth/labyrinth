package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func playerTile(player *Player) world.Position {
	return world.Position{
		X: int(math.Floor(player.X)),
		Y: int(math.Floor(player.Y)),
	}
}

func (state *State) HasKey(player *Player) bool {
	return player != nil &&
		state.World.Key.Location == world.KeyCarried &&
		state.World.Key.CarrierSlot == player.Slot
}

func (state *State) findKeyPosition() (world.Position, bool) {
	w := state.World

	if len(state.Players) == 0 {
		return world.Position{}, false
	}

	distances := make(
		[]map[world.Position]int,
		0,
		len(state.Players),
	)

	for _, player := range state.Players {
		distances = append(
			distances,
			w.DistancesFrom(playerTile(player)),
		)
	}

	exitDistances := make(map[world.Position]int)

	for _, approach := range w.Neighbors(w.Exit.Position) {
		w.UpdateMinDistances(approach, exitDistances)
	}

	var best world.Position
	bestScore := math.Inf(-1)
	found := false

	for _, pos := range w.WalkablePositions() {
		if !w.CanPlaceObject(pos) {
			continue
		}

		occupied := false

		for _, marker := range state.Markers {
			if marker.Position == pos {
				occupied = true
				break
			}
		}

		if occupied {
			continue
		}

		minDistance := math.MaxInt
		maxDistance := 0
		reachable := true

		for _, playerDistances := range distances {
			distance, exists := playerDistances[pos]

			if !exists || distance <= 1 {
				reachable = false
				break
			}

			minDistance = min(minDistance, distance)
			maxDistance = max(maxDistance, distance)
		}

		if !reachable {
			continue
		}

		exitDistance, exists := exitDistances[pos]

		if !exists {
			continue
		}

		spread := maxDistance - minDistance
		neighbors := len(w.Neighbors(pos))

		score := float64(minDistance)*3 -
			float64(spread)*2 +
			float64(exitDistance)*0.75

		if neighbors >= 3 {
			score += 8
		}

		if neighbors == 1 {
			score -= 15
		}

		if score > bestScore {
			best = pos
			bestScore = score
			found = true
		}
	}

	return best, found
}

func (state *State) beginKeyRace() {
	if state.Phase != PhasePuzzle {
		return
	}

	position, found := state.findKeyPosition()

	if !found {
		return
	}

	state.World.Key = world.Key{
		Location:    world.KeyGround,
		Position:    position,
		CarrierSlot: -1,
	}

	state.KeyRevealRemaining = KeyRevealDuration
	state.Phase = PhaseKeyReveal
}

func (state *State) completeKeyReveal() {
	if state.Phase != PhaseKeyReveal {
		return
	}

	state.World.Batteries = nil
	state.Beams = nil

	state.World.Exit.Unlocked = true

	state.SnatchCooldown = 0
	state.KeyRevealRemaining = 0

	state.Phase = PhaseKeyRace
}

func (state *State) pickupKey(player *Player) bool {
	if state.Phase != PhaseKeyRace {
		return false
	}

	key := &state.World.Key

	if key.Location != world.KeyGround {
		return false
	}

	if distanceToTile(player, key.Position) > state.Config.InteractionRange {
		return false
	}

	key.Location = world.KeyCarried
	key.CarrierSlot = player.Slot
	key.Position = world.Position{}

	state.SnatchCooldown = state.Config.KeySnatchCooldown

	return true
}

func sweptContactDistance(a *Player, b *Player) float64 {
	rx := a.previousX - b.previousX
	ry := a.previousY - b.previousY

	vx := (a.X - a.previousX) - (b.X - b.previousX)
	vy := (a.Y - a.previousY) - (b.Y - b.previousY)

	speedSquared := vx*vx + vy*vy

	if speedSquared < 1e-12 {
		return math.Hypot(rx, ry)
	}

	t := -(rx*vx + ry*vy) / speedSquared
	t = max(0.0, min(1.0, t))

	return math.Hypot(rx+vx*t, ry+vy*t)
}

func canSnatchKey(challenger, carrier *Player) bool {
	const epsilon = 1e-6

	dx := challenger.X - challenger.previousX
	dy := challenger.Y - challenger.previousY

	cx := carrier.X - carrier.previousX
	cy := carrier.Y - carrier.previousY

	challengerSpeed := math.Hypot(dx, dy)
	carrierSpeed := math.Hypot(cx, cy)

	if sweptContactDistance(challenger, carrier) > PlayerRadius*2 {
		return false
	}

	if challengerSpeed < epsilon {
		if carrierSpeed < epsilon {
			return false
		}

		rx := carrier.previousX - challenger.previousX
		ry := carrier.previousY - challenger.previousY

		return rx*cx+ry*cy < 0
	}

	if carrierSpeed < epsilon {
		return true
	}

	dot := (dx*cx + dy*cy) / (challengerSpeed * carrierSpeed)

	return dot <= 0.25
}

func (state *State) ResolveKeySnatch() {
	if state.Phase != PhaseKeyRace || state.SnatchCooldown > 0 {
		return
	}

	key := &state.World.Key

	if key.Location != world.KeyCarried {
		return
	}

	carrier := state.PlayerBySlot(key.CarrierSlot)

	if carrier == nil {
		return
	}

	var challenger *Player
	bestDistance := math.Inf(1)

	for _, player := range state.Players {
		if player.Slot == carrier.Slot {
			continue
		}

		if !canSnatchKey(player, carrier) {
			continue
		}

		distance := sweptContactDistance(player, carrier)

		if challenger == nil ||
			distance < bestDistance ||
			(distance == bestDistance && player.Slot < challenger.Slot) {
			challenger = player
			bestDistance = distance
		}
	}

	if challenger == nil {
		return
	}

	state.LastSnatchFrom = carrier.Slot
	state.LastSnatchTo = challenger.Slot
	state.SnatchSequence++

	key.CarrierSlot = challenger.Slot

	state.SnatchCooldown = state.Config.KeySnatchCooldown
}
