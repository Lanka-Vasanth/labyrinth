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

	approaches := make(map[world.Position]int)

	for _, pos := range candidates {
		for _, direction := range world.CardinalDirections {
			next := pos.Add(direction)

			if w.IsWalkable(next) {
				approaches[pos]++
			}
		}
	}

	minDistances := make(map[world.Position]int)

	for _, spawn := range w.Spawns {
		w.UpdateMinDistances(spawn, minDistances)
	}

	rng.Shuffle(len(candidates), func(i int, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	sort.SliceStable(candidates, func(i, j int) bool {
		a := candidates[i]
		b := candidates[j]

		scoreA := minDistances[a] + approaches[a]*8
		scoreB := minDistances[b] + approaches[b]*8

		return scoreA > scoreB
	})

	return candidates
}
