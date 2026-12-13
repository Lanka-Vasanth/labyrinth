package client

import (
	"fmt"
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/protocol"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	CameraZoom = 4.0
)

type Game struct {
	Config           generation.Config
	State            *gameplay.State
	Camera           *Camera
	Lighting         *Lighting
	LightingEnabled  bool
	LocalPlayerIndex int // REMOVE AFTER DONE
	Viewport         *ebiten.Image

	Network       *Network
	LocalPlayerID int

	lastInput gameplay.MoveInput
	lastTick  uint64
}

func NewOnlineGame(url string) (*Game, error) {
	network, welcome, err := Connect(url)
	if err != nil {
		return nil, err
	}

	w, err := welcome.World.BuildWorld()
	if err != nil {
		network.Close()
		return nil, err
	}

	state := gameplay.NewState(w)
	state.Config = welcome.World.Config

	game := newGame(state)

	game.Network = network
	game.LocalPlayerID = *welcome.PlayerID

	game.applySnapshot(*welcome.Snapshot)

	if game.State.PlayerByID(game.LocalPlayerID) == nil {
		network.Close()
		return nil, fmt.Errorf("LOCAL PLAYER NOT FOUND")
	}

	return game, nil
}

func NewGame() (*Game, error) {
	cfg := generation.DefaultConfig()

	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	game := newGame(gameplay.NewState(world))
	game.Config = cfg

	return game, nil
}

func newGame(state *gameplay.State) *Game {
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

		Lighting:        NewLighting(camera),
		LightingEnabled: true,
	}
}

func (game *Game) Update() error {
	if game.Network != nil {
		return game.updateOnline()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		game.Config.Seed++

		world, err := generation.Generate(game.Config)
		if err != nil {
			return err
		}

		game.State = gameplay.NewState(world)
		game.LocalPlayerIndex = 0
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		game.LightingEnabled = !game.LightingEnabled
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		count := len(game.State.Players)

		if count > 0 {
			game.LocalPlayerIndex =
				(game.LocalPlayerIndex + 1) % count
		}
	}

	game.State.Update(gameplay.TickDuration)

	if game.State.Phase == gameplay.PhaseFinished {
		return nil
	}

	if len(game.State.Players) == 0 {
		return nil
	}

	game.updatePlayer()

	player := game.State.Players[game.LocalPlayerIndex]

	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		game.State.Interact(player.ID)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		game.State.Rotate(player.ID)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		game.State.PlaceMarker(player.ID)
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
	player := game.State.Players[game.LocalPlayerIndex]

	game.State.MovePlayer(player.ID, readMoveInput(), gameplay.TickDuration.Seconds())
}

func (game *Game) updateOnline() error {
	select {
	case <-game.Network.Done():
		return fmt.Errorf("disconnected from server")

	default:
	}

	select {
	case snapshot := <-game.Network.incoming:
		game.applySnapshot(snapshot)

	default:
	}

	if game.State.Phase == gameplay.PhaseFinished {
		return nil
	}

	player := game.State.PlayerByID(game.LocalPlayerID)

	if player == nil {
		return fmt.Errorf("local player not found")
	}

	if player.Escaped {
		return nil
	}

	input := readMoveInput()

	if !ebiten.IsFocused() {
		input = gameplay.MoveInput{}
	}

	if input != game.lastInput {
		if !game.Network.Send(protocol.ClientMessage{
			Type:  protocol.TypeInput,
			Input: input,
		}) {
			return fmt.Errorf("could not send movement input")
		}

		game.lastInput = input
	}

	if !ebiten.IsFocused() {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		if !game.Network.Send(protocol.ClientMessage{
			Type: protocol.TypeInteract,
		}) {
			return fmt.Errorf("could not send interaction")
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if !game.Network.Send(protocol.ClientMessage{
			Type: protocol.TypePlaceMarker,
		}) {
			return fmt.Errorf("could not send marker command")
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		if !game.Network.Send(protocol.ClientMessage{
			Type: protocol.TypeRotate,
		}) {
			return fmt.Errorf("could not send rotation command")
		}
	}

	return nil
}

func (game *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{18, 16, 15, 255})

	if len(game.State.Players) == 0 {
		return
	}

	player := game.State.Players[game.LocalPlayerIndex]

	game.Camera.Follow(player.X, player.Y)

	game.Viewport.Fill(color.Black)

	DrawWorld(game.Viewport, game.State.World, game.Camera)

	DrawBeams(game.Viewport, game.State, game.Camera)

	DrawEmitters(game.Viewport, game.State.World, game.Camera)
	DrawMirrors(game.Viewport, game.State.World, game.Camera)
	DrawExit(game.Viewport, game.State.World, game.Camera)

	DrawPuzzleTarget(game.Viewport, game.State, player, game.Camera)

	DrawMarkers(game.Viewport, game.State, game.Camera)

	DrawPlayers(game.Viewport, game.State, game.Camera)

	if game.LightingEnabled {
		game.Lighting.Draw(game.Viewport)
	}

	options := &ebiten.DrawImageOptions{}

	options.GeoM.Translate(
		float64(ViewportX),
		float64(ViewportY),
	)

	screen.DrawImage(game.Viewport, options)

	DrawHUD(screen, game.State, player.ID)
	drawOpticalControls(screen, game.State, player)
}

func (game *Game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (game *Game) applySnapshot(snapshot protocol.Snapshot) {
	if snapshot.Tick < game.lastTick {
		return
	}

	game.lastTick = snapshot.Tick

	state := game.State

	state.Phase = snapshot.Phase
	state.TimeRemaining = snapshot.TimeRemaining

	state.World.Emitters = snapshot.Emitters
	state.World.Mirrors = snapshot.Mirrors
	state.World.Exit = snapshot.Exit
	state.Markers = snapshot.Markers
	state.Beams = state.World.TraceActiveEmitters().Segments

	players := make([]*gameplay.Player, 0, len(snapshot.Players))

	for i, player := range snapshot.Players {
		players = append(
			players,
			&gameplay.Player{
				ID:      player.ID,
				X:       player.X,
				Y:       player.Y,
				Facing:  player.Facing,
				Escaped: player.Escaped,
			},
		)

		if player.ID == game.LocalPlayerID {
			game.LocalPlayerIndex = i
		}
	}

	state.Players = players
}
