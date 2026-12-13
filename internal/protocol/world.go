package protocol

import (
	"fmt"
	"slices"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func NewWorldData(state *gameplay.State) WorldData {
	world := state.World

	return WorldData{
		Width:  world.Width,
		Height: world.Height,

		Tiles: slices.Clone(world.Tiles),
		Rooms: slices.Clone(world.Rooms),
		Props: slices.Clone(world.Props),

		Spawns: slices.Clone(world.Spawns),

		Emitters: slices.Clone(world.Emitters),
		Mirrors:  slices.Clone(world.Mirrors),
		Exit:     world.Exit,

		Config: state.Config,
	}
}

func (data WorldData) BuildWorld() (*world.World, error) {
	if data.Width <= 0 || data.Height <= 0 {
		return nil, fmt.Errorf("INVALID WORLD DIMENSIONS")
	}

	if len(data.Tiles) != data.Width*data.Height {
		return nil, fmt.Errorf("INVALID TILE COUNT")
	}

	w := world.New(data.Width, data.Height)

	copy(w.Tiles, data.Tiles)

	w.Rooms = slices.Clone(data.Rooms)
	w.Spawns = slices.Clone(data.Spawns)

	if !w.CanPlaceObject(data.Exit.Position) {
		return nil, fmt.Errorf(
			"invalid exit position: %v",
			data.Exit.Position,
		)
	}

	w.Exit = data.Exit

	for _, emitter := range data.Emitters {
		if !w.CanPlaceObject(emitter.Position) {
			return nil, fmt.Errorf(
				"invalid emitter position: %v",
				emitter.Position,
			)
		}

		w.Emitters = append(w.Emitters, emitter)
	}

	for _, mirror := range data.Mirrors {
		if !w.CanPlaceObject(mirror.Position) {
			return nil, fmt.Errorf(
				"invalid mirror position: %v",
				mirror.Position,
			)
		}

		w.Mirrors = append(w.Mirrors, mirror)
	}

	validKinds := world.PropKinds()

	for _, prop := range data.Props {
		if !slices.Contains(validKinds, prop.Kind) {
			return nil, fmt.Errorf(
				"invalid prop kind: %d",
				prop.Kind,
			)
		}

		if !w.PlaceProp(prop) {
			return nil, fmt.Errorf(
				"could not reconstruct prop at %v",
				prop.Position,
			)
		}
	}

	return w, nil
}
