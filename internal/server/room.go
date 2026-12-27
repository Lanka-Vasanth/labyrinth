package server

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

type roomMember struct {
	id        int
	username  string
	messages  chan protocol.ServerMessage
	cancel    context.CancelFunc
	connected bool
}

type joinCommand struct {
	username string
	cancel   context.CancelFunc
	reply    chan joinResult
}

type joinResult struct {
	playerID int
	messages <-chan protocol.ServerMessage
	err      error
}

type leaveCommand struct {
	playerID int
}

type inputCommand struct {
	playerID int
	message  protocol.ClientMessage
}

type Room struct {
	code       string
	hostID     int
	maxPlayers int
	status     protocol.RoomStatus

	members map[int]*roomMember
	match   *Match
	matchID uint64

	commands        chan any
	done            chan struct{}
	generationSlots chan struct{}

	lastActivity time.Time
}

const roomIdleTimeout = 15 * time.Minute

func newRoom(code string, maxPlayers int, generationSlots chan struct{}) *Room {
	return &Room{
		code:       code,
		hostID:     -1,
		maxPlayers: maxPlayers,
		status:     protocol.RoomLobby,

		members: make(map[int]*roomMember),

		commands:        make(chan any, 64),
		done:            make(chan struct{}),
		generationSlots: generationSlots,

		lastActivity: time.Now(),
	}
}

func (room *Room) memberIDs() []int {
	ids := make([]int, 0, len(room.members))

	for id := range room.members {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	return ids
}

func (room *Room) lobbyState() protocol.LobbyState {
	state := protocol.LobbyState{
		Code:       room.code,
		HostID:     room.hostID,
		MaxPlayers: room.maxPlayers,
		Status:     room.status,

		Members: make([]protocol.RoomMember, 0, len(room.members)),
	}

	for _, id := range room.memberIDs() {
		member := room.members[id]

		state.Members = append(
			state.Members,
			protocol.RoomMember{
				ID:        member.id,
				Username:  member.username,
				Connected: member.connected,
			},
		)
	}

	return state
}

func (room *Room) send(member *roomMember, message protocol.ServerMessage) {
	if !member.connected {
		return
	}

	select {
	case member.messages <- message:
	default:
		if message.Type != protocol.TypeSnapshot {
			member.cancel()
		}
	}
}

func (room *Room) broadcast(message protocol.ServerMessage) {
	for _, member := range room.members {
		room.send(member, message)
	}
}

func (room *Room) broadcastLobby() {
	state := room.lobbyState()

	room.broadcast(protocol.ServerMessage{
		Type:  protocol.TypeLobbyState,
		Lobby: &state,
	})
}

func (room *Room) returnToLobby(notice string) {
	for id, member := range room.members {
		if !member.connected {
			delete(room.members, id)
		}
	}

	room.match = nil
	room.status = protocol.RoomLobby
	room.lastActivity = time.Now()

	if _, exists := room.members[room.hostID]; !exists {
		room.hostID = -1

		ids := room.memberIDs()

		if len(ids) > 0 {
			room.hostID = ids[0]
		}
	}

	state := room.lobbyState()
	state.Notice = notice

	room.broadcast(protocol.ServerMessage{
		Type:  protocol.TypeLobbyState,
		Lobby: &state,
	})
}

func (room *Room) sendError(playerID int, message string) {
	member := room.members[playerID]

	if member == nil {
		return
	}

	room.send(member, protocol.ServerMessage{
		Type:  protocol.TypeError,
		Error: message,
	})
}

func (room *Room) handleJoin(command joinCommand) {
	if room.status != protocol.RoomLobby {
		command.reply <- joinResult{
			err: fmt.Errorf("match has already begun"),
		}
		return
	}

	if len(room.members) >= room.maxPlayers {
		command.reply <- joinResult{
			err: fmt.Errorf("Room is full"),
		}

		return
	}

	username := strings.TrimSpace(command.username)

	if username == "" || len([]rune(username)) > 12 {
		command.reply <- joinResult{
			err: fmt.Errorf("username must contain 1-12 characters"),
		}

		return
	}

	for _, member := range room.members {
		if strings.EqualFold(member.username, username) {
			command.reply <- joinResult{
				err: fmt.Errorf("username is already in use"),
			}

			return
		}
	}

	playerID := 0

	for {
		if _, exists := room.members[playerID]; !exists {
			break
		}

		playerID++
	}

	member := &roomMember{
		id:        playerID,
		username:  username,
		connected: true,
		messages:  make(chan protocol.ServerMessage, 8),
		cancel:    command.cancel,
	}

	room.members[playerID] = member
	room.lastActivity = time.Now()

	if room.hostID == -1 {
		room.hostID = playerID
	}

	state := room.lobbyState()

	room.send(member, protocol.ServerMessage{
		Type:     protocol.TypeRoomJoined,
		PlayerID: &playerID,
		Lobby:    &state,
	})

	command.reply <- joinResult{
		playerID: playerID,
		messages: member.messages,
	}

	room.broadcastLobby()
}

func (room *Room) handleLeave(command leaveCommand) {
	member := room.members[command.playerID]

	if member == nil || !member.connected {
		return
	}

	room.lastActivity = time.Now()

	member.connected = false
	close(member.messages)

	if room.match != nil {
		delete(room.match.inputs, command.playerID)
	}

	if room.hostID == command.playerID {
		room.hostID = -1

		for _, id := range room.memberIDs() {
			if room.members[id].connected {
				room.hostID = id
				break
			}
		}
	}

	if room.status == protocol.RoomPlaying &&
		room.match != nil &&
		room.match.state.Phase == gameplay.PhaseFinished {
		room.step()
	}

	switch room.status {
	case protocol.RoomLobby:
		delete(room.members, command.playerID)

	case protocol.RoomPlaying:
		room.returnToLobby(fmt.Sprintf("%s disconnected. Match cancelled", member.username))

		return

	case protocol.RoomResults:

	}

	room.broadcastLobby()
}

func (room *Room) connectedCount() int {
	count := 0

	for _, member := range room.members {
		if member.connected {
			count++
		}
	}

	return count
}

func (room *Room) startMatch(playerID int) {
	if room.status != protocol.RoomLobby {
		room.sendError(playerID, "match has already begun")
		return
	}

	if playerID != room.hostID {
		room.sendError(playerID, "only the host can start the game")
		return
	}

	if len(room.members) < generation.MinPlayers {
		room.sendError(playerID, "not enough players")
		return
	}

	room.lastActivity = time.Now()

	select {
	case room.generationSlots <- struct{}{}:
		defer func() {
			<-room.generationSlots
		}()

	default:
		room.sendError(
			playerID,
			"Server is busy generating other matches. Try again shortly.",
		)

		return
	}

	cfg := generation.ConfigForPlayers(len(room.members))
	cfg.Seed = time.Now().UnixNano()

	match, err := NewMatch(cfg)
	if err != nil {
		fmt.Printf(
			"Match generation failed: room=%s seed=%d players=%d error=%v\n",
			room.code,
			cfg.Seed,
			cfg.PlayerCount,
			err,
		)

		room.sendError(
			playerID,
			"Could not generate the world. Try starting again.",
		)

		return
	}

	ids := room.memberIDs()

	for i, player := range match.state.Players {
		player.ID = ids[i]
	}

	room.matchID++
	match.id = room.matchID

	room.match = match
	room.status = protocol.RoomPlaying

	room.broadcastLobby()

	worldData := protocol.NewWorldData(match.state)
	snapshot := match.snapshot()

	for _, id := range ids {
		member := room.members[id]
		localID := id

		room.send(member, protocol.ServerMessage{
			Type:     protocol.TypeWelcome,
			PlayerID: &localID,
			World:    &worldData,
			Snapshot: &snapshot,
		})
	}
}

func (room *Room) submit(ctx context.Context, command any) bool {
	select {
	case <-ctx.Done():
		return false
	case <-room.done:
		return false
	default:
	}

	select {
	case room.commands <- command:
		return true
	case <-ctx.Done():
		return false
	case <-room.done:
		return false
	}
}

func (room *Room) handleCommand(command any) {
	switch command := command.(type) {
	case joinCommand:
		room.handleJoin(command)

	case leaveCommand:
		room.handleLeave(command)

	case inputCommand:
		member := room.members[command.playerID]

		if member == nil || !member.connected {
			return
		}

		if command.message.Type == protocol.TypeStartMatch {
			room.startMatch(command.playerID)
			return
		}

		if command.message.Type == protocol.TypeReturnToLobby {
			if room.status != protocol.RoomResults || room.match == nil {
				return
			}

			if command.message.MatchID != room.match.id {
				return
			}

			if command.playerID != room.hostID {
				room.sendError(command.playerID, "only the host can return players to the lobby")
				return
			}

			room.returnToLobby("")
			return
		}

		if room.status != protocol.RoomPlaying || room.match == nil {
			return
		}

		if command.message.MatchID != room.match.id {
			return
		}

		switch command.message.Type {
		case protocol.TypeInput:
			room.match.SetInput(command.playerID, command.message.Input)

		case protocol.TypeInteract,
			protocol.TypePlaceMarker,
			protocol.TypeRotate:

			room.match.queueAction(command.playerID, command.message.Type)
		}
	}
}

func (room *Room) step() {
	if room.status != protocol.RoomPlaying {
		return
	}

	room.match.step()

	if room.match.state.Phase == gameplay.PhaseFinished {
		room.status = protocol.RoomResults
		room.lastActivity = time.Now()

		snapshot := room.match.snapshot()

		for _, member := range room.members {
			if !member.connected {
				continue
			}

			select {
			case member.messages <- protocol.ServerMessage{
				Type:     protocol.TypeSnapshot,
				Snapshot: &snapshot,
			}:
			default:
				member.cancel()
			}
		}

		room.broadcastLobby()
		return
	}

	const snapshotInterval = gameplay.TickRate / 20

	if room.match.tick%uint64(snapshotInterval) == 0 {
		snapshot := room.match.snapshot()

		room.broadcast(protocol.ServerMessage{
			Type:     protocol.TypeSnapshot,
			Snapshot: &snapshot,
		})
	}
}

func (room *Room) Run(ctx context.Context) {
	ticker := time.NewTicker(gameplay.TickDuration)
	defer ticker.Stop()

	defer func() {
		for _, member := range room.members {
			if member.connected {
				member.cancel()
				close(member.messages)
			}
		}

		close(room.done)
	}()

	for {
		select {
		case <-ctx.Done():
			return

		case command := <-room.commands:
			room.handleCommand(command)

			if room.connectedCount() == 0 {
				return
			}

		case <-ticker.C:
			if room.status != protocol.RoomPlaying &&
				time.Since(room.lastActivity) >= roomIdleTimeout {

				fmt.Printf(
					"Closing inactive room: %s\n",
					room.code,
				)

				return
			}

			room.step()
		}
	}
}
