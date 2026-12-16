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

		Switches:  slices.Clone(world.Switches),
		Emitters:  slices.Clone(world.Emitters),
		Mirrors:   slices.Clone(world.Mirrors),
		Batteries: slices.Clone(world.Batteries),
		Exit:      world.Exit,
		Key:       world.Key,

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

	if len(data.Switches) != len(w.Spawns) {
		return nil, fmt.Errorf("invalid switch count")
	}

	seenSwitchOwners := make(map[int]bool)

	for _, receiver := range data.Switches {
		if receiver.OwnerSlot < 0 ||
			receiver.OwnerSlot >= len(w.Spawns) ||
			seenSwitchOwners[receiver.OwnerSlot] {
			return nil, fmt.Errorf(
				"invalid switch owner: %d",
				receiver.OwnerSlot,
			)
		}

		if !w.CanPlaceObject(receiver.Position) {
			return nil, fmt.Errorf(
				"invalid switch position: %v",
				receiver.Position,
			)
		}

		seenSwitchOwners[receiver.OwnerSlot] = true

		w.Switches = append(w.Switches, receiver)
	}

	if len(data.Batteries) != len(w.Spawns) {
		return nil, fmt.Errorf("invalid battery count")
	}

	seenSlots := make(map[int]bool)

	for _, battery := range data.Batteries {
		if battery.OwnerSlot < 0 ||
			battery.OwnerSlot >= len(w.Spawns) ||
			seenSlots[battery.OwnerSlot] {
			return nil, fmt.Errorf(
				"invalid battery owner: %d",
				battery.OwnerSlot,
			)
		}

		switch battery.Location {
		case world.BatteryGround:
			if !w.CanPlaceObject(battery.Position) {
				return nil, fmt.Errorf(
					"invalid battery position: %v",
					battery.Position,
				)
			}
		case world.BatteryCarried:

		case world.BatteryInserted:
			if _, ok := w.EmitterAt(battery.Position); !ok {
				return nil, fmt.Errorf(
					"battery inserted into missing emitter",
				)
			}

			if w.InsertedBatteryAt(battery.Position) != nil {
				return nil, fmt.Errorf(
					"multiple batteries in emitter",
				)
			}

		default:
			return nil, fmt.Errorf("invalid battery location")
		}

		seenSlots[battery.OwnerSlot] = true

		w.Batteries = append(w.Batteries, battery)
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

	w.Key = data.Key

	return w, nil
}
