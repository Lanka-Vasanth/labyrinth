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
	PlayerSpeed  = 2.5
	PlayerRadius = 0.28
)

type Player struct {
	ID   int
	Slot int

	X float64
	Y float64

	Facing Direction

	moving bool
	target world.Position

	previousX float64
	previousY float64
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
