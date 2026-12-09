package client

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
)

func DrawHUD(
	screen *ebiten.Image,
	state *gameplay.State,
) {
	text := fmt.Sprintf(
		"Phase: %s\nSwitches: %d/%d\nEscaped: %d/%d",
		state.Phase,
		state.ActivatedSwitchCount(),
		len(state.World.Switches),
		state.EscapedPlayerCount(),
		len(state.Players),
	)

	if state.Phase == gameplay.PhaseEscape {
		seconds := int(math.Ceil(
			state.EscapeRemaining.Seconds(),
		))

		text += fmt.Sprintf(
			"\nTime remaining: %02d:%02d",
			seconds/60,
			seconds%60,
		)
	}

	if state.Phase == gameplay.PhaseFinished {
		text += "\n\nGAME FINISHED"

		escaped := state.EscapedPlayerCount()

		switch {
		case state.AllPlayersEscaped():
			text += "\nFull victory"

		case escaped > 0:
			text += "\nPartial victory"

		default:
			text += "\nDefeat"
		}

		text += "\nPress R to restart"
	}

	ebitenutil.DebugPrint(screen, text)
}
