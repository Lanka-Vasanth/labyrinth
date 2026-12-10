package protocol

import "github.com/Lanka-Vasanth/labyrinth/internal/gameplay"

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
	Snapshot *Snapshot   `json:"snapshot,omitempty"`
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
}
