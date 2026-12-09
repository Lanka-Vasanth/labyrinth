package gameplay

import (
	"math"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func CanOccupy(w *world.World, x float64, y float64, radius float64) bool {
	minX := int(math.Floor(x - radius))
	maxX := int(math.Floor(x + radius))

	minY := int(math.Floor(y - radius))
	maxY := int(math.Floor(y + radius))

	for ty := minY; ty <= maxY; ty++ {
		for tx := minX; tx <= maxX; tx++ {
			pos := world.Position{
				X: tx,
				Y: ty,
			}

			if w.IsWalkable(pos) {
				continue
			}

			closestX := math.Max(
				float64(tx),
				math.Min(x, float64(tx+1)),
			)

			closestY := math.Max(
				float64(ty),
				math.Min(y, float64(ty+1)),
			)

			dx := x - closestX
			dy := y - closestY

			if dx*dx+dy*dy < radius*radius {
				return false
			}
		}
	}

	return true
}
