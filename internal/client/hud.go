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
		drawGameResults(screen, state, player)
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

	var phaseLabel string
	var objective string

	switch state.Phase {
	case gameplay.PhasePuzzle:
		phaseLabel = "PHASE 1 - PUZZLE"
		objective = "Activate all switches"

	case gameplay.PhaseKeyRace:
		phaseLabel = "PHASE 2 - KEY RACE"
		objective = "Escape with the key"

	case gameplay.PhaseFinished:
		phaseLabel = "MATCH FINISHED"

	case gameplay.PhaseKeyReveal:
		phaseLabel = "KEY REVEAL"
		objective = "Find the key to the exit"
	}

	drawLabel(
		screen,
		phaseLabel,
		UIPadding+12,
		UIPadding+8,
	)

	drawLabel(
		screen,
		objective,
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

	indicatorSize := (width + 180) / 2

	indicatorX := x + (width-indicatorSize)/2

	DrawPositionIndicator(
		screen,
		state,
		player,
		float32(indicatorX),
		float32(y),
		float32(indicatorSize),
		float32(indicatorSize),
	)

	y += indicatorSize + 20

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

	y += 134

	drawSeparator(
		screen,
		float32(x),
		float32(y),
		float32(width),
	)

	y += 16

	drawSwitchProgress(
		screen,
		state,
		x, y, width,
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

func drawSwitchProgress(
	screen *ebiten.Image,
	state *gameplay.State,
	x, y, width int,
) {
	if state.Phase != gameplay.PhasePuzzle &&
		state.Phase != gameplay.PhaseKeyReveal {
		return
	}

	switches := state.World.Switches

	drawLabel(
		screen,
		"SWITCHES",
		x, y,
	)

	drawLabel(
		screen,
		fmt.Sprintf(
			"%d / %d",
			state.World.ActiveSwitchCount(),
			len(switches),
		),
		x+width-48,
		y,
	)

	if len(switches) == 0 {
		return
	}

	const gap = 8

	size := float32(min(
		36,
		(width-(len(switches)-1)*gap)/len(switches),
	))

	for _, receiver := range switches {
		sx := float32(x) +
			float32(receiver.OwnerSlot)*(size+gap)

		sy := float32(y + 26)

		clr := spawnColors[receiver.OwnerSlot]

		vector.FillRect(
			screen,
			sx, sy,
			size, size,
			uiInset,
			false,
		)

		if receiver.Active {
			vector.FillRect(
				screen,
				sx+4, sy+4,
				size-8, size-8,
				clr,
				false,
			)
		}

		vector.StrokeRect(
			screen,
			sx, sy,
			size, size,
			2,
			clr,
			false,
		)
	}
}

func drawGameResults(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
) {
	const width = 320
	const height = 130

	x := ViewportX +
		(ViewportWidth-width)/2

	y := ViewportY +
		(ViewportHeight-height)/2

	drawPanel(
		screen,
		float32(x),
		float32(y),
		width,
		height,
	)

	var result string
	var description string

	switch {
	case state.WinnerSlot < 0:
		result = "TIME EXPIRED"
		description = "Nobody escaped."

	case state.WinnerSlot == player.Slot:
		result = "YOU WIN"
		description = "You escaped with the key."

	default:
		result = "YOU LOSE"
		description = "A rival escaped with the key."
	}

	drawLabel(screen, result, x+20, y+20)
	drawLabel(screen, description, x+20, y+52)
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

	status := "Empty"
	hint := ""

	if state.Phase == gameplay.PhasePuzzle {
		hint = "Battery unavailable"

		battery := state.World.BatteryForSlot(player.Slot)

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
				hint = "Battery inserted"
			}
		}
	} else if state.HasKey(player) {
		drawKey(
			screen,
			slotX+slotSize/2,
			slotY+slotSize/2,
			slotSize*0.75,
		)

		status = "Key"
		hint = "Reach the exit"
	} else if state.Phase == gameplay.PhaseKeyReveal {
		hint = "Key location revealed"
	} else if state.Phase == gameplay.PhaseKeyRace {
		hint = "Find or snatch the key"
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
	if !state.Phase.Playable() {
		return
	}

	if state.Phase == gameplay.PhaseKeyRace {
		drawKeyControls(screen, state, player)
		return
	}

	emitter, mirror := state.PuzzleTarget(player)

	var firstLine string
	var secondLine string

	switch {
	case emitter != nil:
		battery := state.World.InsertedBatteryAt(
			emitter.Position,
		)

		owned := state.World.BatteryForSlot(player.Slot)

		switch {
		case battery != nil:
			if battery.OwnerSlot == player.Slot {
				firstLine = "E - Retrieve battery"
			} else if owned != nil && owned.Location == world.BatteryCarried {
				firstLine = "E - Replace battery"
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

func drawKeyControls(
	screen *ebiten.Image,
	state *gameplay.State,
	player *gameplay.Player,
) {
	near := func(pos world.Position) bool {
		return math.Hypot(
			player.X-(float64(pos.X)+0.5),
			player.Y-(float64(pos.Y)+0.5),
		) <= state.Config.InteractionRange
	}

	key := state.World.Key

	var hint string

	switch {
	case state.HasKey(player):
		if near(state.World.Exit.Position) {
			hint = "E - Escape"
		} else {
			hint = "Reach the exit"
		}

	case key.Location == world.KeyGround &&
		near(key.Position):
		hint = "E - Pick up key"

	case near(state.World.Exit.Position):
		hint = "Key required"

	default:
		hint = "Find or snatch the key"
	}

	const width = 170
	const height = 28

	x := ViewportX + 12
	y := ViewportY + ViewportHeight - height - 16

	drawPanel(
		screen,
		float32(x),
		float32(y),
		width,
		height,
	)

	drawLabel(screen, hint, x+8, y+6)
}
