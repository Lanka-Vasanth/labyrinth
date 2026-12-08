package client

import (
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const TileSize = 16

var (
	wallColor  = color.RGBA{70, 76, 85, 255}
	floorColor = color.RGBA{25, 30, 36, 255}
)

func DrawWorld(screen *ebiten.Image, w *world.World) {
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			tile := w.At(world.Position{X: x, Y: y})

			clr := floorColor

			if tile == world.Wall {
				clr = wallColor
			}

			vector.FillRect(
				screen,
				float32(x*TileSize),
				float32(y*TileSize),
				TileSize,
				TileSize,
				clr,
				false,
			)
		}
	}
}
