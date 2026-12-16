package world

type Occupancy uint8

const (
	Unoccupied Occupancy = iota
	Decorative
	Solid
)

type World struct {
	Width  int
	Height int

	Tiles []Tile
	Rooms []Room
	Props []Prop

	Spawns []Position
	Exit   Exit

	Key       Key
	Switches  []Switch
	Emitters  []Emitter
	Mirrors   []Mirror
	Batteries []Battery

	occupancy []Occupancy
}

func New(width int, height int) *World {
	return &World{
		Width:     width,
		Height:    height,
		Tiles:     make([]Tile, width*height),
		occupancy: make([]Occupancy, width*height),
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
	return world.InBounds(pos) &&
		pos != world.Exit.Position &&
		world.At(pos).Walkable() &&
		world.occupancy[world.Index(pos)] != Solid
}

func (world *World) HasProp(pos Position) bool {
	return world.InBounds(pos) &&
		world.occupancy[world.Index(pos)] != Unoccupied
}
