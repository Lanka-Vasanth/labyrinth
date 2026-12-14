package client

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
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

	progress := fmt.Sprintf(
		"SWITCHES: %d / %d",
		state.World.ActiveSwitchCount(),
		len(state.World.Switches),
	)

	drawLabel(
		screen,
		progress,
		UIPadding+12,
		UIPadding+8,
	)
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

	exitStatus := "LOCKED"

	if state.World.Exit.Unlocked {
		exitStatus = "UNLOCKED"
	}

	drawLabel(
		screen,
		fmt.Sprintf("EXIT: %s", exitStatus),
		UIPadding+12,
		UIPadding+8,
	)

	drawLabel(
		screen,
		fmt.Sprintf(
			"Players escaped: %d / %d",
			state.EscapedPlayerCount(),
			len(state.Players),
		),
		UIPadding+12,
		UIPadding+30,
	)

	seconds := int(math.Ceil(
		state.TimeRemaining.Seconds(),
	))

	drawLabel(
		screen,
		fmt.Sprintf(
			"Time remaining: %02d:%02d",
			seconds/60,
			seconds%60,
		),
		ViewportX+ViewportWidth-180,
		UIPadding+8,
	)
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

	drawLabel(screen, "POSITION INDICATOR", x, y)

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

	drawItemSlot(
		screen,
		state,
		player,
		float32(x),
		float32(y),
		float32(width),
		114,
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

	clr := spawnColors[player.Slot]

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

		clr := spawnColors[player.Slot]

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
		"Press F5 to restart",
		x+20,
		y+90,
	)
}

func drawItemSlot(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
	x, y, width, height float32,
) {
	drawPanel(screen, x, y, width, height)

	drawLabel(
		screen,
		"ITEM SLOT",
		int(x)+12,
		int(y)+12,
	)

	slotX := x + 12
	slotY := y + 38

	const slotSize float32 = 64

	vector.StrokeRect(
		screen,
		slotX, slotY,
		slotSize, slotSize,
		1,
		color.RGBA{110, 110, 105, 255},
		false,
	)

	battery := state.World.BatteryForSlot(player.Slot)

	status := "Empty"
	hint := "Find your battery"

	if battery != nil {
		switch battery.Location {
		case world.BatteryCarried:
			drawBattery(
				screen,
				slotX+slotSize/2,
				slotY+slotSize/2,
				slotSize*0.75,
				spawnColors[player.Slot],
			)

			status = "Battery"
			hint = "Find an emitter"

		case world.BatteryInserted:
			status = "Empty"
			hint = "Battery inserted"
		}
	}

	drawLabel(
		screen,
		status,
		int(slotX+slotSize)+12,
		int(slotY)+10,
	)

	drawLabel(
		screen,
		hint,
		int(slotX+slotSize)+12,
		int(slotY)+32,
	)
}

func drawOpticalControls(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
) {
	if player.Escaped ||
		state.Phase == gameplay.PhaseFinished {
		return
	}

	emitter, mirror := state.PuzzleTarget(player)

	var firstLine string
	var secondLine string

	battery := state.World.BatteryForSlot(player.Slot)

	switch {
	case battery != nil &&
		battery.Location == world.BatteryGround &&
		math.Hypot(
			player.X-(float64(battery.Position.X)+0.5),
			player.Y-(float64(battery.Position.Y)+0.5),
		) <= state.Config.InteractionRange:

		firstLine = "E - Pick up battery"

	case emitter != nil:
		battery := state.World.InsertedBatteryAt(
			emitter.Position,
		)

		owned := state.World.BatteryForSlot(player.Slot)

		switch {
		case battery != nil:
			if battery.OwnerSlot == player.Slot {
				firstLine = "E - Retrieve battery"
			} else {
				firstLine = "Emitter occupied"
			}

		case owned != nil &&
			owned.Location == world.BatteryCarried:
			firstLine = "E - Insert battery"

		default:
			firstLine = "Battery required"
		}

		secondLine = "R - Rotate emitter"

	case mirror != nil:
		firstLine = "R - Rotate mirror"

	default:
		return
	}

	x := ViewportX + 12
	y := ViewportY + ViewportHeight - 48

	drawPanel(screen, float32(x), float32(y), 200, 40)

	drawLabel(screen, firstLine, x+8, y+6)

	if secondLine != "" {
		drawLabel(screen, secondLine, x+8, y+22)
	}
}
