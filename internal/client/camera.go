package client

import "math"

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
