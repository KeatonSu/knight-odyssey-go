package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/knight-odyssey-go/internal/gfx"
	"github.com/KeatonSu/knight-odyssey-go/internal/physics"
)

type EnemyState int

const (
	EnemyWalk EnemyState = iota
	EnemyShellIdle
	EnemyShellSpin
	EnemyDead
)

// Enemy represents Slime, Armored Beetle (with kickable shell!), and swooping Sky Bat.
type Enemy struct {
	Kind      string // "slime", "beetle", "bat"
	State     EnemyState
	X, Y      float64
	BaseY     float64
	VX, VY    float64
	W, H      float64
	AnimTick  int
	ShellSafe int // brief grace frames right after kicking a shell
}

func NewEnemy(kind string, col, row float64) *Enemy {
	x := col * 16
	y := row * 16
	e := &Enemy{
		Kind:  kind,
		State: EnemyWalk,
		X:     x,
		Y:     y,
		BaseY: y,
		W:     14,
		H:     12,
		VX:    -0.85,
	}
	if kind == "bat" {
		e.VX = -1.1
		e.H = 10
	}
	return e
}

func (e *Enemy) Bounds() physics.Rect {
	return physics.Rect{X: e.X + 1, Y: e.Y + 2, W: e.W, H: e.H}
}

// StompBounds is slightly generous vertically on top for reliable, satisfying enemy stomps.
func (e *Enemy) StompBounds() physics.Rect {
	return physics.Rect{X: e.X, Y: e.Y, W: e.W + 2, H: e.H + 2}
}

// HurtBounds is inset inside the sprite so grazing empty air corners mid-jump never causes unfair damage.
func (e *Enemy) HurtBounds() physics.Rect {
	return physics.Rect{X: e.X + 3.5, Y: e.Y + 4.5, W: e.W - 5, H: e.H - 4}
}

func (e *Enemy) Update(w *World) {
	if e.State == EnemyDead {
		return
	}
	e.AnimTick++
	if e.ShellSafe > 0 {
		e.ShellSafe--
	}

	// Only simulate enemies near the active viewport (keeps patrols fair).
	if math.Abs(e.X-w.CameraX-ScreenWidth*0.5) > ScreenWidth*1.3 && e.State != EnemyShellSpin {
		return
	}

	if e.Kind == "bat" {
		e.X += e.VX
		e.Y = e.BaseY + math.Sin(float64(e.AnimTick)*0.08)*18
		if hit, _ := w.CollidesSolidIgnoreSlopes(e.Bounds()); hit {
			e.VX = -e.VX
		}
		if e.X < 8 || e.X > float64(w.Stage.WidthCols*16-24) {
			e.VX = -e.VX
		}
		return
	}

	// Grounded enemies & spinning shells (with smooth 45-degree slope-crest step-up).
	if e.State != EnemyShellIdle {
		e.X += e.VX
		if hit, rect := w.CollidesSolidIgnoreSlopes(e.Bounds()); hit {
			lip := e.Bounds().Bottom() - rect.Y
			stepped := false
			if lip > 0 && lip <= 8 {
				testY := rect.Y - e.H - 2
				testBox := physics.Rect{X: e.X + 1, Y: testY + 2, W: e.W, H: e.H}
				if blocked, _ := w.CollidesSolidIgnoreSlopes(testBox); !blocked {
					e.Y = testY
					stepped = true
				}
			}
			if !stepped {
				if e.VX > 0 {
					e.X = rect.X - e.W - 1
				} else {
					e.X = rect.X + rect.W - 1
				}
				e.VX = -e.VX
				if e.State == EnemyShellSpin && w.Audio != nil {
					w.Audio.PlaySFX("stomp")
				}
			}
		}
	}

	e.VY += 0.30
	if e.VY > 5.8 {
		e.VY = 5.8
	}
	e.Y += e.VY

	onFloor := false
	if onSlope, surfY := w.SampleSlope(e.Bounds(), true); onSlope && e.VY >= 0 {
		e.Y = surfY - e.H - 2
		e.VY = 0
		onFloor = true
	} else if hit, rect := w.CollidesSolidIgnoreSlopes(e.Bounds()); hit {
		if e.VY > 0 {
			e.Y = rect.Y - e.H - 2
			e.VY = 0
			onFloor = true
		} else {
			e.Y = rect.Y + rect.H - 2
			e.VY = 0
		}
	}

	// Slimes & walking Beetles turn around at cliff edges so they patrol smartly!
	if onFloor && e.State == EnemyWalk {
		probeX := e.X + e.W + 3
		if e.VX < 0 {
			probeX = e.X - 3
		}
		if !w.HasFloorBelow(probeX, e.Y+e.H+6) {
			e.VX = -e.VX
		}
	}

	if e.Y > float64(w.Stage.HeightRows*16)+48 {
		e.State = EnemyDead
	}
}

func (e *Enemy) Draw(screen *ebiten.Image, atlas *gfx.Atlas, camX, camY float64) {
	if e.State == EnemyDead || atlas == nil {
		return
	}
	sx := e.X - camX
	if sx < -24 || sx > ScreenWidth+24 {
		return
	}
	var img *ebiten.Image
	frame := (e.AnimTick / 12) % 2
	switch e.Kind {
	case "slime":
		img = atlas.Slime[frame]
	case "beetle":
		if e.State == EnemyShellIdle || e.State == EnemyShellSpin {
			img = atlas.BeetleShell
		} else {
			img = atlas.Beetle[frame]
		}
	case "bat":
		img = atlas.Bat[frame]
	}
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if e.VX > 0 {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(img.Bounds().Dx()), 0)
	}
	op.GeoM.Translate(sx, e.Y-camY+2)
	screen.DrawImage(img, op)
}

// Projectile represents both Player Flame Bolts and Boss Magma Orbs.
type Projectile struct {
	FromPlayer bool
	X, Y       float64
	VX, VY     float64
	Alive      bool
	Age        int
	Col        color.RGBA
}

func (pr *Projectile) Bounds() physics.Rect {
	return physics.Rect{X: pr.X - 3, Y: pr.Y - 3, W: 6, H: 6}
}

func (pr *Projectile) Update(w *World) {
	if !pr.Alive {
		return
	}
	pr.Age++
	if pr.Age > 140 {
		pr.Alive = false
		return
	}
	pr.X += pr.VX
	if hit, _ := w.CollidesSolidIgnoreSlopes(pr.Bounds()); hit {
		pr.Alive = false
		w.VFX.Burst(pr.X, pr.Y, 5, pr.Col, 1.8, 0.08)
		return
	}
	if pr.FromPlayer {
		pr.VY += 0.24
		pr.Y += pr.VY
		if hit, rect := w.CollidesSolidIgnoreSlopes(pr.Bounds()); hit {
			if pr.VY > 0 {
				pr.Y = rect.Y - 3
				pr.VY = -3.2
			} else {
				pr.Alive = false
			}
		}
	} else {
		pr.Y += pr.VY
	}
}

func (pr *Projectile) Draw(screen *ebiten.Image, camX, camY float64) {
	if !pr.Alive {
		return
	}
	vector.FillCircle(screen, float32(pr.X-camX), float32(pr.Y-camY), 4, pr.Col, false)
	vector.FillCircle(screen, float32(pr.X-camX), float32(pr.Y-camY), 2, color.RGBA{R: 255, G: 248, B: 184, A: 255}, false)
}

// Boss is the World 4 Obsidian Golem multi-phase encounter!
type Boss struct {
	X, Y      float64
	VX, VY    float64
	W, H      float64
	HP        int
	MaxHP     int
	Alive     bool
	HurtFlash int
	Phase     int // 0=patrol, 1=leap, 2=volley
	Timer     int
	AnimTick  int
}

func NewBoss(col, row float64) *Boss {
	return &Boss{
		X:     col * 16,
		Y:     row * 16,
		W:     28,
		H:     24,
		HP:    8,
		MaxHP: 8,
		Alive: true,
		VX:    -1.1,
		Timer: 75,
	}
}

func (b *Boss) Bounds() physics.Rect {
	return physics.Rect{X: b.X + 4, Y: b.Y + 4, W: b.W, H: b.H}
}

func (b *Boss) TakeHit(w *World, dmg int) {
	if !b.Alive || b.HurtFlash > 0 {
		return
	}
	b.HP -= dmg
	b.HurtFlash = 22
	w.HitStop = 5
	w.TriggerShake(7, 14)
	w.VFX.Burst(b.X+18, b.Y+14, 14, color.RGBA{R: 255, G: 184, B: 64, A: 255}, 3.0, 0.10)
	if w.Audio != nil {
		w.Audio.PlaySFX("boss_hit")
	}
	if b.HP <= 0 {
		b.HP = 0
		b.Alive = false
		w.Score += 5000
		w.VFX.Burst(b.X+18, b.Y+14, 32, color.RGBA{R: 255, G: 214, B: 74, A: 255}, 4.2, 0.08)
		w.VFX.AddPopup(b.X+18, b.Y, "BOSS DEFEATED +5000!", color.RGBA{R: 255, G: 224, B: 82, A: 255})
		if w.Audio != nil {
			w.Audio.PlaySFX("stage_clear")
		}
	}
}

func (b *Boss) Update(w *World) {
	if !b.Alive {
		return
	}
	b.AnimTick++
	if b.HurtFlash > 0 {
		b.HurtFlash--
	}

	// Enrage speed boost under 50% HP!
	enraged := b.HP <= b.MaxHP/2
	spd := 1.15
	if enraged {
		spd = 1.65
	}

	b.Timer--
	switch b.Phase {
	case 0: // Stalk toward Knight
		if w.Player.X < b.X {
			b.VX = -spd
		} else {
			b.VX = spd
		}
		if b.Timer <= 0 {
			b.Phase = 1
			b.VY = -6.6
			b.Timer = 80
		}
	case 1: // High Magma Leap!
		if b.Timer <= 0 {
			b.Phase = 2
			b.Timer = 65
			b.VX = 0
		}
	case 2: // Launch Twin Magma Orbs
		if b.Timer == 40 || (enraged && b.Timer == 20) {
			dir := -1.0
			if w.Player.X > b.X {
				dir = 1.0
			}
			w.Bolts = append(w.Bolts,
				&Projectile{FromPlayer: false, X: b.X + 16, Y: b.Y + 14, VX: dir * 2.8, VY: -0.6, Alive: true, Col: color.RGBA{R: 255, G: 84, B: 42, A: 255}},
				&Projectile{FromPlayer: false, X: b.X + 16, Y: b.Y + 14, VX: dir * 2.2, VY: 0.4, Alive: true, Col: color.RGBA{R: 255, G: 148, B: 42, A: 255}},
			)
			if w.Audio != nil {
				w.Audio.PlaySFX("bolt")
			}
		}
		if b.Timer <= 0 {
			b.Phase = 0
			b.Timer = 85
		}
	}

	// Movement + Arena clamping.
	b.X += b.VX
	minX := float64(w.Stage.BossArena.MinCol*16) + 8
	maxX := float64((w.Stage.BossArena.MaxCol-2)*16) - b.W
	if b.X < minX {
		b.X = minX
		b.VX = math.Abs(b.VX)
	}
	if b.X > maxX {
		b.X = maxX
		b.VX = -math.Abs(b.VX)
	}

	prevVY := b.VY
	b.VY += 0.28
	if b.VY > 6.5 {
		b.VY = 6.5
	}
	b.Y += b.VY

	floorY := float64(14*16) - 28
	if b.Y >= floorY {
		b.Y = floorY
		if prevVY > 3.5 && b.Phase == 1 {
			// Ground slam shockwave!
			w.TriggerShake(5, 10)
			w.VFX.Burst(b.X+16, b.Y+26, 12, color.RGBA{R: 255, G: 144, B: 52, A: 255}, 2.6, 0.08)
			w.Bolts = append(w.Bolts,
				&Projectile{FromPlayer: false, X: b.X + 8, Y: b.Y + 22, VX: -2.4, VY: 0, Alive: true, Col: color.RGBA{R: 255, G: 112, B: 38, A: 255}},
				&Projectile{FromPlayer: false, X: b.X + 24, Y: b.Y + 22, VX: 2.4, VY: 0, Alive: true, Col: color.RGBA{R: 255, G: 112, B: 38, A: 255}},
			)
			b.VX = 0
			b.Phase = 2
			b.Timer = 50
		}
		b.VY = 0
	}
}

func (b *Boss) Draw(screen *ebiten.Image, atlas *gfx.Atlas, camX, camY float64) {
	if !b.Alive || atlas == nil {
		return
	}
	img := atlas.Boss[(b.AnimTick/14)%2]
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(1.45, 1.45)
	op.GeoM.Translate(b.X-camX, b.Y-camY)
	if b.HurtFlash > 0 && (b.HurtFlash/3)%2 == 0 {
		op.ColorScale.Scale(2.0, 2.0, 2.0, 1)
	} else if b.HP <= b.MaxHP/2 {
		op.ColorScale.Scale(1.3, 0.85, 0.85, 1)
	}
	screen.DrawImage(img, op)
}
