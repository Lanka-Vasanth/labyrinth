package client

import (
	"image/color"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	ScreenWidth  = 960
	ScreenHeight = 720
	CameraZoom   = 4.0
)

type Game struct {
	World           *world.World
	Config          generation.Config
	State           *gameplay.State
	Camera          *Camera
	Lighting        *Lighting
	LightingEnabled bool
}

func NewGame() (*Game, error) {
	cfg := generation.DefaultConfig()

	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	camera := NewCamera(
		ScreenWidth,
		ScreenHeight,
		CameraZoom,
	)

	return &Game{
		World:           world,
		Config:          cfg,
		State:           gameplay.NewState(world),
		Camera:          camera,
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

		game.World = world
		game.State = gameplay.NewState(world)
	}

	game.updatePlayer()

	return nil
}

func (g *Game) updatePlayer() {
	if len(g.State.Players) == 0 {
		return
	}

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

	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		g.LightingEnabled = !g.LightingEnabled
	}

	gameplay.MovePlayer(
		g.State.World,
		g.State.Players[0],
		input,
		1.0/60.0,
	)
}

func (game *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)

	if len(game.State.Players) == 0 {
		return
	}

	player := game.State.Players[0]

	game.Camera.Follow(player.X, player.Y)

	DrawWorld(screen, game.World, game.Camera)
	DrawPlayers(screen, game.State, game.Camera)

	if game.LightingEnabled {
		game.Lighting.Draw(screen)
	}
}

func (game *Game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
