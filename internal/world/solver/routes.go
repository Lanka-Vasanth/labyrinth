package solver

import "github.com/Lanka-Vasanth/labyrinth/internal/world"

type MirrorSetting struct {
	Index       int
	Orientation world.MirrorOrientation
}

type Route struct {
	EmitterIndex int
	Direction    world.Direction
	Segments     []world.BeamSegment
	Mirrors      []MirrorSetting
}

type rayState struct {
	Position  world.Position
	Direction world.Direction
}

type routeSearch struct {
	world        *world.World
	emitterIndex int
	direction    world.Direction
	routes       *[]Route
	assigned     map[int]world.MirrorOrientation
	visited      map[rayState]bool

	segments []world.BeamSegment
	settings []MirrorSetting
}

func EnumerateRoutes(w *world.World) []Route {
	var routes []Route

	directions := [...]world.Direction{
		world.North,
		world.East,
		world.South,
		world.West,
	}

	for index, emitter := range w.Emitters {
		for _, direction := range directions {
			if !w.CanEmit(emitter.Position, direction) {
				continue
			}

			search := routeSearch{
				world:        w,
				emitterIndex: index,
				direction:    direction,
				routes:       &routes,
				assigned:     make(map[int]world.MirrorOrientation),
				visited:      make(map[rayState]bool),
			}

			search.walk(emitter.Position, direction)
		}
	}

	return routes
}

func (search *routeSearch) walk(current world.Position, direction world.Direction) {
	state := rayState{
		Position:  current,
		Direction: direction,
	}

	if search.visited[state] {
		return
	}

	search.visited[state] = true

	defer delete(search.visited, state)

	next := current.Add(direction.Offset())

	if !search.world.IsWalkable(next) {
		return
	}

	search.segments = append(
		search.segments,
		world.BeamSegment{
			From: current,
			To:   next,
		},
	)

	defer func() {
		search.segments = search.segments[:len(search.segments)-1]
	}()

	if next == search.world.Exit.Position {
		search.recordRoute()
		return
	}

	if _, ok := search.world.EmitterAt(next); ok {
		return
	}

	if index, ok := search.world.MirrorAt(next); ok {
		search.reflect(index, next, direction)
		return
	}

	search.walk(next, direction)
}

func (search *routeSearch) reflect(index int, position world.Position, incoming world.Direction) {
	if orientation, ok := search.assigned[index]; ok {
		outgoing, reflected := orientation.Reflect(incoming)

		if reflected {
			search.walk(position, outgoing)
		}

		return
	}

	orientations := [...]world.MirrorOrientation{
		world.MirrorNE,
		world.MirrorES,
		world.MirrorSW,
		world.MirrorWN,
	}

	for _, orientation := range orientations {
		outgoing, reflected := orientation.Reflect(incoming)

		if !reflected {
			continue
		}

		search.assigned[index] = orientation

		search.settings = append(
			search.settings,
			MirrorSetting{
				Index:       index,
				Orientation: orientation,
			},
		)

		search.walk(position, outgoing)

		delete(search.assigned, index)

		search.settings = search.settings[:len(search.settings)-1]
	}
}

func (search *routeSearch) recordRoute() {
	route := Route{
		EmitterIndex: search.emitterIndex,
		Direction:    search.direction,

		Segments: append([]world.BeamSegment(nil), search.segments...),

		Mirrors: append([]MirrorSetting(nil), search.settings...),
	}

	*search.routes = append(*search.routes, route)
}
