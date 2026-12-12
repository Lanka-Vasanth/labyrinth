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

func DrawWorld(screen *ebiten.Image, w *world.World, camera *Camera) {
	size := float32(camera.Scale())

	minX, minY, maxX, maxY := camera.VisibleBounds()

	minX = max(0, minX)
	minY = max(0, minY)

	maxX = min(w.Width, maxX)
	maxY = min(w.Height, maxY)

	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			pos := world.Position{X: x, Y: y}

			sx, sy := camera.WorldToScreen(
				float64(x),
				float64(y),
			)

			clr := color.RGBA{70, 76, 85, 255}

			if w.At(pos) == world.Floor {
				clr = color.RGBA{25, 30, 36, 255}
			}

			vector.FillRect(
				screen,
				sx,
				sy,
				size,
				size,
				clr,
				false,
			)
		}
	}

	DrawProps(screen, w, camera)
}

func DrawPlayers(screen *ebiten.Image, state *gameplay.State, camera *Camera) {
	for _, player := range state.Players {
		if player.Escaped {
			continue
		}

		x, y := camera.WorldToScreen(
			player.X,
			player.Y,
		)

		radius := float32(gameplay.PlayerRadius * camera.Scale())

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

func DrawProps(screen *ebiten.Image, w *world.World, camera *Camera) {
	scale := float32(camera.Scale())

	for _, prop := range w.Props {
		def := prop.Definition()

		x, y := camera.WorldToScreen(
			float64(prop.Position.X),
			float64(prop.Position.Y),
		)

		clr := color.RGBA{130, 85, 85, 255}

		if def.Solid {
			clr = color.RGBA{155, 120, 75, 255}
		}

		vector.FillRect(
			screen,
			x+1,
			y+1,
			float32(def.Width)*scale-2,
			float32(def.Height)*scale-2,
			clr,
			false,
		)

	}
}

func DrawSwitches(screen *ebiten.Image, w *world.World, camera *Camera) {
	for _, sw := range w.Switches {
		x, y := camera.WorldToScreen(
			float64(sw.Position.X)+0.5,
			float64(sw.Position.Y)+0.5,
		)

		size := float32(camera.Scale()) * 0.35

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

func DrawExit(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
) {
	x, y := tileCenter(camera, w.Exit.Position)

	scale := float32(camera.Scale())

	size := scale * 0.70

	clr := color.RGBA{125, 130, 140, 255}

	if w.Exit.Unlocked {
		clr = color.RGBA{100, 240, 170, 255}
	}

	vector.FillRect(
		screen,
		x-size/2,
		y-size/2,
		size,
		size,
		color.RGBA{35, 40, 45, 255},
		false,
	)

	vector.StrokeRect(
		screen,
		x-size/2,
		y-size/2,
		size,
		size,
		scale*0.045,
		clr,
		false,
	)

	if !w.Exit.Unlocked {
		vector.StrokeLine(
			screen,
			x, y-size/2,
			x, y+size/2,
			scale*0.045,
			clr,
			false,
		)
	} else {
		vector.FillRect(
			screen,
			x-size*0.20,
			y-size*0.30,
			size*0.40,
			size*0.60,
			clr,
			false,
		)
	}
}

func DrawMarkers(screen *ebiten.Image, state *gameplay.State, camera *Camera) {
	scale := float32(camera.Scale())

	for _, marker := range state.Markers {
		x, y := camera.WorldToScreen(
			float64(marker.Position.X)+0.5,
			float64(marker.Position.Y)+0.5,
		)

		clr := spawnColors[marker.OwnerID%len(spawnColors)]

		var dx float32
		var dy float32

		switch marker.Direction {
		case gameplay.North:
			dy = -1
		case gameplay.South:
			dy = 1
		case gameplay.East:
			dx = 1
		case gameplay.West:
			dx = -1
		}

		length := scale * 0.25
		head := scale * 0.15
		thickness := scale * 0.055

		startX := x - dx*length
		startY := y - dy*length

		endX := x + dx*length
		endY := y + dy*length

		vector.StrokeLine(
			screen,
			startX, startY,
			endX, endY,
			thickness,
			clr,
			false,
		)

		baseX := endX - dx*head
		baseY := endY - dy*head

		px := -dy
		py := dx

		vector.StrokeLine(
			screen,
			endX, endY,
			baseX+px*head,
			baseY+py*head,
			thickness,
			clr,
			false,
		)

		vector.StrokeLine(
			screen,
			endX, endY,
			baseX-px*head,
			baseY-py*head,
			thickness,
			clr,
			false,
		)
	}
}
