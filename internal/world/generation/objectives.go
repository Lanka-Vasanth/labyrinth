package generation

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func objectiveCandidates(w *world.World) []world.Position {
	reserved := make(map[world.Position]bool)

	for _, pos := range w.Spawns {
		reserved[pos] = true
	}

	candidates := make([]world.Position, 0)

	for _, pos := range w.WalkablePositions() {
		if w.IsOccupied(pos) {
			continue
		}

		if reserved[pos] {
			continue
		}

		candidates = append(candidates, pos)
	}

	return candidates
}

func updateMinDistances(w *world.World,
	origin world.Position,
	candidates []world.Position,
	minDistances map[world.Position]int,
) {
	distances := w.DistancesFrom(origin)

	for _, pos := range candidates {
		distance, reachable := distances[pos]

		if !reachable {
			continue
		}

		previous, exists := minDistances[pos]

		if !exists || distance < previous {
			minDistances[pos] = distance
		}
	}
}

func selectDistantPosition(
	candidates []world.Position,
	minDistances map[world.Position]int,
	rng *rand.Rand,
) (world.Position, []world.Position) {
	sort.SliceStable(candidates, func(i, j int) bool {
		return minDistances[candidates[i]] >
			minDistances[candidates[j]]
	})

	poolSize := len(candidates) / 5

	if poolSize < 1 {
		poolSize = 1
	}

	index := rng.Intn(poolSize)
	selected := candidates[index]

	candidates[index] = candidates[len(candidates)-1]
	candidates = candidates[:len(candidates)-1]

	return selected, candidates
}

func placeExit(w *world.World, rng *rand.Rand) error {
	candidates := objectiveCandidates(w)

	if len(candidates) == 0 {
		return fmt.Errorf("no avilabale exit positons")
	}

	minDistances := make(map[world.Position]int)

	for _, spawn := range w.Spawns {
		updateMinDistances(w, spawn, candidates, minDistances)
	}

	position, _ := selectDistantPosition(candidates, minDistances, rng)

	w.Exit = world.Exit{
		Position: position,
	}

	return nil
}
