package gfx

import "image/color"

type BiomeID string

const (
	BiomeMeadow  BiomeID = "meadow"
	BiomeDungeon BiomeID = "dungeon"
	BiomeSky     BiomeID = "sky"
	BiomeMagma   BiomeID = "magma"
)

// BiomePalette defines the cohesive indie pixel-art color ramp for a world theme.
type BiomePalette struct {
	SkyTop       color.RGBA
	SkyBottom    color.RGBA
	FarHill      color.RGBA
	MidHill      color.RGBA
	Accent       color.RGBA
	GroundTop    color.RGBA
	GroundTopHi  color.RGBA
	GroundBody   color.RGBA
	GroundShade  color.RGBA
	BrickBase    color.RGBA
	BrickLight   color.RGBA
	BrickDark    color.RGBA
	PlatformTop  color.RGBA
	PlatformBody color.RGBA
}

var Palettes = map[BiomeID]BiomePalette{
	BiomeMeadow: {
		SkyTop:       color.RGBA{R: 62, G: 132, B: 236, A: 255},
		SkyBottom:    color.RGBA{R: 158, G: 218, B: 255, A: 255},
		FarHill:      color.RGBA{R: 96, G: 162, B: 210, A: 255},
		MidHill:      color.RGBA{R: 66, G: 156, B: 112, A: 255},
		Accent:       color.RGBA{R: 255, G: 244, B: 186, A: 255},
		GroundTop:    color.RGBA{R: 62, G: 186, B: 78, A: 255},
		GroundTopHi:  color.RGBA{R: 124, G: 226, B: 116, A: 255},
		GroundBody:   color.RGBA{R: 146, G: 94, B: 56, A: 255},
		GroundShade:  color.RGBA{R: 102, G: 62, B: 38, A: 255},
		BrickBase:    color.RGBA{R: 182, G: 94, B: 56, A: 255},
		BrickLight:   color.RGBA{R: 216, G: 132, B: 88, A: 255},
		BrickDark:    color.RGBA{R: 116, G: 54, B: 32, A: 255},
		PlatformTop:  color.RGBA{R: 212, G: 154, B: 88, A: 255},
		PlatformBody: color.RGBA{R: 148, G: 96, B: 52, A: 255},
	},
	BiomeDungeon: {
		SkyTop:       color.RGBA{R: 18, G: 20, B: 38, A: 255},
		SkyBottom:    color.RGBA{R: 38, G: 42, B: 72, A: 255},
		FarHill:      color.RGBA{R: 28, G: 32, B: 58, A: 255},
		MidHill:      color.RGBA{R: 46, G: 52, B: 84, A: 255},
		Accent:       color.RGBA{R: 255, G: 176, B: 74, A: 255},
		GroundTop:    color.RGBA{R: 102, G: 118, B: 154, A: 255},
		GroundTopHi:  color.RGBA{R: 146, G: 164, B: 204, A: 255},
		GroundBody:   color.RGBA{R: 58, G: 66, B: 96, A: 255},
		GroundShade:  color.RGBA{R: 36, G: 40, B: 64, A: 255},
		BrickBase:    color.RGBA{R: 78, G: 88, B: 122, A: 255},
		BrickLight:   color.RGBA{R: 114, G: 126, B: 164, A: 255},
		BrickDark:    color.RGBA{R: 42, G: 48, B: 72, A: 255},
		PlatformTop:  color.RGBA{R: 138, G: 148, B: 182, A: 255},
		PlatformBody: color.RGBA{R: 84, G: 92, B: 124, A: 255},
	},
	BiomeSky: {
		SkyTop:       color.RGBA{R: 54, G: 118, B: 212, A: 255},
		SkyBottom:    color.RGBA{R: 248, G: 204, B: 164, A: 255},
		FarHill:      color.RGBA{R: 214, G: 228, B: 248, A: 255},
		MidHill:      color.RGBA{R: 178, G: 210, B: 240, A: 255},
		Accent:       color.RGBA{R: 255, G: 246, B: 214, A: 255},
		GroundTop:    color.RGBA{R: 238, G: 242, B: 248, A: 255},
		GroundTopHi:  color.RGBA{R: 255, G: 255, B: 255, A: 255},
		GroundBody:   color.RGBA{R: 168, G: 186, B: 214, A: 255},
		GroundShade:  color.RGBA{R: 118, G: 138, B: 174, A: 255},
		BrickBase:    color.RGBA{R: 198, G: 178, B: 142, A: 255},
		BrickLight:   color.RGBA{R: 236, G: 220, B: 186, A: 255},
		BrickDark:    color.RGBA{R: 138, G: 118, B: 88, A: 255},
		PlatformTop:  color.RGBA{R: 252, G: 232, B: 172, A: 255},
		PlatformBody: color.RGBA{R: 196, G: 158, B: 92, A: 255},
	},
	BiomeMagma: {
		SkyTop:       color.RGBA{R: 26, G: 10, B: 22, A: 255},
		SkyBottom:    color.RGBA{R: 112, G: 28, B: 26, A: 255},
		FarHill:      color.RGBA{R: 54, G: 18, B: 28, A: 255},
		MidHill:      color.RGBA{R: 78, G: 26, B: 30, A: 255},
		Accent:       color.RGBA{R: 255, G: 134, B: 42, A: 255},
		GroundTop:    color.RGBA{R: 98, G: 76, B: 84, A: 255},
		GroundTopHi:  color.RGBA{R: 146, G: 106, B: 108, A: 255},
		GroundBody:   color.RGBA{R: 54, G: 42, B: 50, A: 255},
		GroundShade:  color.RGBA{R: 32, G: 24, B: 30, A: 255},
		BrickBase:    color.RGBA{R: 88, G: 48, B: 56, A: 255},
		BrickLight:   color.RGBA{R: 134, G: 74, B: 76, A: 255},
		BrickDark:    color.RGBA{R: 48, G: 24, B: 30, A: 255},
		PlatformTop:  color.RGBA{R: 214, G: 102, B: 46, A: 255},
		PlatformBody: color.RGBA{R: 112, G: 52, B: 42, A: 255},
	},
}
