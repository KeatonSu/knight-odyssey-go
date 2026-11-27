package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	ColWhite  = color.RGBA{R: 245, G: 248, B: 255, A: 255}
	ColMuted  = color.RGBA{R: 155, G: 168, B: 196, A: 255}
	ColGold   = color.RGBA{R: 252, G: 204, B: 68, A: 255}
	ColCyan   = color.RGBA{R: 102, G: 222, B: 248, A: 255}
	ColGreen  = color.RGBA{R: 98, G: 230, B: 138, A: 255}
	ColRed    = color.RGBA{R: 246, G: 96, B: 104, A: 255}
	ColPanel  = color.RGBA{R: 18, G: 22, B: 38, A: 232}
	ColBorder = color.RGBA{R: 88, G: 106, B: 148, A: 255}
)

// DrawPanel renders a polished beveled dark panel with inner highlight.
func DrawPanel(screen *ebiten.Image, x, y, w, h float32) {
	vector.FillRect(screen, x+2, y+2, w, h, color.RGBA{R: 0, G: 0, B: 0, A: 110}, false)
	vector.FillRect(screen, x, y, w, h, ColPanel, false)
	vector.StrokeRect(screen, x, y, w, h, 1.5, ColBorder, false)
	vector.FillRect(screen, x+2, y+1.5, w-4, 1, color.RGBA{R: 160, G: 184, B: 230, A: 90}, false)
}

// DrawHighlightBar renders a glowing selection pill behind the active menu option.
func DrawHighlightBar(screen *ebiten.Image, x, y, w, h float32) {
	vector.FillRect(screen, x, y, w, h, color.RGBA{R: 54, G: 74, B: 128, A: 215}, false)
	vector.FillRect(screen, x, y, 3, h, ColGold, false)
	vector.StrokeRect(screen, x, y, w, h, 1, color.RGBA{R: 252, G: 204, B: 68, A: 180}, false)
}

// DrawSlider renders a tactile percentage slider bar (0..100) for Settings.
func DrawSlider(screen *ebiten.Image, x, y, w, h float32, pct int, focused bool) {
	vector.FillRect(screen, x, y, w, h, color.RGBA{R: 32, G: 38, B: 62, A: 255}, false)
	fillW := w * float32(pct) / 100.0
	barCol := ColCyan
	if focused {
		barCol = ColGold
	}
	vector.FillRect(screen, x+1, y+1, fillW-2, h-2, barCol, false)
	vector.StrokeRect(screen, x, y, w, h, 1, ColBorder, false)
	DrawText(screen, fmt.Sprintf("%3d%%", pct), float64(x+w+6), float64(y), 1, barCol)
}

// DrawToggle renders a crisp ON/OFF pill indicator.
func DrawToggle(screen *ebiten.Image, x, y float32, on, focused bool) {
	label := "OFF"
	col := ColMuted
	bg := color.RGBA{R: 42, G: 46, B: 66, A: 255}
	if on {
		label = "ON"
		col = ColGreen
		bg = color.RGBA{R: 26, G: 78, B: 54, A: 255}
	}
	vector.FillRect(screen, x, y-1, 34, 11, bg, false)
	border := ColBorder
	if focused {
		border = ColGold
	}
	vector.StrokeRect(screen, x, y-1, 34, 11, 1, border, false)
	DrawTextCentered(screen, label, float64(x+17), float64(y+1), 1, col)
}

// Toast displays animated top-center status notifications.
type Toast struct {
	Msg   string
	Timer int
	Max   int
}

func (t *Toast) Show(msg string, ticks int) {
	t.Msg = msg
	t.Timer = ticks
	t.Max = ticks
}

func (t *Toast) Update() {
	if t.Timer > 0 {
		t.Timer--
	}
}

func (t *Toast) Draw(screen *ebiten.Image, screenW float32) {
	if t.Timer <= 0 || t.Msg == "" {
		return
	}
	slide := float32(0)
	if t.Timer > t.Max-10 {
		slide = float32(t.Timer-(t.Max-10)) * 2.2
	} else if t.Timer < 12 {
		slide = float32(12-t.Timer) * 2.2
	}
	tw := float32(MeasureText(t.Msg, 1)) + 20
	x := (screenW - tw) * 0.5
	y := 8 - slide
	DrawPanel(screen, x, y, tw, 17)
	DrawTextCentered(screen, t.Msg, float64(screenW*0.5), float64(y+5), 1, ColGold)
}
