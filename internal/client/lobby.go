package client

import (
	"fmt"
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	lobbyBackground = color.RGBA{12, 20, 16, 255}
	lobbyForeground = color.RGBA{193, 219, 170, 255}
	lobbySecondary  = color.RGBA{150, 175, 145, 255}
	lobbyMuted      = color.RGBA{97, 124, 101, 255}
	lobbySeparator  = color.RGBA{66, 92, 68, 255}
	lobbyWarning    = color.RGBA{216, 132, 114, 255}
)

const (
	lobbyX = 76

	lobbyCopyX  = lobbyX + 270
	lobbyCopyY  = 236
	lobbyStartY = 550
	lobbyLeaveY = 590

	lobbyActionSize = 20.0

	lobbyStartText = "> START MATCH"
	lobbyLeaveText = "> LEAVE ROOM"
	lobbyCopyText  = "[COPY]"
)

func lobbyActionHovered(label string, x int, y int, size float64) bool {
	width, height := measureText(label, size)

	mx, my := ebiten.CursorPosition()

	return mx >= x-4 &&
		mx <= x+int(width)+4 &&
		my >= y-4 &&
		my <= y+int(height)+4
}

func drawLobbyAction(
	screen *ebiten.Image,
	label string,
	x, y int,
	size float64,
	enabled bool,
) {
	clr := lobbyForeground

	if !enabled {
		clr = lobbyMuted
	} else if lobbyActionHovered(label, x, y, size) {
		width, height := measureText(label, size)

		vector.FillRect(
			screen,
			float32(x-4),
			float32(y-4),
			float32(width+8),
			float32(height+8),
			lobbyForeground,
			false,
		)

		clr = lobbyBackground
	}

	drawText(screen, label, x, y, size, clr)
}

func (game *Game) lobbyConnectedCount() int {
	if game.Lobby == nil {
		return 0
	}

	count := 0

	for _, member := range game.Lobby.Members {
		if member.Connected {
			count++
		}
	}

	return count
}

func (game *Game) lobbyCanStart() bool {
	if game.Lobby == nil || game.Lobby.Status != protocol.RoomLobby {
		return false
	}

	select {
	case <-game.Network.Done():
		return false
	default:
	}

	return game.LocalPlayerID == game.Lobby.HostID &&
		game.lobbyConnectedCount() >= generation.MinPlayers
}

func (game *Game) drawLobby(screen *ebiten.Image) {
	screen.Fill(lobbyBackground)

	drawUISprite(
		screen,
		game.sprites.menuBackground,
		0, 0,
		ScreenWidth,
		ScreenHeight,
	)

	drawText(
		screen,
		"CONNECTION TERMINAL / LOBBY",
		lobbyX, 40,
		16,
		lobbySecondary,
	)

	vector.StrokeLine(
		screen,
		lobbyX, 76,
		ScreenWidth-lobbyX, 76,
		1,
		lobbySeparator,
		false,
	)

	drawText(
		screen,
		"MONKEY BUSINESS",
		lobbyX, 116,
		64,
		lobbyForeground,
	)

	if game.Lobby == nil {
		drawText(
			screen,
			"Connecting to room...",
			lobbyX, 228,
			18,
			lobbySecondary,
		)
	} else {
		game.drawLobbyDetails(screen)
	}

	drawLobbyAction(
		screen,
		lobbyLeaveText,
		lobbyX, lobbyLeaveY,
		lobbyActionSize,
		true,
	)

	if game.StatusError != "" {
		drawText(
			screen,
			game.StatusError,
			lobbyX, 650,
			16,
			lobbyWarning,
		)
	} else if game.Lobby != nil && game.Lobby.Notice != "" {
		drawText(
			screen,
			game.Lobby.Notice,
			lobbyX, 650,
			16,
			lobbyWarning,
		)
	}

	shortcuts := "ESC - Leave room"

	if game.lobbyCanStart() {
		shortcuts = "ENTER - Start match    " + shortcuts
	}

	if game.CopyRoomCode != nil && game.Lobby != nil {
		shortcuts += "    C - Copy room code"
	}

	drawText(
		screen,
		shortcuts,
		lobbyX, ScreenHeight-100,
		14,
		lobbySecondary,
	)

	drawUISprite(
		screen,
		game.sprites.menuLogo,
		lobbyX, ScreenHeight-52,
		32, 32,
	)

	drawSignature(
		screen,
		"Penup Studios",
		lobbyX+44,
		ScreenHeight-48,
		24,
		lobbyForeground,
	)
}

func (game *Game) drawLobbyDetails(
	screen *ebiten.Image,
) {
	lobby := game.Lobby

	drawText(
		screen,
		"ROOM CODE",
		lobbyX, 206,
		14,
		lobbySecondary,
	)

	drawText(
		screen,
		lobby.Code,
		lobbyX, 230,
		36,
		lobbyForeground,
	)

	if game.CopyRoomCode != nil {
		drawLobbyAction(
			screen,
			lobbyCopyText,
			lobbyCopyX, lobbyCopyY,
			16,
			game.clipboardResult == nil,
		)
	}

	if game.clipboardStatus != "" {
		drawText(
			screen,
			game.clipboardStatus,
			lobbyX, 280,
			14,
			lobbySecondary,
		)
	}

	drawText(
		screen,
		fmt.Sprintf(
			"CONNECTED PLAYERS   %d/%d",
			game.lobbyConnectedCount(),
			lobby.MaxPlayers,
		),
		lobbyX, 320,
		16,
		lobbySecondary,
	)

	vector.StrokeLine(
		screen,
		lobbyX, 350,
		lobbyX+480, 350,
		1,
		lobbySeparator,
		false,
	)

	for i := 0; i < lobby.MaxPlayers; i++ {
		y := 364 + i*28

		game.drawLobbyMember(screen, i, y)
	}

	if game.lobbyCanStart() {
		drawLobbyAction(
			screen,
			lobbyStartText,
			lobbyX, lobbyStartY,
			lobbyActionSize,
			true,
		)
	} else {
		message := "Waiting for host to start..."

		if lobby.Status != protocol.RoomLobby {
			message = "Preparing match..."
		} else if game.LocalPlayerID == lobby.HostID {
			message = "Waiting for more players..."
		}

		drawText(
			screen,
			message,
			lobbyX, lobbyStartY,
			16,
			lobbyMuted,
		)
	}
}

func (game *Game) drawLobbyMember(
	screen *ebiten.Image,
	index, y int,
) {
	lobby := game.Lobby

	number := fmt.Sprintf("%02d", index+1)

	drawText(
		screen,
		number,
		lobbyX, y,
		16,
		lobbyMuted,
	)

	if index >= len(lobby.Members) {
		drawText(
			screen,
			"-",
			lobbyX+36, y,
			16,
			lobbyMuted,
		)

		return
	}

	member := lobby.Members[index]

	clr := lobbyForeground
	status := "CONNECTED"

	switch {
	case !member.Connected:
		clr = lobbyMuted
		status = "DISCONNECTED"

	case member.ID == lobby.HostID &&
		member.ID == game.LocalPlayerID:
		status = "HOST / YOU"

	case member.ID == lobby.HostID:
		status = "HOST"

	case member.ID == game.LocalPlayerID:
		status = "YOU"
	}

	drawText(
		screen,
		member.Username,
		lobbyX+36, y,
		16,
		clr,
	)

	width, _ := measureText(status, 14)

	drawText(
		screen,
		status,
		lobbyX+480-int(width), y,
		14,
		lobbySecondary,
	)
}

func (game *Game) updateLobby() error {
	clicked := inpututil.IsMouseButtonJustPressed(
		ebiten.MouseButtonLeft,
	)

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) ||
		(clicked && lobbyActionHovered(lobbyLeaveText, lobbyX, lobbyLeaveY, lobbyActionSize)) {

		game.LeftRoom = true

		return ebiten.Termination
	}

	select {
	case <-game.Network.Done():
		if game.Lobby != nil || game.StatusError == "" {
			game.StatusError = "Disconnected from server."
		}

		return nil

	default:
	}

	if game.Lobby == nil {
		return nil
	}

	if game.clipboardResult != nil {
		select {
		case err := <-game.clipboardResult:
			game.clipboardResult = nil

			if err != nil {
				game.clipboardStatus = "Could not copy. Share the code manually."
			} else {
				game.clipboardStatus = "Room code copied."
			}

		default:
		}
	}

	if game.CopyRoomCode != nil &&
		game.clipboardResult == nil &&
		(inpututil.IsKeyJustPressed(ebiten.KeyC) ||
			(clicked && lobbyActionHovered(lobbyCopyText, lobbyCopyX, lobbyCopyY, 16))) {

		game.clipboardStatus = "Copying..."

		game.clipboardResult = game.CopyRoomCode(game.Lobby.Code)
	}

	if game.lobbyCanStart() &&
		(inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
			(clicked && lobbyActionHovered(
				lobbyStartText,
				lobbyX, lobbyStartY,
				lobbyActionSize,
			))) {

		if !game.sendOnline(protocol.ClientMessage{
			Type: protocol.TypeStartMatch,
		}) {
			return nil
		}

		game.StatusError = ""
	}

	return nil
}
