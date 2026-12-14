package gameplay

import "github.com/Lanka-Vasanth/labyrinth/internal/world"

type Direction = world.Direction

const (
	North = world.North
	South = world.South
	East  = world.East
	West  = world.West
)

const (
	PlayerSpeed  = 2.0
	PlayerRadius = 0.28
)

type Player struct {
	ID   int
	Slot int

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
		Slot:   id,
		X:      float64(spawn.X) + 0.5,
		Y:      float64(spawn.Y) + 0.5,
		Facing: South,
	}
}
