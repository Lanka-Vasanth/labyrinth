package client

import (
	"fmt"

	"github.com/Lanka-Vasanth/labyrinth/internal/gameplay"
	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Game struct {
	World  *world.World
	Config generation.Config

	State *gameplay.State
}

func NewGame() (*Game, error) {
	cfg := generation.DefaultConfig()

	world, err := generation.Generate(cfg)
	if err != nil {
		return nil, err
	}

	return &Game{
		World:  world,
		Config: cfg,
		State:  gameplay.NewState(world),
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

	gameplay.MovePlayer(
		g.State.World,
		g.State.Players[0],
		input,
		1.0/60.0,
	)
}

func (game *Game) Draw(screen *ebiten.Image) {
	DrawWorld(screen, game.World)
	DrawPlayers(screen, game.State)

	ebitenutil.DebugPrint(
		screen,
		fmt.Sprintf("Seed: %d | R: Regenerate", game.Config.Seed),
	)
}

func (game *Game) Layout(_, _ int) (int, int) {
	return game.World.Width * TileSize,
		game.World.Height * TileSize
}
