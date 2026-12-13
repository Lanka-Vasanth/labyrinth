package solver

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/handcrafted"
)

func pos(x, y int) world.Position {
	return world.Position{X: x, Y: y}
}

func fixture(rows []string) *world.World {
	w := world.New(len(rows[0]), len(rows))

	for y, row := range rows {
		for x, tile := range row {
			p := pos(x, y)

			if tile == '#' {
				continue
			}

			w.Set(p, world.Floor)

			switch tile {
			case 'E':
				w.Emitters = append(
					w.Emitters,
					world.Emitter{
						Position: p,
					},
				)

			case 'M':
				w.Mirrors = append(
					w.Mirrors,
					world.Mirror{
						Position: p,
					},
				)

			case 'X':
				w.Exit.Position = p
			}
		}
	}

	return w
}

func TestDirectRoute(t *testing.T) {
	w := fixture([]string{
		"#######",
		"#E...X#",
		"#######",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 1 {
		t.Fatalf(
			"expected 1 route, got %d",
			len(routes),
		)
	}

	route := routes[0]

	if route.Direction != world.East {
		t.Fatal("expected eastward emission")
	}

	if len(route.Segments) != 4 {
		t.Fatal("expected four beam segments")
	}

	if len(route.Mirrors) != 0 {
		t.Fatal("direct route requires no mirrors")
	}
}

func TestBlockedRoute(t *testing.T) {
	w := fixture([]string{
		"#######",
		"#E.#.X#",
		"#######",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 0 {
		t.Fatal("wall must prevent all solutions")
	}
}

func TestSingleReflection(t *testing.T) {
	w := fixture([]string{
		"#######",
		"####X##",
		"####.##",
		"#E..M##",
		"#######",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 1 {
		t.Fatalf(
			"expected 1 route, got %d",
			len(routes),
		)
	}

	route := routes[0]

	if route.Direction != world.East {
		t.Fatal("expected eastward emission")
	}

	if len(route.Segments) != 5 {
		t.Fatal("expected five beam segments")
	}

	if len(route.Mirrors) != 1 {
		t.Fatal("expected one mirror assignment")
	}

	if route.Mirrors[0].Orientation != world.MirrorWN {
		t.Fatal("expected WN reflection")
	}
}

func TestConflictingRoutes(t *testing.T) {
	w := fixture([]string{
		"#########",
		"#E..M####",
		"####.####",
		"####M..X#",
		"####.####",
		"#E..M####",
		"#########",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 2 {
		t.Fatalf(
			"expected 2 routes, got %d",
			len(routes),
		)
	}

	expected := map[int]world.MirrorOrientation{
		0: world.MirrorNE,
		1: world.MirrorES,
	}

	for _, route := range routes {
		found := false

		for _, setting := range route.Mirrors {
			if setting.Index != 1 {
				continue
			}

			found = true

			if setting.Orientation != expected[route.EmitterIndex] {
				t.Fatal(
					"incorrect junction orientation",
				)
			}
		}

		if !found {
			t.Fatal("missing shared mirror")
		}
	}
}

func TestEmitterAbsorption(t *testing.T) {
	w := fixture([]string{
		"########",
		"#E.E..X#",
		"########",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 1 {
		t.Fatalf(
			"expected 1 route, got %d",
			len(routes),
		)
	}

	if routes[0].EmitterIndex != 1 {
		t.Fatal(
			"first emitter must be blocked by second",
		)
	}
}

func TestIrrelevantMirrors(t *testing.T) {
	w := fixture([]string{
		"########",
		"#E....X#",
		"########",
		"#M..M..#",
		"########",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 1 {
		t.Fatal(
			"irrelevant mirrors must not multiply routes",
		)
	}

	if len(routes[0].Mirrors) != 0 {
		t.Fatal(
			"irrelevant mirrors must not be assigned",
		)
	}
}

func TestWorldUnchanged(t *testing.T) {
	w := fixture([]string{
		"#######",
		"####X##",
		"####.##",
		"#E..M##",
		"#######",
	})

	w.Emitters[0].Active = true
	w.Emitters[0].Direction = world.West
	w.Mirrors[0].Orientation = world.MirrorES

	emitters := append(
		[]world.Emitter(nil),
		w.Emitters...,
	)

	mirrors := append(
		[]world.Mirror(nil),
		w.Mirrors...,
	)

	exit := w.Exit

	routes := EnumerateRoutes(w)

	if len(routes) != 1 {
		t.Fatal(
			"current orientations must not affect enumeration",
		)
	}

	if !reflect.DeepEqual(emitters, w.Emitters) {
		t.Fatal("enumeration modified emitters")
	}

	if !reflect.DeepEqual(mirrors, w.Mirrors) {
		t.Fatal("enumeration modified mirrors")
	}

	if exit != w.Exit {
		t.Fatal("enumeration modified exit")
	}
}

func verifyRoute(
	t *testing.T,
	w *world.World,
	route Route,
) {
	t.Helper()

	for _, setting := range route.Mirrors {
		w.Mirrors[setting.Index].Orientation = setting.Orientation
	}

	emitter := w.Emitters[route.EmitterIndex]

	trace := w.TraceRay(
		emitter.Position,
		route.Direction,
	)

	if !trace.HitExit {
		t.Fatal(
			"enumerated route cannot reach exit in tracer",
		)
	}

	if !reflect.DeepEqual(
		trace.Segments,
		route.Segments,
	) {
		t.Fatal(
			"enumerated geometry differs from tracer",
		)
	}
}

func TestRoutesReproduce(t *testing.T) {
	w := fixture([]string{
		"#########",
		"#E..M####",
		"####.####",
		"####M..X#",
		"####.####",
		"#E..M####",
		"#########",
	})

	routes := EnumerateRoutes(w)

	if len(routes) != 2 {
		t.Fatal("expected exactly two routes")
	}

	for _, route := range routes {
		verifyRoute(t, w, route)
	}
}

func routeKey(
	emitter int,
	direction world.Direction,
	segments []world.BeamSegment,
) string {
	return fmt.Sprintf(
		"%d:%d:%v",
		emitter,
		direction,
		segments,
	)
}

func bruteForceRoutes(
	w *world.World,
) map[string]bool {
	routes := make(map[string]bool)

	original := append(
		[]world.Mirror(nil),
		w.Mirrors...,
	)

	defer copy(w.Mirrors, original)

	directions := [...]world.Direction{
		world.North,
		world.East,
		world.South,
		world.West,
	}

	orientations := [...]world.MirrorOrientation{
		world.MirrorNE,
		world.MirrorES,
		world.MirrorSW,
		world.MirrorWN,
	}

	var enumerate func(int)

	enumerate = func(index int) {
		if index == len(w.Mirrors) {
			for i, emitter := range w.Emitters {
				for _, direction := range directions {
					trace := w.TraceRay(
						emitter.Position,
						direction,
					)

					if trace.HitExit {
						key := routeKey(
							i,
							direction,
							trace.Segments,
						)

						routes[key] = true
					}
				}
			}

			return
		}

		for _, orientation := range orientations {
			w.Mirrors[index].Orientation = orientation

			enumerate(index + 1)
		}
	}

	enumerate(0)

	return routes
}

func TestAgainstBruteForce(t *testing.T) {
	fixtures := []struct {
		name string
		rows []string
	}{
		{
			name: "direct",
			rows: []string{
				"#######",
				"#E...X#",
				"#######",
			},
		},
		{
			name: "conflict",
			rows: []string{
				"#########",
				"#E..M####",
				"####.####",
				"####M..X#",
				"####.####",
				"#E..M####",
				"#########",
			},
		},
		{
			name: "open room",
			rows: []string{
				"#######",
				"#E.M..#",
				"#.....#",
				"#M.M.X#",
				"#.....#",
				"#E.M..#",
				"#######",
			},
		},
		{
			name: "loop geometry",
			rows: []string{
				"########",
				"#E.M.M##",
				"###.#.##",
				"###M.MX#",
				"########",
			},
		},
		{
			name: "absorption",
			rows: []string{
				"########",
				"#E.E..X#",
				"########",
			},
		},
	}

	for _, test := range fixtures {
		t.Run(test.name, func(t *testing.T) {
			w := fixture(test.rows)

			expected := bruteForceRoutes(w)

			actual := make(map[string]bool)

			for _, route := range EnumerateRoutes(w) {
				key := routeKey(
					route.EmitterIndex,
					route.Direction,
					route.Segments,
				)

				if actual[key] {
					t.Fatalf(
						"duplicate route: %s",
						key,
					)
				}

				actual[key] = true

				verifyRoute(t, w, route)
			}

			for key := range expected {
				if !actual[key] {
					t.Errorf(
						"missing route: %s",
						key,
					)
				}
			}

			for key := range actual {
				if !expected[key] {
					t.Errorf(
						"unexpected route: %s",
						key,
					)
				}
			}
		})
	}
}

func TestHandcraftedPuzzle(t *testing.T) {
	w := handcrafted.NewPuzzle()

	routes := EnumerateRoutes(w)

	t.Logf(
		"Handcrafted puzzle has %d winning routes",
		len(routes),
	)

	for i, route := range routes {
		t.Logf(
			"Route %d: emitter=%d direction=%v "+
				"segments=%d mirrors=%v",
			i+1,
			route.EmitterIndex,
			route.Direction,
			len(route.Segments),
			route.Mirrors,
		)
	}

	expected := bruteForceRoutes(w)
	actual := make(map[string]bool)

	for _, route := range routes {
		verifyRoute(t, w, route)

		key := routeKey(
			route.EmitterIndex,
			route.Direction,
			route.Segments,
		)

		if actual[key] {
			t.Fatal("duplicate handcrafted route")
		}

		actual[key] = true
	}

	if !reflect.DeepEqual(expected, actual) {
		t.Fatal(
			"handcrafted route enumeration differs from oracle",
		)
	}

	if len(routes) < 2 {
		t.Fatal(
			"handcrafted puzzle must retain its two known routes",
		)
	}
}
