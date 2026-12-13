package handcrafted

import "github.com/Lanka-Vasanth/labyrinth/internal/world"

func NewPuzzle() *world.World {
	w := world.New(25, 19)

	// Main winning routes.
	carveHorizontal(w, 2, 10, 4)
	carveVertical(w, 10, 4, 16)
	carveHorizontal(w, 2, 10, 16)

	// Shared optical path to exit.
	carveHorizontal(w, 10, 18, 10)
	carveVertical(w, 18, 4, 16)
	carveHorizontal(w, 18, 22, 4)

	// Decoy emitter route.
	carveHorizontal(w, 2, 6, 10)
	carveVertical(w, 6, 7, 10)
	carveHorizontal(w, 6, 18, 7)

	// Walking connections and dead ends.
	carveVertical(w, 2, 4, 16)
	carveHorizontal(w, 10, 18, 16)

	carveVertical(w, 14, 2, 7)
	carveHorizontal(w, 14, 20, 2)

	carveVertical(w, 6, 2, 7)
	carveHorizontal(w, 6, 10, 2)

	carveHorizontal(w, 18, 22, 16)
	carveVertical(w, 22, 10, 16)
	carveHorizontal(w, 18, 22, 10)

	w.Spawns = []world.Position{
		{X: 2, Y: 6},
		{X: 2, Y: 14},
		{X: 20, Y: 16},
	}

	w.Emitters = []world.Emitter{
		{
			Position:  world.Position{X: 2, Y: 4},
			Direction: world.North,
		},
		{
			Position:  world.Position{X: 2, Y: 16},
			Direction: world.West,
		},
		{
			Position:  world.Position{X: 2, Y: 10},
			Direction: world.South,
		},
	}

	w.Mirrors = []world.Mirror{
		{
			Position:    world.Position{X: 10, Y: 4},
			Orientation: world.MirrorNE,
		},
		{
			Position:    world.Position{X: 10, Y: 16},
			Orientation: world.MirrorES,
		},
		{
			Position:    world.Position{X: 10, Y: 10},
			Orientation: world.MirrorSW,
		},
		{
			Position:    world.Position{X: 18, Y: 10},
			Orientation: world.MirrorES,
		},
		{
			Position:    world.Position{X: 18, Y: 4},
			Orientation: world.MirrorWN,
		},
		{
			Position:    world.Position{X: 6, Y: 10},
			Orientation: world.MirrorES,
		},
		{
			Position:    world.Position{X: 6, Y: 7},
			Orientation: world.MirrorWN,
		},
	}

	w.Exit = world.Exit{
		Position: world.Position{X: 22, Y: 4},
	}

	return w
}

func carveHorizontal(
	w *world.World,
	x1, x2, y int,
) {
	for x := x1; x <= x2; x++ {
		w.Set(
			world.Position{X: x, Y: y},
			world.Floor,
		)
	}
}

func carveVertical(
	w *world.World,
	x, y1, y2 int,
) {
	for y := y1; y <= y2; y++ {
		w.Set(
			world.Position{X: x, Y: y},
			world.Floor,
		)
	}
}
