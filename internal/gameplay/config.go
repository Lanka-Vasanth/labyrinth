package gameplay

import "time"

const (
	TickRate     = 60
	TickDuration = time.Second / TickRate
)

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
