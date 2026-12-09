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

func MovePlayer(w *world.World, player *Player, input MoveInput, dt float64) {
	if player.Escaped {
		return
	}
	var dx float64
	var dy float64

	if input.Up {
		dy--
	}

	if input.Down {
		dy++
	}
	if input.Left {
		dx--
	}
	if input.Right {
		dx++
	}

	if dx == 0 && dy == 0 {
		return
	}

	if math.Abs(dx) > math.Abs(dy) {
		if dx > 0 {
			player.Facing = East
		} else {
			player.Facing = West
		}
	} else {
		if dy > 0 {
			player.Facing = South
		} else {
			player.Facing = North
		}
	}

	length := math.Hypot(dx, dy)

	dx = dx / length * PlayerSpeed * dt
	dy = dy / length * PlayerSpeed * dt

	if CanOccupy(w, player.X+dx, player.Y, PlayerRadius) {
		player.X += dx
	}

	if CanOccupy(w, player.X, player.Y+dy, PlayerRadius) {
		player.Y += dy
	}
}
