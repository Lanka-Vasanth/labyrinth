package handcrafted

import (
	"testing"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func setMirror(
	t *testing.T,
	w *world.World,
	x, y int,
	orientation world.MirrorOrientation,
) {
	t.Helper()

	index, ok := w.MirrorAt(
		world.Position{X: x, Y: y},
	)

	if !ok {
		t.Fatalf("missing mirror at (%d, %d)", x, y)
	}

	w.Mirrors[index].Orientation = orientation
}

func TestRouteA(t *testing.T) {
	w := NewPuzzle()

	setMirror(t, w, 10, 4, world.MirrorSW)
	setMirror(t, w, 10, 10, world.MirrorNE)
	setMirror(t, w, 18, 10, world.MirrorWN)
	setMirror(t, w, 18, 4, world.MirrorES)

	trace := w.TraceRay(
		w.Emitters[0].Position,
		world.East,
	)

	requireExit(t, trace)

	if len(trace.Segments) != 32 {
		t.Fatalf(
			"expected 32 segments, got %d",
			len(trace.Segments),
		)
	}
}

func TestRouteB(t *testing.T) {
	w := NewPuzzle()

	setMirror(t, w, 10, 16, world.MirrorWN)
	setMirror(t, w, 10, 10, world.MirrorES)
	setMirror(t, w, 18, 10, world.MirrorWN)
	setMirror(t, w, 18, 4, world.MirrorES)

	trace := w.TraceRay(
		w.Emitters[1].Position,
		world.East,
	)

	if !trace.HitExit {
		t.Fatal("route B must reach exit")
	}

	if len(trace.Segments) != 32 {
		t.Fatalf(
			"expected 32 segments, got %d",
			len(trace.Segments),
		)
	}
}

func TestConflictingRoutes(t *testing.T) {
	w := NewPuzzle()

	setMirror(t, w, 10, 4, world.MirrorSW)
	setMirror(t, w, 10, 16, world.MirrorWN)
	setMirror(t, w, 18, 10, world.MirrorWN)
	setMirror(t, w, 18, 4, world.MirrorES)

	setMirror(t, w, 10, 10, world.MirrorNE)

	a := w.TraceRay(
		w.Emitters[0].Position,
		world.East,
	)

	b := w.TraceRay(
		w.Emitters[1].Position,
		world.East,
	)

	if !a.HitExit || b.HitExit {
		t.Fatal("NE must favor route A")
	}

	setMirror(t, w, 10, 10, world.MirrorES)

	a = w.TraceRay(
		w.Emitters[0].Position,
		world.East,
	)

	b = w.TraceRay(
		w.Emitters[1].Position,
		world.East,
	)

	if a.HitExit || !b.HitExit {
		t.Fatal("ES must favor route B")
	}
}

func TestInitialState(t *testing.T) {
	w := NewPuzzle()

	if w.Exit.Unlocked {
		t.Fatal("exit must start locked")
	}

	for _, emitter := range w.Emitters {
		if emitter.Active {
			t.Fatal("emitters must start inactive")
		}

		if !w.IsWalkable(emitter.Position) {
			t.Fatal("emitter must be traversable")
		}
	}

	for _, mirror := range w.Mirrors {
		if !w.IsWalkable(mirror.Position) {
			t.Fatal("mirror must be traversable")
		}
	}

	trace := w.TraceActiveEmitters()

	if trace.HitExit || len(trace.Segments) != 0 {
		t.Fatal("initial world must have no beams")
	}
}

func TestConnectivity(t *testing.T) {
	w := NewPuzzle()

	start := w.Spawns[0]

	visited := map[world.Position]bool{
		start: true,
	}

	queue := []world.Position{start}

	directions := []world.Direction{
		world.North,
		world.South,
		world.East,
		world.West,
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, direction := range directions {
			next := current.Add(
				direction.Offset(),
			)

			if visited[next] ||
				!w.IsWalkable(next) {
				continue
			}

			visited[next] = true
			queue = append(queue, next)
		}
	}

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			pos := world.Position{X: x, Y: y}

			if w.IsWalkable(pos) &&
				!visited[pos] {
				t.Fatalf(
					"unreachable floor at %+v",
					pos,
				)
			}
		}
	}
}

func requireExit(
	t *testing.T,
	trace world.TraceResult,
) {
	t.Helper()

	if trace.HitExit {
		return
	}

	if len(trace.Segments) == 0 {
		t.Fatal("ray produced no segments")
	}

	last := trace.Segments[len(trace.Segments)-1]

	t.Fatalf(
		"ray terminated after %d segments: %+v -> %+v",
		len(trace.Segments),
		last.From,
		last.To,
	)
}
