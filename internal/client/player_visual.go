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

	playerInterpolationDelayTicks  = 6
	playerInterpolationMaxLagTicks = 18
)

type playerPositionSample struct {
	tick uint64
	x    float64
	y    float64
}

type playerVisual struct {
	x float64
	y float64

	samples []playerPositionSample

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

func (visual *playerVisual) interpolatePosition(tick uint64, renderTick float64, x, y float64) {
	samples := visual.samples

	if len(samples) == 0 ||
		tick > samples[len(samples)-1].tick {

		samples = append(samples, playerPositionSample{
			tick: tick,
			x:    x,
			y:    y,
		})
	}

	discard := 0

	for discard+1 < len(samples) && float64(samples[discard+1].tick) <= renderTick {
		discard++
	}

	if discard > 0 {
		copy(samples, samples[discard:])
		samples = samples[:len(samples)-discard]
	}

	visual.samples = samples

	first := samples[0]

	if len(samples) == 1 ||
		renderTick <= float64(first.tick) {

		visual.x = first.x
		visual.y = first.y
		return
	}

	second := samples[1]

	alpha := (renderTick - float64(first.tick)) / float64(second.tick-first.tick)

	alpha = max(0.0, min(1.0, alpha))

	visual.x = first.x + (second.x-first.x)*alpha
	visual.y = first.y + (second.y-first.y)*alpha
}

func (game *Game) updatePlayerVisuals() {
	if game.State == nil {
		game.visualState = nil
		game.playerVisuals = nil
		return
	}

	if game.visualState != game.State || game.visualPhase != game.State.Phase {

		game.visualState = game.State
		game.visualPhase = game.State.Phase
		game.playerVisuals = nil

		game.visualTick = float64(game.lastTick) - playerInterpolationDelayTicks
	}

	if game.playerVisuals == nil {
		game.playerVisuals = make(map[int]*playerVisual)
	}

	if game.Network != nil && game.State.Phase.Playable() {
		latestTick := float64(game.lastTick)
		lead := latestTick - game.visualTick

		if lead > playerInterpolationMaxLagTicks {
			game.visualTick = latestTick - playerInterpolationDelayTicks
		} else {
			step := 1.0

			if lead > playerInterpolationDelayTicks+3 {
				step = 1.15
			} else if lead < playerInterpolationDelayTicks-2 {
				step = 0.85
			}

			game.visualTick = min(latestTick, game.visualTick+step)
		}
	}

	for _, player := range game.State.Players {
		visual := game.playerVisuals[player.ID]

		if visual == nil {
			visual = &playerVisual{
				x:   player.X,
				y:   player.Y,
				row: monkeyIdleRow(player.Facing),
			}

			game.playerVisuals[player.ID] = visual
		}

		previousX := visual.x
		previousY := visual.y

		if game.Network == nil || !game.State.Phase.Playable() {

			visual.x = player.X
			visual.y = player.Y
			visual.samples = nil
		} else {
			visual.interpolatePosition(
				game.lastTick,
				game.visualTick,
				player.X,
				player.Y,
			)
		}

		dx := visual.x - previousX
		dy := visual.y - previousY

		moving := math.Hypot(dx, dy) > 0.0001 && game.State.Phase.Playable()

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
			game.State.Phase.Playable() &&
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
