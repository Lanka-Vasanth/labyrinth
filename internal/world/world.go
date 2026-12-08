package world

type World struct {
	Width  int
	Height int

	Tiles []Tile
	Rooms []Room
}

func New(width int, height int) *World {
	return &World{
		Width:  width,
		Height: height,
		Tiles:  make([]Tile, width*height),
	}
}

func (world *World) InBounds(pos Position) bool {
	return pos.X >= 0 && pos.X < world.Width &&
		pos.Y >= 0 && pos.Y < world.Height
}

func (world *World) Index(pos Position) int {
	return pos.Y*world.Width + pos.X
}

func (world *World) At(pos Position) Tile {
	return world.Tiles[world.Index(pos)]
}

func (world *World) Set(pos Position, tile Tile) {
	world.Tiles[world.Index(pos)] = tile
}

func (world *World) IsWalkable(pos Position) bool {
	return world.InBounds(pos) && world.At(pos).Walkable()
}
