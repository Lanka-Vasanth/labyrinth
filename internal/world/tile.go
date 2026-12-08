package world

type Tile uint8

const (
	Wall Tile = iota
	Floor
)

func (tile Tile) Walkable() bool {
	return tile == Floor
}
