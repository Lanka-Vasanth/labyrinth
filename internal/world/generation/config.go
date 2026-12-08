package generation

import "fmt"

type RoomConfig struct {
	Count    int
	Attempts int

	MinWidth  int
	MaxWidth  int
	MinHeight int
	MaxHeight int

	MinSpacing   int
	MinEntrances int
	MaxCoverage  float64
}

type LoopConfig struct {
	Chance float64
}

type Config struct {
	Width  int
	Height int
	Seed   int64

	Rooms RoomConfig
	Loops LoopConfig
}

func DefaultConfig() Config {
	return Config{
		Width:  41,
		Height: 41,
		Seed:   42,

		Rooms: RoomConfig{
			Count:    8,
			Attempts: 500,

			MinWidth:  4,
			MaxWidth:  6,
			MinHeight: 4,
			MaxHeight: 6,

			MinSpacing:   2,
			MinEntrances: 2,
			MaxCoverage:  0.15,
		},
		Loops: LoopConfig{
			Chance: 0.15,
		},
	}
}

func (cfg Config) Validate() error {
	if cfg.Width < 5 || cfg.Height < 5 {
		return fmt.Errorf("World Dimensions too small")
	}

	if cfg.Width%2 == 0 || cfg.Height%2 == 0 {
		return fmt.Errorf("World dimensions must be odd")
	}

	return nil
}
