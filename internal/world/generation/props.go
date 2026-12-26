package generation

import (
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func randomPropPosition(w *world.World, prop world.Prop, rng *rand.Rand) (world.Position, bool) {
	def := prop.Definition()
	footprint := prop.Footprint()

	width := footprint.Width
	height := footprint.Height

	if def.RoomOnly {
		if len(w.Rooms) == 0 {
			return world.Position{}, false
		}

		room := w.Rooms[rng.Intn(len(w.Rooms))]

		if width > room.Width || height > room.Height {
			return world.Position{}, false
		}

		return world.Position{
			X: room.X + rng.Intn(room.Width-width+1),
			Y: room.Y + rng.Intn(room.Height-height+1),
		}, true
	}

	maxX := w.Width - width - 1
	maxY := w.Height - height - 1

	if maxX < 1 || maxY < 1 {
		return world.Position{}, false
	}

	return world.Position{
		X: 1 + rng.Intn(maxX),
		Y: 1 + rng.Intn(maxY),
	}, true
}

func placePropGroup(w *world.World, kinds []world.PropKind, count int, attempts int, protected []bool, rng *rand.Rand) {
	if len(kinds) == 0 {
		return
	}

	placed := 0

	for attempt := 0; attempt < attempts; attempt++ {
		if placed >= count {
			break
		}

		kind := kinds[rng.Intn(len(kinds))]
		def := kind.Definition()

		rotation := uint8(0)

		if !def.FixedOrientation {
			rotation = uint8(rng.Intn(4))
		}

		prop := world.Prop{
			Kind:        kind,
			Rotation:    rotation,
			VisualScale: def.VisualScale,
		}

		pos, ok := randomPropPosition(w, prop, rng)

		if !ok {
			continue
		}

		prop.Position = pos

		if def.Solid && overlapsProtectedPath(w, prop, protected) {
			continue
		}

		if !w.PlaceProp(prop) {
			continue
		}

		if def.Solid && !w.IsConnected() {
			w.RemoveLastProp()
			continue
		}

		placed++
	}
}

func placeProps(w *world.World, cfg PropConfig, solid bool, protected []bool, rng *rand.Rand) {
	var kinds []world.PropKind

	for _, kind := range world.PropKinds() {
		if kind.Definition().Solid == solid {
			kinds = append(kinds, kind)
		}
	}

	count := cfg.DecorativeCount

	if solid {
		count = cfg.SolidCount
	}

	placePropGroup(w, kinds, count, cfg.Attempts, protected, rng)
}

func overlapsProtectedPath(w *world.World, prop world.Prop, protected []bool) bool {
	if len(protected) == 0 {
		return false
	}

	footprint := prop.Footprint()

	for y := footprint.Y; y < footprint.Y+footprint.Height; y++ {
		for x := footprint.X; x < footprint.X+footprint.Width; x++ {
			pos := world.Position{X: x, Y: y}

			if w.InBounds(pos) && protected[w.Index(pos)] {
				return true
			}
		}
	}

	return false
}
