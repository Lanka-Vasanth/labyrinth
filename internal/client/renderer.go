package client

import (
	"image/color"
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const TileSize = 16

var spawnColors = [...]color.RGBA{
	{249, 65, 68, 255},
	{249, 199, 79, 255},
	{144, 190, 109, 255},
	{87, 117, 144, 255},
	{243, 114, 44, 255},
	{67, 170, 139, 255},
}

func drawTileSprite(
	screen *ebiten.Image,
	sprite *ebiten.Image,
	camera *Camera,
	pos world.Position,
	quarterTurns int,
) {
	x, y := tileCenter(camera, pos)

	bounds := sprite.Bounds()

	options := &ebiten.DrawImageOptions{}

	options.GeoM.Translate(-float64(bounds.Dx())/2, -float64(bounds.Dy())/2)

	options.GeoM.Rotate(float64(quarterTurns) * math.Pi / 2)

	options.GeoM.Scale(camera.Zoom, camera.Zoom)

	options.GeoM.Translate(math.Round(float64(x)), math.Round(float64(y)))

	options.Filter = ebiten.FilterNearest

	screen.DrawImage(sprite, options)
}

func directionTurns(direction world.Direction) int {
	switch direction {
	case world.East:
		return 0
	case world.South:
		return 1
	case world.West:
		return 2
	case world.North:
		return 3
	}

	return 0
}

func DrawWorld(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
	sprites *spriteSet,
) {
	minX, minY, maxX, maxY := camera.VisibleBounds()

	minX = max(0, minX)
	minY = max(0, minY)

	maxX = min(w.Width, maxX)
	maxY = min(w.Height, maxY)

	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			pos := world.Position{
				X: x,
				Y: y,
			}

			sprite := sprites.wall

			if w.At(pos) == world.Floor {
				sprite = sprites.floor
			}

			sx, sy := camera.WorldToScreen(float64(x), float64(y))

			options := &ebiten.DrawImageOptions{}

			options.GeoM.Scale(camera.Zoom, camera.Zoom)

			options.GeoM.Translate(math.Round(float64(sx)), math.Round(float64(sy)))

			options.Filter = ebiten.FilterNearest

			screen.DrawImage(sprite, options)
		}
	}

	DrawProps(screen, w, camera)
}

func DrawPlayers(screen *ebiten.Image, state *gameplay.State, camera *Camera) {
	for _, player := range state.Players {
		x, y := camera.WorldToScreen(
			player.X,
			player.Y,
		)

		radius := float32(gameplay.PlayerRadius * camera.Scale())

		clr := spawnColors[player.Slot]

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

		if state.HasKey(player) {
			vector.StrokeCircle(
				screen,
				x, y,
				radius*1.45,
				2,
				keyColor,
				true,
			)
		}
	}
}

func DrawProps(screen *ebiten.Image, w *world.World, camera *Camera) {
	scale := float32(camera.Scale())

	for _, prop := range w.Props {
		def := prop.Definition()
		footprint := prop.Footprint()

		x, y := camera.WorldToScreen(
			float64(footprint.X),
			float64(footprint.Y),
		)

		clr := color.RGBA{130, 85, 85, 255}

		if def.Solid {
			clr = color.RGBA{155, 120, 75, 255}
		}

		vector.FillRect(
			screen,
			x+1,
			y+1,
			float32(footprint.Width)*scale-2,
			float32(footprint.Height)*scale-2,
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

func DrawMarkers(
	screen *ebiten.Image,
	state *gameplay.State,
	camera *Camera,
	sprites *spriteSet,
) {
	for _, marker := range state.Markers {
		owner := state.PlayerByID(marker.OwnerID)

		if owner == nil {
			continue
		}

		drawTileSprite(
			screen,
			sprites.marker.players[owner.Slot],
			camera,
			marker.Position,
			directionTurns(marker.Direction),
		)
	}
}
