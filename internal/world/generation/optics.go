package generation

import (
	"fmt"
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

var opticalDirections = [...]world.Direction{
	world.North,
	world.East,
	world.South,
	world.West,
}

func pathsToExit(w *world.World) map[world.Position]world.Position {
	exit := w.Exit.Position

	parents := map[world.Position]world.Position{
		exit: exit,
	}

	queue := []world.Position{exit}

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, direction := range opticalDirections {
			next := current.Add(direction.Offset())

			if !w.IsWalkable(next) {
				continue
			}

			if _, visited := parents[next]; visited {
				continue
			}

			parents[next] = current
			queue = append(queue, next)
		}
	}

	return parents
}

func reconstructPath(start world.Position, exit world.Position, parents map[world.Position]world.Position) []world.Position {
	if _, ok := parents[start]; !ok {
		return nil
	}

	path := []world.Position{start}

	for current := start; current != exit; {
		current = parents[current]
		path = append(path, current)
	}

	return path
}

func directionBetween(from world.Position, to world.Position) world.Direction {
	for _, direction := range opticalDirections {
		if from.Add(direction.Offset()) == to {
			return direction
		}
	}

	panic("non-adjacent positions in optical path")
}

func mirrorsForPath(path []world.Position) []world.Mirror {
	var mirrors []world.Mirror

	for i := 1; i < len(path)-1; i++ {
		incoming := directionBetween(path[i-1], path[i])

		outgoing := directionBetween(path[i], path[i+1])

		if incoming == outgoing {
			continue
		}

		for _, orientation := range [...]world.MirrorOrientation{
			world.MirrorNE,
			world.MirrorES,
			world.MirrorSW,
			world.MirrorWN,
		} {
			reflected, ok := orientation.Reflect(incoming)

			if ok && reflected == outgoing {
				mirrors = append(
					mirrors,
					world.Mirror{
						Position:    path[i],
						Orientation: orientation,
					},
				)

				break
			}
		}
	}

	return mirrors
}

func placeOptics(w *world.World, rng *rand.Rand) error {
	parents := pathsToExit(w)

	reserved := make(map[world.Position]bool)

	reserved[w.Exit.Position] = true

	for _, spawn := range w.Spawns {
		reserved[spawn] = true
	}

	candidates := objectiveCandidates(w)

	rng.Shuffle(len(candidates), func(i int, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	for _, start := range candidates {
		if reserved[start] {
			continue
		}

		path := reconstructPath(start, w.Exit.Position, parents)

		if len(path) < 2 {
			continue
		}

		mirrors := mirrorsForPath(path)

		if len(mirrors) < 3 {
			continue
		}

		valid := true

		for _, mirror := range mirrors {
			if reserved[mirror.Position] || w.IsOccupied(mirror.Position) {
				valid = false
				break
			}
		}

		if !valid {
			continue
		}

		direction := directionBetween(path[0], path[1])

		w.Emitters = []world.Emitter{
			{
				Position:  start,
				Direction: direction,
			},
		}

		w.Mirrors = mirrors

		trace := w.TraceRay(start, direction)

		if !trace.HitExit {
			w.Emitters = nil
			w.Mirrors = nil
			continue
		}

		w.Emitters[0].Direction = opticalDirections[rng.Intn(4)]

		for i := range w.Mirrors {
			w.Mirrors[i].Orientation = world.MirrorOrientation(rng.Intn(4))
		}

		return nil
	}

	return fmt.Errorf("could not place a valid optical route")
}
