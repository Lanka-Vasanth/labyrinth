package client

import (
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var beamColor = color.RGBA{255, 215, 130, 255}

func tileCenter(camera *Camera, pos world.Position) (float32, float32) {
	return camera.WorldToScreen(
		float64(pos.X)+0.5,
		float64(pos.Y)+0.5,
	)
}

func DrawEmitters(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
	sprites *spriteSet,
) {
	for _, emitter := range w.Emitters {
		sprite := sprites.laser.neutral

		if battery := w.InsertedBatteryAt(
			emitter.Position,
		); battery != nil {
			sprite = sprites.laser.players[battery.OwnerSlot]
		}

		drawTileSprite(
			screen,
			sprite,
			camera,
			emitter.Position,
			directionTurns(emitter.Direction),
		)
	}
}

func DrawMirrors(
	screen *ebiten.Image,
	w *world.World,
	camera *Camera,
	sprites *spriteSet,
) {
	for _, mirror := range w.Mirrors {
		var turns int

		switch mirror.Orientation {
		case world.MirrorWN:
			turns = 0
		case world.MirrorNE:
			turns = 1
		case world.MirrorES:
			turns = 2
		case world.MirrorSW:
			turns = 3
		default:
			continue
		}

		drawTileSprite(
			screen,
			sprites.mirror,
			camera,
			mirror.Position,
			turns,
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
	sprites *spriteSet,
) {
	for _, receiver := range w.Switches {
		sprite := sprites.switchOff.players[receiver.OwnerSlot]

		if receiver.Active {
			sprite = sprites.switchOn.players[receiver.OwnerSlot]
		}

		drawTileSprite(
			screen,
			sprite,
			camera,
			receiver.Position,
			0,
		)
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
