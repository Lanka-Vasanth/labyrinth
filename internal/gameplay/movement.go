package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type MoveInput struct {
	Up    bool
	Down  bool
	Left  bool
	Right bool
}

func (input MoveInput) Direction(facing Direction) (Direction, bool) {
	up := input.Up && !input.Down
	down := input.Down && !input.Up
	left := input.Left && !input.Right
	right := input.Right && !input.Left

	switch facing {
	case North:
		if up {
			return North, true
		}
	case South:
		if down {
			return South, true
		}
	case West:
		if left {
			return West, true
		}
	case East:
		if right {
			return East, true
		}
	}

	switch {
	case up:
		return North, true
	case down:
		return South, true
	case left:
		return West, true
	case right:
		return East, true
	}

	return facing, false
}

func oppositeDirection(direction Direction) Direction {
	switch direction {
	case North:
		return South
	case South:
		return North
	case East:
		return West
	case West:
		return East
	}

	return direction
}

func directionOffset(direction Direction) world.Position {
	switch direction {
	case North:
		return world.Position{Y: -1}
	case South:
		return world.Position{Y: 1}
	case East:
		return world.Position{X: 1}
	case West:
		return world.Position{X: -1}
	}

	return world.Position{}
}

func movePlayer(w *world.World, player *Player, input MoveInput, dt float64) {
	if player.Escaped || dt <= 0 {
		return
	}

	if player.moving {
		direction, ok := input.Direction(player.Facing)

		if ok && direction == oppositeDirection(player.Facing) {
			player.target = player.target.Add(directionOffset(direction))

			player.Facing = direction
		}
	}

	remaining := PlayerSpeed * dt

	for remaining > 0 {
		if !player.moving {
			direction, ok := input.Direction(player.Facing)

			if !ok {
				return
			}

			current := world.Position{
				X: int(math.Floor(player.X)),
				Y: int(math.Floor(player.Y)),
			}

			target := current.Add(directionOffset(direction))

			player.Facing = direction

			if !w.IsWalkable(target) {
				return
			}

			player.target = target
			player.moving = true
		}

		targetX := float64(player.target.X) + 0.5
		targetY := float64(player.target.Y) + 0.5

		dx := targetX - player.X
		dy := targetY - player.Y

		distance := math.Abs(dx) + math.Abs(dy)

		if remaining >= distance {
			player.X = targetX
			player.Y = targetY

			player.moving = false
			remaining -= distance

			continue
		}

		player.X += dx / distance * remaining
		player.Y += dy / distance * remaining

		return
	}
}
