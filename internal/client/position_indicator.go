package client

import (
	"image/color"
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DrawPositionIndicator(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
	x, y, width, height float32,
) {
	vector.FillRect(
		screen,
		x, y,
		width, height,
		uiInset,
		false,
	)

	drawBorder(screen, x, y, width, height)

	const padding float32 = 8

	worldWidth := float32(state.World.Width)
	worldHeight := float32(state.World.Height)

	if worldWidth <= 0 || worldHeight <= 0 {
		return
	}

	scale := min(
		(width-padding*2)/worldWidth,
		(height-padding*2)/worldHeight,
	)

	originX := x + (width-worldWidth*scale)/2
	originY := y + (height-worldHeight*scale)/2

	toCompass := func(
		wx, wy float64,
	) (float32, float32) {
		wx = math.Max(
			0,
			math.Min(float64(worldWidth), wx),
		)

		wy = math.Max(
			0,
			math.Min(float64(worldHeight), wy),
		)

		return originX + float32(wx)*scale,
			originY + float32(wy)*scale
	}

	if state.Phase == gameplay.PhasePuzzle || state.Phase == gameplay.PhaseKeyReveal {
		for _, segment := range state.Beams {
			x1, y1 := toCompass(
				float64(segment.From.X)+0.5,
				float64(segment.From.Y)+0.5,
			)

			x2, y2 := toCompass(
				float64(segment.To.X)+0.5,
				float64(segment.To.Y)+0.5,
			)

			vector.StrokeLine(
				screen,
				x1, y1,
				x2, y2,
				1.5,
				beamColor,
				true,
			)
		}
	}

	exitX, exitY := toCompass(
		float64(state.World.Exit.Position.X)+0.5,
		float64(state.World.Exit.Position.Y)+0.5,
	)

	exitColor := color.RGBA{160, 164, 170, 255}

	if state.World.Exit.Unlocked {
		exitColor = color.RGBA{100, 240, 170, 255}
	}

	const exitSize float32 = 7

	vector.FillRect(
		screen,
		exitX-exitSize/2,
		exitY-exitSize/2,
		exitSize,
		exitSize,
		exitColor,
		false,
	)

	if state.Phase == gameplay.PhasePuzzle || state.Phase == gameplay.PhaseKeyReveal {
		for _, receiver := range state.World.Switches {
			if !receiver.Active {
				continue
			}

			x, y := toCompass(
				float64(receiver.Position.X)+0.5,
				float64(receiver.Position.Y)+0.5,
			)

			clr := spawnColors[receiver.OwnerSlot]

			vector.FillCircle(
				screen,
				x, y,
				3,
				clr,
				true,
			)
		}
	}

	if state.Phase == gameplay.PhaseKeyRace {
		for _, other := range state.Players {
			if other.Slot == player.Slot {
				continue
			}

			otherX, otherY := toCompass(other.X, other.Y)

			vector.FillCircle(
				screen,
				otherX,
				otherY,
				3,
				spawnColors[other.Slot],
				true,
			)
		}
	}

	playerX, playerY := toCompass(
		player.X,
		player.Y,
	)

	clr := spawnColors[player.Slot]

	vector.FillCircle(
		screen,
		playerX,
		playerY,
		4,
		clr,
		true,
	)
}
