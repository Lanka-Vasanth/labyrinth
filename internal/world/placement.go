package world

func (world *World) CanPlaceProp(prop Prop) bool {
	if int(prop.Kind) >= len(propDefinitions) {
		return false
	}

	if prop.Rotation > 3 {
		return false
	}

	scale := prop.RenderScale()

	if !(scale >= 0.1 && scale <= 1.0) {
		return false
	}

	footprint := prop.Footprint()

	for y := footprint.Y; y < footprint.Y+footprint.Height; y++ {
		for x := footprint.X; x < footprint.X+footprint.Width; x++ {
			pos := Position{X: x, Y: y}

			if !world.CanPlaceObject(pos) {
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

	prop.VisualScale = prop.RenderScale()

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

func (world *World) CanPlaceObject(pos Position) bool {
	if !world.IsWalkable(pos) || world.HasProp(pos) {
		return false
	}

	if pos == world.Exit.Position {
		return false
	}

	for _, spawn := range world.Spawns {
		if spawn == pos {
			return false
		}
	}

	if world.GroundKeyAt(pos) {
		return false
	}

	if _, ok := world.SwitchAt(pos); ok {
		return false
	}

	if _, ok := world.EmitterAt(pos); ok {
		return false
	}

	if _, ok := world.MirrorAt(pos); ok {
		return false
	}

	if world.GroundBatteryAt(pos) != nil {
		return false
	}

	return true
}
