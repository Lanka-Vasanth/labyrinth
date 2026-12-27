package server

import (
	"context"
	"testing"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

func newTestMatch() *Match {
	w := world.New(9, 9)

	for y := 1; y < 8; y++ {
		for x := 1; x < 8; x++ {
			w.Set(
				world.Position{X: x, Y: y},
				world.Floor,
			)
		}
	}

	w.Spawns = []world.Position{
		{X: 2, Y: 2},
		{X: 6, Y: 2},
	}

	w.Exit = world.Exit{
		Position: world.Position{X: 7, Y: 7},
	}

	w.Switches = []world.Switch{
		{
			Position:  world.Position{X: 2, Y: 5},
			OwnerSlot: 0,
		},
		{
			Position:  world.Position{X: 6, Y: 5},
			OwnerSlot: 1,
		},
	}

	w.Batteries = []world.Battery{
		{
			OwnerSlot: 0,
			Location:  world.BatteryCarried,
		},
		{
			OwnerSlot: 1,
			Location:  world.BatteryCarried,
		},
	}

	return &Match{
		id:     1,
		state:  gameplay.NewState(w),
		inputs: make(map[int]gameplay.MoveInput),
	}
}

func TestMatchKeyReveal(t *testing.T) {
	match := newTestMatch()

	state := match.state
	player := state.Players[0]

	for i := range state.World.Switches {
		state.World.Switches[i].Active = true
	}

	match.step()

	if state.Phase != gameplay.PhaseKeyReveal {
		t.Fatalf(
			"expected key reveal, got %v",
			state.Phase,
		)
	}

	if state.World.Key.Location != world.KeyGround {
		t.Fatal("key was not placed during reveal")
	}

	if state.World.Exit.Unlocked {
		t.Fatal("exit unlocked prematurely")
	}

	startX := player.X
	startY := player.Y

	remaining := state.TimeRemaining
	revealRemaining := state.KeyRevealRemaining
	tick := match.tick

	match.SetInput(
		player.ID,
		gameplay.MoveInput{Right: true},
	)

	match.step()

	if match.tick <= tick {
		t.Fatal("server stopped ticking during reveal")
	}

	if state.KeyRevealRemaining >= revealRemaining {
		t.Fatal("reveal countdown did not advance")
	}

	maxTicks := int(
		gameplay.KeyRevealDuration/
			gameplay.TickDuration,
	) + 2

	for i := 0; i < maxTicks &&
		state.Phase == gameplay.PhaseKeyReveal; i++ {

		match.step()

		if player.X != startX ||
			player.Y != startY {
			t.Fatal("player moved during key reveal")
		}

		if state.TimeRemaining != remaining {
			t.Fatal("match timer advanced during reveal")
		}
	}

	if state.Phase != gameplay.PhaseKeyRace {
		t.Fatal("key reveal failed to complete")
	}

	if !state.World.Exit.Unlocked {
		t.Fatal("exit remains locked after reveal")
	}

	if len(state.World.Batteries) != 0 {
		t.Fatal("batteries remain after reveal")
	}

	if len(state.Beams) != 0 {
		t.Fatal("beams remain after reveal")
	}

	match.step()

	if player.X <= startX {
		t.Fatal("movement did not resume after reveal")
	}
}

func addTestMember(
	t *testing.T,
	room *Room,
	username string,
) int {
	t.Helper()

	_, cancel := context.WithCancel(
		context.Background(),
	)

	t.Cleanup(cancel)

	reply := make(chan joinResult, 1)

	room.handleJoin(joinCommand{
		username: username,
		cancel:   cancel,
		reply:    reply,
	})

	result := <-reply

	if result.err != nil {
		t.Fatal(result.err)
	}

	return result.playerID
}

func TestRoomRejectsStaleMatchInput(t *testing.T) {
	room := newRoom(
		"TEST01",
		2,
		make(chan struct{}, 2),
	)

	hostID := addTestMember(t, room, "Host")
	addTestMember(t, room, "Guest")

	room.match = newTestMatch()
	room.match.id = 2
	room.matchID = 2
	room.status = protocol.RoomPlaying

	room.handleCommand(inputCommand{
		playerID: hostID,
		message: protocol.ClientMessage{
			Type:    protocol.TypeInput,
			MatchID: 1,
			Input: gameplay.MoveInput{
				Right: true,
			},
		},
	})

	if _, exists := room.match.inputs[hostID]; exists {
		t.Fatal("accepted input from previous match")
	}

	room.handleCommand(inputCommand{
		playerID: hostID,
		message: protocol.ClientMessage{
			Type:    protocol.TypeInput,
			MatchID: 2,
			Input: gameplay.MoveInput{
				Right: true,
			},
		},
	})

	if !room.match.inputs[hostID].Right {
		t.Fatal("rejected input for current match")
	}
}

func TestRoomDisconnectDuringMatch(t *testing.T) {
	phases := []gameplay.Phase{
		gameplay.PhasePuzzle,
		gameplay.PhaseKeyReveal,
		gameplay.PhaseKeyRace,
	}

	for _, phase := range phases {
		t.Run(phase.String(), func(t *testing.T) {
			room := newRoom(
				"TEST02",
				2,
				make(chan struct{}, 2),
			)

			hostID := addTestMember(
				t, room, "Host",
			)

			guestID := addTestMember(
				t, room, "Guest",
			)

			room.match = newTestMatch()
			room.match.state.Phase = phase
			room.status = protocol.RoomPlaying

			room.handleLeave(leaveCommand{
				playerID: hostID,
			})

			if room.status != protocol.RoomLobby {
				t.Fatal("room did not return to lobby")
			}

			if room.match != nil {
				t.Fatal("cancelled match remains allocated")
			}

			if room.hostID != guestID {
				t.Fatal("host migration failed")
			}

			if len(room.members) != 1 {
				t.Fatal("disconnected player was retained")
			}

			if room.members[guestID] == nil ||
				!room.members[guestID].connected {
				t.Fatal("remaining player disconnected")
			}
		})
	}
}

func TestRoomManagerCapacity(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	manager := NewRoomManager(ctx)

	var rooms []*Room

	t.Cleanup(func() {
		cancel()

		for _, room := range rooms {
			select {
			case <-room.done:
			case <-time.After(time.Second):
				t.Error("room failed to shut down")
			}
		}
	})

	for i := 0; i < maxRooms; i++ {
		room, _, err := manager.Create(
			"Host",
			2,
			func() {},
		)
		if err != nil {
			t.Fatalf(
				"room %d creation failed: %v",
				i,
				err,
			)
		}

		rooms = append(rooms, room)
	}

	_, _, err := manager.Create(
		"ExtraHost",
		2,
		func() {},
	)

	if err == nil {
		t.Fatal("exceeded maximum room capacity")
	}

	_, _, err = manager.Join(
		ctx,
		rooms[0].code,
		"Guest",
		func() {},
	)
	if err != nil {
		t.Fatalf(
			"could not join existing room at capacity: %v",
			err,
		)
	}
}
