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
	objectiveRNG := rand.New(rand.NewSource(cfg.Seed + 5))
	opticalRNG := rand.New(rand.NewSource(cfg.Seed + 6))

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

	placeProps(w, cfg.Props, propRNG)

	if !w.IsConnected() {
		return nil, fmt.Errorf("disconnected after prop generation")
	}

	if err := placeSpawns(w, cfg.PlayerCount, spawnRNG); err != nil {
		return nil, err
	}

	if err := placeExit(w, objectiveRNG); err != nil {
		return nil, err
	}

	if err := placeOptics(w, opticalRNG); err != nil {
		return nil, err
	}

	return w, nil
}
