package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type Marker struct {
	OwnerID   int
	Position  world.Position
	Direction Direction
}

func (state *State) PlacedMarkerCount(playerID int) int {
	count := 0

	for _, marker := range state.Markers {
		if marker.OwnerID == playerID {
			count++
		}
	}

	return count
}

func (state *State) RemainingMarkers(playerID int) int {
	return max(0, state.Config.MarkerLimit-state.PlacedMarkerCount(playerID))
}

func (state *State) CanPlaceMarker(pos world.Position) bool {
	if !state.World.IsWalkable(pos) {
		return false
	}

	if pos == state.World.Exit.Position {
		return false
	}

	if _, ok := state.World.SwitchAt(pos); ok {
		return false
	}

	if _, ok := state.World.EmitterAt(pos); ok {
		return false
	}

	if _, ok := state.World.MirrorAt(pos); ok {
		return false
	}

	if state.World.GroundBatteryAt(pos) != nil {
		return false
	}

	for _, marker := range state.Markers {
		if marker.Position == pos {
			return false
		}
	}

	return true
}

func (state *State) PlaceMarker(playerID int) bool {
	if state.Phase == PhaseFinished {
		return false
	}

	player := state.PlayerByID(playerID)

	if player == nil || player.Escaped {
		return false
	}

	if state.RemainingMarkers(playerID) <= 0 {
		return false
	}

	pos := world.Position{
		X: int(math.Floor(player.X)),
		Y: int(math.Floor(player.Y)),
	}

	if !state.CanPlaceMarker(pos) {
		return false
	}

	state.Markers = append(state.Markers, Marker{
		OwnerID:   player.ID,
		Position:  pos,
		Direction: player.Facing,
	})

	return true
}

func (state *State) retrieveMarker(player *Player) bool {
	nearestIndex := -1
	nearestDistance := math.Inf(1)

	for i, marker := range state.Markers {
		if marker.OwnerID != player.ID {
			continue
		}

		distance := distanceToTile(
			player,
			marker.Position,
		)

		if distance > state.Config.InteractionRange {
			continue
		}

		if distance < nearestDistance {
			nearestIndex = i
			nearestDistance = distance
		}
	}

	if nearestIndex == -1 {
		return false
	}

	state.Markers = append(
		state.Markers[:nearestIndex],
		state.Markers[nearestIndex+1:]...,
	)

	return true
}
