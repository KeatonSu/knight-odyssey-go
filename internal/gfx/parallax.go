package gfx

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DrawParallax renders a rich multi-layer scrolling backdrop tailored to each biome.
func DrawParallax(screen *ebiten.Image, biome BiomeID, camX float64, w, h, tick int) {
	pal := Palettes[biome]

	// 1. Vertical sky gradient (banded for authentic retro pixel feel).
	const bands = 18
	bandH := float32(h) / float32(bands)
	for i := 0; i < bands; i++ {
		t := float64(i) / float64(bands-1)
		c := lerpColor(pal.SkyTop, pal.SkyBottom, t)
		vector.FillRect(screen, 0, float32(i)*bandH, float32(w), bandH+1, c, false)
	}

	// 2. Biome celestial / ambient accents.
	switch biome {
	case BiomeMeadow:
		// Warm sun & drifting clouds.
		vector.FillCircle(screen, float32(w)-66, 44, 18, color.RGBA{R: 255, G: 244, B: 180, A: 220}, false)
		vector.FillCircle(screen, float32(w)-66, 44, 24, color.RGBA{R: 255, G: 244, B: 180, A: 55}, false)
		drawClouds(screen, camX*0.12+float64(tick)*0.12, w, 34, color.RGBA{R: 255, G: 255, B: 255, A: 215})
	case BiomeSky:
		vector.FillCircle(screen, float32(w)-90, 56, 22, color.RGBA{R: 255, G: 234, B: 170, A: 210}, false)
		drawClouds(screen, camX*0.15+float64(tick)*0.18, w, 46, color.RGBA{R: 255, G: 250, B: 240, A: 225})
		drawClouds(screen, camX*0.26+float64(tick)*0.10, w, 172, color.RGBA{R: 240, G: 228, B: 224, A: 145})
	case BiomeDungeon:
		// Glowing distant dungeon torches & pillars.
		offset := math.Mod(camX*0.20, 120)
		for x := -offset; x < float64(w)+120; x += 120 {
			vector.FillRect(screen, float32(x+44), 30, 16, float32(h), pal.FarHill, false)
			flicker := float32(6 + (tick/5)%3)
			vector.FillCircle(screen, float32(x+52), 86, flicker+5, color.RGBA{R: 255, G: 146, B: 46, A: 52}, false)
			vector.FillCircle(screen, float32(x+52), 86, 3.5, pal.Accent, false)
		}
	case BiomeMagma:
		// Rising glowing embers.
		for i := 0; i < 18; i++ {
			ex := math.Mod(float64(i*73)-camX*0.25+math.Sin(float64(tick+i*17)*0.04)*8, float64(w))
			if ex < 0 {
				ex += float64(w)
			}
			ey := math.Mod(float64(h)-math.Mod(float64(tick)*(0.45+float64(i%3)*0.2)+float64(i*29), float64(h)), float64(h))
			vector.FillRect(screen, float32(ex), float32(ey), 2, 2, pal.Accent, false)
		}
	}

	// 3. Far mountain / silhouette ridge (0.16x scroll).
	farOff := math.Mod(camX*0.16, 160)
	for x := -farOff - 160; x < float64(w)+160; x += 160 {
		drawHill(screen, float32(x), float32(h-40), 160, 74, pal.FarHill)
	}

	// 4. Midground rolling hills / spires (0.32x scroll).
	midOff := math.Mod(camX*0.32, 120)
	for x := -midOff - 120; x < float64(w)+120; x += 120 {
		drawHill(screen, float32(x), float32(h-18), 120, 46, pal.MidHill)
	}
}

func drawHill(screen *ebiten.Image, x, baseY, width, height float32, c color.RGBA) {
	steps := 8
	sliceW := width / float32(steps)
	for i := 0; i < steps; i++ {
		t := (float64(i) + 0.5) / float64(steps)
		arch := float32(math.Sin(t * math.Pi))
		hh := height * arch
		vector.FillRect(screen, x+float32(i)*sliceW, baseY-hh, sliceW+1, hh+50, c, false)
	}
}

func drawClouds(screen *ebiten.Image, scroll float64, w int, baseY float32, c color.RGBA) {
	off := math.Mod(scroll, 180)
	for x := -off - 180; x < float64(w)+180; x += 180 {
		cx := float32(x)
		cy := baseY + float32(int(x/180)%2)*14
		vector.FillRect(screen, cx+6, cy+6, 44, 10, c, false)
		vector.FillRect(screen, cx+14, cy, 24, 12, c, false)
		vector.FillRect(screen, cx+28, cy+3, 18, 10, c, false)
	}
}

func lerpColor(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}
