package generation

import "fmt"

const (
	MinPlayers = 2
	MaxPlayers = 6
)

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

type PropConfig struct {
	SolidCount      int
	DecorativeCount int
	Attempts        int
}

type PuzzleConfig struct {
	MirrorPercentage         int
	MinSolutionReflections   int
	FalseMirrorPercentage    int
	MinSolutionMirrorChanges int
}

type Config struct {
	Width       int
	Height      int
	Seed        int64
	PlayerCount int

	Rooms  RoomConfig
	Loops  LoopConfig
	Props  PropConfig
	Puzzle PuzzleConfig
}

func DefaultConfig() Config {
	return Config{
		Width:       41,
		Height:      41,
		Seed:        96,
		PlayerCount: 2,

		Rooms: RoomConfig{
			Count:    22,
			Attempts: 1200,

			MinWidth:  4,
			MaxWidth:  7,
			MinHeight: 4,
			MaxHeight: 7,

			MinSpacing:   2,
			MinEntrances: 3,
			MaxCoverage:  0.20,
		},
		Loops: LoopConfig{
			Chance: 0.30,
		},
		Props: PropConfig{
			SolidCount:      44,
			DecorativeCount: 66,
			Attempts:        1200,
		},
		Puzzle: PuzzleConfig{
			MirrorPercentage:         100,
			MinSolutionReflections:   15,
			FalseMirrorPercentage:    40,
			MinSolutionMirrorChanges: 6,
		},
	}
}

func ConfigForPlayers(playerCount int) Config {
	cfg := DefaultConfig()

	cfg.PlayerCount = playerCount

	switch playerCount {
	case 2:
		cfg.Width = 43
	case 3:
		cfg.Width = 45
	case 4:
		cfg.Width = 47
	case 5:
		cfg.Width = 49
	case 6:
		cfg.Width = 51
	default:
		return cfg
	}
	cfg.Height = cfg.Width

	area := cfg.Width * cfg.Height
	const baseArea = 41 * 41

	scale := func(value int) int {
		return (value*area + baseArea/2) / baseArea
	}

	cfg.Rooms.Count = scale(cfg.Rooms.Count)
	cfg.Rooms.Attempts = scale(cfg.Rooms.Attempts)

	cfg.Props.SolidCount = scale(cfg.Props.SolidCount)
	cfg.Props.DecorativeCount = scale(cfg.Props.DecorativeCount)
	cfg.Props.Attempts = scale(cfg.Props.Attempts)

	return cfg
}

func (cfg Config) Validate() error {
	if cfg.PlayerCount < MinPlayers ||
		cfg.PlayerCount > MaxPlayers {
		return fmt.Errorf(
			"player count must be between %d and %d",
			MinPlayers,
			MaxPlayers,
		)
	}

	if cfg.Width < 5 || cfg.Height < 5 {
		return fmt.Errorf("world dimensions too small")
	}

	if cfg.Width%2 == 0 || cfg.Height%2 == 0 {
		return fmt.Errorf("world dimensions must be odd")
	}

	rooms := cfg.Rooms

	if rooms.Count < 0 || rooms.Attempts < 0 {
		return fmt.Errorf("invalid room count or attempts")
	}

	if rooms.MinWidth < 1 || rooms.MinHeight < 1 {
		return fmt.Errorf("room dimensions must be positive")
	}

	if rooms.MaxWidth < rooms.MinWidth ||
		rooms.MaxHeight < rooms.MinHeight {
		return fmt.Errorf("invalid room dimension range")
	}

	if rooms.MinSpacing < 0 {
		return fmt.Errorf("room spacing cannot be negative")
	}

	if rooms.MinEntrances < 1 {
		return fmt.Errorf("rooms must have at least one entrance")
	}

	if rooms.MaxCoverage < 0 || rooms.MaxCoverage > 1 {
		return fmt.Errorf("room coverage must be between 0 and 1")
	}

	if cfg.Loops.Chance < 0 || cfg.Loops.Chance > 1 {
		return fmt.Errorf("loop chance must be between 0 and 1")
	}

	if cfg.Props.SolidCount < 0 ||
		cfg.Props.DecorativeCount < 0 {
		return fmt.Errorf("prop counts cannot be negative")
	}

	if cfg.Props.Attempts < 0 {
		return fmt.Errorf("prop attempts cannot be negative")
	}

	if cfg.Puzzle.MirrorPercentage < 0 ||
		cfg.Puzzle.MirrorPercentage > 100 {
		return fmt.Errorf(
			"minimum incorrect mirror percentage must be between 0 and 100",
		)
	}

	if cfg.Puzzle.MinSolutionReflections < 1 {
		return fmt.Errorf("minimum solution reflections must be at least 1")
	}

	if cfg.Puzzle.FalseMirrorPercentage < 0 || cfg.Puzzle.FalseMirrorPercentage > 100 {
		return fmt.Errorf("ambiguous mirror percentage must be between 0 and 100")
	}

	if cfg.Puzzle.MinSolutionMirrorChanges < 1 {
		return fmt.Errorf(
			"minimum solution mirror changes must be at least 1",
		)
	}

	return nil
}
