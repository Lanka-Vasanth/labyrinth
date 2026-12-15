package generation

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func Generate(cfg Config) (*world.World, error) {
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
	batteryRNG := rand.New(rand.NewSource(cfg.Seed + 7))
	decoyRNG := rand.New(rand.NewSource(cfg.Seed + 8))

	puzzleStarted := time.Now()

	routes, protected, err := constructPuzzleRoutes(w, cfg.PlayerCount, puzzleRNG)
	if err != nil {
		return nil, err
	}

	placePuzzleRoutes(w, routes)
	fmt.Printf("Puzzle construction: %s\n", time.Since(puzzleStarted))

	occupied := constructDecoyBranches(w, routes, protected, decoyRNG)
	constructDecoyEmitters(w, cfg.PlayerCount*2, occupied, decoyRNG)

	carveLabyrinth(w, rng)
	carveRooms(w, cfg.Rooms, roomRNG)
	carveLoops(w, cfg.Loops, loopRNG)
	placeProps(w, cfg.Props, true, protected, propRNG)

	if !w.IsConnected() {
		return nil, fmt.Errorf("disconnected after terrain generation")
	}

	if err := placeSpawns(w, cfg.PlayerCount, spawnRNG); err != nil {
		return nil, err
	}

	if err := placeExit(w, protected, exitRNG); err != nil {
		return nil, err
	}

	if err := placeBatteries(w, batteryRNG); err != nil {
		return nil, err
	}

	placeProps(w, cfg.Props, false, nil, propRNG)

	validationStarted := time.Now()

	if err := validatePuzzleRoutes(w, routes); err != nil {
		return nil, err
	}

	fmt.Printf(
		"Puzzle validation: %s\n",
		time.Since(validationStarted),
	)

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
	}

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

	return w, nil
}
