package gfx

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Atlas holds all 100% original handcrafted pixel-art GPU sprites built once at startup.
type Atlas struct {
	KnightIdle  *ebiten.Image
	KnightRun   [4]*ebiten.Image
	KnightJump  *ebiten.Image
	KnightFall  *ebiten.Image
	KnightDash  *ebiten.Image
	KnightSlide *ebiten.Image

	Slime       [2]*ebiten.Image
	Beetle      [2]*ebiten.Image
	BeetleShell *ebiten.Image
	Bat         [2]*ebiten.Image
	Boss        [2]*ebiten.Image

	Coin       [2]*ebiten.Image
	Star       *ebiten.Image
	StarEmpty  *ebiten.Image
	HeartFull  *ebiten.Image
	HeartEmpty *ebiten.Image
	FlameRelic *ebiten.Image
	SpringIdle *ebiten.Image
	SpringPop  *ebiten.Image
	Spike      *ebiten.Image
	CheckOff   *ebiten.Image
	CheckOn    *ebiten.Image
	RelicBlock *ebiten.Image
	UsedBlock  *ebiten.Image
	Portal     [2]*ebiten.Image

	Tiles map[BiomeID]BiomeTiles
}

// BiomeTiles contains biome-colored terrain tiles including 45-degree slopes.
type BiomeTiles struct {
	GroundTop   *ebiten.Image
	GroundFill  *ebiten.Image
	Brick       *ebiten.Image
	SlopeRight  *ebiten.Image // '/' rises from left to right
	SlopeLeft   *ebiten.Image // '\' falls from left to right
	OneWay      *ebiten.Image
	MovingPlat  *ebiten.Image
}

// renderPattern turns an ASCII pixel-art matrix + color legend into a crisp GPU *ebiten.Image.
func renderPattern(rows []string, legend map[byte]color.RGBA) *ebiten.Image {
	h := len(rows)
	w := len(rows[0])
	img := ebiten.NewImage(w, h)
	pix := make([]byte, w*h*4)
	for y, row := range rows {
		for x := 0; x < w && x < len(row); x++ {
			ch := row[x]
			if col, ok := legend[ch]; ok && col.A > 0 {
				idx := (y*w + x) * 4
				pix[idx] = col.R
				pix[idx+1] = col.G
				pix[idx+2] = col.B
				pix[idx+3] = col.A
			}
		}
	}
	img.WritePixels(pix)
	return img
}

func NewAtlas() *Atlas {
	a := &Atlas{
		Tiles: make(map[BiomeID]BiomeTiles, 4),
	}

	knightLegend := map[byte]color.RGBA{
		'O': {R: 22, G: 24, B: 36, A: 255},    // outline
		'G': {R: 252, G: 204, B: 64, A: 255},  // gold plume / trim
		'g': {R: 206, G: 146, B: 38, A: 255},  // gold shade
		'S': {R: 228, G: 236, B: 248, A: 255}, // bright steel
		's': {R: 158, G: 174, B: 202, A: 255}, // steel mid
		'd': {R: 96, G: 112, B: 144, A: 255},  // steel shadow
		'C': {R: 54, G: 132, B: 236, A: 255},  // sapphire cape/tunic
		'c': {R: 32, G: 84, B: 176, A: 255},   // cape shadow
		'E': {R: 102, G: 240, B: 255, A: 255}, // visor eye glow
		'B': {R: 120, G: 76, B: 46, A: 255},   // leather boots
	}

	a.KnightIdle = renderPattern([]string{
		".....OGGGO......",
		"....OGgGGGO.....",
		"....OSSSSSO.....",
		"...OSSsSSSSO....",
		"...OSOOEOEOO....",
		"...OSOOOOOOO....",
		"...OsSSSSssO....",
		"..OCCGGGGGCO....",
		".OcCCsSSsCCCO...",
		".OcCOsSSsOCCO...",
		".OcOOsSSsOOdO...",
		"..OO.OCCCdO.....",
		".....OCcCdO.....",
		".....OO.OOO.....",
		"....OBO..OBO....",
		"....OOO..OOO....",
	}, knightLegend)

	a.KnightRun[0] = renderPattern([]string{
		"......OGGGO.....",
		".....OGgGGGO....",
		"....OSSSSSO.....",
		"...OSSsSSSSO....",
		"...OSOOEOEOO....",
		"...OSOOOOOOO....",
		"...OsSSSSssO....",
		".OCCCGGGGGCO....",
		"OcCCCsSSsCCCO...",
		"OcC.OsSSsO.OO...",
		".OO..OCCCdO.....",
		"....OOCcCdOO....",
		"...OBO....OBO...",
		"...OOO....OOO...",
		"................",
		"................",
	}, knightLegend)

	a.KnightRun[1] = a.KnightIdle

	a.KnightRun[2] = renderPattern([]string{
		".....OGGGO......",
		"....OGgGGGO.....",
		"....OSSSSSO.....",
		"...OSSsSSSSO....",
		"...OSOOEOEOO....",
		"...OSOOOOOOO....",
		"...OsSSSSssO....",
		"..OCCGGGGGCO....",
		".OcCCsSSsCCCO...",
		"..OOOsSSsO.OO...",
		".....OCCCdO.....",
		".....OCcCdO.....",
		"....OBO.OBO.....",
		"....OOO.OOO.....",
		"................",
		"................",
	}, knightLegend)

	a.KnightRun[3] = a.KnightRun[0]

	a.KnightJump = renderPattern([]string{
		".....OGGGO......",
		"....OGgGGGO.....",
		"....OSSSSSO.....",
		"...OSSsSSSSO....",
		"...OSOOEOEOO....",
		"...OSOOOOOOO....",
		"..OOsSSSSssOO...",
		".OcCCGGGGGCSO...",
		".OcCOsSSsO.OO...",
		"..OO.OCCCdO.....",
		"....OOCcCdO.....",
		"...OBO...OBO....",
		"...OOO...OOO....",
		"................",
		"................",
		"................",
	}, knightLegend)

	a.KnightFall = renderPattern([]string{
		"....OGGGO.......",
		"...OGgGGGO......",
		"....OSSSSSO.....",
		"...OSSsSSSSO....",
		"...OSOOEOEOO....",
		"...OSOOOOOOO....",
		".OOCsSSSSssOO...",
		"OcCCCGGGGGCCO...",
		".OOOOsSSsO.OO...",
		".....OCCCdO.....",
		"....OOCcCdO.....",
		"....OBO.OBO.....",
		"....OOO.OOO.....",
		"................",
		"................",
		"................",
	}, knightLegend)

	a.KnightDash = renderPattern([]string{
		"................",
		"......OGGGO.....",
		".....OGgGGGO....",
		"....OSSSSSSO....",
		"....OSOOEOEOO...",
		"..OOCsSSSSssO...",
		"OOcCCCGGGGGCSO..",
		"OcCCOsSSsO.OOO..",
		".OOOOOCCCdO.....",
		"....OBO..OBO....",
		"....OOO..OOO....",
		"................",
		"................",
		"................",
		"................",
		"................",
	}, knightLegend)

	a.KnightSlide = renderPattern([]string{
		".....OGGGO......",
		"....OGgGGGO.....",
		"....OSSSSSO.....",
		"...OSSsSSSSO....",
		"...OSOOEOEOO....",
		"...OSOOOOOOO....",
		"...OsSSSSssOO...",
		"..OCCGGGGGCSO...",
		"..OcOsSSsO.OO...",
		"..OO.OCCCdO.....",
		".....OCcCdO.....",
		"....OBO.OBO.....",
		"....OOO.OOO.....",
		"................",
		"................",
		"................",
	}, knightLegend)

	// Slime (16x14)
	slimeLegend := map[byte]color.RGBA{
		'O': {R: 22, G: 44, B: 28, A: 255},
		'L': {R: 144, G: 244, B: 118, A: 255},
		'G': {R: 68, G: 196, B: 88, A: 255},
		'D': {R: 38, G: 132, B: 62, A: 255},
		'W': {R: 255, G: 255, B: 255, A: 255},
	}
	a.Slime[0] = renderPattern([]string{
		".....OOOOOO.....",
		"...OOLGGGGGOO...",
		"..OLLGGGGGGGGO..",
		".OLGGGGGGGGGGGO.",
		".OGGOWOGGGOWOGO.",
		"OGGGOOOGGGOOOGGO",
		"OGGGGGGGGGGGGGGO",
		"OGGGGGGGGGGGGGGO",
		"ODGGGGGGGGGGGGDO",
		"ODDDDDGGGGDDDDDO",
		".ODDDDDDDDDDDDO.",
		"..OOOOOOOOOOOO..",
	}, slimeLegend)
	a.Slime[1] = renderPattern([]string{
		"................",
		"....OOOOOOOO....",
		"..OOLGGGGGGGOO..",
		".OLLGGGGGGGGGGO.",
		"OLGGOWOGGGOWOGGO",
		"OGGGOOOGGGOOOGGO",
		"OGGGGGGGGGGGGGGO",
		"ODGGGGGGGGGGGGDO",
		"ODDDDDGGGGDDDDDO",
		"ODDDDDDDDDDDDDDO",
		".OOOOOOOOOOOOOO.",
		"................",
	}, slimeLegend)

	// Armored Beetle (16x14) + Kickable Shell
	beetleLegend := map[byte]color.RGBA{
		'O': {R: 20, G: 18, B: 32, A: 255},
		'R': {R: 214, G: 66, B: 74, A: 255},
		'r': {R: 156, G: 38, B: 52, A: 255},
		'H': {R: 252, G: 152, B: 134, A: 255},
		'Y': {R: 246, G: 218, B: 136, A: 255},
		'W': {R: 255, G: 255, B: 255, A: 255},
	}
	a.Beetle[0] = renderPattern([]string{
		"....OOOOOOOO....",
		"..OOHHRRRRRROO..",
		".OHHRRRRRRRRRRO.",
		".ORRRROORRRRRRO.",
		"ORRRRORRORRRRRRO",
		"ORRRRRRRRRRRRRRO",
		"OrrrRRRRRRRRrrrO",
		"OYYYYYYYYYYYYYYO",
		"OYYWOYYYOOWYYYYO",
		".OOYYYYYYYYYYOO.",
		"..OOO......OOO..",
		"..OOO......OOO..",
	}, beetleLegend)
	a.Beetle[1] = renderPattern([]string{
		"....OOOOOOOO....",
		"..OOHHRRRRRROO..",
		".OHHRRRRRRRRRRO.",
		".ORRRROORRRRRRO.",
		"ORRRRORRORRRRRRO",
		"ORRRRRRRRRRRRRRO",
		"OrrrRRRRRRRRrrrO",
		"OYYYYYYYYYYYYYYO",
		"OYYWOYYYOOWYYYYO",
		".OOYYYYYYYYYYOO.",
		"....OOO..OOO....",
		"....OOO..OOO....",
	}, beetleLegend)
	a.BeetleShell = renderPattern([]string{
		"................",
		"....OOOOOOOO....",
		"..OOHHRRRRRROO..",
		".OHHRRRRRRRRRRO.",
		"ORRRROOORRRRRRRO",
		"ORRRRORORRRRRRRO",
		"OrrrRRRRRRRRrrrO",
		"OrrrrrrrrrrrrrrO",
		".OYYYYYYYYYYYYO.",
		"..OOOOOOOOOOOO..",
		"................",
		"................",
	}, beetleLegend)

	// Sky Bat (16x12)
	batLegend := map[byte]color.RGBA{
		'O': {R: 22, G: 16, B: 36, A: 255},
		'P': {R: 138, G: 78, B: 204, A: 255},
		'p': {R: 88, G: 44, B: 146, A: 255},
		'E': {R: 255, G: 220, B: 82, A: 255},
	}
	a.Bat[0] = renderPattern([]string{
		"OO............OO",
		"OPO..O....O..OPO",
		"OPPOOPOOOOOOPPPO",
		"OPPPPPPPPPPPPPPO",
		".OPppPEPPPEppPO.",
		"..OOpPPPPPPpOO..",
		"....OOPPPPPO....",
		".....OO..OO.....",
	}, batLegend)
	a.Bat[1] = renderPattern([]string{
		"................",
		".....O....O.....",
		"....OPOOOOOP....",
		"..OOPPPPPPPPOO..",
		".OPppPEPPPEppPO.",
		"OPPpPPPPPPPPpPPO",
		"OPO.OOPPPPPO.OPO",
		"OO...OO..OO...OO",
	}, batLegend)

	// Obsidian Golem Boss (24x24)
	bossLegend := map[byte]color.RGBA{
		'O': {R: 18, G: 12, B: 20, A: 255},
		'S': {R: 92, G: 74, B: 96, A: 255},
		's': {R: 58, G: 44, B: 66, A: 255},
		'H': {R: 138, G: 118, B: 144, A: 255},
		'F': {R: 255, G: 128, B: 34, A: 255},
		'Y': {R: 255, G: 232, B: 92, A: 255},
	}
	a.Boss[0] = renderPattern([]string{
		"...OO..............OO...",
		"..OYYO...OOOOOO...OYYO..",
		"..OFOO.OOHHHHHOOO.OOFO..",
		"...OOOOOHSSSSSSHOOOOO...",
		"...OSSSSSHSSSSSHSSSSO...",
		"..OSSsOOOOOOOOOOOOOsSO..",
		"..OSsO.OYYO..OYYO.OsSO..",
		"..OSsO.OFOO..OFOO.OsSO..",
		"..OSSS.OOOOOOOOOO.SSSO..",
		".OSSSSSSOOFFFFOOSSSSSSO.",
		"OSSHSSSSOFYYYYFOSSSHSSSO",
		"OSSsSSSSOFYYYYFOSSSsSSSO",
		"OSSsSSSSOOFFFFOOSSSsSSSO",
		"OsssSSSSSSOOOOSSSSSSsssO",
		".OOOsSSSSSSSSSSSSSSsOOO.",
		"...OssssssssssssssssO...",
		"...OSSSSO......OSSSSO...",
		"..OSSSSSO......OSSSSSO..",
		"..OsssssO......OsssssO..",
		"..OOOOOOO......OOOOOOO..",
	}, bossLegend)
	a.Boss[1] = renderPattern([]string{
		"..OO................OO..",
		".OYYO....OOOOOO....OYYO.",
		".OFOO..OOHHHHHOOO..OOFO.",
		"..OOOOOOHSSSSSSHOOOOOO..",
		"..OSSSSSSHSSSSSHSSSSSO..",
		".OSSsOOOOOOOOOOOOOOsSSO.",
		".OSsO..OYYO..OYYO..OsSO.",
		".OSsO..OYYO..OYYO..OsSO.",
		".OSSS..OOOOOOOOOO..SSSO.",
		"OSSSSSSSOOYYYYOOSSSSSSSO",
		"OSSHSSSSOYFFFFYOSSSHSSSO",
		"OSSsSSSSOYFFFFYOSSSsSSSO",
		"OSSsSSSSOOYYYYOOSSSsSSSO",
		"OsssSSSSSSOOOOSSSSSSsssO",
		".OOOsSSSSSSSSSSSSSSsOOO.",
		"...OssssssssssssssssO...",
		"..OSSSSO........OSSSSO..",
		".OSSSSSO........OSSSSSO.",
		".OsssssO........OsssssO.",
		".OOOOOOO........OOOOOOO.",
	}, bossLegend)

	// Coins (12x12)
	coinLegend := map[byte]color.RGBA{
		'O': {R: 112, G: 68, B: 14, A: 255},
		'Y': {R: 255, G: 214, B: 56, A: 255},
		'W': {R: 255, G: 250, B: 196, A: 255},
		'D': {R: 216, G: 144, B: 28, A: 255},
	}
	a.Coin[0] = renderPattern([]string{
		"...OOOOOO...",
		"..OYYYYYYO..",
		".OYWWYYDDYO.",
		"OYWYYWWYDDYO",
		"OYWYWDDWYDYO",
		"OYWYWDDWYDYO",
		"OYWYWDDWYDYO",
		"OYWYYDDYYDYO",
		".OYDDDDDDYO.",
		"..OYYYYYYO..",
		"...OOOOOO...",
		"............",
	}, coinLegend)
	a.Coin[1] = renderPattern([]string{
		"....OOOO....",
		"...OYYYYO...",
		"...OYWWYO...",
		"..OYWYYDYO..",
		"..OYWYYDYO..",
		"..OYWYYDYO..",
		"..OYWYYDYO..",
		"..OYWYYDYO..",
		"...OYDDYO...",
		"...OYYYYO...",
		"....OOOO....",
		"............",
	}, coinLegend)

	// Star Relic (14x14)
	starLegend := map[byte]color.RGBA{
		'O': {R: 118, G: 68, B: 12, A: 255},
		'Y': {R: 255, G: 220, B: 64, A: 255},
		'W': {R: 255, G: 255, B: 224, A: 255},
		'D': {R: 226, G: 148, B: 26, A: 255},
	}
	starPattern := []string{
		"......OO......",
		".....OYYO.....",
		".....OWYO.....",
		"....OYWWYO....",
		"OOOOOYWWYOOOOO",
		"OYYYYWWWWYYYYO",
		".OYYWWWWWWYYO.",
		"..OYYWWWWYYO..",
		"...OYYYYYYO...",
		"..OYYOYYOYYO..",
		"..OYO.OO.OYO..",
		".OYO......OYO.",
		".OO........OO.",
		"..............",
	}
	a.Star = renderPattern(starPattern, starLegend)
	a.StarEmpty = renderPattern(starPattern, map[byte]color.RGBA{
		'O': {R: 34, G: 38, B: 56, A: 255},
		'Y': {R: 62, G: 70, B: 96, A: 255},
		'W': {R: 78, G: 86, B: 116, A: 255},
		'D': {R: 48, G: 54, B: 78, A: 255},
	})

	// Hearts (11x10)
	heartPat := []string{
		"..OO...OO..",
		".OLLO.ORRO.",
		"OLWRRORRRRO",
		"OLRRRRRRRRO",
		"ORRRRRRRRRO",
		".ORRRRRRRO.",
		"..ORRRRRO..",
		"...ORRRO...",
		"....ORO....",
		".....O.....",
	}
	a.HeartFull = renderPattern(heartPat, map[byte]color.RGBA{
		'O': {R: 64, G: 12, B: 24, A: 255},
		'R': {R: 238, G: 58, B: 78, A: 255},
		'L': {R: 255, G: 126, B: 138, A: 255},
		'W': {R: 255, G: 238, B: 240, A: 255},
	})
	a.HeartEmpty = renderPattern(heartPat, map[byte]color.RGBA{
		'O': {R: 28, G: 30, B: 46, A: 255},
		'R': {R: 62, G: 66, B: 88, A: 255},
		'L': {R: 78, G: 84, B: 108, A: 255},
		'W': {R: 92, G: 98, B: 122, A: 255},
	})

	// Flame Relic Power-up (14x14)
	a.FlameRelic = renderPattern([]string{
		"......OO......",
		".....OYYO.....",
		"....OYFFYO....",
		"...OYFWWFYO...",
		"..OFFWWWWFFO..",
		"..OFRWWWWFPO..",
		".OFRRWWWWPRFO.",
		".OFRRRWWPRRFO.",
		"..OFRRRRRRFO..",
		"...OFRRRRFO...",
		"....OFFFFO....",
		".....OOOO.....",
		"..............",
		"..............",
	}, map[byte]color.RGBA{
		'O': {R: 84, G: 22, B: 16, A: 255},
		'W': {R: 255, G: 250, B: 204, A: 255},
		'Y': {R: 255, G: 208, B: 64, A: 255},
		'F': {R: 255, G: 112, B: 34, A: 255},
		'R': {R: 222, G: 46, B: 42, A: 255},
		'P': {R: 244, G: 82, B: 48, A: 255},
	})

	// Spring (16x16)
	springLegend := map[byte]color.RGBA{
		'O': {R: 24, G: 24, B: 36, A: 255},
		'R': {R: 236, G: 68, B: 74, A: 255},
		'Y': {R: 255, G: 214, B: 78, A: 255},
		'S': {R: 186, G: 198, B: 222, A: 255},
		'D': {R: 114, G: 124, B: 152, A: 255},
	}
	a.SpringIdle = renderPattern([]string{
		"................",
		"................",
		"................",
		"................",
		".OOOOOOOOOOOOOO.",
		"ORRRRRYYYYRRRRRO",
		".OOOOOOOOOOOOOO.",
		"....OSSSSSSO....",
		"...OODDDDDDOO...",
		"....OSSSSSSO....",
		"...OODDDDDDOO...",
		"....OSSSSSSO....",
		"..OOOOOOOOOOOO..",
		".ODDDDDDDDDDDDO.",
		".OOOOOOOOOOOOOO.",
		"................",
	}, springLegend)
	a.SpringPop = renderPattern([]string{
		".OOOOOOOOOOOOOO.",
		"ORRRRRYYYYRRRRRO",
		".OOOOOOOOOOOOOO.",
		"....OSSSSSSO....",
		".....ODDDDO.....",
		"....OSSSSSSO....",
		".....ODDDDO.....",
		"....OSSSSSSO....",
		".....ODDDDO.....",
		"....OSSSSSSO....",
		".....ODDDDO.....",
		"....OSSSSSSO....",
		"..OOOOOOOOOOOO..",
		".ODDDDDDDDDDDDO.",
		".OOOOOOOOOOOOOO.",
		"................",
	}, springLegend)

	// Spikes (16x16)
	a.Spike = renderPattern([]string{
		"................",
		"................",
		"................",
		"................",
		"...O........O...",
		"..OSO......OSO..",
		"..OSSO....OSSO..",
		".OSDSO....OSDSO.",
		".OSDDSO..OSDDSO.",
		"OSSDDDSOOSSDDDSO",
		"OSSDDDSOOSSDDDSO",
		"ODDDDDDOODDDDDDO",
		"ODDDDDDOODDDDDDO",
		"OOOOOOOOOOOOOOOO",
		"OOOOOOOOOOOOOOOO",
		"................",
	}, map[byte]color.RGBA{
		'O': {R: 28, G: 30, B: 44, A: 255},
		'S': {R: 222, G: 232, B: 248, A: 255},
		'D': {R: 132, G: 146, B: 176, A: 255},
	})

	// Checkpoint Banner (16x24)
	cpPat := []string{
		"...OO...........",
		"..OGGO..........",
		"..OGGGOOOOOOO...",
		"..OGBFFFFFFFFO..",
		"..OGBFFFFFFFBO..",
		"..OGBFFFFFFBO...",
		"..OGBFFFFFFFBO..",
		"..OGBFFFFFFFFO..",
		"..OGBOOOOOOOO...",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		"..OGBO..........",
		".OOGBOO.........",
		"OGGGGGGO........",
		"OOOOOOOO........",
		"................",
	}
	a.CheckOff = renderPattern(cpPat, map[byte]color.RGBA{
		'O': {R: 24, G: 26, B: 40, A: 255},
		'G': {R: 162, G: 174, B: 200, A: 255},
		'B': {R: 102, G: 112, B: 140, A: 255},
		'F': {R: 116, G: 128, B: 158, A: 255},
	})
	a.CheckOn = renderPattern(cpPat, map[byte]color.RGBA{
		'O': {R: 34, G: 24, B: 16, A: 255},
		'G': {R: 255, G: 214, B: 74, A: 255},
		'B': {R: 214, G: 146, B: 38, A: 255},
		'F': {R: 72, G: 234, B: 148, A: 255},
	})

	// Relic (?) Block & Used Block (16x16)
	a.RelicBlock = renderPattern([]string{
		"OOOOOOOOOOOOOOOO",
		"OYYYYYYYYYYYYYYO",
		"OYWYYYYYYYYYYDYO",
		"OYYYYOOOOOOYYYDO",
		"OYYYOYWWWWYOYYDO",
		"OYYYOYYOOYYOYYDO",
		"OYYYYOOYYYOYYYDO",
		"OYYYYYYOYOYYYYDO",
		"OYYYYYYOYOYYYYDO",
		"OYYYYYYOOYYYYYDO",
		"OYYYYYYOYOYYYYDO",
		"OYYYYYYOOYYYYYDO",
		"OYYYYYYYYYYYYYDO",
		"OYDDDDDDDDDDDDDO",
		"ODDDDDDDDDDDDDDO",
		"OOOOOOOOOOOOOOOO",
	}, map[byte]color.RGBA{
		'O': {R: 74, G: 42, B: 14, A: 255},
		'Y': {R: 246, G: 184, B: 46, A: 255},
		'W': {R: 255, G: 248, B: 204, A: 255},
		'D': {R: 184, G: 112, B: 24, A: 255},
	})
	a.UsedBlock = renderPattern([]string{
		"OOOOOOOOOOOOOOOO",
		"OSSSSSSSSSSSSSSO",
		"OSLSSSSSSSSSSDSO",
		"OSSDSSSSSSSSDSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSSSSSSSSSSSSDO",
		"OSSDSSSSSSSSDSDO",
		"OSDDDDDDDDDDDDDO",
		"ODDDDDDDDDDDDDDO",
		"OOOOOOOOOOOOOOOO",
	}, map[byte]color.RGBA{
		'O': {R: 32, G: 34, B: 48, A: 255},
		'S': {R: 112, G: 118, B: 142, A: 255},
		'L': {R: 152, G: 160, B: 186, A: 255},
		'D': {R: 74, G: 78, B: 98, A: 255},
	})

	// Goal Portal Arch (24x32)
	a.Portal[0] = buildPortalSprite(false)
	a.Portal[1] = buildPortalSprite(true)

	// Build themed tiles & 45-degree slopes for every biome.
	for id, pal := range Palettes {
		a.Tiles[id] = buildBiomeTiles(pal)
	}

	return a
}

func buildPortalSprite(alt bool) *ebiten.Image {
	w, h := 24, 32
	img := ebiten.NewImage(w, h)
	pix := make([]byte, w*h*4)
	set := func(x, y int, c color.RGBA) {
		if x < 0 || x >= w || y < 0 || y >= h {
			return
		}
		i := (y*w + x) * 4
		pix[i], pix[i+1], pix[i+2], pix[i+3] = c.R, c.G, c.B, c.A
	}
	stone := color.RGBA{R: 136, G: 146, B: 178, A: 255}
	gold := color.RGBA{R: 252, G: 204, B: 68, A: 255}
	dark := color.RGBA{R: 28, G: 32, B: 50, A: 255}
	c1 := color.RGBA{R: 64, G: 214, B: 255, A: 230}
	c2 := color.RGBA{R: 162, G: 246, B: 255, A: 240}
	if alt {
		c1, c2 = c2, color.RGBA{R: 108, G: 156, B: 255, A: 230}
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := float64(x) - 11.5
			dy := float64(y) - 12.0
			inArch := y >= 12 || (dx*dx+dy*dy <= 11.5*11.5)
			if !inArch {
				continue
			}
			// Outer border
			if x == 0 || x == w-1 || y == h-1 || (y < 12 && dx*dx+dy*dy >= 9.2*9.2) {
				set(x, y, dark)
			} else if x <= 3 || x >= w-4 || (y < 12 && dx*dx+dy*dy >= 6.8*6.8) {
				if (x+y)%5 == 0 {
					set(x, y, gold)
				} else {
					set(x, y, stone)
				}
			} else {
				// Shimmering portal core
				if ((x + y) % 4) < 2 {
					set(x, y, c1)
				} else {
					set(x, y, c2)
				}
			}
		}
	}
	img.WritePixels(pix)
	return img
}

func buildBiomeTiles(p BiomePalette) BiomeTiles {
	const sz = 16
	makeImg := func(fn func(x, y int) color.RGBA) *ebiten.Image {
		img := ebiten.NewImage(sz, sz)
		pix := make([]byte, sz*sz*4)
		for y := 0; y < sz; y++ {
			for x := 0; x < sz; x++ {
				c := fn(x, y)
				if c.A == 0 {
					continue
				}
				i := (y*sz + x) * 4
				pix[i], pix[i+1], pix[i+2], pix[i+3] = c.R, c.G, c.B, c.A
			}
		}
		img.WritePixels(pix)
		return img
	}

	outline := color.RGBA{R: 22, G: 24, B: 34, A: 255}

	groundTop := makeImg(func(x, y int) color.RGBA {
		if y == 0 {
			return outline
		}
		if y == 1 {
			return p.GroundTopHi
		}
		if y <= 4 || (y == 5 && (x%3 != 1)) {
			return p.GroundTop
		}
		if (x+y*3)%7 == 0 {
			return p.GroundShade
		}
		return p.GroundBody
	})

	groundFill := makeImg(func(x, y int) color.RGBA {
		if (x*5+y*3)%9 == 0 {
			return p.GroundShade
		}
		if (x == 3 && y == 4) || (x == 11 && y == 10) {
			return p.GroundTopHi
		}
		return p.GroundBody
	})

	brick := makeImg(func(x, y int) color.RGBA {
		if x == 0 || y == 0 || x == sz-1 || y == sz-1 {
			return outline
		}
		if y == 8 || (y < 8 && x == 8) || (y > 8 && x == 4) || (y > 8 && x == 12) {
			return p.BrickDark
		}
		if y == 1 || y == 9 {
			return p.BrickLight
		}
		return p.BrickBase
	})

	slopeRight := makeImg(func(x, y int) color.RGBA {
		surfaceY := sz - 1 - x
		if y < surfaceY {
			return color.RGBA{}
		}
		if y == surfaceY {
			return outline
		}
		if y <= surfaceY+1 {
			return p.GroundTopHi
		}
		if y <= surfaceY+4 {
			return p.GroundTop
		}
		if (x+y*2)%7 == 0 {
			return p.GroundShade
		}
		return p.GroundBody
	})

	slopeLeft := makeImg(func(x, y int) color.RGBA {
		surfaceY := x
		if y < surfaceY {
			return color.RGBA{}
		}
		if y == surfaceY {
			return outline
		}
		if y <= surfaceY+1 {
			return p.GroundTopHi
		}
		if y <= surfaceY+4 {
			return p.GroundTop
		}
		if (x+y*2)%7 == 0 {
			return p.GroundShade
		}
		return p.GroundBody
	})

	oneWay := makeImg(func(x, y int) color.RGBA {
		if y > 6 {
			return color.RGBA{}
		}
		if y == 0 || y == 6 || x == 0 || x == sz-1 {
			return outline
		}
		if y <= 2 {
			return p.PlatformTop
		}
		if x%4 == 0 {
			return outline
		}
		return p.PlatformBody
	})

	moving := makeImg(func(x, y int) color.RGBA {
		if y > 8 {
			return color.RGBA{}
		}
		if y == 0 || y == 8 || x == 0 || x == sz-1 {
			return outline
		}
		if y == 1 || y == 2 {
			return p.GroundTopHi
		}
		if y == 4 && (x == 4 || x == 11) {
			return color.RGBA{R: 255, G: 224, B: 102, A: 255}
		}
		return p.PlatformBody
	})

	return BiomeTiles{
		GroundTop:  groundTop,
		GroundFill: groundFill,
		Brick:      brick,
		SlopeRight: slopeRight,
		SlopeLeft:  slopeLeft,
		OneWay:     oneWay,
		MovingPlat: moving,
	}
}
