package world

type MirrorOrientation uint8

const (
	MirrorNE MirrorOrientation = iota
	MirrorES
	MirrorSW
	MirrorWN
)

type Mirror struct {
	Position    Position
	Orientation MirrorOrientation
}

type Emitter struct {
	Position  Position
	Direction Direction
}

type BeamSegment struct {
	From Position
	To   Position
}

type SwitchHit struct {
	SwitchIndex int
	OwnerSlot   int
}

type TraceResult struct {
	Segments    []BeamSegment
	SwitchIndex int
}

type ActiveTraceResult struct {
	Segments []BeamSegment
	Hits     []SwitchHit
}

type rayState struct {
	Position  Position
	Direction Direction
}

func (orientation MirrorOrientation) Valid() bool {
	return orientation <= MirrorWN
}

func (orientation MirrorOrientation) Sides() (Direction, Direction) {
	switch orientation {
	case MirrorNE:
		return North, East
	case MirrorES:
		return East, South
	case MirrorSW:
		return South, West
	case MirrorWN:
		return West, North
	}

	return North, North
}

func (mirror *Mirror) Rotate() {
	mirror.Orientation = (mirror.Orientation + 1) % 4
}

func (orientation MirrorOrientation) Reflect(travel Direction) (Direction, bool) {
	if !orientation.Valid() || !travel.Valid() {
		return travel, false
	}

	entry := travel.Opposite()
	a, b := orientation.Sides()

	switch entry {
	case a:
		return b, true
	case b:
		return a, true
	default:
		return travel, false
	}
}

func (world *World) MirrorAt(pos Position) (int, bool) {
	for i := range world.Mirrors {
		if world.Mirrors[i].Position == pos {
			return i, true
		}
	}

	return -1, false
}

func (world *World) EmitterAt(pos Position) (int, bool) {
	for i := range world.Emitters {
		if world.Emitters[i].Position == pos {
			return i, true
		}
	}

	return -1, false
}

func (world *World) CanEmit(pos Position, direction Direction) bool {
	if !direction.Valid() || !world.IsWalkable(pos) {
		return false
	}

	return world.IsWalkable(pos.Add(direction.Offset()))
}

func (world *World) TraceRay(start Position, direction Direction) TraceResult {
	result := TraceResult{
		SwitchIndex: -1,
	}

	if !world.CanEmit(start, direction) {
		return result
	}

	visited := make(map[rayState]bool)

	current := start

	for {
		state := rayState{
			Position:  current,
			Direction: direction,
		}

		if visited[state] {
			return result
		}

		visited[state] = true

		next := current.Add(direction.Offset())

		if !world.IsWalkable(next) {
			return result
		}

		result.Segments = append(
			result.Segments,
			BeamSegment{
				From: current,
				To:   next,
			},
		)

		if index, ok := world.SwitchAt(next); ok {
			result.SwitchIndex = index
			return result
		}

		if _, ok := world.EmitterAt(next); ok {
			return result
		}

		if index, ok := world.MirrorAt(next); ok {
			reflected, ok := world.Mirrors[index].Orientation.Reflect(direction)

			if !ok {
				return result
			}

			direction = reflected
		}

		current = next
	}
}

func (world *World) TraceActiveEmitters() ActiveTraceResult {
	var result ActiveTraceResult

	for _, emitter := range world.Emitters {
		battery := world.InsertedBatteryAt(emitter.Position)

		if battery == nil {
			continue
		}

		trace := world.TraceRay(emitter.Position, emitter.Direction)

		result.Segments = append(result.Segments, trace.Segments...)

		if trace.SwitchIndex >= 0 {
			result.Hits = append(
				result.Hits,
				SwitchHit{
					SwitchIndex: trace.SwitchIndex,
					OwnerSlot:   battery.OwnerSlot,
				},
			)
		}
	}

	return result
}

func (emitter *Emitter) Rotate() {
	emitter.Direction = emitter.Direction.Clockwise()
}
