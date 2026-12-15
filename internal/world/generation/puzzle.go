package generation

import (
	"fmt"
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

var beamDirections = [...]world.Direction{
	world.North,
	world.East,
	world.South,
	world.West,
}

type puzzleRoute struct {
	path    []world.Position
	mirrors []world.Mirror
}

func buildBeamPath(
	w *world.World,
	start world.Position,
	reserved []bool,
	targetLength int,
	rng *rand.Rand,
) []world.Position {
	visited := make([]bool, len(w.Tiles))

	path := []world.Position{start}
	visited[w.Index(start)] = true

	current := start

	var previous world.Direction
	hasPrevious := false

	for len(path)-1 < targetLength {
		directions := beamDirections

		rng.Shuffle(len(directions), func(i int, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		if hasPrevious && rng.Float64() < 0.70 {
			for i, direction := range directions {
				if direction == previous {
					directions[0], directions[i] = directions[i], directions[0]
					break
				}
			}
		}

		advanced := false

		for _, direction := range directions {
			offset := direction.Offset()

			between := current.Add(offset)
			next := between.Add(offset)

			if next.X <= 0 || next.X >= w.Width-1 ||
				next.Y <= 0 || next.Y >= w.Height-1 {
				continue
			}

			betweenIndex := w.Index(between)
			nextIndex := w.Index(next)

			if reserved[betweenIndex] ||
				reserved[nextIndex] ||
				visited[betweenIndex] ||
				visited[nextIndex] {
				continue
			}

			path = append(path, between, next)

			visited[betweenIndex] = true
			visited[nextIndex] = true

			current = next
			previous = direction
			hasPrevious = true
			advanced = true

			break
		}

		if !advanced {
			break
		}
	}

	return path
}

func routeScore(path []world.Position, mirrors []world.Mirror) int {
	if len(path) < 2 {
		return 0
	}

	minX, maxX := path[0].X, path[0].X
	minY, maxY := path[0].Y, path[0].Y

	for _, pos := range path {
		minX = min(minX, pos.X)
		maxX = max(maxX, pos.X)

		minY = min(minY, pos.Y)
		maxY = max(maxY, pos.Y)
	}

	start := path[0]
	end := path[len(path)-1]

	separation := absInt(start.X-end.X) + absInt(start.Y-end.Y)

	coverage := (maxX - minX) + (maxY - minY)

	return (len(path)-1)*3 + coverage*2 + separation - len(mirrors)*2
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

func constructPuzzleRoutes(w *world.World, playerCount int, rng *rand.Rand) ([]puzzleRoute, []bool, error) {
	const networkAttempts = 12
	const candidatesPerRoute = 64

	var starts []world.Position

	for y := 1; y < w.Height-1; y += 2 {
		for x := 1; x < w.Width-1; x += 2 {
			starts = append(starts, world.Position{
				X: x,
				Y: y,
			})
		}
	}

	targetLength := len(starts) / playerCount / 2
	targetLength = max(60, targetLength)
	targetLength -= targetLength % 2

	minLength := targetLength * 2 / 3

	for attempt := 0; attempt < networkAttempts; attempt++ {
		reserved := make([]bool, len(w.Tiles))

		routes := make([]puzzleRoute, 0, playerCount)

		for slot := 0; slot < playerCount; slot++ {
			var best puzzleRoute
			bestScore := -1

			for candidate := 0; candidate < candidatesPerRoute; candidate++ {
				start := starts[rng.Intn(len(starts))]

				if reserved[w.Index(start)] {
					continue
				}

				path := buildBeamPath(w, start, reserved, targetLength, rng)

				if len(path)-1 < minLength {
					continue
				}

				mirrors := mirrorsForPath(path)
				score := routeScore(path, mirrors)

				if score > bestScore {
					bestScore = score

					best = puzzleRoute{
						path:    path,
						mirrors: mirrors,
					}
				}
			}

			if bestScore < 0 {
				break
			}

			for _, pos := range best.path {
				reserved[w.Index(pos)] = true
			}

			routes = append(routes, best)
		}

		if len(routes) == playerCount {
			return routes, reserved, nil
		}
	}

	return nil, nil, fmt.Errorf(
		"could not construct %d compatible beam routes",
		playerCount,
	)
}

func placePuzzleRoutes(w *world.World, routes []puzzleRoute) {
	for slot, route := range routes {
		for _, pos := range route.path {
			w.Set(pos, world.Floor)
		}

		start := route.path[0]
		end := route.path[len(route.path)-1]

		w.Emitters = append(w.Emitters, world.Emitter{
			Position:  start,
			Direction: directionBetween(start, route.path[1]),
		})

		w.Switches = append(w.Switches, world.Switch{
			Position:  end,
			OwnerSlot: slot,
		})

		w.Mirrors = append(w.Mirrors, route.mirrors...)
	}
}

func validatePuzzleRoutes(w *world.World, routes []puzzleRoute) error {
	if len(w.Switches) != len(routes) ||
		len(w.Emitters) < len(routes) {
		return fmt.Errorf("incomplete puzzle network")
	}

	for slot, route := range routes {
		for _, mirror := range route.mirrors {
			index, ok := w.MirrorAt(mirror.Position)

			if !ok {
				return fmt.Errorf(
					"missing mirror at %v",
					mirror.Position,
				)
			}

			w.Mirrors[index].Orientation = mirror.Orientation
		}

		emitter := w.Emitters[slot]

		direction := directionBetween(route.path[0], route.path[1])

		trace := w.TraceRay(emitter.Position, direction)

		if trace.SwitchIndex != slot {
			return fmt.Errorf(
				"route %d does not reach its switch",
				slot,
			)
		}

		if len(trace.Segments) != len(route.path)-1 {
			return fmt.Errorf(
				"route %d has unexpected length",
				slot,
			)
		}

		for i, segment := range trace.Segments {
			if segment.From != route.path[i] ||
				segment.To != route.path[i+1] {
				return fmt.Errorf(
					"route %d diverges at segment %d",
					slot,
					i,
				)
			}
		}
	}

	return nil
}

func randomizePuzzle(w *world.World, rng *rand.Rand) {
	for i := range w.Emitters {
		w.Emitters[i].Direction = beamDirections[rng.Intn(len(beamDirections))]
	}

	for i := range w.Mirrors {
		w.Mirrors[i].Orientation = world.MirrorOrientation(rng.Intn(4))
	}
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

func placeBatteries(w *world.World, rng *rand.Rand) error {
	candidates := objectiveCandidates(w)

	if len(candidates) < len(w.Spawns) {
		return fmt.Errorf("not enough battery positions")
	}

	rng.Shuffle(len(candidates), func(i int, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	for slot := range w.Spawns {
		w.Batteries = append(w.Batteries, world.Battery{
			OwnerSlot: slot,
			Location:  world.BatteryGround,
			Position:  candidates[slot],
		})
	}

	return nil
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
