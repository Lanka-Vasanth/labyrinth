package generation

import (
	"math/rand"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func Generate(cfg Config) (*world.World, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	w := world.New(cfg.Width, cfg.Height)

	rng := rand.New(rand.NewSource(cfg.Seed))

	carveLabyrinth(w, rng)

	return w, nil
}
