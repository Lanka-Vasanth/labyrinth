package client

import (
	"fmt"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Game struct {
	World  *world.World
	Config generation.Config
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
	}

	return nil
}

func (game *Game) Draw(screen *ebiten.Image) {
	DrawWorld(screen, game.World)

	ebitenutil.DebugPrint(
		screen,
		fmt.Sprintf("Seed: %d | R: Regenerate", game.Config.Seed),
	)
}

func (game *Game) Layout(_, _ int) (int, int) {
	return game.World.Width * TileSize,
		game.World.Height * TileSize
}
