package generation

import (
	"fmt"
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func spawnCandidates(w *world.World) []world.Position {
	candidates := make([]world.Position, 0)

	regionWidth := w.Width / 4
	regionHeight := w.Height / 4

	for _, pos := range w.WalkablePositions() {
		if w.IsOccupied(pos) {
			continue
		}

		nearLeft := pos.X < regionWidth
		nearRight := pos.X >= w.Width-regionWidth

		nearTop := pos.Y < regionHeight
		nearBottom := pos.Y >= w.Height-regionHeight

		if (nearLeft || nearRight) &&
			(nearTop || nearBottom) {
			candidates = append(candidates, pos)
		}
	}

	return candidates
}

func placeSpawns(w *world.World, count int, rng *rand.Rand) error {
	if count <= 0 {
		return fmt.Errorf("Invalid spawn count")
	}

	candidates := spawnCandidates(w)

	if len(candidates) < count {
		return fmt.Errorf("not enough spawn candidates")
	}

	spawns := make([]world.Position, 0, count)

	rng.Shuffle(len(candidates), func(i int, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	minDistances := make(map[world.Position]int)

	for len(spawns) < count {
		best := candidates[0]

		if len(spawns) > 0 {
			for _, pos := range candidates {
				if minDistances[pos] > minDistances[best] {
					best = pos
				}
			}
		}

		spawns = append(spawns, best)

		if len(spawns) == count {
			break
		}

		distances := w.DistancesFrom(best)

		for _, pos := range candidates {
			distance, reachable := distances[pos]
			if !reachable {
				return fmt.Errorf("Unreachable spawn candidate")
			}

			previous, exists := minDistances[pos]

			if !exists || distance < previous {
				minDistances[pos] = distance
			}
		}
	}

	w.Spawns = spawns

	return nil
}
