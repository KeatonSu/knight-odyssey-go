package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Transition provides silky eased fade + horizontal shutter transitions between scenes.
type Transition struct {
	active    bool
	progress  float64 // 0 -> 1 (close), 1 -> 2 (open)
	speed     float64
	swapped   bool
	onMid     func()
}

// Start launches a smooth transition that invokes onMidpoint when the screen is fully veiled.
func (t *Transition) Start(durationTicks int, onMidpoint func()) {
	if durationTicks < 8 {
		durationTicks = 8
	}
	t.active = true
	t.progress = 0
	t.speed = 2.0 / float64(durationTicks)
	t.swapped = false
	t.onMid = onMidpoint
}

func (t *Transition) Active() bool {
	return t.active
}

func (t *Transition) Update() {
	if !t.active {
		return
	}
	t.progress += t.speed
	if !t.swapped && t.progress >= 1.0 {
		t.swapped = true
		if t.onMid != nil {
			t.onMid()
		}
	}
	if t.progress >= 2.0 {
		t.active = false
		t.progress = 0
		t.onMid = nil
	}
}

func easeInOutCubic(x float64) float64 {
	if x < 0.5 {
		return 4 * x * x * x
	}
	return 1 - math.Pow(-2*x+2, 3)/2
}

// Draw renders a silky two-curtain shutter + alpha fade overlay.
func (t *Transition) Draw(screen *ebiten.Image, w, h float32) {
	if !t.active {
		return
	}
	var k float64
	if t.progress <= 1.0 {
		k = easeInOutCubic(t.progress)
	} else {
		k = 1.0 - easeInOutCubic(t.progress-1.0)
	}

	alpha := uint8(math.Min(255, k*245))
	veil := color.RGBA{R: 10, G: 12, B: 22, A: alpha}
	vector.FillRect(screen, 0, 0, w, h, veil, false)

	// Top & bottom cinema shutter bars with gold trim line for tactile polish.
	barH := float32(k) * (h * 0.52)
	solid := color.RGBA{R: 12, G: 14, B: 24, A: 255}
	trim := color.RGBA{R: 245, G: 196, B: 74, A: uint8(k * 200)}
	vector.FillRect(screen, 0, 0, w, barH, solid, false)
	vector.FillRect(screen, 0, h-barH, w, barH, solid, false)
	if barH > 2 && barH < h*0.50 {
		vector.FillRect(screen, 0, barH-1.5, w, 1.5, trim, false)
		vector.FillRect(screen, 0, h-barH, w, 1.5, trim, false)
	}
}
