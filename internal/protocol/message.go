package protocol

import (
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
)

type MessageType string

const (
	TypeWelcome     MessageType = "welcome"
	TypeInput       MessageType = "input"
	TypeInteract    MessageType = "interact"
	TypePlaceMarker MessageType = "place_marker"
	TypeSnapshot    MessageType = "snapshot"
)

type ClientMessage struct {
	Type  MessageType        `json:"type"`
	Input gameplay.MoveInput `json:"input"`
}
type ServerMessage struct {
	Type     MessageType `json:"type"`
	PlayerID *int        `json:"player_id,omitempty"`
	World    *WorldData  `json:"world,omitempty"`
	Snapshot *Snapshot   `json:"snapshot,omitempty"`
}

type WorldData struct {
	Width  int `json:"width"`
	Height int `json:"height"`

	Tiles []world.Tile `json:"tiles"`
	Rooms []world.Room `json:"rooms"`
	Props []world.Prop `json:"props"`

	Spawns []world.Position `json:"spawns"`

	Config gameplay.Config `json:"config"`
}

type PlayerSnapshot struct {
	ID      int                `json:"id"`
	X       float64            `json:"x"`
	Y       float64            `json:"y"`
	Facing  gameplay.Direction `json:"facing"`
	Escaped bool               `json:"escaped"`
}

type Snapshot struct {
	Tick    uint64           `json:"tick"`
	Players []PlayerSnapshot `json:"players"`

	Switches []world.Switch    `json:"switches"`
	Exit     world.Exit        `json:"exit"`
	Markers  []gameplay.Marker `json:"markers"`

	Phase           gameplay.Phase `json:"phase"`
	EscapeRemaining time.Duration  `json:"escape_remaining"`
}
