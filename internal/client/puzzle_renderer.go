package client

import (
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	beamColor = color.RGBA{255, 215, 130, 255}

	emitterBaseColor = color.RGBA{55, 62, 70, 255}
	emitterOffColor  = color.RGBA{145, 150, 155, 255}
	emitterOnColor   = color.RGBA{245, 190, 85, 255}

	mirrorFaceColor = color.RGBA{210, 225, 235, 255}
	mirrorBackColor = color.RGBA{65, 72, 82, 255}
)

func tileCenter(camera *Camera, pos world.Position) (float32, float32) {
	return camera.WorldToScreen(
		float64(pos.X)+0.5,
		float64(pos.Y)+0.5,
	)
}

func DrawEmitters(screen *ebiten.Image, w *world.World, camera *Camera) {
	scale := float32(camera.Scale())

	for _, emitter := range w.Emitters {
		x, y := tileCenter(camera, emitter.Position)

		offset := emitter.Direction.Offset()

		dx := float32(offset.X)
		dy := float32(offset.Y)

		clr := emitterOffColor

		if battery := w.InsertedBatteryAt(emitter.Position); battery != nil {
			clr = spawnColors[battery.OwnerSlot]
		}

		vector.FillCircle(
			screen,
			x, y,
			scale*0.32,
			emitterBaseColor,
			true,
		)

		vector.StrokeCircle(
			screen,
			x, y,
			scale*0.32,
			scale*0.035,
			emitterOffColor,
			true,
		)

		endX := x + dx*scale*0.30
		endY := y + dy*scale*0.30

		vector.StrokeLine(
			screen,
			x, y,
			endX, endY,
			scale*0.19,
			clr,
			true,
		)

		px := -dy
		py := dx

		vector.StrokeLine(
			screen,
			endX-px*scale*0.11,
			endY-py*scale*0.11,
			endX+px*scale*0.11,
			endY+py*scale*0.11,
			scale*0.045,
			color.White,
			true,
		)

		vector.FillCircle(
			screen,
			x, y,
			scale*0.075,
			clr,
			true,
		)
	}
}

func DrawMirrors(screen *ebiten.Image, w *world.World, camera *Camera) {
	scale := float32(camera.Scale())

	for _, mirror := range w.Mirrors {
		x, y := tileCenter(camera, mirror.Position)

		var nx, ny float32

		switch mirror.Orientation {
		case world.MirrorNE:
			nx, ny = 1, -1

		case world.MirrorES:
			nx, ny = 1, 1

		case world.MirrorSW:
			nx, ny = -1, 1

		case world.MirrorWN:
			nx, ny = -1, -1

		default:
			continue
		}

		nx *= 0.70710678
		ny *= 0.70710678

		tx := -ny
		ty := nx

		length := scale * 0.43
		thickness := scale * 0.13

		x1 := x - tx*length
		y1 := y - ty*length

		x2 := x + tx*length
		y2 := y + ty*length

		vector.StrokeLine(
			screen,
			x1, y1,
			x2, y2,
			thickness,
			color.RGBA{20, 25, 30, 255},
			true,
		)

		backOffset := thickness * 0.30

		vector.StrokeLine(
			screen,
			x1-nx*backOffset,
			y1-ny*backOffset,
			x2-nx*backOffset,
			y2-ny*backOffset,
			thickness*0.40,
			mirrorBackColor,
			true,
		)

		faceOffset := thickness * 0.30

		vector.StrokeLine(
			screen,
			x1+nx*faceOffset,
			y1+ny*faceOffset,
			x2+nx*faceOffset,
			y2+ny*faceOffset,
			thickness*0.40,
			mirrorFaceColor,
			true,
		)
	}
}

func DrawBeams(screen *ebiten.Image, state *gameplay.State, camera *Camera) {
	scale := float32(camera.Scale())

	for _, segment := range state.Beams {
		x1, y1 := tileCenter(camera, segment.From)
		x2, y2 := tileCenter(camera, segment.To)

		vector.StrokeLine(
			screen,
			x1, y1,
			x2, y2,
			scale*0.045,
			beamColor,
			true,
		)
	}
}

func DrawPuzzleTarget(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
	camera *Camera,
) {
	if state.Phase != gameplay.PhasePuzzle {
		return
	}

	emitter, mirror := state.PuzzleTarget(player)

	var pos world.Position

	switch {
	case emitter != nil:
		pos = emitter.Position

	case mirror != nil:
		pos = mirror.Position

	default:
		return
	}

	x, y := tileCenter(camera, pos)

	scale := float32(camera.Scale())
	size := scale * 0.85

	vector.StrokeRect(
		screen,
		x-size/2,
		y-size/2,
		size,
		size,
		scale*0.025,
		color.RGBA{210, 210, 195, 255},
		false,
	)
}

func DrawBatteries(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
) {
	scale := float32(camera.Scale())

	for _, battery := range w.Batteries {
		if battery.Location != world.BatteryGround {
			continue
		}

		x, y := tileCenter(camera, battery.Position)

		drawBattery(
			screen,
			x, y,
			scale*0.72,
			spawnColors[battery.OwnerSlot],
		)
	}
}

func DrawSwitches(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
) {
	scale := float32(camera.Scale())

	for _, receiver := range w.Switches {
		x, y := tileCenter(camera, receiver.Position)

		clr := spawnColors[receiver.OwnerSlot]

		size := scale * 0.60
		left := x - size/2
		top := y - size/2

		vector.FillRect(
			screen,
			left, top,
			size, size,
			color.RGBA{35, 39, 44, 255},
			true,
		)

		vector.StrokeRect(
			screen,
			left, top,
			size, size,
			scale*0.045,
			clr,
			true,
		)

		if receiver.Active {
			vector.FillCircle(
				screen,
				x, y,
				scale*0.19,
				clr,
				true,
			)
		} else {
			vector.StrokeCircle(
				screen,
				x, y,
				scale*0.19,
				scale*0.035,
				clr,
				true,
			)
		}
	}
}

func drawBattery(
	screen *ebiten.Image,
	x, y, size float32,
	clr color.RGBA,
) {
	width := size * 0.48
	height := size * 0.68

	left := x - width/2
	top := y - height/2

	vector.FillRect(
		screen,
		left, top,
		width, height,
		clr,
		true,
	)

	vector.FillRect(
		screen,
		x-width*0.22,
		top-size*0.10,
		width*0.44,
		size*0.10,
		clr,
		true,
	)

	vector.StrokeRect(
		screen,
		left, top,
		width, height,
		size*0.035,
		color.RGBA{25, 28, 32, 255},
		true,
	)

	symbolColor := color.RGBA{25, 28, 32, 255}

	vector.StrokeLine(
		screen,
		x-width*0.22, y,
		x+width*0.22, y,
		size*0.045,
		symbolColor,
		true,
	)

	vector.StrokeLine(
		screen,
		x, y-width*0.22,
		x, y+width*0.22,
		size*0.045,
		symbolColor,
		true,
	)
}

var keyColor = color.RGBA{
	235, 192, 85, 255,
}

func DrawKey(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
) {
	if w.Key.Location != world.KeyGround {
		return
	}

	x, y := tileCenter(camera, w.Key.Position)

	drawKey(
		screen,
		x, y,
		float32(camera.Scale())*0.85,
	)
}

func drawKey(
	screen *ebiten.Image,
	x, y, size float32,
) {
	radius := size * 0.16
	stroke := size * 0.075

	vector.StrokeCircle(
		screen,
		x-size*0.19,
		y,
		radius,
		stroke,
		keyColor,
		true,
	)

	vector.StrokeLine(
		screen,
		x-size*0.03, y,
		x+size*0.35, y,
		stroke,
		keyColor,
		true,
	)

	vector.StrokeLine(
		screen,
		x+size*0.24, y,
		x+size*0.24, y+size*0.16,
		stroke,
		keyColor,
		true,
	)

	vector.StrokeLine(
		screen,
		x+size*0.35, y,
		x+size*0.35, y+size*0.11,
		stroke,
		keyColor,
		true,
	)
}
