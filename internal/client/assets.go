package client

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"github.com/Lanka-Vasanth/labyrinth/internal/world"
	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png
var spriteFiles embed.FS

type coloredSprite struct {
	neutral *ebiten.Image
	players [len(spawnColors)]*ebiten.Image
}

const (
	monkeyColumns = 4
	monkeyRows    = 5
)

type spriteSet struct {
	wall       *ebiten.Image
	floor      *ebiten.Image
	mirror     *ebiten.Image
	key        *ebiten.Image
	exitOpen   *ebiten.Image
	exitClosed *ebiten.Image

	laser     coloredSprite
	switchOn  coloredSprite
	switchOff coloredSprite
	marker    coloredSprite

	battery coloredSprite

	monkey [len(spawnColors)][monkeyRows][monkeyColumns]*ebiten.Image

	props map[world.PropKind]*ebiten.Image

	menuBackground *ebiten.Image
	menuLogo       *ebiten.Image
	menuSignature  *ebiten.Image
}

func decodeSprite(name string, width int, height int) (image.Image, error) {
	data, err := spriteFiles.ReadFile("assets/" + name)
	if err != nil {
		return nil, fmt.Errorf(
			"load sprite %s:%w",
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

	return img, nil
}

func loadSprite(name string, width int, height int) (*ebiten.Image, error) {
	img, err := decodeSprite(name, width, height)
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
}

func recolorSprite(src image.Image, replacement color.Color) *ebiten.Image {
	bounds := src.Bounds()
	dst := image.NewNRGBA(bounds)

	magenta := color.NRGBA{
		R: 255,
		G: 0,
		B: 255,
		A: 255,
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)

			if pixel == magenta {
				dst.Set(x, y, replacement)
			} else {
				dst.SetNRGBA(x, y, pixel)
			}
		}
	}

	return ebiten.NewImageFromImage(dst)
}

func loadColoredSprite(name string, width int, height int) (coloredSprite, error) {
	var sprite coloredSprite

	img, err := decodeSprite(name, width, height)
	if err != nil {
		return sprite, err
	}

	sprite.neutral = recolorSprite(
		img,
		color.RGBA{145, 150, 155, 255},
	)

	for slot, clr := range spawnColors {
		sprite.players[slot] = recolorSprite(img, clr)
	}

	return sprite, nil
}

func loadSprites() (*spriteSet, error) {
	sprites := &spriteSet{}

	for _, asset := range []struct {
		name string
		dst  **ebiten.Image
	}{
		{"wall.png", &sprites.wall},
		{"floor.png", &sprites.floor},
		{"mirror.png", &sprites.mirror},
		{"key.png", &sprites.key},
		{"exit_open.png", &sprites.exitOpen},
		{"exit_closed.png", &sprites.exitClosed},
	} {
		img, err := loadSprite(asset.name, TileSize, TileSize)
		if err != nil {
			return nil, err
		}

		*asset.dst = img
	}

	for _, asset := range []struct {
		name string
		dst  *coloredSprite
	}{
		{"laser.png", &sprites.laser},
		{"switch_on.png", &sprites.switchOn},
		{"switch_off.png", &sprites.switchOff},
		{"marker.png", &sprites.marker},
		{"battery.png", &sprites.battery},
	} {
		img, err := loadColoredSprite(asset.name, TileSize, TileSize)
		if err != nil {
			return nil, err
		}

		*asset.dst = img
	}

	monkey, err := loadColoredSprite("monkey.png", TileSize*monkeyColumns, TileSize*monkeyRows)
	if err != nil {
		return nil, err
	}

	for slot, sheet := range monkey.players {
		for row := 0; row < monkeyRows; row++ {
			for frame := 0; frame < monkeyColumns; frame++ {
				x := frame * TileSize
				y := row * TileSize

				sprites.monkey[slot][row][frame] = sheet.SubImage(image.Rect(
					x,
					y,
					x+TileSize,
					y+TileSize,
				)).(*ebiten.Image)
			}
		}
	}

	propFiles := map[world.PropKind]string{
		world.PropBarrel:    "barrel.png",
		world.PropCrate1:    "crates1x1.png",
		world.PropCrate2:    "crates2x1.png",
		world.PropBox1:      "box_1.png",
		world.PropComputer1: "computer1.png",
		world.PropCryonic:   "cryonic.png",
		world.PropShelf1:    "shelf_1.png",
		world.PropShelf2:    "shelf_2.png",
		world.PropLabcoat1:  "labcoat_1.png",
		world.PropLabcoat2:  "labcoat_2.png",
		world.PropFluid1:    "fluid_1.png",
		world.PropFluid2:    "fluid_2.png",
		world.PropPapers1:   "papers_1.png",
		world.PropPapers2:   "papers_2.png",
	}

	sprites.props = make(map[world.PropKind]*ebiten.Image)

	for kind, filename := range propFiles {
		def := kind.Definition()

		img, err := loadSprite(
			filename,
			def.Width*TileSize,
			def.Height*TileSize,
		)
		if err != nil {
			return nil, err
		}

		sprites.props[kind] = img
	}

	for _, asset := range []struct {
		name          string
		width, height int
		dst           **ebiten.Image
	}{
		{"menu_background.png", 640, 400, &sprites.menuBackground},
		{"logo_white_128.png", 32, 32, &sprites.menuLogo},
	} {
		img, err := loadSprite(
			asset.name,
			asset.width,
			asset.height,
		)
		if err != nil {
			return nil, err
		}

		*asset.dst = img
	}

	return sprites, nil
}
