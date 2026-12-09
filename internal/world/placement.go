package world

func (world *World) CanPlaceProp(prop Prop) bool {
	footprint := prop.Footprint()

	for y := footprint.Y; y < footprint.Y+footprint.Height; y++ {
		for x := footprint.X; x < footprint.X+footprint.Width; x++ {
			pos := Position{X: x, Y: y}

			if !world.IsWalkable(pos) {
				return false
			}

			if world.IsOccupied(pos) {
				return false
			}
		}
	}

	return true
}

func (world *World) setPropOccupancy(prop Prop, occupancy Occupancy) {
	footprint := prop.Footprint()

	for y := footprint.Y; y < footprint.Y+footprint.Height; y++ {
		for x := footprint.X; x < footprint.X+footprint.Width; x++ {
			pos := Position{X: x, Y: y}

			world.occupancy[world.Index(pos)] = occupancy
		}
	}
}

func (world *World) PlaceProp(prop Prop) bool {
	if !world.CanPlaceProp(prop) {
		return false
	}

	occupancy := Decorative

	if prop.Definition().Solid {
		occupancy = Solid
	}

	world.setPropOccupancy(prop, occupancy)
	world.Props = append(world.Props, prop)

	return true
}

func (world *World) RemoveLastProp() {
	if len(world.Props) == 0 {
		return
	}

	last := len(world.Props) - 1
	prop := world.Props[last]

	world.setPropOccupancy(prop, Unoccupied)
	world.Props = world.Props[:last]
}
