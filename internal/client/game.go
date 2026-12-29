package client

import (
	"fmt"
	"image/color"
	"slices"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	CameraZoom    = 4.0
	ToastDuration = 3 * time.Second
	ToastFadeIn   = 200 * time.Millisecond
	ToastFadeOut  = 300 * time.Millisecond
)

type Game struct {
	Config           generation.Config
	State            *gameplay.State
	Camera           *Camera
	Lighting         *Lighting
	LightingEnabled  bool
	LocalPlayerIndex int // REMOVE AFTER DONE
	Viewport         *ebiten.Image
	sprites          *spriteSet

	playerVisuals map[int]*playerVisual
	visualState   *gameplay.State
	visualPhase   gameplay.Phase
	visualTick    float64

	Network       *Network
	Lobby         *protocol.LobbyState
	StatusError   string
	LocalPlayerID int

	toastText      string
	toastRemaining time.Duration
	toastImage     *ebiten.Image

	lastActiveSwitches      uint8
	lastBatteryReplacements [generation.MaxPlayers]uint64

	lastToastPhase gameplay.Phase
	lastKeyCarrier int
	keyWasCarried  bool

	lastInput     gameplay.MoveInput
	lastTick      uint64
	revealElapsed time.Duration
	revealState   *gameplay.State

	lastSnatchSequence uint64
	snatchFeedback     string
	snatchFeedbackTime time.Duration
	matchID            uint64

	CopyRoomCode    func(string) <-chan error
	LeftRoom        bool
	clipboardResult <-chan error
	clipboardStatus string
}

func NewOnlineGame(url string, request protocol.ClientMessage) (*Game, error) {
	game, err := newGame(nil)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize client: %w",
			err,
		)
	}

	network, err := Connect(url)
	if err != nil {
		return nil, err
	}

	if !network.Send(request) {
		network.Close()

		return nil, fmt.Errorf("could not send room request")
	}

	game.Network = network
	game.LocalPlayerID = -1

	return game, nil
}

func (game *Game) startOnlineMatch(welcome protocol.ServerMessage) error {
	if welcome.PlayerID == nil ||
		welcome.World == nil ||
		welcome.Snapshot == nil {
		return fmt.Errorf("invalid welcome message")
	}

	w, err := welcome.World.BuildWorld()
	if err != nil {
		return err
	}

	state := gameplay.NewState(w)
	state.Config = welcome.World.Config

	game.State = state
	game.resetSnatchFeedback()
	game.LocalPlayerID = *welcome.PlayerID

	game.matchID = welcome.Snapshot.MatchID
	game.lastTick = 0
	game.lastInput = gameplay.MoveInput{}

	game.applySnapshot(*welcome.Snapshot)

	if state.PlayerByID(game.LocalPlayerID) == nil {
		return fmt.Errorf("local player not found")
	}

	game.StatusError = ""

	return nil
}

func NewGame() (*Game, error) {
	cfg := generation.ConfigForPlayers(2)

	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	game, err := newGame(gameplay.NewState(world))
	if err != nil {
		return nil, err
	}
	game.Config = cfg

	return game, nil
}

func newGame(state *gameplay.State) (*Game, error) {
	if err := loadUIFont(); err != nil {
		return nil, err
	}

	sprites, err := loadSprites()
	if err != nil {
		return nil, err
	}
	camera := NewCamera(
		ViewportWidth,
		ViewportHeight,
		CameraZoom,
	)

	return &Game{
		State:  state,
		Camera: camera,

		Viewport: ebiten.NewImage(
			ViewportWidth,
			ViewportHeight,
		),
		sprites: sprites,

		Lighting:        NewLighting(camera),
		LightingEnabled: true,
	}, nil
}

func (game *Game) Update() error {
	defer game.updateSnatchFeedback(gameplay.TickDuration)
	defer game.updateMatchToast(gameplay.TickDuration)
	defer game.updatePlayerVisuals()
	defer game.updateRevealClock()

	if game.Network != nil {
		return game.updateOnline()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		game.Config.Seed++

		world, err := generation.Generate(game.Config)
		if err != nil {
			fmt.Printf(
				"Could not generate match: %v\n",
				err,
			)

			game.StatusError = "Could not generate maze. Press F5 to retry."
		} else {
			game.State = gameplay.NewState(world)
			game.LocalPlayerIndex = 0
			game.StatusError = ""

			game.resetSnatchFeedback()
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF6) &&
		game.State.Phase == gameplay.PhasePuzzle {
		for i := range game.State.World.Switches {
			game.State.World.Switches[i].Active = true
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		game.LightingEnabled = !game.LightingEnabled
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		count := len(game.State.Players)

		if count > 0 {
			game.LocalPlayerIndex = (game.LocalPlayerIndex + 1) % count

			game.snatchFeedback = ""
			game.snatchFeedbackTime = 0
		}
	}

	phase := game.State.Phase

	game.State.Update(gameplay.TickDuration)

	if game.State.Phase != phase || !game.State.Phase.Playable() {
		return nil
	}

	if len(game.State.Players) == 0 {
		return nil
	}

	game.updatePlayer()

	if game.State.Phase != phase {
		return nil
	}

	player := game.State.Players[game.LocalPlayerIndex]

	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		game.State.Interact(player.ID)
	}

	if game.State.Phase != phase {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		game.State.PlaceMarker(player.ID)
	}

	if game.State.Phase != phase {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		game.State.Rotate(player.ID)
	}

	return nil
}

func readMoveInput() gameplay.MoveInput {
	return gameplay.MoveInput{
		Up: ebiten.IsKeyPressed(ebiten.KeyW) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowUp),

		Down: ebiten.IsKeyPressed(ebiten.KeyS) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowDown),

		Left: ebiten.IsKeyPressed(ebiten.KeyA) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowLeft),

		Right: ebiten.IsKeyPressed(ebiten.KeyD) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowRight),
	}
}

func (game *Game) updatePlayer() {
	state := game.State
	state.BeginMovementTick()

	for i, player := range state.Players {
		input := gameplay.MoveInput{}

		if i == game.LocalPlayerIndex {
			input = readMoveInput()
		}

		state.MovePlayer(player.ID, input, gameplay.TickDuration.Seconds())
	}

	state.ResolveKeySnatch()
}

func (game *Game) updateOnline() error {
	if err := game.processServerMessages(); err != nil {
		return err
	}

	if game.State == nil {
		return game.updateLobby()
	}

	select {
	case <-game.Network.Done():
		game.StatusError = "Disconnected from server. Restart client to reconnect"

		return nil
	default:
	}

	select {
	case snapshot := <-game.Network.incoming:
		game.applySnapshot(snapshot)

	default:
	}

	if game.State.Phase == gameplay.PhaseFinished {
		if game.Lobby != nil &&
			game.LocalPlayerID == game.Lobby.HostID &&
			ebiten.IsFocused() &&
			inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			if !game.sendOnline(protocol.ClientMessage{
				Type:    protocol.TypeReturnToLobby,
				MatchID: game.matchID,
			}) {
				return nil
			}
		}

		return nil
	}

	player := game.State.PlayerByID(game.LocalPlayerID)

	if player == nil {
		return fmt.Errorf("local player not found")
	}

	input := readMoveInput()

	if !ebiten.IsFocused() {
		input = gameplay.MoveInput{}
	}

	if input != game.lastInput {
		if !game.sendOnline(protocol.ClientMessage{
			Type:    protocol.TypeInput,
			MatchID: game.matchID,
			Input:   input,
		}) {
			return nil
		}

		game.lastInput = input
	}

	if !ebiten.IsFocused() || !game.State.Phase.Playable() {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		if !game.sendOnline(protocol.ClientMessage{
			Type:    protocol.TypeInteract,
			MatchID: game.matchID,
		}) {
			return nil
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if !game.sendOnline(protocol.ClientMessage{
			Type:    protocol.TypePlaceMarker,
			MatchID: game.matchID,
		}) {
			return nil
		}
	}

	if game.State.Phase == gameplay.PhasePuzzle &&
		inpututil.IsKeyJustPressed(ebiten.KeyR) {
		if !game.sendOnline(protocol.ClientMessage{
			Type:    protocol.TypeRotate,
			MatchID: game.matchID,
		}) {
			return nil
		}
	}

	return nil
}

func (game *Game) sendOnline(message protocol.ClientMessage) bool {
	if game.Network.Send(message) {
		return true
	}

	game.StatusError = "Disconnected from server.Restart client to reconnect"

	return false
}

func (game *Game) handleServerMessage(message protocol.ServerMessage) error {
	switch message.Type {
	case protocol.TypeRoomJoined:
		if message.PlayerID == nil ||
			message.Lobby == nil {
			return fmt.Errorf("invalid room joined message")
		}

		game.LocalPlayerID = *message.PlayerID
		game.Lobby = message.Lobby
		game.StatusError = ""

	case protocol.TypeLobbyState:
		if message.Lobby == nil {
			return fmt.Errorf("invalid lobby state")
		}

		game.Lobby = message.Lobby

		if game.Lobby.Status == protocol.RoomLobby && game.State != nil {
			game.State = nil
			game.matchID = 0
			game.lastTick = 0
			game.lastInput = gameplay.MoveInput{}
			game.LocalPlayerIndex = 0
			game.StatusError = ""

			game.resetSnatchFeedback()
		}

	case protocol.TypeWelcome:
		return game.startOnlineMatch(message)

	case protocol.TypeError:
		game.StatusError = message.Error
	}

	return nil
}

func (game *Game) processServerMessages() error {
	for {
		select {
		case message := <-game.Network.messages:
			if err := game.handleServerMessage(message); err != nil {
				return err
			}

		default:
			return nil
		}
	}
}

func (game *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{18, 16, 15, 255})

	if game.State == nil {
		game.drawLobby(screen)
		return
	}

	if len(game.State.Players) == 0 {
		return
	}

	player := game.State.Players[game.LocalPlayerIndex]

	renderX, renderY := playerRenderPosition(player, game.playerVisuals)

	cameraX, cameraY := game.revealCameraPosition(renderX, renderY)

	game.Camera.Follow(cameraX, cameraY)

	game.Viewport.Fill(color.Black)

	DrawWorld(game.Viewport, game.State.World, game.Camera, game.sprites)

	DrawBeams(game.Viewport, game.State, game.Camera)

	DrawSwitches(game.Viewport, game.State.World, game.Camera, game.sprites)
	DrawEmitters(game.Viewport, game.State.World, game.Camera, game.sprites)
	DrawMirrors(game.Viewport, game.State.World, game.Camera, game.sprites)
	DrawBatteries(game.Viewport, game.State.World, game.Camera, game.sprites)
	DrawKey(game.Viewport, game.State.World, game.Camera, game.sprites)

	DrawExit(game.Viewport, game.State.World, game.Camera, game.sprites)

	DrawPuzzleTarget(game.Viewport, game.State, player, game.Camera)

	DrawMarkers(game.Viewport, game.State, game.Camera, game.sprites)

	DrawPlayers(game.Viewport, game.State, game.Camera, game.sprites, game.playerVisuals)

	if game.LightingEnabled &&
		(game.State.Phase == gameplay.PhasePuzzle ||
			game.State.Phase == gameplay.PhaseKeyReveal) {

		game.Lighting.Draw(game.Viewport)
	}

	options := &ebiten.DrawImageOptions{}

	options.GeoM.Translate(
		float64(ViewportX),
		float64(ViewportY),
	)

	screen.DrawImage(game.Viewport, options)

	DrawHUD(screen, game.State, player.ID)

	if game.Network == nil &&
		game.State.Phase == gameplay.PhaseFinished {
		drawLabel(
			screen,
			"F5 - Generate new match",
			ViewportX+12,
			ViewportY+12,
		)
	}

	if game.Network != nil &&
		game.State.Phase == gameplay.PhaseFinished &&
		game.Lobby != nil {
		hint := "Waiting for host to return to lobby"

		if game.LocalPlayerID == game.Lobby.HostID {
			hint = "ENTER - Return to lobby"
		}

		drawLabel(
			screen,
			hint,
			ViewportX+12,
			ViewportY+12,
		)
	}

	drawOpticalControls(screen, game.State, player)

	if game.StatusError != "" {
		drawLabel(
			screen,
			game.StatusError,
			40,
			40,
		)
	}

	game.drawSnatchFeedback(screen)
	game.drawMatchToast(screen)
}

func (game *Game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (game *Game) applySnapshot(snapshot protocol.Snapshot) {
	if game.State == nil || snapshot.MatchID != game.matchID || snapshot.Tick < game.lastTick {
		return
	}

	game.lastTick = snapshot.Tick

	state := game.State

	beamsChanged := state.Phase != snapshot.Phase ||
		!slices.Equal(state.World.Emitters, snapshot.Emitters) ||
		!slices.Equal(state.World.Mirrors, snapshot.Mirrors) ||
		!slices.Equal(state.World.Batteries, snapshot.Batteries) ||
		!slices.Equal(state.World.Switches, snapshot.Switches) ||
		state.World.Exit.Position != snapshot.Exit.Position

	state.Phase = snapshot.Phase
	state.TimeRemaining = snapshot.TimeRemaining
	state.KeyRevealRemaining = snapshot.KeyRevealRemaining

	state.World.Switches = snapshot.Switches
	state.World.Emitters = snapshot.Emitters
	state.World.Mirrors = snapshot.Mirrors
	state.World.Batteries = snapshot.Batteries
	state.World.Exit = snapshot.Exit
	state.Markers = snapshot.Markers
	state.World.Key = snapshot.Key

	if state.Phase == gameplay.PhasePuzzle ||
		state.Phase == gameplay.PhaseKeyReveal {

		if beamsChanged {
			state.Beams = state.World.TraceActiveEmitters().Segments
		}
	} else {
		state.Beams = nil
	}

	state.WinnerSlot = snapshot.WinnerSlot
	state.SnatchCooldown = snapshot.SnatchCooldown
	state.SnatchSequence = snapshot.SnatchSequence
	state.LastSnatchFrom = snapshot.LastSnatchFrom
	state.LastSnatchTo = snapshot.LastSnatchTo

	if len(state.Players) != len(snapshot.Players) {
		state.Players = make([]*gameplay.Player, len(snapshot.Players))
	}

	for i, player := range snapshot.Players {
		existing := state.Players[i]

		if existing == nil || existing.ID != player.ID {
			existing = &gameplay.Player{}
			state.Players[i] = existing
		}

		*existing = gameplay.Player{
			ID:     player.ID,
			Slot:   player.Slot,
			X:      player.X,
			Y:      player.Y,
			Facing: player.Facing,
		}

		if player.ID == game.LocalPlayerID {
			game.LocalPlayerIndex = i
		}
	}
}

func (game *Game) updateSnatchFeedback(dt time.Duration) {
	if game.State == nil {
		return
	}

	game.snatchFeedbackTime = max(
		0,
		game.snatchFeedbackTime-dt,
	)

	state := game.State

	if state.SnatchSequence ==
		game.lastSnatchSequence {
		return
	}

	game.lastSnatchSequence = state.SnatchSequence

	if game.LocalPlayerIndex < 0 ||
		game.LocalPlayerIndex >= len(state.Players) {
		return
	}

	player := state.Players[game.LocalPlayerIndex]

	switch player.Slot {
	case state.LastSnatchTo:
		game.snatchFeedback = "KEY SNATCHED"

	case state.LastSnatchFrom:
		game.snatchFeedback = "KEY LOST"

	default:
		return
	}

	game.snatchFeedbackTime =
		900 * time.Millisecond
}

func (game *Game) resetSnatchFeedback() {
	game.lastSnatchSequence = 0
	game.snatchFeedback = ""
	game.snatchFeedbackTime = 0

	game.toastText = ""
	game.toastRemaining = 0
	game.lastActiveSwitches = 0
	game.lastBatteryReplacements = [generation.MaxPlayers]uint64{}

	game.lastToastPhase = gameplay.PhasePuzzle
	game.lastKeyCarrier = -1
	game.keyWasCarried = false
}

func (game *Game) drawSnatchFeedback(
	screen *ebiten.Image,
) {
	if game.snatchFeedbackTime <= 0 ||
		game.State.Phase != gameplay.PhaseKeyRace {
		return
	}

	clr := keyColor

	if game.snatchFeedback == "KEY LOST" {
		clr = color.RGBA{220, 90, 90, 255}
	}

	progress := float64(game.snatchFeedbackTime) /
		float64(900*time.Millisecond)

	clr.A = uint8(
		255 * max(0.0, min(1.0, progress)),
	)

	vector.StrokeRect(
		screen,
		float32(ViewportX),
		float32(ViewportY),
		float32(ViewportWidth),
		float32(ViewportHeight),
		4,
		clr,
		true,
	)

	const width = 180
	const height = 32

	x := ViewportX + (ViewportWidth-width)/2
	y := ViewportY + 16

	drawPanel(
		screen,
		float32(x),
		float32(y),
		width,
		height,
	)

	drawLabel(
		screen,
		game.snatchFeedback,
		x+12,
		y+10,
	)
}

func (game *Game) showMatchToast(message string) {
	game.toastText = message
	game.toastRemaining = ToastDuration
}

func (game *Game) playerNameForSlot(slot int) string {
	if game.State != nil && game.Lobby != nil {
		player := game.State.PlayerBySlot(slot)

		if player != nil {
			for _, member := range game.Lobby.Members {
				if member.ID == player.ID {
					return member.Username
				}
			}
		}
	}

	return fmt.Sprintf("Player %d", slot+1)
}

func (game *Game) detectSwitchActivations() []string {
	var active uint8
	var activated []string

	for _, receiver := range game.State.World.Switches {
		if !receiver.Active {
			continue
		}

		bit := uint8(1) << receiver.OwnerSlot

		active |= bit

		if game.lastActiveSwitches&bit == 0 {
			activated = append(activated, game.playerNameForSlot(receiver.OwnerSlot))
		}
	}

	game.lastActiveSwitches = active

	return activated
}

func (game *Game) detectBatteryReplacement() string {
	state := game.State

	if state == nil ||
		game.LocalPlayerIndex < 0 ||
		game.LocalPlayerIndex >= len(state.Players) {
		return ""
	}

	localSlot := state.Players[game.LocalPlayerIndex].Slot
	message := ""

	for _, battery := range state.World.Batteries {
		slot := battery.OwnerSlot

		if slot < 0 || slot >= len(game.lastBatteryReplacements) {
			continue
		}

		previous := game.lastBatteryReplacements[slot]
		game.lastBatteryReplacements[slot] = battery.ReplacementCount

		if slot == localSlot && battery.ReplacementCount > previous {
			message = fmt.Sprintf(
				"%s replaced your battery!",
				game.playerNameForSlot(battery.LastReplacedBySlot),
			)
		}
	}

	return message
}

func (game *Game) updateMatchToast(dt time.Duration) {
	game.toastRemaining = max(0, game.toastRemaining-dt)

	if game.State == nil {
		return
	}

	state := game.State
	replacement := game.detectBatteryReplacement()

	if state.Phase == gameplay.PhasePuzzle {
		activated := game.detectSwitchActivations()

		switch len(activated) {
		case 0:

		case 1:
			game.showMatchToast(
				fmt.Sprintf(
					"%s's switch activated! (%d/%d)",
					activated[0],
					state.World.ActiveSwitchCount(),
					len(state.World.Switches),
				),
			)

		default:
			game.showMatchToast(
				fmt.Sprintf(
					"%d switches activated! (%d/%d)",
					len(activated),
					state.World.ActiveSwitchCount(),
					len(state.World.Switches),
				),
			)
		}

		if replacement != "" {
			if len(activated) > 0 {
				replacement = fmt.Sprintf(
					"Battery replaced! (%d/%d switches)",
					state.World.ActiveSwitchCount(),
					len(state.World.Switches),
				)
			}

			game.showMatchToast(replacement)
		}

		game.lastToastPhase = state.Phase
		game.keyWasCarried = false

		return
	}

	if state.Phase == gameplay.PhaseKeyReveal {
		activated := game.detectSwitchActivations()

		if game.lastToastPhase != gameplay.PhaseKeyReveal {
			if len(activated) == 1 {
				game.showMatchToast(
					fmt.Sprintf(
						"%s's switch activated! Find the key.",
						activated[0],
					),
				)
			} else {
				game.showMatchToast(
					"All switches activated! Find the key and unlock the exit",
				)
			}
		}

		if replacement != "" {
			game.showMatchToast("Battery replaced! Find the key.")
		}

		game.lastToastPhase = state.Phase
		game.keyWasCarried = false

		return
	}

	if state.Phase != gameplay.PhaseKeyRace {
		game.lastToastPhase = state.Phase
		game.keyWasCarried = false
		game.toastRemaining = 0
		return
	}

	if game.lastToastPhase == gameplay.PhasePuzzle {
		game.showMatchToast("All switches activated! Find the key and unlock the exit")
	}

	game.lastToastPhase = state.Phase

	key := state.World.Key

	if key.Location != world.KeyCarried {
		game.keyWasCarried = false
		return
	}

	if !game.keyWasCarried || key.CarrierSlot != game.lastKeyCarrier {
		game.showMatchToast(fmt.Sprintf("%s has the key !", game.playerNameForSlot(key.CarrierSlot)))
	}

	game.lastKeyCarrier = key.CarrierSlot
	game.keyWasCarried = true
}

func (game *Game) drawMatchToast(screen *ebiten.Image) {
	if game.State == nil ||
		game.State.Phase == gameplay.PhaseFinished ||
		game.toastRemaining <= 0 {
		return
	}

	elapsed := ToastDuration - game.toastRemaining

	alpha := 1.0

	if elapsed < ToastFadeIn {
		alpha = float64(elapsed) / float64(ToastFadeIn)
	} else if game.toastRemaining < ToastFadeOut {
		alpha = float64(game.toastRemaining) / float64(ToastFadeOut)
	}

	const width = 440
	const height = 36

	if game.toastImage == nil {
		game.toastImage = ebiten.NewImage(width, height)
	}

	game.toastImage.Clear()

	drawPanel(
		game.toastImage,
		0, 0,
		width,
		height,
	)

	textWidth, textHeight := measureText(game.toastText, UILabelSize)

	textX := max(8, int((float64(width)-textWidth)/2))
	textY := int((float64(height) - textHeight) / 2)

	drawLabel(
		game.toastImage,
		game.toastText,
		textX,
		textY,
	)
	x := ViewportX + (ViewportWidth-width)/2

	y := ViewportY + ViewportHeight - height - 16

	options := &ebiten.DrawImageOptions{}

	options.GeoM.Translate(float64(x), float64(y))

	options.ColorScale.ScaleAlpha(float32(alpha))

	screen.DrawImage(game.toastImage, options)
}
