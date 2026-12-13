package generation

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/solver"
)

func TestGeneratedOptics(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		t.Run(fmt.Sprintf("seed_%d", seed), func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.Seed = seed

			w, err := Generate(cfg)
			if err != nil {
				t.Fatal(err)
			}

			if len(w.Emitters) != 1 {
				t.Fatal("expected one emitter")
			}

			if len(w.Mirrors) < 3 {
				t.Fatal("expected at least three mirrors")
			}

			if len(w.Switches) != 0 {
				t.Fatal("legacy switches must not be placed")
			}

			if !w.IsConnected() {
				t.Fatal("generated world is disconnected")
			}

			if w.Exit.Unlocked {
				t.Fatal("exit must start locked")
			}

			if w.Emitters[0].Active {
				t.Fatal("emitter must start inactive")
			}

			routes := solver.EnumerateRoutes(w)

			if len(routes) == 0 {
				t.Fatal("generated puzzle has no winning route")
			}

			t.Logf(
				"mirrors=%d winning routes=%d",
				len(w.Mirrors),
				len(routes),
			)
		})
	}
}

func TestOpticalPlacement(t *testing.T) {
	w, err := Generate(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}

	reserved := make(map[world.Position]bool)

	reserved[w.Exit.Position] = true

	for _, spawn := range w.Spawns {
		reserved[spawn] = true
	}

	checkPosition := func(pos world.Position) {
		t.Helper()

		if !w.IsWalkable(pos) {
			t.Fatalf("non-walkable optical position: %v", pos)
		}

		if w.IsOccupied(pos) {
			t.Fatalf("optical object overlaps prop: %v", pos)
		}

		if reserved[pos] {
			t.Fatalf("overlapping optical object: %v", pos)
		}

		reserved[pos] = true
	}

	for _, emitter := range w.Emitters {
		checkPosition(emitter.Position)
	}

	for _, mirror := range w.Mirrors {
		checkPosition(mirror.Position)
	}
}

func TestOpticalDeterminism(t *testing.T) {
	cfg := DefaultConfig()

	a, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	b, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(a.Emitters, b.Emitters) {
		t.Fatal("emitter placement is not deterministic")
	}

	if !reflect.DeepEqual(a.Mirrors, b.Mirrors) {
		t.Fatal("mirror placement is not deterministic")
	}

	if a.Exit != b.Exit {
		t.Fatal("exit placement is not deterministic")
	}
}
