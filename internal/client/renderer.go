package client

import (
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const TileSize = 16

var (
	wallColor  = color.RGBA{70, 76, 85, 255}
	floorColor = color.RGBA{25, 30, 36, 255}
)

var spawnColors = [...]color.RGBA{
	{220, 90, 90, 255},
	{90, 140, 220, 255},
	{90, 200, 120, 255},
	{220, 190, 90, 255},
	{170, 110, 220, 255},
	{90, 200, 200, 255},
}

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
	DrawSwitches(screen, w)
	DrawExit(screen, w)
}

func DrawPlayers(screen *ebiten.Image, state *gameplay.State) {
	for _, player := range state.Players {
		x := float32(player.X * float64(TileSize))
		y := float32(player.Y * float64(TileSize))

		radius := float32(gameplay.PlayerRadius * float64(TileSize))

		clr := spawnColors[player.ID%len(spawnColors)]

		vector.FillCircle(
			screen,
			x,
			y,
			radius,
			clr,
			false,
		)

		fx, fy := x, y

		switch player.Facing {
		case gameplay.North:
			fy -= radius

		case gameplay.South:
			fy += radius

		case gameplay.East:
			fx += radius

		case gameplay.West:
			fx -= radius
		}

		vector.StrokeLine(
			screen,
			x,
			y,
			fx,
			fy,
			2,
			color.White,
			false,
		)
	}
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

func DrawSwitches(screen *ebiten.Image, w *world.World) {
	for _, sw := range w.Switches {
		x := float32(sw.Position.X*TileSize) +
			float32(TileSize)/2

		y := float32(sw.Position.Y*TileSize) +
			float32(TileSize)/2

		size := float32(TileSize) * 0.35

		clr := color.RGBA{240, 165, 65, 255}

		if sw.Activated {
			clr = color.RGBA{100, 220, 130, 255}
		}

		var path vector.Path

		path.MoveTo(x, y-size)
		path.LineTo(x+size, y)
		path.LineTo(x, y+size)
		path.LineTo(x-size, y)
		path.Close()

		vector.FillRect(
			screen,
			x-size,
			y-size,
			size*2,
			size*2,
			clr,
			false,
		)
	}
}

func DrawExit(screen *ebiten.Image, w *world.World) {
	pos := w.Exit.Position

	clr := color.RGBA{190, 190, 210, 255}

	if w.Exit.Unlocked {
		clr = color.RGBA{100, 240, 170, 255}
	}

	vector.FillRect(
		screen,
		float32(pos.X*TileSize)+2,
		float32(pos.Y*TileSize)+2,
		float32(TileSize)-4,
		float32(TileSize)-4,
		clr,
		false,
	)
}
