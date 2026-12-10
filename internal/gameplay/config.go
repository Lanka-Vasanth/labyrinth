package gameplay

import "time"

type Config struct {
	EscapeDuration   time.Duration
	InteractionRange float64
	MarkerLimit      int
}

func DefaultConfig() Config {
	return Config{
		EscapeDuration:   90 * time.Second,
		InteractionRange: 1.0,
		MarkerLimit:      8,
	}
}
