package gameplay

import "github.com/Lanka-Vasanth/labyrinth/internal/world"

type Direction uint8

const (
	North Direction = iota
	South
	East
	West
)

const (
	PlayerSpeed  = 4.0
	PlayerRadius = 0.28
)

type Player struct {
	ID int

	X float64
	Y float64

	Facing Direction

	Escaped bool

	moving bool
	target world.Position
}

func NewPlayer(id int, spawn world.Position) *Player {
	return &Player{
		ID:     id,
		X:      float64(spawn.X) + 0.5,
		Y:      float64(spawn.Y) + 0.5,
		Facing: South,
	}
}
