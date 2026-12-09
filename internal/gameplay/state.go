package gameplay

import "github.com/Lanka-Vasanth/labyrinth/internal/world"

type State struct {
	World   *world.World
	Players []*Player
}

func NewState(w *world.World) *State {
	state := &State{
		World:   w,
		Players: make([]*Player, 0, len(w.Spawns)),
	}

	for i, spawn := range w.Spawns {
		player := NewPlayer(i, spawn)

		state.Players = append(
			state.Players,
			player,
		)
	}

	return state
}
