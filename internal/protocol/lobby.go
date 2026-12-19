package protocol

type RoomStatus string

const (
	RoomLobby   RoomStatus = "lobby"
	RoomPlaying RoomStatus = "playing"
	RoomResults RoomStatus = "results"
)

type RoomMember struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Connected bool   `json:"connected"`
}

type LobbyState struct {
	Code       string       `json:"code"`
	HostID     int          `json:"host_id"`
	MaxPlayers int          `json:"max_players"`
	Status     RoomStatus   `json:"status"`
	Members    []RoomMember `json:"members"`
	Notice     string       `json:"notice,omitempty"`
}
