package client

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	uiBackground = color.RGBA{25, 22, 20, 255}
	uiInset      = color.RGBA{17, 16, 15, 255}
	uiBorder     = color.RGBA{138, 125, 103, 255}
	uiMuted      = color.RGBA{75, 69, 58, 255}
	uiActive     = color.RGBA{158, 185, 128, 255}
	uiWarning    = color.RGBA{220, 105, 90, 255}
)

//go:embed assets/fonts/VCR_MONO.ttf
var uiFontData []byte

var uiFontSource *text.GoTextFaceSource

const UILabelSize = 12.0

var uiTextColor = color.RGBA{228, 229, 213, 255}

func loadUIFont() error {
	if uiFontSource != nil {
		return nil
	}

	source, err := text.NewGoTextFaceSource(bytes.NewReader(uiFontData))
	if err != nil {
		return fmt.Errorf("load UI Font: %w", err)
	}

	uiFontSource = source

	return nil
}

func drawText(
	screen *ebiten.Image,
	value string,
	x, y int,
	size float64,
	clr color.Color,
) {
	face := &text.GoTextFace{
		Source: uiFontSource,
		Size:   size,
	}

	options := &text.DrawOptions{}

	options.GeoM.Translate(float64(x), float64(y))
	options.ColorScale.ScaleWithColor(clr)
	options.LineSpacing = size * 1.25

	text.Draw(screen, value, face, options)
}

func drawPanel(screen *ebiten.Image, x float32, y float32, width float32, height float32) {
	vector.FillRect(
		screen,
		x,
		y,
		width,
		height,
		uiBackground,
		false,
	)

	drawBorder(screen, x, y, width, height)
}

func drawBorder(screen *ebiten.Image, x float32, y float32, width float32, height float32) {
	vector.StrokeRect(
		screen,
		x,
		y,
		width,
		height,
		1.5,
		uiBorder,
		false,
	)
}

func drawLabel(screen *ebiten.Image, value string, x int, y int) {
	drawText(
		screen,
		value,
		x, y,
		UILabelSize,
		uiTextColor,
	)
}

func drawSeparator(screen *ebiten.Image, x float32, y float32, width float32) {
	vector.StrokeLine(
		screen,
		x,
		y,
		x+width,
		y,
		1,
		uiMuted,
		false,
	)
}

func measureText(
	value string,
	size float64,
) (float64, float64) {
	face := &text.GoTextFace{
		Source: uiFontSource,
		Size:   size,
	}

	return text.Measure(
		value,
		face,
		size*1.25,
	)
}
