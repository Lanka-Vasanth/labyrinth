package generation

import (
	"fmt"
	"math/rand"
	"time"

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

type routeTile uint8

const (
	routeUnused routeTile = iota
	routeStraight
	routeMirror
	routeEndpoint
)

func classifyRouteTile(path []world.Position, index int) routeTile {
	if index == 0 || index == len(path)-1 {
		return routeEndpoint
	}

	incoming := directionBetween(path[index-1], path[index])

	outgoing := directionBetween(path[index], path[index+1])

	if incoming != outgoing {
		return routeMirror
	}

	return routeStraight
}

func compatibleRoute(w *world.World, path []world.Position, occupied []routeTile) bool {
	shared := 0

	for i, pos := range path {
		existing := occupied[w.Index(pos)]

		if existing == routeUnused {
			continue
		}

		required := classifyRouteTile(path, i)

		if existing == routeEndpoint || required == routeEndpoint {
			return false
		}

		if existing != required {
			return false
		}

		shared++
	}

	return shared*4 <= len(path)
}

func buildBeamPath(
	w *world.World,
	start world.Position,
	reserved []bool,
	targetLength int,
	rng *rand.Rand,
) []world.Position {
	return buildBeamPathWithDirection(
		w,
		start,
		reserved,
		targetLength,
		nil,
		rng,
	)
}

func buildBeamPathWithDirection(
	w *world.World,
	start world.Position,
	reserved []bool,
	targetLength int,
	initialDirection *world.Direction,
	rng *rand.Rand,
) []world.Position {
	visited := make([]bool, len(w.Tiles))

	path := []world.Position{start}
	visited[w.Index(start)] = true

	current := start

	var previous world.Direction
	hasPrevious := false

	straightLength := 0
	preferredLength := 2 + rng.Intn(2)*3

	for len(path)-1 < targetLength {
		directions := beamDirections

		rng.Shuffle(len(directions), func(i int, j int) {
			directions[i], directions[j] = directions[j], directions[i]
		})

		if hasPrevious && rng.Float64() < 0.70 {
			preferStraight := straightLength < preferredLength

			for i := range directions {
				if directions[i] != previous {
					continue
				}

				if preferStraight {
					directions[0], directions[i] = directions[i], directions[0]
				} else {
					last := len(directions) - 1

					directions[last], directions[i] = directions[i], directions[last]
				}

				break
			}
		}

		advanced := false

		for _, direction := range directions {
			if len(path) == 1 &&
				initialDirection != nil &&
				direction != *initialDirection {
				continue
			}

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

			if hasPrevious && direction == previous {
				straightLength += 2
			} else {
				straightLength = 2
				preferredLength = 2 + rng.Intn(2)*3
			}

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

	shortPenalty := 0
	longPenalty := 0

	straightLength := 0
	previous := directionBetween(path[0], path[1])

	scoreSection := func(length int) {
		if length < 3 {
			shortPenalty += (3 - length) * 3
		}

		if length > 5 {
			longPenalty += (length - 5) * 4
		}
	}

	for i := 1; i < len(path); i++ {
		direction := directionBetween(path[i-1], path[i])

		if direction != previous {
			scoreSection(straightLength)
			straightLength = 0
			previous = direction
		}

		straightLength++
	}

	scoreSection(straightLength)

	return (len(path)-1)*3 + coverage*2 + separation + len(mirrors)*4 - shortPenalty - longPenalty
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

func compatibleOpticalNetwork(w *world.World, routes []puzzleRoute, candidate puzzleRoute, cfg PuzzleConfig) bool {
	trial := world.New(w.Width, w.Height)

	trialRoutes := make([]puzzleRoute, 0, len(routes)+1)

	trialRoutes = append(trialRoutes, routes...)
	trialRoutes = append(trialRoutes, candidate)

	placePuzzleRoutes(trial, trialRoutes)

	if err := validatePuzzleRoutes(trial, trialRoutes); err != nil {
		return false
	}

	_, shortcut := trial.FindWinningRouteUpTo(cfg.MinSolutionReflections - 1)

	return !shortcut
}

func constructPuzzleRoutes(w *world.World, playerCount int, cfg PuzzleConfig, rng *rand.Rand) ([]puzzleRoute, []bool, error) {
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

	const reflectionMargin = 4
	const preferredStraightLength = 4

	targetMirrors := cfg.MinSolutionReflections + reflectionMargin
	targetLength := (targetMirrors + 1) * preferredStraightLength

	opticalRejected := 0

	for attempt := 0; attempt < networkAttempts; attempt++ {
		reserved := make([]bool, len(w.Tiles))
		occupied := make([]routeTile, len(w.Tiles))
		blocked := make([]bool, len(w.Tiles))

		mirrorSettings := make(map[world.Position]world.MirrorOrientation)

		routes := make([]puzzleRoute, 0, playerCount)

		for slot := 0; slot < playerCount; slot++ {
			var best puzzleRoute
			bestScore := -1

			for candidate := 0; candidate < candidatesPerRoute; candidate++ {
				start := starts[rng.Intn(len(starts))]

				if reserved[w.Index(start)] {
					continue
				}

				path := buildBeamPath(w, start, blocked, targetLength, rng)

				if len(path) < 2 {
					continue
				}

				if !compatibleRoute(w, path, occupied) {
					continue
				}

				mirrors := mirrorsForPath(path)

				if len(mirrors) < targetMirrors {
					continue
				}

				score := routeScore(path, mirrors)

				for _, mirror := range mirrors {
					orientation, exists := mirrorSettings[mirror.Position]

					if !exists {
						continue
					}

					score += 8

					if orientation != mirror.Orientation {
						score += 16
					}
				}

				if score <= bestScore {
					continue
				}

				proposed := puzzleRoute{
					path:    path,
					mirrors: mirrors,
				}

				if !compatibleOpticalNetwork(
					w,
					routes,
					proposed,
					cfg,
				) {
					opticalRejected++
					continue
				}

				bestScore = score
				best = proposed

			}

			if bestScore < 0 {
				break
			}

			for i, pos := range best.path {
				index := w.Index(pos)
				required := classifyRouteTile(best.path, i)

				reserved[index] = true
				occupied[index] = required

				if required == routeEndpoint {
					blocked[index] = true
				}
			}

			for _, mirror := range best.mirrors {
				mirrorSettings[mirror.Position] = mirror.Orientation
			}

			routes = append(routes, best)
		}

		if len(routes) == playerCount {
			fmt.Printf(
				"Intended network: routes=%d "+
					"attempts=%d opticalRejected=%d\n",
				len(routes),
				attempt+1,
				opticalRejected,
			)

			return routes, reserved, nil
		}
	}

	return nil, nil, fmt.Errorf(
		"%w: could not construct %d compatible "+
			"intended routes (opticalRejected=%d)",
		errPuzzleLayout,
		playerCount,
		opticalRejected,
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

		for _, mirror := range route.mirrors {
			if _, exists := w.MirrorAt(mirror.Position); exists {
				continue
			}

			w.Mirrors = append(w.Mirrors, mirror)
		}
	}
}

func validatePuzzleRoutes(w *world.World, routes []puzzleRoute) error {
	if len(w.Switches) != len(routes) ||
		len(w.Emitters) < len(routes) {
		return fmt.Errorf("incomplete puzzle network")
	}

	originalOrientations := make([]world.MirrorOrientation, len(w.Mirrors))

	for i, mirror := range w.Mirrors {
		originalOrientations[i] = mirror.Orientation
	}

	defer func() {
		for i, orientation := range originalOrientations {
			w.Mirrors[i].Orientation = orientation
		}
	}()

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

func validateMinimumReflections(w *world.World, cfg PuzzleConfig) error {
	limit := cfg.MinSolutionReflections - 1

	shortcut, found := w.FindWinningRouteUpTo(limit)

	if !found {
		return nil
	}

	emitter := w.Emitters[shortcut.EmitterIndex]
	receiver := w.Switches[shortcut.SwitchIndex]

	return fmt.Errorf(
		"%w: emitter=%v switch=%v "+
			"reflections=%d minimum=%d length=%d",
		errPuzzleLayout,
		emitter.Position,
		receiver.Position,
		shortcut.Reflections,
		cfg.MinSolutionReflections,
		len(shortcut.Segments),
	)
}

func repairOpticalShortcuts(w *world.World, occupied []bool, cfg PuzzleConfig) error {
	const maxRepairs = 32

	started := time.Now()

	limit := cfg.MinSolutionReflections - 1

	repairs := 0

	for {
		shortcut, found := w.FindWinningRouteUpTo(limit)

		if !found {
			fmt.Printf("Optical repair: repaired=%d duration=%s\n", repairs, time.Since(started))
			return nil
		}

		if repairs >= maxRepairs {
			return fmt.Errorf("%w: optical repair limit reached (%d)", errPuzzleLayout, repairs)
		}

		emitter := w.Emitters[shortcut.EmitterIndex]
		receiver := w.Switches[shortcut.SwitchIndex]

		repaired := false

		for _, segment := range shortcut.Segments {
			pos := segment.To

			if !w.IsWalkable(pos) {
				continue
			}

			if occupied[w.Index(pos)] {
				continue
			}

			original := w.At(pos)

			w.Set(pos, world.Wall)

			if !w.IsConnected() {
				w.Set(pos, original)
				continue
			}

			repairs++
			repaired = true

			fmt.Printf(
				"  Optical shortcut repaired: "+
					"emitter=%v switch=%v "+
					"reflections=%d blocker=%v\n",
				emitter.Position,
				receiver.Position,
				shortcut.Reflections,
				pos,
			)

			break
		}

		if !repaired {
			return fmt.Errorf(
				"%w: unrepairable optical shortcut "+
					"emitter=%v switch=%v "+
					"reflections=%d repairs=%d",
				errPuzzleLayout,
				emitter.Position,
				receiver.Position,
				shortcut.Reflections,
				repairs,
			)
		}
	}
}

func placeExit(w *world.World, protected []bool, rng *rand.Rand) error {
	candidates := exitCandidates(w, rng)

	for _, pos := range candidates {
		if protected[w.Index(pos)] {
			continue
		}

		if len(w.Neighbors(pos)) < 3 {
			continue
		}

		w.Exit = world.Exit{
			Position: pos,
		}

		if w.IsConnected() {
			return nil
		}

		w.Exit = world.Exit{}
	}

	return fmt.Errorf("no suitable solid exit position")
}

func alternativeLeadsToMirror(
	w *world.World,
	anchor world.Position,
	direction world.Direction,
) bool {
	current := anchor

	for {
		next := current.Add(direction.Offset())

		if !w.IsWalkable(next) {
			return false
		}

		if _, ok := w.SwitchAt(next); ok {
			return false
		}

		if _, ok := w.EmitterAt(next); ok {
			return false
		}

		if _, ok := w.MirrorAt(next); ok {
			for _, orientation := range [...]world.MirrorOrientation{
				world.MirrorNE,
				world.MirrorES,
				world.MirrorSW,
				world.MirrorWN,
			} {

				outgoing, reflected := orientation.Reflect(direction)

				if reflected &&
					w.IsWalkable(
						next.Add(outgoing.Offset()),
					) {
					return true
				}
			}

			return false
		}

		current = next
	}
}

func countAmbiguousMirrors(
	w *world.World,
	route puzzleRoute,
) int {
	count := 0

	for i := 1; i < len(route.path)-1; i++ {
		incoming := directionBetween(
			route.path[i-1],
			route.path[i],
		)

		outgoing := directionBetween(
			route.path[i],
			route.path[i+1],
		)

		if incoming == outgoing {
			continue
		}

		alternative := outgoing.Opposite()

		if alternativeLeadsToMirror(
			w,
			route.path[i],
			alternative,
		) {
			count++
		}
	}

	return count
}

func constructDecoyBranches(
	w *world.World,
	routes []puzzleRoute,
	protected []bool,
	cfg PuzzleConfig,
	rng *rand.Rand,
) []bool {
	const attemptsPerMirror = 6

	occupied := append([]bool(nil), protected...)

	placed := 0
	opticalRejected := 0

	for slot, route := range routes {
		required :=
			(len(route.mirrors)*
				cfg.FalseMirrorPercentage + 99) / 100

		var anchors []int

		// Collect the turn positions of the intended route.
		for i := 1; i < len(route.path)-1; i++ {
			incoming := directionBetween(
				route.path[i-1],
				route.path[i],
			)

			outgoing := directionBetween(
				route.path[i],
				route.path[i+1],
			)

			if incoming != outgoing {
				anchors = append(anchors, i)
			}
		}

		rng.Shuffle(len(anchors), func(i, j int) {
			anchors[i], anchors[j] =
				anchors[j], anchors[i]
		})

		for _, index := range anchors {
			if countAmbiguousMirrors(w, route) >= required {
				break
			}

			anchor := route.path[index]

			outgoing := directionBetween(
				anchor,
				route.path[index+1],
			)

			alternative := outgoing.Opposite()

			// Do not create an unnecessary decoy branch.
			if alternativeLeadsToMirror(
				w,
				anchor,
				alternative,
			) {
				continue
			}

			for attempt := 0; attempt < attemptsPerMirror; attempt++ {

				// Shorter, deliberately placed decoy paths.
				targetLength := 6 + rng.Intn(4)*2

				path := buildBeamPathWithDirection(
					w,
					anchor,
					occupied,
					targetLength,
					&alternative,
					rng,
				)

				if len(path)-1 < 4 {
					continue
				}

				mirrors := mirrorsForPath(path)

				if len(mirrors) < 1 {
					continue
				}

				// Temporarily introduce the decoy branch.
				oldMirrorCount := len(w.Mirrors)

				oldTiles := make(
					[]world.Tile,
					len(path)-1,
				)

				for i, pos := range path[1:] {
					oldTiles[i] = w.At(pos)
					w.Set(pos, world.Floor)
				}

				w.Mirrors = append(
					w.Mirrors,
					mirrors...,
				)

				// Reject branches introducing short solutions.
				_, shortcut := w.FindWinningRouteUpTo(
					cfg.MinSolutionReflections - 1,
				)

				useful := alternativeLeadsToMirror(
					w,
					anchor,
					alternative,
				)

				if shortcut || !useful {
					w.Mirrors = w.Mirrors[:oldMirrorCount]

					for i, pos := range path[1:] {
						w.Set(pos, oldTiles[i])
					}

					if shortcut {
						opticalRejected++
					}

					continue
				}

				// Commit the useful, optically valid branch.
				for _, pos := range path[1:] {
					occupied[w.Index(pos)] = true
				}

				placed++
				break
			}
		}

		fmt.Printf(
			"Route %d ambiguity construction: "+
				"ambiguous=%d/%d target=%d\n",
			slot+1,
			countAmbiguousMirrors(w, route),
			len(route.mirrors),
			required,
		)
	}

	fmt.Printf(
		"Decoy branches: placed=%d opticalRejected=%d\n",
		placed,
		opticalRejected,
	)

	return occupied
}

func constructDecoyEmitters(
	w *world.World,
	count int,
	occupied []bool,
	rng *rand.Rand,
) {
	placed := 0

	for attempt := 0; attempt < count*64; attempt++ {
		if placed >= count {
			break
		}

		start := world.Position{
			X: 1 + rng.Intn((w.Width-1)/2)*2,
			Y: 1 + rng.Intn((w.Height-1)/2)*2,
		}

		if occupied[w.Index(start)] {
			continue
		}

		targetLength := 18 + rng.Intn(10)*2

		path := buildBeamPath(
			w,
			start,
			occupied,
			targetLength,
			rng,
		)

		if len(path)-1 < 12 {
			continue
		}

		mirrors := mirrorsForPath(path)

		if len(mirrors) < 3 {
			continue
		}

		for _, pos := range path {
			occupied[w.Index(pos)] = true
			w.Set(pos, world.Floor)
		}

		w.Emitters = append(
			w.Emitters,
			world.Emitter{
				Position:  start,
				Direction: directionBetween(start, path[1]),
			},
		)

		w.Mirrors = append(w.Mirrors, mirrors...)

		placed++
	}
}

func randomizePuzzle(w *world.World, rng *rand.Rand) {
	for i := range w.Emitters {
		w.Emitters[i].Direction = beamDirections[rng.Intn(len(beamDirections))]
	}

	for i := range w.Mirrors {
		w.Mirrors[i].Orientation = world.MirrorOrientation(rng.Intn(4))
	}
}

func hasInitialSwitchHit(w *world.World) bool {
	for _, emitter := range w.Emitters {
		for _, direction := range beamDirections {
			trace := w.TraceRay(emitter.Position, direction)

			if trace.SwitchIndex >= 0 {
				return true
			}
		}
	}

	return false
}

func hasDirectSwitchHit(w *world.World) bool {
	for _, emitter := range w.Emitters {
		for _, direction := range beamDirections {
			trace := w.TraceRay(
				emitter.Position,
				direction,
			)

			if trace.SwitchIndex < 0 {
				continue
			}

			hasMirror := false

			for _, segment := range trace.Segments {
				if _, ok := w.MirrorAt(segment.To); ok {
					hasMirror = true
					break
				}
			}

			if !hasMirror {
				fmt.Printf(
					"Direct shortcut: emitter=%v switch=%v direction=%v\n",
					emitter.Position,
					w.Switches[trace.SwitchIndex].Position,
					direction,
				)

				return true
			}
		}
	}

	return false
}

func scramblePuzzle(
	w *world.World,
	routes []puzzleRoute,
	cfg PuzzleConfig,
	rng *rand.Rand,
) error {
	const maxAttempts = 128

	if hasDirectSwitchHit(w) {
		return fmt.Errorf(
			"%w: direct emitter-to-switch connection",
			errPuzzleScramble,
		)
	}

	// Record every required orientation for each mirror.
	requiredMasks := make(map[world.Position]uint8)

	for _, route := range routes {
		for _, mirror := range route.mirrors {
			if _, ok := w.MirrorAt(mirror.Position); !ok {
				return fmt.Errorf(
					"missing mirror at %v",
					mirror.Position,
				)
			}

			requiredMasks[mirror.Position] |= uint8(1) << mirror.Orientation
		}
	}

	quotaRejected := 0
	shortcutRejected := 0
	easyRejected := 0

	fmt.Printf("Puzzle scramble target: %d%% incorrect mirrors\n", cfg.MirrorPercentage)

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		randomizePuzzle(w, rng)

		quotasMet := true
		adjusted := 0

		for _, route := range routes {
			required := (len(route.mirrors)*cfg.MirrorPercentage + 99) / 100

			incorrect := 0

			var correct []int

			for _, mirror := range route.mirrors {
				index, _ := w.MirrorAt(mirror.Position)

				if w.Mirrors[index].Orientation != mirror.Orientation {
					incorrect++
				} else {
					correct = append(correct, index)
				}
			}

			if incorrect >= required {
				continue
			}

			rng.Shuffle(len(correct), func(i, j int) {
				correct[i], correct[j] = correct[j], correct[i]
			})

			for _, index := range correct {
				if incorrect >= required {
					break
				}

				mirror := &w.Mirrors[index]
				mask := requiredMasks[mirror.Position]

				var alternatives []world.MirrorOrientation

				for _, orientation := range [...]world.MirrorOrientation{
					world.MirrorNE,
					world.MirrorES,
					world.MirrorSW,
					world.MirrorWN,
				} {

					if mask&(uint8(1)<<orientation) != 0 {
						continue
					}

					alternatives = append(alternatives, orientation)
				}

				if len(alternatives) == 0 {
					continue
				}

				mirror.Orientation = alternatives[rng.Intn(len(alternatives))]

				incorrect++
				adjusted++
			}

			if incorrect < required {
				quotasMet = false
				break
			}
		}

		if !quotasMet {
			quotaRejected++
			continue
		}

		if hasInitialSwitchHit(w) {
			shortcutRejected++
			continue
		}

		limit := cfg.MinSolutionMirrorChanges - 1

		easyRoute, found := w.FindWinningRouteWithinChanges(limit)

		if found {
			easyRejected++

			fmt.Printf(
				"  Initial solution rejected: "+
					"emitter=%v switch=%v "+
					"reflections=%d mirrorChanges=%d "+
					"minimum=%d\n",
				w.Emitters[easyRoute.EmitterIndex].Position,
				w.Switches[easyRoute.SwitchIndex].Position,
				easyRoute.Reflections,
				easyRoute.MirrorChanges,
				cfg.MinSolutionMirrorChanges,
			)

			continue
		}

		fmt.Printf(
			"Puzzle scramble: attempts=%d "+
				"adjusted=%d "+
				"quotaRejected=%d "+
				"shortcutRejected=%d\n",
			attempt,
			adjusted,
			quotaRejected,
			shortcutRejected,
		)

		return nil
	}

	return fmt.Errorf(
		"%w: could not scramble after %d attempts "+
			"(quotaRejected=%d "+
			"shortcutRejected=%d "+
			"easyRejected=%d)",
		errPuzzleScramble,
		maxAttempts,
		quotaRejected,
		shortcutRejected,
		easyRejected,
	)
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

func straightSectionStats(
	path []world.Position,
) (short, preferred, long, longest int) {
	if len(path) < 2 {
		return
	}

	record := func(length int) {
		longest = max(longest, length)

		switch {
		case length < 4:
			short++

		case length <= 6:
			preferred++

		default:
			long++
		}
	}

	previous := directionBetween(path[0], path[1])
	length := 0

	for i := 1; i < len(path); i++ {
		direction := directionBetween(
			path[i-1],
			path[i],
		)

		if direction != previous {
			record(length)
			length = 0
			previous = direction
		}

		length++
	}

	record(length)

	return
}

func sharedMirrorStats(
	routes []puzzleRoute,
) (shared, conflicting int) {
	settings := make(
		map[world.Position]world.MirrorOrientation,
	)

	sharedPositions := make(map[world.Position]bool)
	conflicts := make(map[world.Position]bool)

	for _, route := range routes {
		for _, mirror := range route.mirrors {
			previous, exists := settings[mirror.Position]

			if !exists {
				settings[mirror.Position] = mirror.Orientation

				continue
			}

			sharedPositions[mirror.Position] = true

			if previous != mirror.Orientation {
				conflicts[mirror.Position] = true
			}
		}
	}

	return len(sharedPositions), len(conflicts)
}
