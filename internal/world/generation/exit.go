package generation

import (
	"math/rand"
	"sort"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func objectiveCandidates(w *world.World) []world.Position {
	var candidates []world.Position

	for _, pos := range w.WalkablePositions() {
		if w.CanPlaceObject(pos) {
			candidates = append(candidates, pos)
		}
	}

	return candidates
}

func exitCandidates(w *world.World, rng *rand.Rand) []world.Position {
	candidates := objectiveCandidates(w)

	minDistances := make(map[world.Position]int)

	for _, spawn := range w.Spawns {
		w.UpdateMinDistances(spawn, minDistances)
	}

	rng.Shuffle(len(candidates), func(i int, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	sort.SliceStable(candidates, func(i int, j int) bool {
		return minDistances[candidates[i]] > minDistances[candidates[j]]
	})

	return candidates
}
