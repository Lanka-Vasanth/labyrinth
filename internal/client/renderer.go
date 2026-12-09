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

	DrawProps(screen, w)
}

func DrawProps(screen *ebiten.Image, w *world.World) {
	for _, prop := range w.Props {
		def := prop.Definition()

		clr := color.RGBA{130, 85, 85, 255}

		if def.Solid {
			clr = color.RGBA{155, 120, 75, 255}
		}

		vector.FillRect(
			screen,
			float32(prop.Position.X*TileSize)+1,
			float32(prop.Position.Y*TileSize)+1,
			float32(def.Width*TileSize)-2,
			float32(def.Height*TileSize)-2,
			clr,
			false,
		)

	}
}
