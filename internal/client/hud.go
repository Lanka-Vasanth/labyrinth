package client

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
)

func DrawHUD(
	screen *ebiten.Image,
	state *gameplay.State,
	localPlayerID int,
) {
	player := state.PlayerByID(localPlayerID)

	if player == nil {
		return
	}

	drawBorder(
		screen,
		ViewportX,
		ViewportY,
		ViewportWidth,
		ViewportHeight,
	)

	drawPhaseHeader(screen, state)
	drawSidebar(screen, state, player)

	if state.Phase == gameplay.PhaseFinished {
		drawGameResults(screen, state)
	}
}

func drawPhaseHeader(
	screen *ebiten.Image,
	state *gameplay.State,
) {
	drawPanel(
		screen,
		UIPadding,
		UIPadding,
		ViewportWidth,
		HeaderHeight,
	)

	drawLabel(
		screen,
		fmt.Sprintf("%s PHASE", state.Phase),
		UIPadding+12,
		UIPadding+8,
	)

	drawLabel(
		screen,
		fmt.Sprintf(
			"Switches activated: %d / %d",
			state.ActivatedSwitchCount(),
			len(state.World.Switches),
		),
		UIPadding+12,
		UIPadding+30,
	)

	const slotSize = 18
	const gap = 8

	total := len(state.World.Switches)

	startX := ViewportX + ViewportWidth -
		20 - total*(slotSize+gap)

	for i, sw := range state.World.Switches {
		clr := uiMuted

		if sw.Activated {
			clr = uiActive
		}

		x := float32(
			startX + i*(slotSize+gap),
		)

		vector.FillRect(
			screen,
			x,
			float32(UIPadding+12),
			slotSize,
			slotSize,
			clr,
			false,
		)
	}

	if state.Phase == gameplay.PhaseEscape {
		seconds := int(math.Ceil(
			state.EscapeRemaining.Seconds(),
		))

		drawLabel(
			screen,
			fmt.Sprintf(
				"Time remaining: %02d:%02d",
				seconds/60,
				seconds%60,
			),
			ViewportX+ViewportWidth-180,
			UIPadding+38,
		)
	}
}

func drawSidebar(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
) {
	drawPanel(
		screen,
		SidebarX,
		SidebarY,
		SidebarWidth,
		SidebarHeight,
	)

	const padding = 16

	x := SidebarX + padding
	y := SidebarY + padding

	width := SidebarWidth - padding*2

	drawLabel(screen, "POSITION", x, y)

	y += 24

	DrawPositionIndicator(
		screen,
		state,
		player,
		float32(x),
		float32(y),
		float32(width),
		180,
	)

	y += 200

	drawMarkerInventory(
		screen,
		state,
		player,
		x, y, width,
	)

	y += 90

	drawSeparator(
		screen,
		float32(x),
		float32(y),
		float32(width),
	)

	y += 16

	drawLabel(screen, "TEAM CHAT", x, y)

	drawLabel(
		screen,
		"Not connected",
		x,
		y+28,
	)

	teamY := SidebarY + SidebarHeight - 82
	inputY := teamY - 56

	vector.FillRect(
		screen,
		float32(x),
		float32(inputY),
		float32(width),
		36,
		uiInset,
		false,
	)

	drawBorder(
		screen,
		float32(x),
		float32(inputY),
		float32(width),
		36,
	)

	drawLabel(
		screen,
		"Type a message...",
		x+10,
		inputY+10,
	)

	drawSeparator(
		screen,
		float32(x),
		float32(teamY-12),
		float32(width),
	)

	drawTeamPanel(
		screen,
		state,
		player,
		x, teamY, width,
	)
}

func drawMarkerInventory(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
	x, y, width int,
) {
	remaining := state.RemainingMarkers(
		player.ID,
	)

	limit := state.Config.MarkerLimit

	drawLabel(screen, "MARKERS", x, y)

	drawLabel(
		screen,
		fmt.Sprintf("%d / %d", remaining, limit),
		x+width-48,
		y,
	)

	if limit <= 0 {
		return
	}

	const gap = 6

	slotSize := min(
		44,
		(width-(limit-1)*gap)/limit,
	)

	if slotSize < 12 {
		return
	}

	clr := spawnColors[player.ID%len(spawnColors)]

	for i := 0; i < limit; i++ {
		sx := float32(x + i*(slotSize+gap))
		sy := float32(y + 26)

		size := float32(slotSize)

		vector.FillRect(
			screen,
			sx, sy,
			size, size,
			uiInset,
			false,
		)

		drawBorder(
			screen,
			sx, sy,
			size, size,
		)

		if i >= remaining {
			continue
		}

		cx := sx + size/2
		cy := sy + size/2

		length := size * 0.23
		head := size * 0.16

		vector.StrokeLine(
			screen,
			cx-length, cy,
			cx+length, cy,
			2, clr, false,
		)

		vector.StrokeLine(
			screen,
			cx+length, cy,
			cx+length-head, cy-head,
			2, clr, false,
		)

		vector.StrokeLine(
			screen,
			cx+length, cy,
			cx+length-head, cy+head,
			2, clr, false,
		)
	}
}

func drawTeamPanel(
	screen *ebiten.Image,
	state *gameplay.State,
	localPlayer *gameplay.Player,
	x, y, width int,
) {
	drawLabel(screen, "TEAM", x, y)

	count := len(state.Players)

	if count == 0 {
		return
	}

	spacing := float32(width) /
		float32(count)

	for i, player := range state.Players {
		cx := float32(x) +
			float32(i)*spacing + 10

		cy := float32(y + 34)

		clr := spawnColors[player.ID%len(spawnColors)]

		if player.Escaped {
			clr = uiMuted
		}

		vector.FillCircle(
			screen,
			cx, cy,
			6, clr, true,
		)

		if player.ID == localPlayer.ID {
			vector.StrokeCircle(
				screen,
				cx, cy,
				9,
				1.5,
				uiBorder,
				true,
			)
		}

		label := fmt.Sprintf("%d", player.ID+1)

		if player.Escaped {
			label += "*"
		}

		drawLabel(
			screen,
			label,
			int(cx)+12,
			int(cy)-7,
		)
	}
}

func drawGameResults(
	screen *ebiten.Image,
	state *gameplay.State,
) {
	const width = 320
	const height = 130

	x := ViewportX +
		(ViewportWidth-width)/2

	y := ViewportY +
		(ViewportHeight-height)/2

	drawPanel(screen, float32(x), float32(y), width, height)

	result := "DEFEAT"

	switch {
	case state.AllPlayersEscaped():
		result = "FULL VICTORY"

	case state.EscapedPlayerCount() > 0:
		result = "PARTIAL VICTORY"
	}

	drawLabel(
		screen,
		result,
		x+20,
		y+20,
	)

	drawLabel(
		screen,
		fmt.Sprintf(
			"%d / %d players escaped",
			state.EscapedPlayerCount(),
			len(state.Players),
		),
		x+20,
		y+52,
	)

	drawLabel(
		screen,
		"Press R to restart",
		x+20,
		y+90,
	)
}
