package world

type Position struct {
	X int
	Y int
}

func (pos Position) Add(other Position) Position {
	return Position{
		X: pos.X + other.X,
		Y: pos.Y + other.Y,
	}
}

var CardinalDirections = [4]Position{
	{X: 0, Y: -1}, // NORTH
	{X: 0, Y: 1},  // SOUTH
	{X: 1, Y: 0},  // EAST
	{X: -1, Y: 0}, // WEST
}
