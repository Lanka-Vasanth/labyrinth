package client

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	LightRadius     = 5.0
	LightInnerRatio = 0.30
)

type Lighting struct {
	overlay *ebiten.Image
}

func NewLighting(camera *Camera) *Lighting {
	lighting := &Lighting{}

	lighting.Generate(camera)

	return lighting
}

func (lighting *Lighting) Generate(camera *Camera) {
	width := camera.Width
	height := camera.Height

	centerX := float64(width) / 2
	centerY := float64(height) / 2

	radius := LightRadius * camera.Scale()
	innerRadius := radius * LightInnerRatio

	pixels := make([]byte, width*height*4)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dx := float64(x) + 0.5 - centerX
			dy := float64(y) + 0.5 - centerY

			distance := math.Hypot(dx, dy)

			t := (distance - innerRadius) / (radius - innerRadius)

			t = math.Max(0, math.Min(1, t))

			t = t * t * (3 - 2*t)

			alpha := uint8(t * 255)

			index := (y*width + x) * 4

			pixels[index+3] = alpha
		}
	}

	if lighting.overlay != nil {
		lighting.overlay.Deallocate()
	}

	lighting.overlay = ebiten.NewImage(width, height)
	lighting.overlay.WritePixels(pixels)
}

func (lighting *Lighting) Draw(screen *ebiten.Image) {
	if lighting.overlay == nil {
		return
	}

	screen.DrawImage(lighting.overlay, nil)
}
