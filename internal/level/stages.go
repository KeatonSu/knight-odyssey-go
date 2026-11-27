package level

import "github.com/KeatonSu/knight-odyssey-go/internal/gfx"

const TotalStages = 4

// GetStage returns one of the 4 handcrafted worlds (1..4).
func GetStage(id int) *StageDef {
	switch id {
	case 1:
		return buildStage1Meadow()
	case 2:
		return buildStage2Dungeon()
	case 3:
		return buildStage3Sky()
	case 4:
		return buildStage4Magma()
	default:
		return buildStage1Meadow()
	}
}

// StageMeta returns lightweight display info for World Select cards.
type StageMeta struct {
	ID       int
	Name     string
	Subtitle string
	Biome    gfx.BiomeID
}

func AllMeta() []StageMeta {
	return []StageMeta{
		{ID: 1, Name: "WORLD 1", Subtitle: "EMERALD MEADOW", Biome: gfx.BiomeMeadow},
		{ID: 2, Name: "WORLD 2", Subtitle: "SHADOW DUNGEON", Biome: gfx.BiomeDungeon},
		{ID: 3, Name: "WORLD 3", Subtitle: "SKY CITADEL", Biome: gfx.BiomeSky},
		{ID: 4, Name: "WORLD 4", Subtitle: "MAGMA KEEP", Biome: gfx.BiomeMagma},
	}
}

// World 1: Emerald Meadow — Introduces slopes, springs, double-jump, dash, slimes, beetles, and 3 Star Relics.
func buildStage1Meadow() *StageDef {
	const W, H = 148, 18
	g := newGrid(W, H)

	// Opening plateau + gentle 45-degree slope climb!
	fillGround(g, 0, 22, 14)
	g[13][14] = TileSlopeRight
	fillGround(g, 15, 22, 13)
	g[12][18] = TileSlopeRight
	fillGround(g, 19, 22, 12)
	g[12][23] = TileSlopeLeft
	fillGround(g, 23, 35, 13)
	g[13][36] = TileSlopeLeft
	fillGround(g, 36, 48, 14)

	// Overhead brick & relic blocks
	fillRect(g, 10, 12, 10, 10, TileBrick)
	g[10][11] = TileRelicBlock

	fillRect(g, 27, 32, 9, 9, TileBrick)
	g[9][29] = TileRelicBlock
	// High one-way cloud platform holding Star #1
	fillRect(g, 28, 32, 6, 6, TileOneWay)

	// First pit with a moving bridge platform
	fillGround(g, 58, 78, 14)

	// Spring launch section up to a high meadow ledge + secret alcove
	fillRect(g, 66, 74, 8, 8, TileOneWay)
	fillRect(g, 76, 84, 10, 10, TileBrick)
	g[10][80] = TileRelicBlock

	// Mid-stage wall-jump tower + checkpoint plateau
	fillGround(g, 82, 104, 14)
	fillRect(g, 90, 91, 9, 13, TileBrick)
	fillRect(g, 96, 97, 8, 13, TileBrick)
	fillRect(g, 92, 95, 7, 7, TileOneWay)

	// Beetle shell bowling alley + descending slopes to portal
	fillGround(g, 108, 126, 13)
	g[12][108] = TileSlopeRight
	fillGround(g, 109, 124, 12)
	g[12][125] = TileSlopeLeft
	fillGround(g, 126, 147, 14)

	// Portal platform
	fillRect(g, 136, 144, 13, 13, TileGroundTop)
	fillRect(g, 136, 144, 14, 17, TileGroundFill)

	coins := []CoinSpec{
		{8, 12}, {9, 12}, {15, 11}, {16, 11}, {20, 10}, {21, 10},
		{28, 8}, {30, 8}, {31, 8}, {40, 12}, {41, 12}, {42, 12},
		{52, 10}, {53, 10}, {54, 10}, {68, 6}, {69, 6}, {70, 6},
		{71, 6}, {112, 10}, {113, 10}, {114, 10}, {115, 10}, {130, 12}, {131, 12},
	}

	return &StageDef{
		ID: 1, Name: "WORLD 1", Subtitle: "EMERALD MEADOW",
		Biome: gfx.BiomeMeadow, BGM: "meadow",
		WidthCols: W, HeightRows: H, Grid: g,
		SpawnCol: 3, SpawnRow: 12,
		PortalCol: 140, PortalRow: 11,
		RelicBlocks: []RelicBlockSpec{
			{Col: 11, Row: 10, Drop: DropFlameRelic},
			{Col: 29, Row: 9, Drop: DropCoin},
			{Col: 80, Row: 10, Drop: DropHeart},
		},
		MovingPlatforms: []MovingPlatformSpec{
			{Col: 50, Row: 13, WidthTiles: 3, EndCol: 55, EndRow: 12, Speed: 0.75},
		},
		Springs: []SpringSpec{
			{Col: 63, Row: 13, Power: -9.4},
			{Col: 103, Row: 13, Power: -8.6},
		},
		Checkpoints: []CheckpointSpec{
			{Col: 84, Row: 13},
		},
		Enemies: []EnemySpec{
			{Kind: "slime", Col: 21, Row: 11},
			{Kind: "slime", Col: 31, Row: 12},
			{Kind: "beetle", Col: 44, Row: 13},
			{Kind: "slime", Col: 70, Row: 13},
			{Kind: "beetle", Col: 111, Row: 11},
			{Kind: "slime", Col: 116, Row: 11},
			{Kind: "slime", Col: 119, Row: 11},
			{Kind: "beetle", Col: 129, Row: 13},
		},
		Coins: coins,
		Stars: []StarSpec{
			{Index: 0, Col: 30, Row: 4},
			{Index: 1, Col: 93, Row: 5},
			{Index: 2, Col: 122, Row: 8},
		},
	}
}

// World 2: Shadow Dungeon — Wall-jump shafts, moving stone lifts, spikes, bats, and beetle shells.
func buildStage2Dungeon() *StageDef {
	const W, H = 152, 18
	g := newGrid(W, H)

	// Dungeon ceiling
	fillRect(g, 0, W-1, 0, 1, TileBrick)

	// Entrance hall
	fillGround(g, 0, 26, 14)
	fillRect(g, 14, 16, 13, 13, TileSpike)
	fillRect(g, 12, 18, 10, 10, TileOneWay)
	g[10][22] = TileRelicBlock

	// Wall-jump chimney shaft!
	fillRect(g, 26, 27, 7, 17, TileBrick)
	fillRect(g, 32, 33, 4, 11, TileBrick)
	fillGround(g, 28, 37, 14)
	fillRect(g, 34, 42, 7, 7, TileOneWay)
	// Upper Star #1 vault
	fillRect(g, 22, 25, 6, 6, TileOneWay)

	// Spike chasm with twin moving lifts
	fillGround(g, 38, 64, 16)
	fillRect(g, 38, 63, 15, 15, TileSpike)

	// Mid checkpoint chamber
	fillGround(g, 64, 84, 14)
	g[13][72] = TileSlopeRight
	fillGround(g, 73, 84, 13)
	fillRect(g, 76, 80, 9, 9, TileBrick)
	g[9][78] = TileRelicBlock

	// Subterranean beetle & bat corridor
	fillGround(g, 89, 118, 14)
	fillRect(g, 98, 101, 13, 13, TileSpike)
	fillRect(g, 97, 102, 10, 10, TileOneWay)
	fillRect(g, 108, 112, 8, 8, TileOneWay)

	// Final lift ascent to exit portal
	fillGround(g, 126, 151, 13)
	g[10][132] = TileRelicBlock

	coins := []CoinSpec{
		{7, 12}, {8, 12}, {13, 8}, {15, 8}, {17, 8},
		{35, 5}, {37, 5}, {39, 5}, {46, 11}, {47, 11}, {55, 10}, {56, 10},
		{75, 11}, {77, 11}, {79, 11}, {93, 12}, {94, 12}, {99, 8}, {100, 8},
		{109, 6}, {110, 6}, {122, 9}, {123, 9}, {136, 11}, {137, 11},
	}

	return &StageDef{
		ID: 2, Name: "WORLD 2", Subtitle: "SHADOW DUNGEON",
		Biome: gfx.BiomeDungeon, BGM: "dungeon",
		WidthCols: W, HeightRows: H, Grid: g,
		SpawnCol: 3, SpawnRow: 12,
		PortalCol: 145, PortalRow: 11,
		RelicBlocks: []RelicBlockSpec{
			{Col: 22, Row: 10, Drop: DropFlameRelic},
			{Col: 78, Row: 9, Drop: DropHeart},
			{Col: 132, Row: 10, Drop: DropCoin},
		},
		MovingPlatforms: []MovingPlatformSpec{
			{Col: 41, Row: 12, WidthTiles: 3, EndCol: 50, EndRow: 12, Speed: 0.9},
			{Col: 53, Row: 13, WidthTiles: 3, EndCol: 61, EndRow: 10, Speed: 0.85},
			{Col: 120, Row: 14, WidthTiles: 3, EndCol: 123, EndRow: 9, Speed: 0.8},
		},
		Springs: []SpringSpec{
			{Col: 83, Row: 12, Power: -9.0},
		},
		Checkpoints: []CheckpointSpec{
			{Col: 67, Row: 13},
		},
		Enemies: []EnemySpec{
			{Kind: "beetle", Col: 20, Row: 13},
			{Kind: "bat", Col: 48, Row: 8},
			{Kind: "bat", Col: 58, Row: 7},
			{Kind: "slime", Col: 76, Row: 12},
			{Kind: "beetle", Col: 92, Row: 13},
			{Kind: "slime", Col: 95, Row: 13},
			{Kind: "bat", Col: 105, Row: 7},
			{Kind: "beetle", Col: 114, Row: 13},
			{Kind: "bat", Col: 134, Row: 8},
		},
		Coins: coins,
		Stars: []StarSpec{
			{Index: 0, Col: 23, Row: 4},
			{Index: 1, Col: 60, Row: 6},
			{Index: 2, Col: 110, Row: 5},
		},
	}
}

// World 3: Sky Citadel — Aerial islands, spring chains, swooping bats, and dash-parkour!
func buildStage3Sky() *StageDef {
	const W, H = 156, 18
	g := newGrid(W, H)

	// Starting sky island
	fillGround(g, 0, 16, 13)
	g[12][10] = TileSlopeRight
	fillGround(g, 11, 16, 12)
	g[9][13] = TileRelicBlock

	// Cloud islands chain 1
	fillRect(g, 21, 27, 11, 11, TileOneWay)
	fillRect(g, 32, 39, 9, 9, TileOneWay)
	fillGround(g, 43, 55, 13)
	fillRect(g, 47, 51, 8, 8, TileOneWay)

	// Moving sky-ship platforms across wide void
	fillGround(g, 76, 92, 12)
	g[11][82] = TileSlopeRight
	fillGround(g, 83, 92, 11)
	g[8][86] = TileRelicBlock

	// Spring bounce sky-staircase!
	fillRect(g, 97, 102, 14, 14, TileGroundTop)
	fillRect(g, 97, 102, 15, 17, TileGroundFill)
	fillRect(g, 106, 112, 9, 9, TileOneWay)
	fillRect(g, 117, 123, 12, 12, TileGroundTop)
	fillRect(g, 117, 123, 13, 17, TileGroundFill)
	fillRect(g, 127, 134, 7, 7, TileOneWay)

	// Citadel summit island with exit portal
	fillGround(g, 138, 155, 12)

	coins := []CoinSpec{
		{6, 11}, {7, 11}, {23, 9}, {24, 9}, {25, 9},
		{34, 7}, {35, 7}, {36, 7}, {48, 6}, {49, 6}, {50, 6},
		{60, 10}, {61, 10}, {69, 9}, {70, 9}, {99, 12}, {100, 12},
		{108, 7}, {109, 7}, {110, 7}, {129, 5}, {130, 5}, {131, 5},
		{142, 10}, {143, 10},
	}

	return &StageDef{
		ID: 3, Name: "WORLD 3", Subtitle: "SKY CITADEL",
		Biome: gfx.BiomeSky, BGM: "sky",
		WidthCols: W, HeightRows: H, Grid: g,
		SpawnCol: 3, SpawnRow: 11,
		PortalCol: 149, PortalRow: 10,
		RelicBlocks: []RelicBlockSpec{
			{Col: 13, Row: 9, Drop: DropFlameRelic},
			{Col: 86, Row: 8, Drop: DropHeart},
		},
		MovingPlatforms: []MovingPlatformSpec{
			{Col: 57, Row: 12, WidthTiles: 3, EndCol: 64, EndRow: 10, Speed: 0.95},
			{Col: 66, Row: 11, WidthTiles: 3, EndCol: 73, EndRow: 11, Speed: 1.0},
			{Col: 131, Row: 11, WidthTiles: 3, EndCol: 136, EndRow: 11, Speed: 0.85},
		},
		Springs: []SpringSpec{
			{Col: 53, Row: 12, Power: -9.5},
			{Col: 100, Row: 13, Power: -10.0},
			{Col: 120, Row: 11, Power: -9.8},
		},
		Checkpoints: []CheckpointSpec{
			{Col: 79, Row: 11},
		},
		Enemies: []EnemySpec{
			{Kind: "bat", Col: 29, Row: 7},
			{Kind: "slime", Col: 48, Row: 12},
			{Kind: "bat", Col: 62, Row: 7},
			{Kind: "bat", Col: 71, Row: 6},
			{Kind: "beetle", Col: 87, Row: 10},
			{Kind: "bat", Col: 104, Row: 6},
			{Kind: "bat", Col: 115, Row: 7},
			{Kind: "slime", Col: 142, Row: 11},
		},
		Coins: coins,
		Stars: []StarSpec{
			{Index: 0, Col: 36, Row: 5},
			{Index: 1, Col: 68, Row: 6},
			{Index: 2, Col: 130, Row: 4},
		},
	}
}

// World 4: Magma Keep — Volcanic fortress gauntlet + Obsidian Golem Boss Fight!
func buildStage4Magma() *StageDef {
	const W, H = 136, 18
	g := newGrid(W, H)

	// Fortress ceiling (except over boss arena for high jumping)
	fillRect(g, 0, 96, 0, 1, TileBrick)

	// Lava floor along pits
	fillRect(g, 0, W-1, 16, 17, TileLava)

	// Opening obsidian bridge
	fillGround(g, 0, 20, 13)
	g[9][12] = TileRelicBlock

	// Lava islands + moving lifts
	fillGround(g, 25, 34, 13)
	fillRect(g, 28, 30, 12, 12, TileSpike)
	fillRect(g, 27, 31, 9, 9, TileOneWay)

	fillGround(g, 48, 62, 13)
	g[12][52] = TileSlopeRight
	fillGround(g, 53, 62, 12)
	g[8][57] = TileRelicBlock

	// Gauntlet bridges & springs
	fillGround(g, 68, 86, 13)
	fillRect(g, 74, 76, 12, 12, TileSpike)
	fillRect(g, 73, 77, 8, 8, TileOneWay)

	// Pre-boss checkpoint ledge
	fillGround(g, 90, 102, 13)
	g[9][97] = TileRelicBlock

	// Boss Arena (cols 104..134) — wide flat obsidian colosseum with 2 side platforms!
	fillGround(g, 104, 135, 14)
	fillRect(g, 134, 135, 2, 13, TileBrick) // right arena wall
	fillRect(g, 108, 112, 10, 10, TileOneWay)
	fillRect(g, 124, 128, 10, 10, TileOneWay)

	coins := []CoinSpec{
		{7, 11}, {8, 11}, {28, 7}, {29, 7}, {30, 7},
		{40, 10}, {41, 10}, {54, 10}, {55, 10},
		{74, 6}, {75, 6}, {76, 6}, {94, 11}, {95, 11},
	}

	return &StageDef{
		ID: 4, Name: "WORLD 4", Subtitle: "MAGMA KEEP",
		Biome: gfx.BiomeMagma, BGM: "magma",
		WidthCols: W, HeightRows: H, Grid: g,
		SpawnCol: 3, SpawnRow: 11,
		PortalCol: 118, PortalRow: 12, // Appears in center of arena once Boss is defeated!
		RelicBlocks: []RelicBlockSpec{
			{Col: 12, Row: 9, Drop: DropFlameRelic},
			{Col: 57, Row: 8, Drop: DropHeart},
			{Col: 97, Row: 9, Drop: DropFlameRelic},
		},
		MovingPlatforms: []MovingPlatformSpec{
			{Col: 36, Row: 12, WidthTiles: 3, EndCol: 45, EndRow: 11, Speed: 1.0},
		},
		Springs: []SpringSpec{
			{Col: 61, Row: 11, Power: -9.0},
			{Col: 106, Row: 13, Power: -9.2},
			{Col: 131, Row: 13, Power: -9.2},
		},
		Checkpoints: []CheckpointSpec{
			{Col: 93, Row: 12},
		},
		Enemies: []EnemySpec{
			{Kind: "beetle", Col: 17, Row: 12},
			{Kind: "bat", Col: 40, Row: 7},
			{Kind: "slime", Col: 56, Row: 11},
			{Kind: "beetle", Col: 71, Row: 12},
			{Kind: "bat", Col: 80, Row: 7},
			{Kind: "beetle", Col: 83, Row: 12},
		},
		Coins: coins,
		Stars: []StarSpec{
			{Index: 0, Col: 29, Row: 5},
			{Index: 1, Col: 75, Row: 5},
			{Index: 2, Col: 118, Row: 6}, // Floating high in the Boss Arena!
		},
		BossArena: BossArenaSpec{
			Enabled:  true,
			TriggerX: float64(104 * TileSize),
			MinCol:   104,
			MaxCol:   135,
			SpawnCol: 125,
			SpawnRow: 11,
		},
	}
}
