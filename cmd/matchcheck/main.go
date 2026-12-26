package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

func check(condition bool, message string) {
	if !condition {
		panic(message)
	}

	fmt.Println("PASS:", message)
}

func newState() *gameplay.State {
	cfg := generation.ConfigForPlayers(2)

	w, err := generation.Generate(cfg)
	if err != nil {
		panic(err)
	}

	return gameplay.NewState(w)
}

func moveTo(
	player *gameplay.Player,
	pos world.Position,
) {
	player.X = float64(pos.X) + 0.5
	player.Y = float64(pos.Y) + 0.5
}

func checkLifecycle() {
	state := newState()

	check(
		state.Phase == gameplay.PhasePuzzle,
		"starts in puzzle phase",
	)

	check(
		state.World.Key.Location == world.KeyUnavailable,
		"key initially unavailable",
	)

	check(
		!state.World.Exit.Unlocked,
		"exit initially locked",
	)

	initialTime := state.TimeRemaining

	state.Update(time.Second)

	check(
		state.TimeRemaining == initialTime-time.Second,
		"timer runs during puzzle phase",
	)

	// Simulate completion of the optical puzzle.
	for i := range state.World.Switches {
		state.World.Switches[i].Active = true
	}

	state.Update(gameplay.TickDuration)

	check(
		state.Phase == gameplay.PhaseKeyReveal,
		"completed puzzle starts key reveal",
	)

	check(
		state.World.Key.Location == world.KeyGround,
		"key appears during reveal",
	)

	check(
		!state.World.Exit.Unlocked,
		"exit remains locked during reveal",
	)

	check(
		len(state.World.Batteries) > 0,
		"batteries retained during reveal",
	)

	timeBeforeReveal := state.TimeRemaining

	state.Update(gameplay.KeyRevealDuration)

	check(
		state.TimeRemaining == timeBeforeReveal,
		"countdown pauses during reveal",
	)

	check(
		state.Phase == gameplay.PhaseKeyRace,
		"completed puzzle starts key race",
	)

	check(
		state.World.Exit.Unlocked,
		"exit unlocked",
	)

	check(
		len(state.World.Batteries) == 0,
		"batteries removed",
	)

	check(
		len(state.Beams) == 0,
		"beams extinguished",
	)

	check(
		state.World.Key.Location == world.KeyGround,
		"key spawned",
	)

	check(
		state.World.IsWalkable(state.World.Key.Position),
		"key is accessible",
	)

	check(
		!state.World.IsWalkable(state.World.Exit.Position),
		"exit is solid",
	)

	check(
		state.World.IsConnected(),
		"maze remains connected",
	)

	check(
		state.TimeRemaining < initialTime,
		"phase transition preserves countdown",
	)

	player := state.Players[0]
	rival := state.Players[1]

	approaches := state.World.Neighbors(
		state.World.Exit.Position,
	)

	check(
		len(approaches) > 0,
		"exit has accessible approaches",
	)

	moveTo(rival, approaches[0])

	check(
		!state.Interact(rival.ID),
		"cannot escape without key",
	)

	moveTo(player, state.World.Key.Position)

	check(
		state.Interact(player.ID),
		"key can be collected",
	)

	check(
		state.HasKey(player),
		"collector owns key",
	)

	check(
		!state.HasKey(rival),
		"key has only one owner",
	)

	state.Update(state.Config.KeySnatchCooldown)

	check(
		state.SnatchCooldown == 0,
		"snatch cooldown expires",
	)

	moveTo(player, approaches[0])

	check(
		state.Interact(player.ID),
		"carrier escapes from adjacent tile",
	)

	check(
		state.Phase == gameplay.PhaseFinished,
		"victory finishes match",
	)

	check(
		state.WinnerSlot == player.Slot,
		"correct winner recorded",
	)

	remaining := state.TimeRemaining

	state.Update(time.Minute)

	check(
		state.TimeRemaining == remaining,
		"finished match timer stops",
	)

	check(
		!state.Interact(rival.ID),
		"finished match rejects interaction",
	)
}

func checkTimeout() {
	state := newState()

	state.Update(state.TimeRemaining)

	check(
		state.Phase == gameplay.PhaseFinished,
		"timeout finishes match",
	)

	check(
		state.TimeRemaining == 0,
		"timer clamps to zero",
	)

	check(
		state.WinnerSlot == -1,
		"timeout has no winner",
	)
}

func checkWorldReconstruction() {
	state := newState()
	original := state.World

	data := protocol.NewWorldData(state)

	encoded, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	var received protocol.WorldData

	if err := json.Unmarshal(encoded, &received); err != nil {
		panic(err)
	}

	reconstructed, err := received.BuildWorld()
	if err != nil {
		panic(err)
	}

	check(
		original.Width == reconstructed.Width &&
			original.Height == reconstructed.Height,
		"world dimensions preserved",
	)

	check(
		slices.Equal(original.Tiles, reconstructed.Tiles),
		"terrain preserved",
	)

	check(
		slices.Equal(original.Props, reconstructed.Props),
		"prop positions and rotations preserved",
	)

	for y := 0; y < original.Height; y++ {
		for x := 0; x < original.Width; x++ {
			pos := world.Position{X: x, Y: y}

			if original.IsWalkable(pos) !=
				reconstructed.IsWalkable(pos) {
				panic(fmt.Sprintf(
					"walkability mismatch at %v",
					pos,
				))
			}

			if original.HasProp(pos) !=
				reconstructed.HasProp(pos) {
				panic(fmt.Sprintf(
					"prop occupancy mismatch at %v",
					pos,
				))
			}
		}
	}

	check(
		reconstructed.IsConnected(),
		"reconstructed world remains connected",
	)

	fmt.Println("PASS: world occupancy preserved")
}

func main() {
	checkLifecycle()
	checkTimeout()
	checkWorldReconstruction()

	fmt.Println("\nMatch checks passed")
}
