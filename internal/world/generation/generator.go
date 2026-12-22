package generation

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type puzzleDebug struct {
	effectiveSeed int64
	routes        []puzzleRoute
}

var (
	errPuzzleScramble = errors.New("puzzle scrambling failed")
	errPuzzleLayout   = errors.New("puzzle layout rejected")
)

func generateOnce(cfg Config, debug *puzzleDebug) (*world.World, error) {
	started := time.Now()

	defer func() {
		fmt.Printf("Generation: seed=%d players=%d size=%dx%d duration=%s\n",
			cfg.Seed,
			cfg.PlayerCount,
			cfg.Width,
			cfg.Height,
			time.Since(started),
		)
	}()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	w := world.New(cfg.Width, cfg.Height)

	rng := rand.New(rand.NewSource(cfg.Seed))
	roomRNG := rand.New(rand.NewSource(cfg.Seed + 1))
	loopRNG := rand.New(rand.NewSource(cfg.Seed + 2))
	propRNG := rand.New(rand.NewSource(cfg.Seed + 3))
	spawnRNG := rand.New(rand.NewSource(cfg.Seed + 4))
	exitRNG := rand.New(rand.NewSource(cfg.Seed + 5))
	puzzleRNG := rand.New(rand.NewSource(cfg.Seed + 6))
	decoyRNG := rand.New(rand.NewSource(cfg.Seed + 8))
	scrambleRNG := rand.New(rand.NewSource(cfg.Seed + 9))

	puzzleStarted := time.Now()

	routes, protected, err := constructPuzzleRoutes(w, cfg.PlayerCount, cfg.Puzzle, puzzleRNG)
	if err != nil {
		return nil, err
	}

	placePuzzleRoutes(w, routes)
	fmt.Printf("Puzzle construction: %s\n", time.Since(puzzleStarted))
	if err := validateMinimumReflections(w, cfg.Puzzle); err != nil {
		return nil, fmt.Errorf("intended network: %w", err)
	}

	occupied := constructDecoyBranches(w, routes, protected, cfg.Puzzle, decoyRNG)
	constructDecoyEmitters(w, cfg.PlayerCount*2, occupied, decoyRNG)

	if err := validateMinimumReflections(w, cfg.Puzzle); err != nil {
		return nil, fmt.Errorf("decoy network: %w", err)
	}

	carveLabyrinth(w, rng)
	carveRooms(w, cfg.Rooms, roomRNG)
	carveLoops(w, cfg.Loops, loopRNG)

	if err := repairOpticalShortcuts(w, occupied, cfg.Puzzle); err != nil {
		return nil, fmt.Errorf("terrain network: %w", err)
	}

	placeProps(w, cfg.Props, true, occupied, propRNG)

	if !w.IsConnected() {
		return nil, fmt.Errorf(
			"%w: disconnected after terrain generation",
			errPuzzleLayout,
		)
	}

	if err := placeSpawns(w, cfg.PlayerCount, spawnRNG); err != nil {
		return nil, fmt.Errorf(
			"%w: spawn placement: %v",
			errPuzzleLayout,
			err,
		)
	}

	if err := placeExit(w, occupied, exitRNG); err != nil {
		return nil, fmt.Errorf(
			"%w: exit placement: %v",
			errPuzzleLayout,
			err,
		)
	}

	initializeBatteries(w)

	placeProps(w, cfg.Props, false, nil, propRNG)

	validationStarted := time.Now()

	if err := validatePuzzleRoutes(w, routes); err != nil {
		return nil, err
	}

	complexityStarted := time.Now()

	if err := validateMinimumReflections(w, cfg.Puzzle); err != nil {
		return nil, err
	}

	fmt.Printf(
		"Puzzle complexity validation: %s (minimum=%d reflections)\n",
		time.Since(complexityStarted),
		cfg.Puzzle.MinSolutionReflections,
	)

	fmt.Printf(
		"Puzzle validation: %s\n",
		time.Since(validationStarted),
	)

	scrambleStarted := time.Now()

	if err := scramblePuzzle(w, routes, cfg.Puzzle, scrambleRNG); err != nil {
		return nil, err
	}

	fmt.Printf("Puzzle scrambling: %s\n", time.Since(scrambleStarted))

	for slot, route := range routes {
		length := len(route.path) - 1
		short, preferred, long, longest := straightSectionStats(route.path)

		fmt.Printf(
			"  Sections: short=%d preferred=%d long=%d longest=%d\n",
			short,
			preferred,
			long,
			longest,
		)

		fmt.Printf(
			"Route %d: emitter=%v switch=%v length=%d mirrors=%d avgStraight=%.1f\n",
			slot+1,
			route.path[0],
			route.path[len(route.path)-1],
			length,
			len(route.mirrors),
			float64(length)/float64(len(route.mirrors)+1),
		)

		incorrect := 0

		for _, mirror := range route.mirrors {
			index, ok := w.MirrorAt(mirror.Position)

			if ok && w.Mirrors[index].Orientation !=
				mirror.Orientation {
				incorrect++
			}
		}

		incorrectPercent := 0.0

		if len(route.mirrors) > 0 {
			incorrectPercent = 100 *
				float64(incorrect) /
				float64(len(route.mirrors))
		}

		fmt.Printf(
			"  Incorrect mirrors: %d/%d (%.1f%%, minimum=%d%%)\n",
			incorrect,
			len(route.mirrors),
			incorrectPercent,
			cfg.Puzzle.MirrorPercentage,
		)

		ambiguous := countAmbiguousMirrors(w, route)

		ambiguousPercentage := 0.0

		if len(route.mirrors) > 0 {
			ambiguousPercentage =
				100 * float64(ambiguous) /
					float64(len(route.mirrors))
		}

		fmt.Printf(
			"  Ambiguous mirrors: %d/%d "+
				"(%.1f%%, target=%d%%)\n",
			ambiguous,
			len(route.mirrors),
			ambiguousPercentage,
			cfg.Puzzle.FalseMirrorPercentage,
		)
	}

	fmt.Printf(
		"Puzzle initial switch hit: %t\n",
		hasInitialSwitchHit(w),
	)

	shared, conflicts := sharedMirrorStats(routes)

	fmt.Printf(
		"Puzzle: switches=%d emitters=%d decoyEmitters=%d mirrors=%d shared=%d conflicts=%d\n",
		len(w.Switches),
		len(w.Emitters),
		len(w.Emitters)-len(routes),
		len(w.Mirrors),
		shared,
		conflicts,
	)

	if debug != nil {
		debug.effectiveSeed = cfg.Seed
		debug.routes = routes
	}

	return w, nil
}

func Generate(cfg Config) (*world.World, error) {
	return generate(cfg, nil)
}

func generate(cfg Config, debug *puzzleDebug) (*world.World, error) {
	const maxAttempts = 16
	const seedStride int64 = 1_000_003

	var lastErr error

	started := time.Now()

	for attempt := 0; attempt < maxAttempts; attempt++ {
		attemptConfig := cfg

		attemptConfig.Seed =
			cfg.Seed + int64(attempt)*seedStride

		w, err := generateOnce(attemptConfig, debug)

		if err == nil {
			if attempt > 0 {
				fmt.Printf(
					"Generation retry succeeded: "+
						"seed=%d effectiveSeed=%d "+
						"attempts=%d total=%s\n",
					cfg.Seed,
					attemptConfig.Seed,
					attempt+1,
					time.Since(started),
				)
			}

			return w, nil
		}

		if !errors.Is(err, errPuzzleScramble) {
			if !errors.Is(err, errPuzzleLayout) {
				return nil, err
			}
		}

		lastErr = err

		fmt.Printf(
			"Generation layout rejected: "+
				"seed=%d effectiveSeed=%d "+
				"attempt=%d reason=%v\n",
			cfg.Seed,
			attemptConfig.Seed,
			attempt+1,
			err,
		)
	}

	return nil, fmt.Errorf(
		"generation failed for seed %d after %d attempts: %w",
		cfg.Seed,
		maxAttempts,
		lastErr,
	)
}
