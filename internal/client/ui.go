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
	uiBackground = color.RGBA{12, 20, 16, 255}
	uiInset      = color.RGBA{10, 16, 12, 255}
	uiBorder     = color.RGBA{66, 92, 68, 255}
	uiMuted      = color.RGBA{97, 124, 101, 255}
	uiActive     = color.RGBA{193, 219, 170, 255}
	uiWarning    = color.RGBA{216, 132, 114, 255}
)

//go:embed assets/fonts/VCR_MONO.ttf
var uiFontData []byte

//go:embed assets/fonts/amsterdam.ttf
var signatureFontData []byte

var (
	uiFontSource        *text.GoTextFaceSource
	signatureFontSource *text.GoTextFaceSource
)

const UILabelSize = 12.0

var uiTextColor = color.RGBA{193, 219, 170, 255}

func fillPanel(screen *ebiten.Image, x, y, width, height float32) {
	vector.FillRect(
		screen,
		x, y,
		width, height,
		uiBackground,
		false,
	)
}

func loadUIFont() error {
	if uiFontSource != nil {
		return nil
	}

	source, err := text.NewGoTextFaceSource(bytes.NewReader(uiFontData))
	if err != nil {
		return fmt.Errorf("load UI Font: %w", err)
	}

	uiFontSource = source

	signatureSource, err := text.NewGoTextFaceSource(
		bytes.NewReader(signatureFontData),
	)
	if err != nil {
		return err
	}

	signatureFontSource = signatureSource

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

func drawPanel(screen *ebiten.Image, x, y, width, height float32) {
	fillPanel(screen, x, y, width, height)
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

func drawUISprite(
	screen *ebiten.Image,
	sprite *ebiten.Image,
	x, y, width, height float32,
) {
	if sprite == nil {
		return
	}

	bounds := sprite.Bounds()

	options := &ebiten.DrawImageOptions{}

	options.GeoM.Scale(
		float64(width)/float64(bounds.Dx()),
		float64(height)/float64(bounds.Dy()),
	)

	options.GeoM.Translate(float64(x), float64(y))

	options.Filter = ebiten.FilterNearest

	screen.DrawImage(sprite, options)
}

func drawSignature(
	screen *ebiten.Image,
	value string,
	x, y, size float64,
	clr color.Color,
) {
	face := &text.GoTextFace{
		Source: signatureFontSource,
		Size:   size,
	}

	options := &text.DrawOptions{}
	options.GeoM.Translate(x, y)
	options.ColorScale.ScaleWithColor(clr)

	text.Draw(screen, value, face, options)
}
