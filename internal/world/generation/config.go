package generation

import "fmt"

type Config struct {
	Width  int
	Height int
	Seed   int64
}

func DefaultConfig() Config {
	return Config{
		Width:  41,
		Height: 41,
		Seed:   42,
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
