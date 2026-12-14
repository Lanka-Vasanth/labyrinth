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

type puzzleRoute struct {
	path    []world.Position
	mirrors []world.Mirror
	score   int
}

func pathsFromApproach(w *world.World, approach world.Direction, rng *rand.Rand) map[world.Position]world.Position {
	destination := w.Switches[0].Position
	first := destination.Add(approach.Offset())

	if !w.IsWalkable(first) {
		return nil
	}

	parents := map[world.Position]world.Position{
		destination: destination,
		first:       destination,
	}

	blocked := make(map[world.Position]bool)

	for _, direction := range beamDirections {
		if direction != approach {
			blocked[destination.Add(direction.Offset())] = true
		}
	}

	var visit func(world.Position, world.Direction)

	visit = func(current world.Position, incoming world.Direction) {
		directions := beamDirections

		rng.Shuffle(len(directions), func(i int, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		for i, direction := range directions {
			if direction == incoming {
				directions[0], directions[i] = directions[i], directions[0]
				break
			}
		}

		for _, direction := range directions {
			if direction == incoming.Opposite() {
				continue
			}

			if direction != incoming && !w.CanPlaceObject(current) {
				continue
			}

			next := current.Add(direction.Offset())

			if blocked[next] || !w.IsWalkable(next) {
				continue
			}

			if _, visited := parents[next]; visited {
				continue
			}

			parents[next] = current

			visit(next, direction)
		}
	}

	visit(first, approach)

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

func routeCandidates(w *world.World, approach world.Direction, rng *rand.Rand) []puzzleRoute {
	const minRouteLength = 60

	parents := pathsFromApproach(w, approach, rng)

	if len(parents) == 0 {
		return nil
	}

	destination := w.Switches[0].Position

	var candidates []puzzleRoute

	for _, position := range objectiveCandidates(w) {
		path := reconstructPath(position, destination, parents)

		length := len(path) - 1

		if length < minRouteLength {
			continue
		}

		mirrors := mirrorsForPath(path)

		dx := math.Abs(float64(position.X - destination.X))
		dy := math.Abs(float64(position.Y - destination.Y))

		separation := int(dx + dy)

		candidates = append(candidates, puzzleRoute{
			path:    path,
			mirrors: mirrors,
			score: length +
				separation*2 -
				len(mirrors)*2,
		})
	}

	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] =
			candidates[j], candidates[i]
	})

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	return candidates
}

func compatibleRoutes(a puzzleRoute, b puzzleRoute) bool {
	for _, pos := range a.path {
		if pos == b.path[0] {
			return false
		}
	}

	for _, pos := range b.path {
		if pos == a.path[0] {
			return false
		}
	}

	aMirrors := make(map[world.Position]bool)
	bMirrors := make(map[world.Position]bool)

	for _, mirror := range a.mirrors {
		aMirrors[mirror.Position] = true
	}

	for _, mirror := range b.mirrors {
		bMirrors[mirror.Position] = true
	}

	aPositions := make(map[world.Position]bool)

	for _, pos := range a.path[:len(a.path)-1] {
		aPositions[pos] = true
	}

	for _, pos := range b.path[:len(b.path)-1] {
		if !aPositions[pos] {
			continue
		}

		if aMirrors[pos] != bMirrors[pos] {
			return false
		}
	}

	return true
}

func sharedPathLength(a puzzleRoute, b puzzleRoute) int {
	segments := make(map[world.BeamSegment]bool)

	for i := 1; i < len(a.path); i++ {
		from := a.path[i-1]
		to := a.path[i]

		segments[world.BeamSegment{
			From: from,
			To:   to,
		}] = true

		segments[world.BeamSegment{
			From: to,
			To:   from,
		}] = true
	}

	shared := 0

	for i := 1; i < len(b.path); i++ {
		segment := world.BeamSegment{
			From: b.path[i-1],
			To:   b.path[i],
		}

		if segments[segment] {
			shared++
		}
	}

	return shared
}

func mirrorConflicts(a, b puzzleRoute) int {
	orientations := make(map[world.Position]world.MirrorOrientation)

	for _, mirror := range a.mirrors {
		orientations[mirror.Position] = mirror.Orientation
	}

	conflicts := 0

	for _, mirror := range b.mirrors {
		orientation, exists := orientations[mirror.Position]

		if exists && orientation != mirror.Orientation {
			conflicts++
		}
	}

	return conflicts
}

func selectPuzzleRoutes(w *world.World, rng *rand.Rand) []puzzleRoute {
	directions := beamDirections

	rng.Shuffle(len(directions), func(i, j int) {
		directions[i], directions[j] =
			directions[j], directions[i]
	})

	var selected []puzzleRoute

	for _, approach := range directions {
		candidates := routeCandidates(w, approach, rng)

		bestIndex := -1
		bestScore := 0

		for i, candidate := range candidates {
			score := candidate.score
			valid := true

			for _, existing := range selected {
				if !compatibleRoutes(existing, candidate) {
					valid = false
					break
				}

				shared := sharedPathLength(existing, candidate)

				shortest := min(len(existing.path)-1, len(candidate.path)-1)

				if shared*4 > shortest {
					valid = false
					break
				}

				score -= shared * 2

				score += min(mirrorConflicts(existing, candidate), 3) * 8
			}

			if !valid {
				continue
			}

			if bestIndex == -1 || score > bestScore {
				bestIndex = i
				bestScore = score
			}
		}

		if bestIndex != -1 {
			selected = append(selected, candidates[bestIndex])
		}
	}

	return selected
}

func placeWinningRoutes(w *world.World, routes []puzzleRoute) {
	w.Emitters = nil
	w.Mirrors = nil

	placedMirrors := make(map[world.Position]bool)

	for _, route := range routes {
		w.Emitters = append(
			w.Emitters,
			world.Emitter{
				Position: route.path[0],
				Direction: directionBetween(
					route.path[0],
					route.path[1],
				),
			},
		)

		for _, mirror := range route.mirrors {
			if placedMirrors[mirror.Position] {
				continue
			}

			w.Mirrors = append(w.Mirrors, mirror)

			placedMirrors[mirror.Position] = true
		}
	}
}

func matchesIntendedRoutes(intended []puzzleRoute, actual []world.WinningRoute) bool {
	if len(intended) != len(actual) {
		return false
	}

	for i, route := range intended {
		found := false

		for _, winning := range actual {
			if winning.EmitterIndex != i {
				continue
			}

			if winning.SwitchIndex != 0 {
				continue
			}

			if len(winning.Segments) != len(route.path)-1 {
				continue
			}

			matches := true

			for j, segment := range winning.Segments {
				if segment.From != route.path[j] ||
					segment.To != route.path[j+1] {
					matches = false
					break
				}
			}

			if matches {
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

func decoyPath(
	w *world.World,
	start world.Position,
	direction world.Direction,
	protected map[world.Position]bool,
	rng *rand.Rand,
) []world.Position {
	const maxSteps = 30

	path := []world.Position{start}

	visited := map[world.Position]bool{
		start: true,
	}

	current := start

	for step := 0; step < maxSteps; step++ {
		next := current.Add(direction.Offset())

		if !w.IsWalkable(next) ||
			protected[next] ||
			visited[next] {
			break
		}

		path = append(path, next)
		visited[next] = true
		current = next

		directions := beamDirections

		rng.Shuffle(len(directions), func(i, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		for i, candidate := range directions {
			if candidate == direction {
				directions[0], directions[i] = directions[i], directions[0]
				break
			}
		}

		found := false

		for _, candidate := range directions {
			if candidate == direction.Opposite() {
				continue
			}

			if candidate != direction && !w.CanPlaceObject(current) {
				continue
			}

			next := current.Add(candidate.Offset())

			if !w.IsWalkable(next) ||
				protected[next] ||
				visited[next] {
				continue
			}

			direction = candidate
			found = true
			break
		}

		if !found {
			break
		}
	}

	return path
}

func placeDecoys(w *world.World, intended []puzzleRoute, rng *rand.Rand) {
	protected := make(map[world.Position]bool)

	for _, route := range intended {
		for _, pos := range route.path {
			protected[pos] = true
		}
	}

	for _, spawn := range w.Spawns {
		protected[spawn] = true
	}

	mirrors := append([]world.Mirror(nil), w.Mirrors...)

	rng.Shuffle(len(mirrors), func(i, j int) {
		mirrors[i], mirrors[j] = mirrors[j], mirrors[i]
	})

	const maxBranches = 6

	branches := 0

	for _, mirror := range mirrors {
		if branches >= maxBranches {
			break
		}

		directions := beamDirections

		rng.Shuffle(len(directions), func(i, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		for _, direction := range directions {
			path := decoyPath(
				w,
				mirror.Position,
				direction,
				protected,
				rng,
			)

			if len(path) < 8 {
				continue
			}

			additional := mirrorsForPath(path)

			if len(additional) == 0 {
				continue
			}

			oldCount := len(w.Mirrors)

			w.Mirrors = append(w.Mirrors, additional...)

			actual := w.EnumerateWinningRoutes()

			if !matchesIntendedRoutes(intended, actual) {
				w.Mirrors = w.Mirrors[:oldCount]
				continue
			}

			for _, pos := range path {
				protected[pos] = true
			}

			branches++
			break
		}
	}

	candidates := objectiveCandidates(w)

	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	const maxDecoyEmitters = 3

	placed := 0

	for _, start := range candidates {
		if placed >= maxDecoyEmitters {
			break
		}

		if protected[start] || !w.CanPlaceObject(start) {
			continue
		}

		directions := beamDirections

		rng.Shuffle(len(directions), func(i, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		for _, direction := range directions {
			path := decoyPath(
				w,
				start,
				direction,
				protected,
				rng,
			)

			if len(path) < 8 {
				continue
			}

			additional := mirrorsForPath(path)

			if len(additional) == 0 {
				continue
			}

			oldEmitterCount := len(w.Emitters)
			oldMirrorCount := len(w.Mirrors)

			w.Emitters = append(
				w.Emitters,
				world.Emitter{
					Position:  start,
					Direction: direction,
				},
			)

			w.Mirrors = append(w.Mirrors, additional...)

			actual := w.EnumerateWinningRoutes()

			if !matchesIntendedRoutes(intended, actual) {
				w.Emitters = w.Emitters[:oldEmitterCount]
				w.Mirrors = w.Mirrors[:oldMirrorCount]
				continue
			}

			for _, pos := range path {
				protected[pos] = true
			}

			placed++
			break
		}
	}
}

func tryPlacePuzzle(w *world.World, rng *rand.Rand) error {
	intended := selectPuzzleRoutes(w, rng)

	if len(intended) == 0 {
		return fmt.Errorf("no viable winning routes")
	}

	placeWinningRoutes(w, intended)

	actual := w.EnumerateWinningRoutes()

	if !matchesIntendedRoutes(intended, actual) {
		return fmt.Errorf(
			"constructed routes do not match winning routes",
		)
	}

	placeDecoys(w, intended, rng)

	actual = w.EnumerateWinningRoutes()

	if !matchesIntendedRoutes(intended, actual) {
		return fmt.Errorf(
			"decoy placement altered winning routes",
		)
	}

	for i, route := range actual {
		average := float64(len(route.Segments)) /
			float64(len(route.Mirrors)+1)

		fmt.Printf(
			"Route %d: emitter=%v switch=%v length=%d mirrors=%d avgStraight=%.1f\n",
			i+1,
			w.Emitters[route.EmitterIndex].Position,
			w.Switches[route.SwitchIndex].Position,
			len(route.Segments),
			len(route.Mirrors),
			average,
		)
	}

	for i := range intended {
		for j := i + 1; j < len(intended); j++ {
			fmt.Printf(
				"Routes %d and %d: shared=%d conflicts=%d\n",
				i+1,
				j+1,
				sharedPathLength(intended[i], intended[j]),
				mirrorConflicts(intended[i], intended[j]),
			)
		}
	}

	fmt.Printf(
		"Puzzle: winning=%d decoyEmitters=%d totalMirrors=%d\n",
		len(actual),
		len(w.Emitters)-len(intended),
		len(w.Mirrors),
	)

	for i := range w.Emitters {
		w.Emitters[i].Direction = beamDirections[rng.Intn(len(beamDirections))]
	}

	for i := range w.Mirrors {
		w.Mirrors[i].Orientation = world.MirrorOrientation(rng.Intn(4))
	}

	return nil
}

func placePuzzle(w *world.World, exitRNG *rand.Rand, puzzleRNG *rand.Rand) error {
	const maxCandidates = 8
	const attemptsPerCandidate = 4

	candidates := exitCandidates(w, exitRNG)

	if len(candidates) == 0 {
		return fmt.Errorf("no available exit positions")
	}

	var lastErr error

	for i, position := range candidates {
		if i >= maxCandidates {
			break
		}

		w.Switches = []world.Switch{
			{
				Position:  position,
				OwnerSlot: 0,
			},
		}

		for attempt := 0; attempt < attemptsPerCandidate; attempt++ {
			w.Emitters = nil
			w.Mirrors = nil

			if err := tryPlacePuzzle(w, puzzleRNG); err != nil {
				lastErr = err
				continue
			}

			exits := exitCandidates(w, exitRNG)

			if len(exits) == 0 {
				lastErr = fmt.Errorf(
					"no available exit position",
				)
				continue
			}

			w.Exit = world.Exit{
				Position: exits[0],
			}

			return nil
		}
	}

	w.Exit = world.Exit{}
	w.Switches = nil
	w.Emitters = nil
	w.Mirrors = nil

	return fmt.Errorf("Could not construct beam puzzle %w", lastErr)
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

func routeOverlap(a world.WinningRoute, b world.WinningRoute) float64 {
	segments := make(map[world.BeamSegment]bool)

	for _, segment := range a.Segments {
		segments[segment] = true
	}

	shared := 0

	for _, segment := range b.Segments {
		if segments[segment] {
			shared++
		}
	}

	shortest := min(len(a.Segments), len(b.Segments))

	if shortest == 0 {
		return 0
	}

	return float64(shared) / float64(shortest)
}
