package world

type Direction uint8

const (
	North Direction = iota
	South
	East
	West
)

func (direction Direction) Valid() bool {
	return direction <= West
}

func (direction Direction) Opposite() Direction {
	switch direction {
	case North:
		return South
	case South:
		return North
	case West:
		return East
	case East:
		return West
	}

	return direction
}

func (direction Direction) Offset() Position {
	switch direction {
	case North:
		return Position{Y: -1}
	case South:
		return Position{Y: 1}
	case West:
		return Position{X: -1}
	case East:
		return Position{X: 1}
	}

	return Position{}
}

func (direction Direction) Clockwise() Direction {
	switch direction {
	case North:
		return East
	case East:
		return South
	case South:
		return West
	case West:
		return North
	}

	return direction
}
