package world

type Room struct {
	X      int
	Y      int
	Width  int
	Height int
}

func (room Room) Area() int {
	return room.Width * room.Height
}

func (room Room) Contains(pos Position) bool {
	return pos.X >= room.X && pos.X < room.X+room.Width &&
		pos.Y >= room.Y && pos.Y < room.Y+room.Height
}

func (room Room) Intersects(other Room, padding int) bool {
	return room.X < other.X+other.Width+padding &&
		room.X+room.Width+padding > other.X &&
		room.Y < other.Y+other.Height+padding &&
		room.Y+room.Height+padding > other.Y
}
