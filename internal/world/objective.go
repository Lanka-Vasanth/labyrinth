package world

type Switch struct {
	Position  Position
	Activated bool
}

type Exit struct {
	Position Position
	Unlocked bool
}
