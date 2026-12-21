package world

type MirrorSetting struct {
	Index       int
	Orientation MirrorOrientation
}

type WinningRoute struct {
	EmitterIndex  int
	SwitchIndex   int
	MirrorChanges int
	Direction     Direction
	Segments      []BeamSegment
	Mirrors       []MirrorSetting
	Reflections   int
}

type routeSearch struct {
	world        *World
	emitterIndex int
	direction    Direction
	routes       *[]WinningRoute
	assigned     map[int]MirrorOrientation
	visited      map[rayState]bool

	firstOnly        bool
	segments         []BeamSegment
	settings         []MirrorSetting
	reflections      int
	maxReflections   int
	maxMirrorChanges int
	mirrorChanges    int
}

func (w *World) EnumerateWinningRoutes() []WinningRoute {
	return w.enumerateWinningRoutes(-1, -1, false)
}

func (w *World) EnumerateWinningRoutesUpTo(maxReflections int) []WinningRoute {
	return w.enumerateWinningRoutes(maxReflections, -1, false)
}

func (w *World) FindWinningRouteUpTo(maxReflections int) (WinningRoute, bool) {
	routes := w.enumerateWinningRoutes(maxReflections, -1, true)

	if len(routes) == 0 {
		return WinningRoute{}, false
	}

	return routes[0], true
}

func (w *World) FindWinningRouteWithinChanges(
	maxChanges int,
) (WinningRoute, bool) {
	routes := w.enumerateWinningRoutes(
		-1,
		maxChanges,
		true,
	)

	if len(routes) == 0 {
		return WinningRoute{}, false
	}

	return routes[0], true
}

func (w *World) enumerateWinningRoutes(maxReflections int, maxMirrorChanges int, firstOnly bool) []WinningRoute {
	var routes []WinningRoute

	directions := [...]Direction{
		North,
		East,
		South,
		West,
	}

	for index, emitter := range w.Emitters {
		for _, direction := range directions {
			if !w.CanEmit(emitter.Position, direction) {
				continue
			}

			search := routeSearch{
				world:            w,
				emitterIndex:     index,
				direction:        direction,
				routes:           &routes,
				assigned:         make(map[int]MirrorOrientation),
				visited:          make(map[rayState]bool),
				maxReflections:   maxReflections,
				firstOnly:        firstOnly,
				maxMirrorChanges: maxMirrorChanges,
			}

			search.walk(emitter.Position, direction)

			if firstOnly && len(routes) > 0 {
				return routes
			}
		}
	}

	return routes
}

func (search *routeSearch) walk(current Position, direction Direction) {
	if search.firstOnly && len(*search.routes) > 0 {
		return
	}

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
		BeamSegment{
			From: current,
			To:   next,
		},
	)

	defer func() {
		search.segments = search.segments[:len(search.segments)-1]
	}()

	if index, ok := search.world.SwitchAt(next); ok {
		search.recordRoute(index)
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

func (search *routeSearch) reflect(index int, position Position, incoming Direction) {
	if search.maxReflections >= 0 && search.reflections >= search.maxReflections {
		return
	}

	search.reflections++
	defer func() {
		search.reflections--
	}()

	if orientation, ok := search.assigned[index]; ok {
		outgoing, reflected := orientation.Reflect(incoming)

		if reflected {
			search.walk(position, outgoing)
		}

		return
	}

	orientations := [...]MirrorOrientation{
		MirrorNE,
		MirrorES,
		MirrorSW,
		MirrorWN,
	}

	for _, orientation := range orientations {
		outgoing, reflected := orientation.Reflect(incoming)

		if !reflected {
			continue
		}

		changeCost := 0

		if orientation != search.world.Mirrors[index].Orientation {
			changeCost = 1
		}

		if search.maxMirrorChanges >= 0 && search.mirrorChanges+changeCost > search.maxMirrorChanges {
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

		search.mirrorChanges += changeCost
		search.walk(position, outgoing)
		search.mirrorChanges -= changeCost

		delete(search.assigned, index)

		search.settings = search.settings[:len(search.settings)-1]
	}
}

func (search *routeSearch) recordRoute(switchIndex int) {
	route := WinningRoute{
		EmitterIndex: search.emitterIndex,
		SwitchIndex:  switchIndex,
		Direction:    search.direction,

		Segments:      append([]BeamSegment(nil), search.segments...),
		Mirrors:       append([]MirrorSetting(nil), search.settings...),
		Reflections:   search.reflections,
		MirrorChanges: search.mirrorChanges,
	}

	*search.routes = append(*search.routes, route)
}
