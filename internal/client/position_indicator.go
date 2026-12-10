package client

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DrawPositionIndicator(screen *ebiten.Image, state *gameplay.State, player *gameplay.Player,
	x float32, y float32, width float32, height float32,
) {
	vector.FillRect(
		screen,
		x,
		y,
		width,
		height,
		uiInset,
		false,
	)

	drawBorder(screen, x, y, width, height)
	normalizedX := player.X / float64(state.World.Width)

	normalizedY := player.Y / float64(state.World.Height)

	normalizedX = math.Max(0, math.Min(1, normalizedX))
	normalizedY = math.Max(0, math.Min(1, normalizedY))

	const radius float32 = 4
	const padding float32 = 6

	dotX := x + padding + float32(normalizedX)*(width-padding*2)
	dotY := y + padding + float32(normalizedY)*(height-padding*2)

	clr := spawnColors[player.ID%len(spawnColors)]

	vector.FillCircle(
		screen,
		dotX,
		dotY,
		radius,
		clr,
		true,
	)
}
