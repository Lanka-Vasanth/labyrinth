package main

import (
	"fmt"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func check(condition bool, message string) {
	if !condition {
		panic(message)
	}

	fmt.Println("PASS:", message)
}

func newFixture() *gameplay.State {
	w := world.New(7, 7)

	for y := 1; y < 6; y++ {
		for x := 1; x < 6; x++ {
			w.Set(
				world.Position{X: x, Y: y},
				world.Floor,
			)
		}
	}

	w.Spawns = []world.Position{
		{X: 1, Y: 4},
		{X: 5, Y: 4},
	}

	w.Emitters = []world.Emitter{
		{
			Position:  world.Position{X: 1, Y: 5},
			Direction: world.East,
		},
	}

	w.Mirrors = []world.Mirror{
		{
			Position:    world.Position{X: 3, Y: 5},
			Orientation: world.MirrorWN,
		},
		{
			Position:    world.Position{X: 3, Y: 2},
			Orientation: world.MirrorES,
		},
	}

	w.Exit = world.Exit{
		Position: world.Position{X: 5, Y: 2},
	}

	return gameplay.NewState(w)
}

func moveToExit(state *gameplay.State, id int) {
	player := state.PlayerByID(id)

	player.X = float64(state.World.Exit.Position.X) + 0.5
	player.Y = float64(state.World.Exit.Position.Y) + 0.5
}

func checkLifecycle() {
	state := newFixture()

	check(
		state.Phase == gameplay.PhasePlaying,
		"match starts in playing phase",
	)

	check(
		state.TimeRemaining == 10*time.Minute,
		"timer starts at twelve minutes",
	)

	check(!state.World.Exit.Unlocked, "exit initially locked")

	// Countdown before the puzzle is solved.

	state.Update(30 * time.Second)

	check(
		state.TimeRemaining == 9*time.Minute+30*time.Second,
		"timer runs before exit unlock",
	)

	// Activate the correctly oriented emitter.

	beforeUnlock := state.TimeRemaining

	check(state.Interact(0), "activate emitter")
	check(state.World.Exit.Unlocked, "beam unlocks exit")

	check(
		state.Phase == gameplay.PhasePlaying,
		"unlock does not change phase",
	)

	check(
		state.TimeRemaining == beforeUnlock,
		"unlock does not reset timer",
	)

	// Remove the successful beam.

	check(state.Interact(0), "deactivate emitter")
	check(len(state.Beams) == 0, "beam removed")

	check(
		state.World.Exit.Unlocked,
		"exit remains permanently unlocked",
	)

	state.Update(10 * time.Second)

	check(
		state.TimeRemaining == beforeUnlock-10*time.Second,
		"timer continues after unlock",
	)

	// First player escapes.

	moveToExit(state, 0)

	check(state.Interact(0), "first player escapes")

	check(
		state.EscapedPlayerCount() == 1,
		"one escaped player",
	)

	check(
		state.Phase == gameplay.PhasePlaying,
		"match continues for remaining player",
	)

	check(
		!state.Interact(0),
		"escaped player cannot interact",
	)

	// Second player escapes.

	moveToExit(state, 1)

	check(state.Interact(1), "second player escapes")

	check(
		state.AllPlayersEscaped(),
		"all players escaped",
	)

	check(
		state.Phase == gameplay.PhaseFinished,
		"full victory finishes immediately",
	)

	remaining := state.TimeRemaining

	state.Update(time.Minute)

	check(
		state.TimeRemaining == remaining,
		"finished match timer stops",
	)
}

func checkTimeout() {
	state := newFixture()

	// No one escapes.

	state.Update(13 * time.Minute)

	check(
		state.TimeRemaining == 0,
		"timer clamps to zero",
	)

	check(
		state.Phase == gameplay.PhaseFinished,
		"timeout finishes match",
	)

	check(
		state.EscapedPlayerCount() == 0,
		"timeout without escapes is defeat",
	)

	check(
		!state.Interact(0),
		"finished match rejects interaction",
	)

	check(
		!state.Rotate(0),
		"finished match rejects rotation",
	)
}

func checkPartialVictory() {
	state := newFixture()

	check(state.Interact(0), "unlock exit for partial victory")

	moveToExit(state, 0)

	check(state.Interact(0), "one player escapes")

	state.Update(state.TimeRemaining)

	check(
		state.Phase == gameplay.PhaseFinished,
		"partial victory finishes on timeout",
	)

	check(
		state.EscapedPlayerCount() == 1,
		"escaped player count preserved",
	)

	check(
		!state.AllPlayersEscaped(),
		"not a full victory",
	)

	moveToExit(state, 1)

	check(
		!state.Interact(1),
		"cannot escape after timeout",
	)
}

func checkLockedExit() {
	state := newFixture()

	moveToExit(state, 0)

	check(
		!state.Interact(0),
		"locked exit rejects escape",
	)

	check(
		!state.PlayerByID(0).Escaped,
		"player remains in match",
	)
}

func checkInvalidDelta() {
	state := newFixture()

	remaining := state.TimeRemaining

	state.Update(0)
	state.Update(-time.Second)

	check(
		state.TimeRemaining == remaining,
		"non-positive delta ignored",
	)
}

func main() {
	checkLifecycle()
	checkTimeout()
	checkPartialVictory()
	checkLockedExit()
	checkInvalidDelta()

	fmt.Println("\nMatch lifecycle checks passed")
}
