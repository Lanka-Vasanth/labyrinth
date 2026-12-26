package gameplay

import "time"

const (
	TickRate          = 60
	TickDuration      = time.Second / TickRate
	KeyRevealDuration = 5 * time.Second
)

type Config struct {
	GameDuration      time.Duration
	InteractionRange  float64
	KeySnatchCooldown time.Duration
	MarkerLimit       int
}

func DefaultConfig() Config {
	return Config{
		GameDuration:      10 * time.Minute,
		InteractionRange:  1.0,
		KeySnatchCooldown: time.Second,
		MarkerLimit:       8,
	}
}
