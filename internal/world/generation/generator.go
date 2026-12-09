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

	carveLabyrinth(w, rng)
	carveRooms(w, cfg.Rooms, roomRNG)
	carveLoops(w, cfg.Loops, loopRNG)

	if !w.IsConnected() {
		return nil, fmt.Errorf("Genereted world is disconnected")
	}

	return w, nil
}
