package client

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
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

func drawLabel(screen *ebiten.Image, text string, x int, y int) {
	ebitenutil.DebugPrintAt(screen, text, x, y)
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
