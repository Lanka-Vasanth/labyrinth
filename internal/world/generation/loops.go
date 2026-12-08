package generation

import (
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func canCarveLoop(w *world.World, pos world.Position) bool {
	if w.At(pos) != world.Wall {
		return false
	}

	north := w.IsWalkable(world.Position{
		X: pos.X, Y: pos.Y - 1,
	})

	south := w.IsWalkable(world.Position{
		X: pos.X, Y: pos.Y + 1,
	})

	east := w.IsWalkable(world.Position{
		X: pos.X + 1, Y: pos.Y,
	})

	west := w.IsWalkable(world.Position{
		X: pos.X - 1, Y: pos.Y,
	})

	vertical := north && south && !east && !west
	horizontal := !north && !south && east && west

	return vertical || horizontal
}

func carveLoops(w *world.World, cfg LoopConfig, rng *rand.Rand) {
	if cfg.Chance == 0 {
		return
	}

	var candidates []world.Position

	for y := 1; y < w.Height-1; y++ {
		for x := 1; x < w.Width-1; x++ {
			pos := world.Position{X: x, Y: y}

			if canCarveLoop(w, pos) {
				candidates = append(candidates, pos)
			}
		}
	}

	rng.Shuffle(len(candidates), func(i int, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	for _, pos := range candidates {
		if rng.Float64() >= cfg.Chance {
			continue
		}

		if !canCarveLoop(w, pos) {
			continue
		}

		w.Set(pos, world.Floor)
	}
}
