package generation

import (
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func carveLabyrinth(w *world.World, rng *rand.Rand) {
	start := world.Position{X: 1, Y: 1}

	visited := make([]bool, len(w.Tiles))

	visited[w.Index(start)] = true
	w.Set(start, world.Floor)

	stack := []world.Position{start}

	for len(stack) > 0 {
		current := stack[len(stack)-1]

		var candidates [4]world.Position
		count := 0

		for _, dir := range world.CardinalDirections {
			next := world.Position{
				X: current.X + dir.X*2,
				Y: current.Y + dir.Y*2,
			}

			if next.X <= 0 || next.X >= w.Width-1 ||
				next.Y <= 0 || next.Y >= w.Height-1 {
				continue
			}

			if visited[w.Index(next)] {
				continue
			}

			candidates[count] = next
			count++
		}

		if count == 0 {
			stack = stack[:len(stack)-1]
			continue
		}

		next := candidates[rng.Intn(count)]

		between := world.Position{
			X: (current.X + next.X) / 2,
			Y: (current.Y + next.Y) / 2,
		}

		w.Set(between, world.Floor)
		w.Set(next, world.Floor)

		visited[w.Index(next)] = true

		stack = append(stack, next)
	}
}
