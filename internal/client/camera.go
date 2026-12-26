package client

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
)

type Camera struct {
	X float64
	Y float64

	Width  int
	Height int

	Zoom float64
}

func NewCamera(width int, height int, zoom float64) *Camera {
	return &Camera{
		Width:  width,
		Height: height,
		Zoom:   zoom,
	}
}

func (camera *Camera) Follow(x float64, y float64) {
	camera.X = x
	camera.Y = y
}

func (camera *Camera) Scale() float64 {
	return float64(TileSize) * camera.Zoom
}

func (camera *Camera) WorldToScreen(x float64, y float64) (float32, float32) {
	scale := camera.Scale()

	sx := (x-camera.X)*scale + float64(camera.Width)/2
	sy := (y-camera.Y)*scale + float64(camera.Height)/2

	return float32(sx), float32(sy)
}

func (camera *Camera) VisibleBounds() (minX int, minY int, maxX int, maxY int) {
	scale := camera.Scale()

	halfWidth := float64(camera.Width) / (2 * scale)
	halfHeight := float64(camera.Height) / (2 * scale)

	minX = int(math.Floor(camera.X - halfWidth))
	minY = int(math.Floor(camera.Y - halfHeight))

	maxX = int(math.Ceil(camera.X + halfWidth))
	maxY = int(math.Ceil(camera.Y + halfHeight))

	return
}

func (game *Game) updateRevealClock() {
	if game.State == nil || game.State.Phase != gameplay.PhaseKeyReveal {

		game.revealElapsed = 0
		game.revealState = nil

		return
	}

	serverElapsed := max(0, gameplay.KeyRevealDuration-game.State.KeyRevealRemaining)

	if game.revealState != game.State {
		game.revealState = game.State
		game.revealElapsed = serverElapsed

		return
	}

	game.revealElapsed = min(
		gameplay.KeyRevealDuration,
		max(serverElapsed, game.revealElapsed+gameplay.TickDuration),
	)
}

func smoothStep(t float64) float64 {
	t = max(0.0, min(1.0, t))

	return t * t * (3 - 2*t)
}

func (game *Game) revealCameraPosition(playerX, playerY float64) (float64, float64) {
	if game.State.Phase != gameplay.PhaseKeyReveal {
		return playerX, playerY
	}

	const (
		panStart    = 0.5
		panEnd      = 2.0
		returnStart = 3.0
		returnEnd   = 4.75
	)

	elapsed := game.revealElapsed.Seconds()

	keyX := float64(game.State.World.Key.Position.X) + 0.5

	keyY := float64(game.State.World.Key.Position.Y) + 0.5

	var progress float64

	switch {
	case elapsed < panStart:
		progress = 0

	case elapsed < panEnd:
		progress = smoothStep((elapsed - panStart) / (panEnd - panStart))

	case elapsed < returnStart:
		progress = 1

	case elapsed < returnEnd:
		progress = 1 - smoothStep((elapsed-returnStart)/(returnEnd-returnStart))

	default:
		progress = 0
	}

	x := playerX + (keyX-playerX)*progress
	y := playerY + (keyY-playerY)*progress

	return x, y
}
