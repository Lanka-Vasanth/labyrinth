package generation

import (
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func carveLabyrinth(w *world.World, rng *rand.Rand) {
	start := world.Position{X: 1, Y: 1}

	w.Set(start, world.Floor)

	stack := []world.Position{start}

	for len(stack) > 0 {
		current := stack[len(stack)-1]

		var candidates []world.Position

		for _, dir := range world.CardinalDirections {
			next := world.Position{
				X: current.X + dir.X*2,
				Y: current.Y + dir.Y*2,
			}

			if next.X <= 0 || next.X >= w.Width-1 ||
				next.Y <= 0 || next.Y >= w.Height-1 {
				continue
			}

			if w.At(next) == world.Wall {
				candidates = append(candidates, next)
			}
		}

		if len(candidates) == 0 {
			stack = stack[:len(stack)-1]
			continue
		}

		next := candidates[rng.Intn(len(candidates))]

		between := world.Position{
			X: (current.X + next.X) / 2,
			Y: (current.Y + next.Y) / 2,
		}

		w.Set(between, world.Floor)
		w.Set(next, world.Floor)

		stack = append(stack, next)
	}
}
