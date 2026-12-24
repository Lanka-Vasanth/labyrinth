package client

import (
	"math"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
)

const (
	monkeyIdleDown = iota
	monkeyWalkDown
	monkeyIdleUp
	monkeyWalkUp
	monkeyWalkRight
)

const (
	monkeyIdleFrameDuration = 200 * time.Millisecond
	monkeyWalkFrameDuration = 100 * time.Millisecond

	monkeyWalkGracePeriod = 80 * time.Millisecond

	playerInterpolationTicks = 3
)

type playerVisual struct {
	x float64
	y float64

	targetX float64
	targetY float64

	remainingTicks int

	row   int
	frame int
	flip  bool

	elapsed   time.Duration
	walkGrace time.Duration
}

func monkeyIdleRow(facing gameplay.Direction) int {
	if facing == gameplay.North {
		return monkeyIdleUp
	}

	return monkeyIdleDown
}

func playerRenderPosition(player *gameplay.Player, visuals map[int]*playerVisual) (float64, float64) {
	if visual := visuals[player.ID]; visual != nil {
		return visual.x, visual.y
	}

	return player.X, player.Y
}

func (game *Game) updatePlayerVisuals() {
	if game.visualState != game.State {
		game.visualState = game.State
		game.playerVisuals = nil
	}

	if game.State == nil {
		return
	}

	if game.playerVisuals == nil {
		game.playerVisuals = make(map[int]*playerVisual)
	}

	for _, player := range game.State.Players {
		visual := game.playerVisuals[player.ID]

		if visual == nil {
			visual = &playerVisual{
				x:       player.X,
				y:       player.Y,
				targetX: player.X,
				targetY: player.Y,
				row:     monkeyIdleRow(player.Facing),
			}

			game.playerVisuals[player.ID] = visual
		}

		previousX := visual.x
		previousY := visual.y

		if game.Network == nil || game.State.Phase == gameplay.PhaseFinished {

			visual.x = player.X
			visual.y = player.Y

			visual.targetX = player.X
			visual.targetY = player.Y

			visual.remainingTicks = 0
		} else {
			if player.X != visual.targetX ||
				player.Y != visual.targetY {

				visual.targetX = player.X
				visual.targetY = player.Y

				visual.remainingTicks = playerInterpolationTicks
			}

			if visual.remainingTicks > 0 {
				remaining := float64(visual.remainingTicks)

				visual.x += (visual.targetX - visual.x) / remaining

				visual.y += (visual.targetY - visual.y) / remaining

				visual.remainingTicks--
			}
		}

		dx := visual.x - previousX
		dy := visual.y - previousY

		moving := math.Hypot(dx, dy) > 0.0001 && game.State.Phase != gameplay.PhaseFinished

		row := monkeyIdleRow(player.Facing)
		flip := false
		duration := monkeyIdleFrameDuration

		if moving {
			duration = monkeyWalkFrameDuration

			visual.walkGrace = monkeyWalkGracePeriod

			if math.Abs(dx) > math.Abs(dy) {
				row = monkeyWalkRight
				flip = dx < 0
			} else if dy < 0 {
				row = monkeyWalkUp
			} else {
				row = monkeyWalkDown
			}
		} else if game.Network != nil &&
			game.State.Phase != gameplay.PhaseFinished &&
			visual.walkGrace > 0 {

			visual.walkGrace = max(
				0,
				visual.walkGrace-gameplay.TickDuration,
			)

			if visual.walkGrace > 0 {
				row = visual.row
				flip = visual.flip
				duration = monkeyWalkFrameDuration
			}
		} else {
			visual.walkGrace = 0
		}

		if visual.row != row || visual.flip != flip {
			visual.row = row
			visual.flip = flip
			visual.frame = 0
			visual.elapsed = 0
		} else {
			visual.elapsed += gameplay.TickDuration

			for visual.elapsed >= duration {
				visual.elapsed -= duration
				visual.frame = (visual.frame + 1) % monkeyColumns
			}
		}
	}
}
