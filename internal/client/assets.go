package client

import (
	"bytes"
	"embed"
	"fmt"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png
var spriteFiles embed.FS

type spriteSet struct {
	wall  *ebiten.Image
	floor *ebiten.Image
}

func loadSprite(name string, width int, height int) (*ebiten.Image, error) {
	data, err := spriteFiles.ReadFile("assets/" + name)
	if err != nil {
		return nil, fmt.Errorf(
			"load sprite %s: %w",
			name,
			err,
		)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf(
			"decode sprite %s:%w",
			name,
			err,
		)
	}

	bounds := img.Bounds()

	if bounds.Dx() != width || bounds.Dy() != height {
		return nil, fmt.Errorf(
			"invalid sprite size for %s: got %dx%d, expected %dx%d",
			name,
			bounds.Dx(),
			bounds.Dy(),
			width,
			height,
		)
	}

	return ebiten.NewImageFromImage(img), nil
}

func loadSprites() (*spriteSet, error) {
	wall, err := loadSprite("wall.png", TileSize, TileSize)
	if err != nil {
		return nil, err
	}

	floor, err := loadSprite("floor.png", TileSize, TileSize)
	if err != nil {
		return nil, err
	}

	return &spriteSet{
		wall:  wall,
		floor: floor,
	}, nil
}
