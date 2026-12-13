package generation

import (
	"fmt"
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func Generate(cfg Config) (*world.World, error) {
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

	carveLabyrinth(w, rng)
	if !w.IsConnected() {
		return nil, fmt.Errorf("disconnected after labyrinth generation")
	}

	carveRooms(w, cfg.Rooms, roomRNG)
	if !w.IsConnected() {
		return nil, fmt.Errorf("disconnected after room generation")
	}

	carveLoops(w, cfg.Loops, loopRNG)
	if !w.IsConnected() {
		return nil, fmt.Errorf("disconnected after loop generation")
	}

	placeProps(w, cfg.Props, true, propRNG)

	if !w.IsConnected() {
		return nil, fmt.Errorf("disconnected after prop generation")
	}

	if err := placeSpawns(w, cfg.PlayerCount, spawnRNG); err != nil {
		return nil, err
	}

	if err := placeExit(w, exitRNG); err != nil {
		return nil, err
	}

	if err := placePuzzle(w, puzzleRNG); err != nil {
		return nil, err
	}

	placeProps(w, cfg.Props, false, propRNG)

	return w, nil
}
