package generation

import (
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func countEntrances(w *world.World, room world.Room) int {
	count := 0

	for _, y := range []int{room.Y - 1, room.Y + room.Height} {
		inOpening := false

		for x := room.X; x < room.X+room.Width; x++ {
			open := w.IsWalkable(world.Position{X: x, Y: y})

			if open && !inOpening {
				count++
			}

			inOpening = open
		}
	}

	for _, x := range []int{room.X - 1, room.X + room.Width} {
		inOpening := false

		for y := room.Y; y < room.Y+room.Height; y++ {
			open := w.IsWalkable(world.Position{X: x, Y: y})

			if open && !inOpening {
				count++
			}

			inOpening = open
		}
	}

	return count
}

func carveRoom(w *world.World, room world.Room) {
	for y := room.Y; y < room.Y+room.Height; y++ {
		for x := room.X; x < room.X+room.Width; x++ {
			w.Set(
				world.Position{X: x, Y: y},
				world.Floor,
			)
		}
	}
}

func carveRooms(
	w *world.World,
	cfg RoomConfig,
	rng *rand.Rand,
) {
	occupiedArea := 0
	maxArea := int(float64(w.Width*w.Height) * cfg.MaxCoverage)

	for attempt := 0; attempt < cfg.Attempts; attempt++ {
		if len(w.Rooms) >= cfg.Count {
			break
		}

		width := cfg.MinWidth +
			rng.Intn(cfg.MaxWidth-cfg.MinWidth+1)

		height := cfg.MinHeight +
			rng.Intn(cfg.MaxHeight-cfg.MinHeight+1)

		if width > w.Width-2 || height > w.Height-2 {
			continue
		}

		room := world.Room{
			X:      1 + rng.Intn(w.Width-width-1),
			Y:      1 + rng.Intn(w.Height-height-1),
			Width:  width,
			Height: height,
		}

		if occupiedArea+room.Area() > maxArea {
			continue
		}

		overlaps := false

		for _, existing := range w.Rooms {
			if room.Intersects(existing, cfg.MinSpacing) {
				overlaps = true
				break
			}
		}

		if overlaps {
			continue
		}

		if countEntrances(w, room) < cfg.MinEntrances {
			continue
		}

		carveRoom(w, room)

		w.Rooms = append(w.Rooms, room)
		occupiedArea += room.Area()
	}
}
