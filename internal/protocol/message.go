package protocol

import (
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type MessageType string

const (
	TypeWelcome       MessageType = "welcome"
	TypeInput         MessageType = "input"
	TypeInteract      MessageType = "interact"
	TypePlaceMarker   MessageType = "place_marker"
	TypeRotate        MessageType = "rotate"
	TypeSnapshot      MessageType = "snapshot"
	TypeCreateRoom    MessageType = "create_room"
	TypeJoinRoom      MessageType = "join_room"
	TypeRoomJoined    MessageType = "room_joined"
	TypeLobbyState    MessageType = "lobby_state"
	TypeStartMatch    MessageType = "start_match"
	TypeReturnToLobby MessageType = "return_to_lobby"
	TypeError         MessageType = "error"
)

type ClientMessage struct {
	Type       MessageType        `json:"type"`
	Input      gameplay.MoveInput `json:"input"`
	Username   string             `json:"username,omitempty"`
	RoomCode   string             `json:"room_code,omitempty"`
	MaxPlayers int                `json:"max_players,omitempty"`
	MatchID    uint64             `json:"match_id,omitempty"`
}
type ServerMessage struct {
	Type     MessageType `json:"type"`
	PlayerID *int        `json:"player_id,omitempty"`
	World    *WorldData  `json:"world,omitempty"`
	Snapshot *Snapshot   `json:"snapshot,omitempty"`
	Lobby    *LobbyState `json:"lobby,omitempty"`
	Error    string      `json:"error,omitempty"`
}

type WorldData struct {
	Width  int `json:"width"`
	Height int `json:"height"`

	Tiles []world.Tile `json:"tiles"`
	Rooms []world.Room `json:"rooms"`
	Props []world.Prop `json:"props"`

	Spawns []world.Position `json:"spawns"`

	Switches  []world.Switch  `json:"switches"`
	Emitters  []world.Emitter `json:"emitters"`
	Mirrors   []world.Mirror  `json:"mirrors"`
	Batteries []world.Battery `json:"batteries"`
	Exit      world.Exit      `json:"exit"`
	Key       world.Key       `json:"key"`

	Config gameplay.Config `json:"config"`
}

type PlayerSnapshot struct {
	ID     int                `json:"id"`
	Slot   int                `json:"slot"`
	X      float64            `json:"x"`
	Y      float64            `json:"y"`
	Facing gameplay.Direction `json:"facing"`
}

type Snapshot struct {
	Tick    uint64           `json:"tick"`
	MatchID uint64           `json:"match_id"`
	Players []PlayerSnapshot `json:"players"`

	Switches  []world.Switch    `json:"switches"`
	Emitters  []world.Emitter   `json:"emitters"`
	Mirrors   []world.Mirror    `json:"mirrors"`
	Batteries []world.Battery   `json:"batteries"`
	Exit      world.Exit        `json:"exit"`
	Markers   []gameplay.Marker `json:"markers"`
	Key       world.Key         `json:"key"`

	WinnerSlot     int           `json:"winnerSlot"`
	SnatchCooldown time.Duration `json:"snatchCooldown"`
	SnatchSequence uint64        `json:"snatchSequence"`
	LastSnatchFrom int           `json:"lastSnatchFrom"`
	LastSnatchTo   int           `json:"lastSnatchTo"`

	Phase              gameplay.Phase `json:"phase"`
	TimeRemaining      time.Duration  `json:"time_remaining"`
	KeyRevealRemaining time.Duration  `json:"key_reveal_remaining"`
}
