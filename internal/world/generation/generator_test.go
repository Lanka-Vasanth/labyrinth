package generation

import (
	"reflect"
	"testing"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func TestDeterminism(t *testing.T) {
	cfg := DefaultConfig()

	a, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	b, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(a.Tiles, b.Tiles) {
		t.Fatal("same seed generated different worlds")
	}
}

func TestFloorCount(t *testing.T) {
	cfg := DefaultConfig()

	w, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	count := 0

	for _, tile := range w.Tiles {
		if tile == world.Floor {
			count++
		}
	}

	nodes := (cfg.Width / 2) * (cfg.Height / 2)
	expected := 2*nodes - 1

	if count != expected {
		t.Fatalf("expected %d floors, got %d",
			expected, count)
	}
}
