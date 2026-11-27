package level

import "github.com/KeatonSu/knight-odyssey-go/internal/gfx"

const TileSize = 16

type TileKind int

const (
	TileEmpty TileKind = iota
	TileGroundTop
	TileGroundFill
	TileBrick
	TileSlopeRight // '/' rises left-to-right
	TileSlopeLeft  // '\' falls left-to-right
	TileOneWay
	TileRelicBlock // hits from below to drop Heart or Flame Relic
	TileSpike
	TileLava
)

type RelicDrop string

const (
	DropCoin       RelicDrop = "coin"
	DropFlameRelic RelicDrop = "flame"
	DropHeart      RelicDrop = "heart"
)

type RelicBlockSpec struct {
	Col, Row int
	Drop     RelicDrop
}

type MovingPlatformSpec struct {
	Col, Row   float64
	WidthTiles int
	EndCol     float64
	EndRow     float64
	Speed      float64
}

type SpringSpec struct {
	Col, Row int
	Power    float64 // upward launch velocity
}

type CheckpointSpec struct {
	Col, Row int
}

type EnemySpec struct {
	Kind     string // "slime", "beetle", "bat"
	Col, Row float64
}

type CoinSpec struct {
	Col, Row int
}

type StarSpec struct {
	Index    int // 0, 1, 2
	Col, Row int
}

type BossArenaSpec struct {
	Enabled   bool
	TriggerX  float64
	MinCol    int
	MaxCol    int
	SpawnCol  float64
	SpawnRow  float64
}

// StageDef defines one complete handcrafted world.
// Row 0 is the top of the grid; Row (HeightRows - 1) is the bottom.
type StageDef struct {
	ID         int
	Name       string
	Subtitle   string
	Biome      gfx.BiomeID
	BGM        string
	WidthCols  int
	HeightRows int
	Grid       [][]TileKind

	SpawnCol        float64
	SpawnRow        float64
	PortalCol       int
	PortalRow       int
	RelicBlocks     []RelicBlockSpec
	MovingPlatforms []MovingPlatformSpec
	Springs         []SpringSpec
	Checkpoints     []CheckpointSpec
	Enemies         []EnemySpec
	Coins           []CoinSpec
	Stars           []StarSpec
	BossArena       BossArenaSpec
}

func newGrid(w, h int) [][]TileKind {
	g := make([][]TileKind, h)
	for r := 0; r < h; r++ {
		g[r] = make([]TileKind, w)
	}
	return g
}

func fillRect(g [][]TileKind, c1, c2, r1, r2 int, k TileKind) {
	for r := r1; r <= r2; r++ {
		if r < 0 || r >= len(g) {
			continue
		}
		for c := c1; c <= c2; c++ {
			if c < 0 || c >= len(g[r]) {
				continue
			}
			g[r][c] = k
		}
	}
}

func fillGround(g [][]TileKind, c1, c2, topRow int) {
	fillRect(g, c1, c2, topRow, topRow, TileGroundTop)
	fillRect(g, c1, c2, topRow+1, len(g)-1, TileGroundFill)
}
