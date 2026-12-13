package generation

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

var beamDirections = [...]world.Direction{
	world.North,
	world.East,
	world.South,
	world.West,
}

func pathsToExit(w *world.World, rng *rand.Rand) map[world.Position]world.Position {
	exit := w.Exit.Position

	parents := map[world.Position]world.Position{
		exit: exit,
	}

	var visit func(world.Position, world.Direction, bool)

	visit = func(
		current world.Position,
		incoming world.Direction,
		hasIncoming bool,
	) {
		directions := beamDirections

		rng.Shuffle(len(directions), func(i int, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		if hasIncoming {
			for i, direction := range directions {
				if direction == incoming {
					directions[0], directions[i] = directions[i], directions[0]
					break
				}
			}
		}

		for _, direction := range directions {
			if hasIncoming {
				if direction == incoming.Opposite() {
					continue
				}

				if direction != incoming && !w.CanPlaceObject(current) {
					continue
				}
			}

			next := current.Add(direction.Offset())

			if !w.IsWalkable(next) {
				continue
			}

			if _, visited := parents[next]; visited {
				continue
			}

			parents[next] = current

			visit(next, direction, true)
		}
	}

	visit(exit, world.North, false)

	return parents
}

func reconstructPath(
	start world.Position,
	exit world.Position,
	parents map[world.Position]world.Position,
) []world.Position {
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
	for _, direction := range beamDirections {
		if from.Add(direction.Offset()) == to {
			return direction
		}
	}

	panic("non-adjacent positions in beam path")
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

func tryPlacePuzzle(w *world.World, rng *rand.Rand) error {
	const targetRoutes = 3
	const minRouteLength = 60

	parents := pathsToExit(w, rng)

	reserved := make(map[world.Position]bool)
	reserved[w.Exit.Position] = true

	for _, spawn := range w.Spawns {
		reserved[spawn] = true
	}

	type candidate struct {
		position world.Position
		path     []world.Position
		score    int
	}

	var candidates []candidate

	exit := w.Exit.Position

	for _, position := range objectiveCandidates(w) {
		path := reconstructPath(position, exit, parents)

		if len(path) < 2 {
			continue
		}

		dx := math.Abs(float64(position.X - exit.X))
		dy := math.Abs(float64(position.Y - exit.Y))

		separation := int(dx) + int(dy)

		candidates = append(candidates, candidate{
			position: position,
			path:     path,
			score:    len(path) - 1 + separation,
		})
	}

	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] =
			candidates[j], candidates[i]
	})

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	var accepted []world.WinningRoute

	for _, candidate := range candidates {
		start := candidate.position

		if reserved[start] {
			continue
		}

		if _, ok := w.EmitterAt(start); ok {
			continue
		}

		if _, ok := w.MirrorAt(start); ok {
			continue
		}

		path := candidate.path

		if len(path)-1 < minRouteLength {
			continue
		}

		mirrors := mirrorsForPath(path)

		valid := true

		for _, mirror := range mirrors {
			if reserved[mirror.Position] || w.HasProp(mirror.Position) {
				valid = false
				break
			}

			if _, ok := w.EmitterAt(mirror.Position); ok {
				valid = false
				break
			}
		}

		if !valid {
			continue
		}

		oldEmitters := w.Emitters
		oldMirrors := w.Mirrors

		w.Emitters = append(
			append([]world.Emitter(nil), oldEmitters...),
			world.Emitter{
				Position:  start,
				Direction: directionBetween(path[0], path[1]),
			},
		)

		w.Mirrors = mergeMirrors(oldMirrors, mirrors)

		routes := w.EnumerateWinningRoutes()

		valid = len(routes) == len(accepted)+1 && preservesRoutes(accepted, routes)

		if valid && len(routes) == targetRoutes {
			valid = allRoutesHaveConflict(routes)
		}

		if valid {
			for _, route := range routes {
				if len(route.Segments) < minRouteLength {
					valid = false
					break
				}
			}
		}

		if !valid {
			w.Emitters = oldEmitters
			w.Mirrors = oldMirrors
			continue
		}

		accepted = routes

		if len(accepted) == targetRoutes {
			break
		}

	}

	if len(accepted) != targetRoutes {
		return fmt.Errorf("could only construct %d of %d winning routes", len(accepted), targetRoutes)
	}

	for i, route := range accepted {
		fmt.Printf(
			"Route %d: emitter=%v exit=%v length=%d mirrors=%d\n",
			i+1,
			w.Emitters[route.EmitterIndex].Position,
			w.Exit.Position,
			len(route.Segments),
			len(route.Mirrors),
		)
	}

	for i := range w.Emitters {
		w.Emitters[i].Active = false
		w.Emitters[i].Direction = beamDirections[rng.Intn(4)]
	}

	for i := range w.Mirrors {
		w.Mirrors[i].Orientation = world.MirrorOrientation(rng.Intn(4))
	}

	return nil
}

func placePuzzle(w *world.World, exitRNG *rand.Rand, puzzleRNG *rand.Rand) error {
	const maxExitCandidates = 8
	const attemptsPerExit = 4

	candidates := exitCandidates(w, exitRNG)

	if len(candidates) == 0 {
		return fmt.Errorf("no available exit positions")
	}

	var lastErr error

	for i, position := range candidates {
		if i >= maxExitCandidates {
			break
		}

		w.Exit = world.Exit{
			Position: position,
		}

		for attempt := 0; attempt < attemptsPerExit; attempt++ {
			w.Emitters = nil
			w.Mirrors = nil

			err := tryPlacePuzzle(w, puzzleRNG)
			if err == nil {
				return nil
			}

			lastErr = err
		}
	}

	w.Exit = world.Exit{}
	w.Emitters = nil
	w.Mirrors = nil

	return fmt.Errorf("Could not construct beam puzzle %w", lastErr)
}

func routesConflict(a world.WinningRoute, b world.WinningRoute) bool {
	for _, first := range a.Mirrors {
		for _, second := range b.Mirrors {
			if first.Index == second.Index && first.Orientation != second.Orientation {
				return true
			}
		}
	}
	return false
}

func allRoutesHaveConflict(routes []world.WinningRoute) bool {
	if len(routes) < 2 {
		return false
	}

	for i, route := range routes {
		conflict := false

		for j, other := range routes {
			if i == j {
				continue
			}

			if routesConflict(route, other) {
				conflict = true
				break
			}
		}

		if !conflict {
			return false
		}
	}

	return true
}

func mergeMirrors(existing []world.Mirror, additional []world.Mirror) []world.Mirror {
	merged := append([]world.Mirror(nil), existing...)

	positions := make(map[world.Position]bool)

	for _, mirror := range merged {
		positions[mirror.Position] = true
	}

	for _, mirror := range additional {
		if positions[mirror.Position] {
			continue
		}

		merged = append(merged, mirror)
		positions[mirror.Position] = true
	}

	return merged
}

func sameRoute(a world.WinningRoute, b world.WinningRoute) bool {
	if a.EmitterIndex != b.EmitterIndex ||
		a.Direction != b.Direction ||
		len(a.Segments) != len(b.Segments) {
		return false
	}

	for i := range a.Segments {
		if a.Segments[i] != b.Segments[i] {
			return false
		}
	}

	return true
}

func preservesRoutes(previous []world.WinningRoute, current []world.WinningRoute) bool {
	for _, old := range previous {
		found := false

		for _, candidate := range current {
			if sameRoute(old, candidate) {
				found = true
				break
			}
		}

		if !found {
			return false
		}
	}

	return true
}
