package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/knight-odyssey-go/internal/audio"
	"github.com/KeatonSu/knight-odyssey-go/internal/config"
	"github.com/KeatonSu/knight-odyssey-go/internal/gfx"
	"github.com/KeatonSu/knight-odyssey-go/internal/input"
	"github.com/KeatonSu/knight-odyssey-go/internal/level"
	"github.com/KeatonSu/knight-odyssey-go/internal/physics"
	"github.com/KeatonSu/knight-odyssey-go/internal/storage"
	"github.com/KeatonSu/knight-odyssey-go/internal/ui"
)

type MovingPlatform struct {
	X, Y       float64
	StartX, SY float64
	EndX, EY   float64
	W, H       float64
	DX, DY     float64
	Speed      float64
	T          float64
	Dir        float64
}

func (mp *MovingPlatform) Update() {
	prevX, prevY := mp.X, mp.Y
	dist := math.Hypot(mp.EndX-mp.StartX, mp.EY-mp.SY)
	if dist < 1 {
		mp.DX, mp.DY = 0, 0
		return
	}
	mp.T += (mp.Speed / dist) * mp.Dir
	if mp.T >= 1 {
		mp.T = 1
		mp.Dir = -1
	} else if mp.T <= 0 {
		mp.T = 0
		mp.Dir = 1
	}
	// Smooth ease at endpoints so lifts feel polished.
	smooth := mp.T * mp.T * (3 - 2*mp.T)
	mp.X = mp.StartX + (mp.EndX-mp.StartX)*smooth
	mp.Y = mp.SY + (mp.EY-mp.SY)*smooth
	mp.DX = mp.X - prevX
	mp.DY = mp.Y - prevY
}

type Spring struct {
	Col, Row int
	Power    float64
	PopTimer int
}

type Checkpoint struct {
	Col, Row  int
	Activated bool
}

type CoinItem struct {
	Col, Row  int
	Collected bool
}

func (c CoinItem) Key() string { return fmt.Sprintf("%d:%d", c.Col, c.Row) }

type StarItem struct {
	Index     int
	Col, Row  int
	Collected bool
}

type RelicBlock struct {
	Col, Row   int
	Drop       level.RelicDrop
	Used       bool
	BumpOffset float64
	BumpVel    float64
}

func (rb RelicBlock) Key() string { return fmt.Sprintf("%d:%d", rb.Col, rb.Row) }

type Pickup struct {
	Kind      level.RelicDrop
	X, Y      float64
	VY        float64
	Collected bool
}

// World simulates an active stage with hit-stop, screen shake, slopes, moving platforms, and Boss.
type World struct {
	Stage    *level.StageDef
	Atlas    *gfx.Atlas
	Audio    *audio.Manager
	Settings *config.Settings

	Player          *Player
	MovingPlatforms []*MovingPlatform
	Springs         []*Spring
	Checkpoints     []*Checkpoint
	RelicBlocks     map[string]*RelicBlock
	Coins           []*CoinItem
	Stars           []*StarItem
	Pickups         []*Pickup
	Enemies         []*Enemy
	Bolts           []*Projectile
	Boss            *Boss
	BossActive      bool
	VFX             VFX

	CameraX      float64
	CameraY      float64
	ShakeAmp     float64
	ShakeTimer   int
	HitStop      int
	Tick         int
	Elapsed      float64
	Score        int
	CoinsGot     int
	CheckpointX  float64
	CheckpointY  float64
	StageCleared bool
}

func NewWorld(stage *level.StageDef, atlas *gfx.Atlas, audioMgr *audio.Manager, cfg *config.Settings) *World {
	spawnX := stage.SpawnCol * 16
	spawnY := stage.SpawnRow * 16
	w := &World{
		Stage:       stage,
		Atlas:       atlas,
		Audio:       audioMgr,
		Settings:    cfg,
		Player:      NewPlayer(spawnX, spawnY),
		RelicBlocks: make(map[string]*RelicBlock, len(stage.RelicBlocks)),
		CheckpointX: spawnX,
		CheckpointY: spawnY,
	}

	for _, mp := range stage.MovingPlatforms {
		w.MovingPlatforms = append(w.MovingPlatforms, &MovingPlatform{
			X:      mp.Col * 16,
			Y:      mp.Row * 16,
			StartX: mp.Col * 16,
			SY:     mp.Row * 16,
			EndX:   mp.EndCol * 16,
			EY:     mp.EndRow * 16,
			W:      float64(mp.WidthTiles * 16),
			H:      8,
			Speed:  mp.Speed,
			Dir:    1,
		})
	}
	for _, sp := range stage.Springs {
		w.Springs = append(w.Springs, &Spring{Col: sp.Col, Row: sp.Row, Power: sp.Power})
	}
	for _, cp := range stage.Checkpoints {
		w.Checkpoints = append(w.Checkpoints, &Checkpoint{Col: cp.Col, Row: cp.Row})
	}
	for _, rb := range stage.RelicBlocks {
		b := &RelicBlock{Col: rb.Col, Row: rb.Row, Drop: rb.Drop}
		w.RelicBlocks[b.Key()] = b
	}
	for _, c := range stage.Coins {
		w.Coins = append(w.Coins, &CoinItem{Col: c.Col, Row: c.Row})
	}
	for _, st := range stage.Stars {
		w.Stars = append(w.Stars, &StarItem{Index: st.Index, Col: st.Col, Row: st.Row})
	}
	for _, es := range stage.Enemies {
		w.Enemies = append(w.Enemies, NewEnemy(es.Kind, es.Col, es.Row))
	}
	if stage.BossArena.Enabled {
		w.Boss = NewBoss(stage.BossArena.SpawnCol, stage.BossArena.SpawnRow)
	}
	w.snapCamera()
	return w
}

func (w *World) TriggerShake(amp float64, ticks int) {
	if w.Settings != nil && !w.Settings.ScreenShake {
		return
	}
	if amp > w.ShakeAmp {
		w.ShakeAmp = amp
	}
	if ticks > w.ShakeTimer {
		w.ShakeTimer = ticks
	}
}

func (w *World) TileAt(col, row int) level.TileKind {
	if row < 0 || row >= w.Stage.HeightRows || col < 0 || col >= w.Stage.WidthCols {
		return level.TileEmpty
	}
	return w.Stage.Grid[row][col]
}

func isSolidFull(k level.TileKind) bool {
	return k == level.TileGroundTop || k == level.TileGroundFill || k == level.TileBrick || k == level.TileRelicBlock
}

func (w *World) CollidesSolidIgnoreSlopes(r physics.Rect) (bool, physics.Rect) {
	c1 := int(math.Floor(r.X / 16))
	c2 := int(math.Floor((r.Right() - 0.01) / 16))
	r1 := int(math.Floor(r.Y / 16))
	r2 := int(math.Floor((r.Bottom() - 0.01) / 16))

	for row := r1; row <= r2; row++ {
		for col := c1; col <= c2; col++ {
			if isSolidFull(w.TileAt(col, row)) {
				tr := physics.Rect{X: float64(col * 16), Y: float64(row * 16), W: 16, H: 16}
				if r.Intersects(tr) {
					return true, tr
				}
			}
		}
	}
	return false, physics.Rect{}
}

func (w *World) CollidesCeilingTile(r physics.Rect) (bool, physics.Rect, int, int) {
	c1 := int(math.Floor(r.X / 16))
	c2 := int(math.Floor((r.Right() - 0.01) / 16))
	r1 := int(math.Floor(r.Y / 16))
	r2 := int(math.Floor((r.Bottom() - 0.01) / 16))

	centerX := r.CenterX()
	bestDist := math.MaxFloat64
	found := false
	var bestRect physics.Rect
	bestCol, bestRow := 0, 0
	for row := r1; row <= r2; row++ {
		for col := c1; col <= c2; col++ {
			if isSolidFull(w.TileAt(col, row)) {
				tr := physics.Rect{X: float64(col * 16), Y: float64(row * 16), W: 16, H: 16}
				if r.Intersects(tr) {
					d := math.Abs(tr.CenterX() - centerX)
					if d < bestDist {
						bestDist = d
						bestRect = tr
						bestCol, bestRow = col, row
						found = true
					}
				}
			}
		}
	}
	return found, bestRect, bestCol, bestRow
}

// SampleSlope checks if an actor's foot center is resting on or descending onto a 45-degree slope tile.
func (w *World) SampleSlope(r physics.Rect, wasGrounded bool) (bool, float64) {
	cx := r.CenterX()
	col := int(math.Floor(cx / 16))
	footRow := int(math.Floor((r.Bottom() - 0.5) / 16))

	maxRow := footRow
	if wasGrounded {
		maxRow = footRow + 1 // Stick cleanly when walking downhill!
	}
	for row := footRow; row <= maxRow; row++ {
		k := w.TileAt(col, row)
		if k != level.TileSlopeRight && k != level.TileSlopeLeft {
			continue
		}
		tileX := float64(col * 16)
		tileY := float64(row * 16)
		surfY := physics.SlopeSurfaceY(tileX, tileY, 16, cx, k == level.TileSlopeRight)
		snapTol := 3.5
		if wasGrounded {
			snapTol = 8.5
		}
		if r.Bottom() >= surfY-snapTol && r.Bottom() <= tileY+16.5 {
			return true, surfY
		}
	}
	return false, 0
}

// HasTallWall returns true only when a genuine vertical wall (>=2 solid tiles tall, not a 1-tile ledge lip)
// sits immediately adjacent to the player's side (dir = -1 left, +1 right).
func (w *World) HasTallWall(r physics.Rect, dir int) bool {
	probeX := r.Right() + 1.5
	if dir < 0 {
		probeX = r.X - 1.5
	}
	col := int(math.Floor(probeX / 16))
	topRow := int(math.Floor((r.Y + 2) / 16))
	botRow := int(math.Floor((r.Bottom() - 2) / 16))
	// Require solid tiles at both upper and lower torso AND a wall tile continuing vertically (not a single floating brick).
	if !isSolidFull(w.TileAt(col, topRow)) || !isSolidFull(w.TileAt(col, botRow)) {
		return false
	}
	return isSolidFull(w.TileAt(col, topRow-1)) || isSolidFull(w.TileAt(col, botRow+1))
}

func (w *World) CollidesOneWay(r physics.Rect, prevBottom float64) (bool, float64) {
	c1 := int(math.Floor(r.X / 16))
	c2 := int(math.Floor((r.Right() - 0.01) / 16))
	r1 := int(math.Floor(prevBottom / 16))
	r2 := int(math.Floor(r.Bottom() / 16))
	for row := r1; row <= r2; row++ {
		for col := c1; col <= c2; col++ {
			if w.TileAt(col, row) == level.TileOneWay {
				topY := float64(row * 16)
				if prevBottom <= topY+3 && r.Bottom() >= topY {
					return true, topY
				}
			}
		}
	}
	return false, 0
}

func (w *World) CollidesMovingPlatform(r physics.Rect, prevBottom float64) *MovingPlatform {
	for _, mp := range w.MovingPlatforms {
		if r.Right() > mp.X+2 && r.X < mp.X+mp.W-2 {
			prevPlatTop := mp.Y - mp.DY
			if prevBottom <= prevPlatTop+6 && r.Bottom() >= mp.Y-2 {
				return mp
			}
		}
	}
	return nil
}

func (w *World) HasFloorBelow(x, y float64) bool {
	col := int(math.Floor(x / 16))
	row := int(math.Floor(y / 16))
	k := w.TileAt(col, row)
	return isSolidFull(k) || k == level.TileSlopeLeft || k == level.TileSlopeRight || k == level.TileOneWay
}

func (w *World) OnBlockHeadbutt(col, row int) {
	key := fmt.Sprintf("%d:%d", col, row)
	rb, ok := w.RelicBlocks[key]
	if !ok || rb.Used {
		return
	}
	rb.Used = true
	rb.BumpOffset = -1
	rb.BumpVel = -2.4
	px := float64(col * 16)
	py := float64(row*16) - 14

	switch rb.Drop {
	case level.DropCoin:
		w.CoinsGot++
		w.Score += 200
		w.VFX.Burst(px+8, py+4, 8, ui.ColGold, 2.0, 0.08)
		w.VFX.AddPopup(px+8, py, "+200", ui.ColGold)
		if w.Audio != nil {
			w.Audio.PlaySFX("coin")
		}
	default:
		w.Pickups = append(w.Pickups, &Pickup{Kind: rb.Drop, X: px + 1, Y: py, VY: -2.8})
		if w.Audio != nil {
			w.Audio.PlaySFX("powerup")
		}
	}
}

func (w *World) ActivePlayerBolts() int {
	n := 0
	for _, b := range w.Bolts {
		if b.Alive && b.FromPlayer {
			n++
		}
	}
	return n
}

func (w *World) Update(in input.State) {
	w.Tick++
	if w.ShakeTimer > 0 {
		w.ShakeTimer--
		if w.ShakeTimer == 0 {
			w.ShakeAmp = 0
		}
	}
	if w.HitStop > 0 {
		w.HitStop--
		return
	}
	w.Elapsed += 1.0 / float64(TPS)
	w.VFX.Update()

	for _, rb := range w.RelicBlocks {
		if rb.BumpOffset < 0 || rb.BumpVel != 0 {
			rb.BumpOffset += rb.BumpVel
			rb.BumpVel += 0.45
			if rb.BumpOffset >= 0 {
				rb.BumpOffset, rb.BumpVel = 0, 0
			}
		}
	}
	for _, mp := range w.MovingPlatforms {
		mp.Update()
	}
	for _, sp := range w.Springs {
		if sp.PopTimer > 0 {
			sp.PopTimer--
		}
	}

	// Player death / checkpoint respawn flow.
	if w.Player.Dead {
		w.Player.RespawnTimer--
		if w.Player.RespawnTimer <= 0 {
			w.respawnAtCheckpoint()
		}
		return
	}

	w.Player.Update(w, in)
	pBox := w.Player.Bounds()
	pHurt := w.Player.HurtBounds()

	// Pit fall or hazard tiles (Spikes / Lava).
	if w.Player.Y > float64(w.Stage.HeightRows*16)+12 {
		w.Player.HP = 0
		w.Player.Dead = true
		w.Player.RespawnTimer = 35
		if w.Audio != nil {
			w.Audio.PlaySFX("hurt")
		}
		return
	}
	if w.touchesHazard(pHurt) {
		dir := -1.0
		if !w.Player.FacingRight {
			dir = 1.0
		}
		w.Player.Damage(w, dir)
		if w.Player.Dead {
			return
		}
	}

	// Springs!
	for _, sp := range w.Springs {
		sr := physics.Rect{X: float64(sp.Col*16) + 1, Y: float64(sp.Row*16) + 4, W: 14, H: 12}
		if pBox.Intersects(sr) && w.Player.VY >= -1.0 {
			w.Player.VY = sp.Power
			w.Player.OnGround = false
			w.Player.AirJumpsLeft = 1
			w.Player.AirDashReady = true
			sp.PopTimer = 14
			w.VFX.Burst(sr.CenterX(), sr.Y, 8, ui.ColGold, 2.2, 0.06)
			if w.Audio != nil {
				w.Audio.PlaySFX("spring")
			}
		}
	}

	// Checkpoints!
	for _, cp := range w.Checkpoints {
		if cp.Activated {
			continue
		}
		cr := physics.Rect{X: float64(cp.Col * 16), Y: float64(cp.Row*16) - 8, W: 16, H: 24}
		if pBox.Intersects(cr) {
			cp.Activated = true
			w.CheckpointX = float64(cp.Col * 16)
			w.CheckpointY = float64(cp.Row * 16)
			w.VFX.Burst(cr.CenterX(), cr.Y+8, 12, ui.ColGreen, 2.2, 0.05)
			w.VFX.AddPopup(cr.CenterX(), cr.Y-4, "CHECKPOINT!", ui.ColGreen)
			if w.Audio != nil {
				w.Audio.PlaySFX("checkpoint")
			}
		}
	}

	// Collect Coins.
	for _, c := range w.Coins {
		if c.Collected {
			continue
		}
		cr := physics.Rect{X: float64(c.Col*16) + 2, Y: float64(c.Row*16) + 2, W: 12, H: 12}
		if pBox.Intersects(cr) {
			c.Collected = true
			w.CoinsGot++
			w.Score += 100
			w.VFX.Burst(cr.CenterX(), cr.CenterY(), 6, ui.ColGold, 1.6, 0.04)
			if w.Audio != nil {
				w.Audio.PlaySFX("coin")
			}
		}
	}

	// Collect 3 Star Relics.
	for _, st := range w.Stars {
		if st.Collected {
			continue
		}
		sr := physics.Rect{X: float64(st.Col*16) + 1, Y: float64(st.Row*16) + 1, W: 14, H: 14}
		if pBox.Intersects(sr) {
			st.Collected = true
			w.Score += 1000
			w.VFX.Burst(sr.CenterX(), sr.CenterY(), 16, ui.ColGold, 2.8, 0.04)
			w.VFX.AddPopup(sr.CenterX(), sr.Y-4, "STAR RELIC!", ui.ColGold)
			if w.Audio != nil {
				w.Audio.PlaySFX("star")
			}
		}
	}

	// Relic Pickups (Flame Relic / Heart).
	for _, pk := range w.Pickups {
		if pk.Collected {
			continue
		}
		pk.VY += 0.22
		pk.Y += pk.VY
		pr := physics.Rect{X: pk.X, Y: pk.Y, W: 14, H: 14}
		if hit, rect := w.CollidesSolidIgnoreSlopes(pr); hit && pk.VY > 0 {
			pk.Y = rect.Y - 14
			pk.VY = 0
		}
		if pBox.Intersects(physics.Rect{X: pk.X, Y: pk.Y, W: 14, H: 14}) {
			pk.Collected = true
			if pk.Kind == level.DropFlameRelic {
				w.Player.HasFlameRelic = true
				w.Score += 500
				w.VFX.AddPopup(pk.X+7, pk.Y-6, "FLAME RELIC!", color.RGBA{R: 255, G: 144, B: 56, A: 255})
			} else if pk.Kind == level.DropHeart {
				if w.Player.HP < w.Player.MaxHP {
					w.Player.HP++
				}
				w.Score += 300
				w.VFX.AddPopup(pk.X+7, pk.Y-6, "+1 HEART", ui.ColRed)
			}
			w.VFX.Burst(pk.X+7, pk.Y+7, 12, ui.ColGold, 2.2, 0.04)
			if w.Audio != nil {
				w.Audio.PlaySFX("powerup")
			}
		}
	}

	// Update Projectiles & Hits.
	bolts := w.Bolts[:0]
	for _, b := range w.Bolts {
		b.Update(w)
		if !b.Alive {
			continue
		}
		bb := b.Bounds()
		if b.FromPlayer {
			for _, e := range w.Enemies {
				if e.State != EnemyDead && bb.Intersects(e.Bounds()) {
					b.Alive = false
					e.State = EnemyDead
					w.Score += 250
					w.VFX.Burst(e.X+8, e.Y+8, 10, color.RGBA{R: 255, G: 138, B: 46, A: 255}, 2.4, 0.08)
					w.VFX.AddPopup(e.X+8, e.Y, "+250", ui.ColGold)
					if w.Audio != nil {
						w.Audio.PlaySFX("stomp")
					}
					break
				}
			}
			if b.Alive && w.BossActive && w.Boss != nil && w.Boss.Alive && bb.Intersects(w.Boss.Bounds()) {
				b.Alive = false
				w.Boss.TakeHit(w, 1)
			}
		} else if bb.Intersects(pHurt) {
			b.Alive = false
			dir := 1.0
			if b.VX < 0 {
				dir = -1.0
			}
			w.Player.Damage(w, dir)
		}
		if b.Alive {
			bolts = append(bolts, b)
		}
	}
	w.Bolts = bolts

	// Update Enemies, Spinning Shell Bowling, & Player Stomp Combos!
	for i, e := range w.Enemies {
		e.Update(w)
		if e.State == EnemyDead {
			continue
		}
		eb := e.Bounds()

		// Spinning shells bowl through other enemies!
		if e.State == EnemyShellSpin {
			for j, other := range w.Enemies {
				if i == j || other.State == EnemyDead {
					continue
				}
				if eb.Intersects(other.Bounds()) {
					other.State = EnemyDead
					w.Score += 400
					w.VFX.Burst(other.X+8, other.Y+8, 10, ui.ColGold, 2.4, 0.08)
					w.VFX.AddPopup(other.X+8, other.Y, "SHELL KO +400", ui.ColCyan)
					if w.Audio != nil {
						w.Audio.PlaySFX("stomp")
					}
				}
			}
		}

		// Kick a stationary beetle shell!
		if e.State == EnemyShellIdle {
			if !pBox.Intersects(eb) {
				continue
			}
			e.State = EnemyShellSpin
			e.ShellSafe = 14
			if w.Player.Bounds().CenterX() < eb.CenterX() {
				e.VX = 4.6
			} else {
				e.VX = -4.6
			}
			w.VFX.AddPopup(e.X+8, e.Y-4, "KICK!", ui.ColCyan)
			if w.Audio != nil {
				w.Audio.PlaySFX("shell_kick")
			}
			continue
		}

		// Stomp check uses generous top StompBounds so descending or apex landings reliably bounce!
		stompBox := e.StompBounds()
		if pBox.Intersects(stompBox) && w.Player.VY >= -0.35 && (pBox.Bottom()-math.Max(0, w.Player.VY)) <= stompBox.Y+stompBox.H*0.65 {
			w.Player.StompCombo++
			pts := 200 * w.Player.StompCombo
			w.Score += pts
			w.Player.VY = -5.4
			if in.JumpHeld {
				w.Player.VY = -6.3
			}
			w.Player.AirJumpsLeft = 1
			w.Player.AirDashReady = true
			w.HitStop = 2
			w.TriggerShake(3, 6)

			if e.Kind == "beetle" && e.State == EnemyWalk {
				e.State = EnemyShellIdle
				e.VX = 0
				w.VFX.AddPopup(e.X+8, e.Y-4, fmt.Sprintf("+%d", pts), ui.ColGold)
			} else {
				e.State = EnemyDead
				lbl := fmt.Sprintf("+%d", pts)
				if w.Player.StompCombo >= 2 {
					lbl = fmt.Sprintf("%dX +%d", w.Player.StompCombo, pts)
				}
				w.VFX.AddPopup(e.X+8, e.Y-4, lbl, ui.ColGold)
			}
			w.VFX.Burst(eb.CenterX(), eb.Y, 8, ui.ColWhite, 2.0, 0.08)
			if w.Audio != nil {
				w.Audio.PlaySFX("stomp")
			}
			continue
		}

		// Ignore briefly right after kicking shell.
		if e.State == EnemyShellSpin && e.ShellSafe > 0 {
			continue
		}
		// Damage requires overlapping the tight inset HurtBounds of both player and enemy!
		if !pHurt.Intersects(e.HurtBounds()) {
			continue
		}
		dir := 1.0
		if w.Player.X < e.X {
			dir = -1.0
		}
		w.Player.Damage(w, dir)
	}

	// Boss Arena activation & battle!
	if w.Stage.BossArena.Enabled && w.Boss != nil {
		if !w.BossActive && w.Player.X >= w.Stage.BossArena.TriggerX {
			w.BossActive = true
			w.VFX.AddPopup(w.Boss.X+16, w.Boss.Y-16, "OBSIDIAN GOLEM!", ui.ColRed)
			w.TriggerShake(5, 16)
		}
		if w.BossActive && w.Boss.Alive {
			w.Boss.Update(w)
			bb := w.Boss.Bounds()
			if pBox.Intersects(bb) && w.Player.VY >= -0.35 && (pBox.Bottom()-math.Max(0, w.Player.VY)) <= bb.Y+14 {
				w.Boss.TakeHit(w, 2)
				w.Player.VY = -6.2
				w.Player.AirJumpsLeft = 1
				w.Player.AirDashReady = true
			} else if pHurt.Intersects(physics.Rect{X: bb.X + 3, Y: bb.Y + 4, W: bb.W - 6, H: bb.H - 5}) {
				dir := 1.0
				if w.Player.X < w.Boss.X {
					dir = -1.0
				}
				w.Player.Damage(w, dir)
			}
		}
	}

	// Goal Portal check (in World 4, unlocked once Boss is defeated!).
	portalUnlocked := !w.Stage.BossArena.Enabled || (w.Boss != nil && !w.Boss.Alive)
	if portalUnlocked {
		pr := physics.Rect{X: float64(w.Stage.PortalCol * 16), Y: float64(w.Stage.PortalRow * 16), W: 24, H: 32}
		if pBox.Intersects(pr) {
			w.StageCleared = true
			w.Score += 1000
			if w.Audio != nil {
				w.Audio.PlaySFX("stage_clear")
			}
			return
		}
	}

	w.updateCamera()
}

func (w *World) touchesHazard(hr physics.Rect) bool {
	c1 := int(math.Floor(hr.X / 16))
	c2 := int(math.Floor(hr.Right() / 16))
	r1 := int(math.Floor(hr.Y / 16))
	r2 := int(math.Floor(hr.Bottom() / 16))
	for row := r1; row <= r2; row++ {
		for col := c1; col <= c2; col++ {
			k := w.TileAt(col, row)
			switch k {
			case level.TileSpike:
				// Match exact metal spike pixels (bottom 9px, narrow tips) — zero air-collision deaths!
				spikeBox := physics.Rect{X: float64(col*16) + 3, Y: float64(row*16) + 7, W: 10, H: 9}
				if hr.Intersects(spikeBox) {
					return true
				}
			case level.TileLava:
				lavaBox := physics.Rect{X: float64(col*16) + 1, Y: float64(row*16) + 5, W: 14, H: 11}
				if hr.Intersects(lavaBox) {
					return true
				}
			}
		}
	}
	return false
}

func (w *World) respawnAtCheckpoint() {
	w.Player.X = w.CheckpointX
	w.Player.Y = w.CheckpointY
	w.Player.VX = 0
	w.Player.VY = 0
	w.Player.HP = 3
	w.Player.Dead = false
	w.Player.RidingPlat = nil
	w.Player.InvulnTimer = 90
	w.Bolts = nil
	w.BossActive = false
	if w.Stage.BossArena.Enabled {
		w.Boss = NewBoss(w.Stage.BossArena.SpawnCol, w.Stage.BossArena.SpawnRow)
	}
	w.snapCamera()
}

func (w *World) snapCamera() {
	maxX := float64(w.Stage.WidthCols*16 - ScreenWidth)
	if maxX < 0 {
		maxX = 0
	}
	w.CameraX = physics.Clamp(w.Player.X-ScreenWidth*0.38, 0, maxX)
	maxY := float64(w.Stage.HeightRows*16 - ScreenHeight)
	if maxY < 0 {
		maxY = 0
	}
	w.CameraY = physics.Clamp(w.Player.Y-ScreenHeight*0.55, 0, maxY)
}

func (w *World) updateCamera() {
	maxX := float64(w.Stage.WidthCols*16 - ScreenWidth)
	if maxX < 0 {
		maxX = 0
	}
	// Smooth look-ahead in facing direction!
	look := 32.0
	if !w.Player.FacingRight {
		look = -32.0
	}
	targetX := w.Player.X + look - ScreenWidth*0.44
	if w.BossActive {
		targetX = float64(w.Stage.BossArena.MinCol * 16)
	}
	targetX = physics.Clamp(targetX, 0, maxX)
	w.CameraX += (targetX - w.CameraX) * 0.14

	maxY := float64(w.Stage.HeightRows*16 - ScreenHeight)
	if maxY < 0 {
		maxY = 0
	}
	targetY := physics.Clamp(w.Player.Y-ScreenHeight*0.56, 0, maxY)
	w.CameraY += (targetY - w.CameraY) * 0.12
}

func (w *World) StarsCollectedArray() [3]bool {
	var arr [3]bool
	for _, st := range w.Stars {
		if st.Collected && st.Index >= 0 && st.Index < 3 {
			arr[st.Index] = true
		}
	}
	return arr
}

// ExportActiveRun creates a lightweight JSON snapshot for saving into a save slot.
func (w *World) ExportActiveRun() *storage.ActiveRun {
	ar := &storage.ActiveRun{
		StageID:       w.Stage.ID,
		PlayerX:       w.Player.X,
		PlayerY:       w.Player.Y,
		HP:            w.Player.HP,
		HasFlameRelic: w.Player.HasFlameRelic,
		Score:         w.Score,
		Coins:         w.CoinsGot,
		Elapsed:       w.Elapsed,
		CheckpointX:   w.CheckpointX,
		CheckpointY:   w.CheckpointY,
		BossDefeated:  w.Boss != nil && !w.Boss.Alive,
	}
	for _, c := range w.Coins {
		if c.Collected {
			ar.TakenCoins = append(ar.TakenCoins, c.Key())
		}
	}
	for _, st := range w.Stars {
		if st.Collected {
			ar.TakenStars = append(ar.TakenStars, st.Index)
		}
	}
	for k, rb := range w.RelicBlocks {
		if rb.Used {
			ar.UsedBlocks = append(ar.UsedBlocks, k)
		}
	}
	return ar
}

// RestoreActiveRun applies a saved mid-stage snapshot cleanly onto this World.
func (w *World) RestoreActiveRun(ar *storage.ActiveRun) {
	if ar == nil {
		return
	}
	w.Player.X = ar.PlayerX
	w.Player.Y = ar.PlayerY
	if ar.HP > 0 {
		w.Player.HP = ar.HP
	}
	w.Player.HasFlameRelic = ar.HasFlameRelic
	w.Score = ar.Score
	w.CoinsGot = ar.Coins
	w.Elapsed = ar.Elapsed
	w.CheckpointX = ar.CheckpointX
	w.CheckpointY = ar.CheckpointY

	// Restore visual activated state for any reached checkpoints.
	for _, cp := range w.Checkpoints {
		if math.Abs(float64(cp.Col*16)-w.CheckpointX) < 4 {
			cp.Activated = true
		}
	}
	if ar.BossDefeated && w.Boss != nil {
		w.Boss.Alive = false
		w.Boss.HP = 0
	}

	coinSet := make(map[string]bool, len(ar.TakenCoins))
	for _, k := range ar.TakenCoins {
		coinSet[k] = true
	}
	for _, c := range w.Coins {
		if coinSet[c.Key()] {
			c.Collected = true
		}
	}
	starSet := make(map[int]bool, len(ar.TakenStars))
	for _, idx := range ar.TakenStars {
		starSet[idx] = true
	}
	for _, st := range w.Stars {
		if starSet[st.Index] {
			st.Collected = true
		}
	}
	for _, k := range ar.UsedBlocks {
		if rb, ok := w.RelicBlocks[k]; ok {
			rb.Used = true
		}
	}
	w.snapCamera()
}

// Draw renders parallax backdrop, tiles, slopes, props, entities, VFX, and screen shake.
func (w *World) Draw(screen *ebiten.Image) {
	shakeX, shakeY := 0.0, 0.0
	if w.ShakeTimer > 0 {
		shakeX = math.Sin(float64(w.Tick)*2.3) * w.ShakeAmp
		shakeY = math.Cos(float64(w.Tick)*2.9) * w.ShakeAmp * 0.6
	}
	camX := math.Round(w.CameraX + shakeX)
	camY := math.Round(w.CameraY + shakeY)

	// 1. Multi-layer parallax biome background.
	gfx.DrawParallax(screen, w.Stage.Biome, camX, ScreenWidth, ScreenHeight, w.Tick)

	if w.Atlas == nil {
		return
	}
	bt := w.Atlas.Tiles[w.Stage.Biome]

	// 2. Visible tile grid (culled tightly to viewport).
	c1 := int(math.Max(0, math.Floor(camX/16)-1))
	c2 := int(math.Min(float64(w.Stage.WidthCols-1), math.Ceil((camX+ScreenWidth)/16)+1))
	r1 := int(math.Max(0, math.Floor(camY/16)-1))
	r2 := int(math.Min(float64(w.Stage.HeightRows-1), math.Ceil((camY+ScreenHeight)/16)+1))

	for row := r1; row <= r2; row++ {
		for col := c1; col <= c2; col++ {
			k := w.Stage.Grid[row][col]
			if k == level.TileEmpty {
				continue
			}
			sx := float64(col*16) - camX
			sy := float64(row*16) - camY

			if k == level.TileLava {
				wave := float32(math.Sin(float64(w.Tick)*0.12+float64(col)*0.8) * 1.5)
				vector.FillRect(screen, float32(sx), float32(sy)+wave+2, 16, 16, color.RGBA{R: 236, G: 76, B: 28, A: 245}, false)
				vector.FillRect(screen, float32(sx), float32(sy)+wave+2, 16, 3, color.RGBA{R: 255, G: 214, B: 74, A: 255}, false)
				continue
			}

			var img *ebiten.Image
			switch k {
			case level.TileGroundTop:
				img = bt.GroundTop
			case level.TileGroundFill:
				img = bt.GroundFill
			case level.TileBrick:
				img = bt.Brick
			case level.TileSlopeRight:
				img = bt.SlopeRight
			case level.TileSlopeLeft:
				img = bt.SlopeLeft
			case level.TileOneWay:
				img = bt.OneWay
			case level.TileSpike:
				img = w.Atlas.Spike
			case level.TileRelicBlock:
				rb := w.RelicBlocks[fmt.Sprintf("%d:%d", col, row)]
				if rb != nil && rb.Used {
					img = w.Atlas.UsedBlock
				} else {
					img = w.Atlas.RelicBlock
				}
				if rb != nil {
					sy += rb.BumpOffset
				}
			}
			if img != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(sx, sy)
				screen.DrawImage(img, op)
			}
		}
	}

	// 3. Moving platforms.
	for _, mp := range w.MovingPlatforms {
		tiles := int(mp.W / 16)
		for i := 0; i < tiles; i++ {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(mp.X+float64(i*16)-camX, mp.Y-camY)
			screen.DrawImage(bt.MovingPlat, op)
		}
	}

	// 4. Springs & Checkpoints.
	for _, sp := range w.Springs {
		img := w.Atlas.SpringIdle
		if sp.PopTimer > 0 {
			img = w.Atlas.SpringPop
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(sp.Col*16)-camX, float64(sp.Row*16)-camY)
		screen.DrawImage(img, op)
	}
	for _, cp := range w.Checkpoints {
		img := w.Atlas.CheckOff
		if cp.Activated {
			img = w.Atlas.CheckOn
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(cp.Col*16)-camX, float64(cp.Row*16)-8-camY)
		screen.DrawImage(img, op)
	}

	// 5. Goal Portal.
	portalUnlocked := !w.Stage.BossArena.Enabled || (w.Boss != nil && !w.Boss.Alive)
	if portalUnlocked {
		pImg := w.Atlas.Portal[(w.Tick/10)%2]
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(w.Stage.PortalCol*16)-camX, float64(w.Stage.PortalRow*16)-camY)
		screen.DrawImage(pImg, op)
	}

	// 6. Coins, Star Relics, & Pickups.
	bob := math.Sin(float64(w.Tick)*0.10) * 2.0
	cImg := w.Atlas.Coin[(w.Tick/14)%2]
	for _, c := range w.Coins {
		if c.Collected {
			continue
		}
		sx := float64(c.Col*16) + 2 - camX
		if sx < -16 || sx > ScreenWidth+16 {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(sx, float64(c.Row*16)+2+bob-camY)
		screen.DrawImage(cImg, op)
	}
	for _, st := range w.Stars {
		if st.Collected {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(st.Col*16)+1-camX, float64(st.Row*16)+bob*1.3-camY)
		screen.DrawImage(w.Atlas.Star, op)
	}
	for _, pk := range w.Pickups {
		if pk.Collected {
			continue
		}
		img := w.Atlas.FlameRelic
		if pk.Kind == level.DropHeart {
			img = w.Atlas.HeartFull
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(pk.X-camX, pk.Y-camY)
		screen.DrawImage(img, op)
	}

	// 7. Enemies, Boss, Projectiles, VFX, & Pixel Knight!
	for _, e := range w.Enemies {
		e.Draw(screen, w.Atlas, camX, camY)
	}
	if w.BossActive && w.Boss != nil {
		w.Boss.Draw(screen, w.Atlas, camX, camY)
	}
	for _, b := range w.Bolts {
		b.Draw(screen, camX, camY)
	}
	w.VFX.Draw(screen, camX, camY)
	w.Player.Draw(screen, w.Atlas, camX, camY)
}
