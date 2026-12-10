package client

import (
	"image/color"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	CameraZoom = 4.0
)

const TickDuration = time.Second / 60

type Game struct {
	Config           generation.Config
	State            *gameplay.State
	Camera           *Camera
	Lighting         *Lighting
	LightingEnabled  bool
	LocalPlayerIndex int // REMOVE AFTER DONE
	Viewport         *ebiten.Image
}

func NewGame() (*Game, error) {
	cfg := generation.DefaultConfig()

	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	camera := NewCamera(
		ViewportWidth,
		ViewportHeight,
		CameraZoom,
	)

	return &Game{
		Config: cfg,
		State:  gameplay.NewState(world),

		Camera: camera,

		Viewport: ebiten.NewImage(
			ViewportWidth,
			ViewportHeight,
		),

		Lighting:        NewLighting(camera),
		LightingEnabled: true,
	}, nil
}

func (game *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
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

	game.State.Update(TickDuration)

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

	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		game.State.PlaceMarker(player.ID)
	}

	return nil
}

func (game *Game) updatePlayer() {
	input := gameplay.MoveInput{
		Up: ebiten.IsKeyPressed(ebiten.KeyW) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowUp),

		Down: ebiten.IsKeyPressed(ebiten.KeyS) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowDown),

		Left: ebiten.IsKeyPressed(ebiten.KeyA) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowLeft),

		Right: ebiten.IsKeyPressed(ebiten.KeyD) ||
			ebiten.IsKeyPressed(ebiten.KeyArrowRight),
	}

	gameplay.MovePlayer(
		game.State.World,
		game.State.Players[game.LocalPlayerIndex],
		input,
		TickDuration.Seconds(),
	)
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
}

func (game *Game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
