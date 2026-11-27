package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/KeatonSu/knight-odyssey-go/internal/gfx"
	"github.com/KeatonSu/knight-odyssey-go/internal/input"
	"github.com/KeatonSu/knight-odyssey-go/internal/physics"
)

func sinStd(x float64) float64 { return math.Sin(x) }
func cosStd(x float64) float64 { return math.Cos(x) }

const (
	ScreenWidth  = 480
	ScreenHeight = 270
	TPS          = 60

	playerMaxSpeed  = 2.65
	playerAccel     = 0.30
	playerAirAccel  = 0.22
	playerFriction  = 0.26
	playerJumpVel   = -6.10
	playerDblJumpV  = -5.50
	playerWallJumpX = 3.0
	playerWallJumpY = -5.6
	playerHoldGrav  = 0.21
	playerNormGrav  = 0.34
	playerCutGrav   = 0.56
	playerMaxFall   = 6.4
	playerSlideFall = 2.15

	dashSpeed     = 5.6
	dashDuration  = 9
	dashCooldown  = 28
	coyoteMax     = 7
	jumpBufferMax = 7
)

// Player is the Pixel Knight with double-jump, air/ground dash, wall-jump, slopes, and flame bolts.
type Player struct {
	X, Y         float64
	VX, VY       float64
	W, H         float64
	FacingRight  bool
	OnGround     bool
	OnSlope      bool
	OnOneWay     bool
	DropThrough  int
	RidingPlat   *MovingPlatform
	WallSlideDir int // -1 left wall, +1 right wall, 0 none
	WallJumpLock int // brief horizontal momentum lock right after a wall jump

	HP            int
	MaxHP         int
	HasFlameRelic bool
	AirJumpsLeft  int
	DashTimer     int
	DashCD        int
	DashDir       float64
	AirDashReady  bool

	CoyoteTimer  int
	JumpBuffer   int
	InvulnTimer  int
	BoltCD       int
	StompCombo   int
	AnimTick     int
	WalkFrame    int
	HurtKnock    int
	Dead         bool
	RespawnTimer int
}

func NewPlayer(x, y float64) *Player {
	return &Player{
		X:            x,
		Y:            y,
		W:            12,
		H:            15,
		FacingRight:  true,
		HP:           3,
		MaxHP:        5,
		AirJumpsLeft: 1,
		AirDashReady: true,
	}
}

func (p *Player) Bounds() physics.Rect {
	return physics.Rect{X: p.X + 2, Y: p.Y + 1, W: p.W, H: p.H}
}

// HurtBounds is slightly inset from the visual sprite so near-misses in mid-air feel fair.
func (p *Player) HurtBounds() physics.Rect {
	return physics.Rect{X: p.X + 3.5, Y: p.Y + 2.5, W: p.W - 3, H: p.H - 3}
}

func (p *Player) Damage(w *World, knockDir float64) {
	if p.InvulnTimer > 0 || p.Dead || p.DashTimer > 0 {
		return
	}
	p.HP--
	p.InvulnTimer = 85
	p.HurtKnock = 6
	p.VX = knockDir * 2.0
	p.VY = -3.4
	p.RidingPlat = nil
	p.StompCombo = 0
	w.TriggerShake(6, 12)
	w.HitStop = 4
	w.VFX.Burst(p.X+8, p.Y+8, 10, color.RGBA{R: 255, G: 100, B: 100, A: 255}, 2.4, 0.12)
	if w.Audio != nil {
		w.Audio.PlaySFX("hurt")
	}
	if p.HP <= 0 {
		p.Dead = true
		p.RespawnTimer = 45
	}
}

func (p *Player) Update(w *World, in input.State) {
	p.AnimTick++
	if p.InvulnTimer > 0 {
		p.InvulnTimer--
	}
	if p.DashCD > 0 {
		p.DashCD--
	}
	if p.BoltCD > 0 {
		p.BoltCD--
	}
	if p.HurtKnock > 0 {
		p.HurtKnock--
	}
	if p.WallJumpLock > 0 {
		p.WallJumpLock--
	}
	if p.DropThrough > 0 {
		p.DropThrough--
	}

	// Carry player seamlessly with the moving platform they were riding (handles downward & diagonal lifts cleanly).
	if p.RidingPlat != nil {
		mp := p.RidingPlat
		p.X += mp.DX
		p.clampHorizontalBounds(w)
		if hit, rect := w.CollidesSolidIgnoreSlopes(p.Bounds()); hit {
			if mp.DX > 0 {
				p.X = rect.X - p.W - 2
			} else if mp.DX < 0 {
				p.X = rect.X + rect.W - 2
			}
		}
		p.Y += mp.DY
		if hit, rect := w.CollidesSolidIgnoreSlopes(p.Bounds()); hit {
			if mp.DY < 0 {
				p.Y = rect.Y + rect.H - 1
			} else if mp.DY > 0 {
				p.Y = rect.Y - p.H - 1
			}
		}
	}

	// Dash trigger (ground or mid-air!).
	if in.DashPressed && p.DashTimer == 0 && p.DashCD == 0 && (p.OnGround || p.AirDashReady) {
		p.DashTimer = dashDuration
		p.DashCD = dashCooldown
		if !p.OnGround {
			p.AirDashReady = false
		}
		dir := 1.0
		if !p.FacingRight {
			dir = -1.0
		}
		if in.Left && !in.Right {
			dir = -1.0
			p.FacingRight = false
		} else if in.Right && !in.Left {
			dir = 1.0
			p.FacingRight = true
		}
		p.DashDir = dir
		p.VX = dir * dashSpeed
		p.VY = 0
		p.WallSlideDir = 0
		w.TriggerShake(2.5, 6)
		w.VFX.Burst(p.X+8, p.Y+10, 6, color.RGBA{R: 102, G: 236, B: 255, A: 255}, 1.8, 0.02)
		if w.Audio != nil {
			w.Audio.PlaySFX("dash")
		}
	}

	// Arcane Flame Bolt attack.
	if in.AttackPress && p.HasFlameRelic && p.BoltCD == 0 && w.ActivePlayerBolts() < 3 {
		dir := 1.0
		bx := p.X + 12
		if !p.FacingRight {
			dir = -1.0
			bx = p.X - 4
		}
		w.Bolts = append(w.Bolts, &Projectile{
			FromPlayer: true,
			X:          bx,
			Y:          p.Y + 6,
			VX:         dir * 5.2,
			VY:         0.2,
			Alive:      true,
			Col:        color.RGBA{R: 255, G: 132, B: 42, A: 255},
		})
		p.BoltCD = 14
		if w.Audio != nil {
			w.Audio.PlaySFX("bolt")
		}
	}

	// Jump buffering & coyote timer.
	if p.OnGround {
		p.CoyoteTimer = coyoteMax
		p.AirJumpsLeft = 1
		p.AirDashReady = true
		p.StompCombo = 0
	} else if p.CoyoteTimer > 0 {
		p.CoyoteTimer--
	}
	if in.JumpPressed {
		p.JumpBuffer = jumpBufferMax
	} else if p.JumpBuffer > 0 {
		p.JumpBuffer--
	}

	if p.DashTimer > 0 {
		p.DashTimer--
		p.VX = p.DashDir * dashSpeed
		p.VY = 0
		if w.Atlas != nil && p.DashTimer%2 == 0 {
			col := color.RGBA{R: 92, G: 214, B: 255, A: 255}
			if p.HasFlameRelic {
				col = color.RGBA{R: 255, G: 158, B: 64, A: 255}
			}
			w.VFX.AddAfterimage(p.X, p.Y, p.FacingRight, w.Atlas.KnightDash, col)
		}
	} else {
		// Horizontal steering (briefly paused only during knockback or wall-jump kick).
		if p.HurtKnock == 0 && p.WallJumpLock == 0 {
			acc := playerAccel
			if !p.OnGround {
				acc = playerAirAccel
			}
			if in.Right && !in.Left {
				p.FacingRight = true
				p.VX = physics.Approach(p.VX, playerMaxSpeed, acc)
			} else if in.Left && !in.Right {
				p.FacingRight = false
				p.VX = physics.Approach(p.VX, -playerMaxSpeed, acc)
			} else if p.OnGround {
				p.VX = physics.Approach(p.VX, 0, playerFriction)
			} else {
				p.VX = physics.Approach(p.VX, 0, playerAirAccel*0.35)
			}
		}

		// Drop smoothly through a one-way bridge when pressing Down + Jump!
		if in.Down && in.JumpPressed && p.OnOneWay && p.OnGround {
			p.DropThrough = 10
			p.Y += 2
			p.OnGround = false
			p.OnOneWay = false
			p.RidingPlat = nil
			p.CoyoteTimer = 0
			p.JumpBuffer = 0
		}

		// Jump execution: Ground/Coyote -> Wall Jump (only when actively sliding on a tall wall) -> Double Jump!
		if p.JumpBuffer > 0 {
			if p.CoyoteTimer > 0 {
				p.VY = playerJumpVel
				p.OnGround = false
				p.OnSlope = false
				p.OnOneWay = false
				p.RidingPlat = nil
				p.WallSlideDir = 0
				p.CoyoteTimer = 0
				p.JumpBuffer = 0
				w.VFX.Burst(p.X+8, p.Y+15, 5, color.RGBA{R: 230, G: 235, B: 245, A: 200}, 1.2, 0.04)
				if w.Audio != nil {
					w.Audio.PlaySFX("jump")
				}
			} else if p.WallSlideDir != 0 {
				p.VX = float64(-p.WallSlideDir) * playerWallJumpX
				p.VY = playerWallJumpY
				p.FacingRight = p.WallSlideDir < 0
				p.WallJumpLock = 6
				p.WallSlideDir = 0
				p.RidingPlat = nil
				p.JumpBuffer = 0
				p.AirJumpsLeft = 1
				p.AirDashReady = true
				w.VFX.Burst(p.X+8, p.Y+8, 6, color.RGBA{R: 220, G: 232, B: 255, A: 220}, 1.5, 0.05)
				if w.Audio != nil {
					w.Audio.PlaySFX("jump")
				}
			} else if p.AirJumpsLeft > 0 {
				p.VY = playerDblJumpV
				p.AirJumpsLeft--
				p.RidingPlat = nil
				p.JumpBuffer = 0
				w.VFX.Burst(p.X+8, p.Y+14, 8, color.RGBA{R: 162, G: 236, B: 255, A: 240}, 1.7, 0.03)
				if w.Audio != nil {
					w.Audio.PlaySFX("double_jump")
				}
			}
		}

		// Gravity with variable jump height & crisp non-sticky wall-slide cap.
		grav := playerNormGrav
		if p.VY < 0 {
			if in.JumpHeld {
				grav = playerHoldGrav
			} else {
				grav = playerCutGrav
			}
		}
		p.VY += grav
		maxFall := playerMaxFall
		if p.WallSlideDir != 0 && p.VY > 0 {
			maxFall = playerSlideFall
			if p.AnimTick%7 == 0 {
				w.VFX.Burst(p.X+8+float64(p.WallSlideDir)*6, p.Y+10, 1, color.RGBA{R: 210, G: 220, B: 240, A: 180}, 0.5, 0.05)
			}
		}
		if p.VY > maxFall {
			p.VY = maxFall
		}
	}

	// ---- Horizontal resolution (with smooth slope crest step-up & ledge-lip forgiveness!) ----
	wasOnGround := p.OnGround
	wasOnSlope := p.OnSlope
	p.X += p.VX
	p.clampHorizontalBounds(w)

	if hit, rect := w.CollidesSolidIgnoreSlopes(p.Bounds()); hit {
		b := p.Bounds()
		lipOverlap := b.Bottom() - rect.Y

		// 1) Smoothly step onto flat ground at the top of a 45-degree slope (or forgiving 5px ledge lip when jumping forward).
		maxStep := 5.0
		if wasOnSlope {
			maxStep = 9.0
		}
		stepped := false
		if lipOverlap > 0 && lipOverlap <= maxStep && p.VY >= -2.5 {
			testY := rect.Y - p.H - 1
			testBox := physics.Rect{X: p.X + 2, Y: testY + 1, W: p.W, H: p.H}
			if blocked, _ := w.CollidesSolidIgnoreSlopes(testBox); !blocked {
				p.Y = testY
				if p.VY > 0 {
					p.VY = 0
				}
				stepped = true
			}
		}

		if !stepped {
			if p.VX > 0 {
				p.X = rect.X - p.W - 2
			} else if p.VX < 0 {
				p.X = rect.X + rect.W - 2
			}
			p.VX = 0
		}
	}

	// ---- Vertical resolution (Slopes -> Solid tiles + Ceiling Corner Nudge -> One-Way -> Moving Platforms) ----
	prevBottom := p.Bounds().Bottom()
	p.Y += p.VY
	if p.Y < 0 {
		p.Y = 0
		if p.VY < 0 {
			p.VY = 0
		}
	}

	p.OnGround = false
	p.OnSlope = false
	p.OnOneWay = false
	p.RidingPlat = nil

	// 1. Check 45-degree slopes strictly when not rising (never snatches you back down mid-jump!).
	if p.VY >= 0 {
		if onSlope, surfY := w.SampleSlope(p.Bounds(), wasOnGround); onSlope {
			p.Y = surfY - p.H - 1
			p.VY = 0
			p.OnGround = true
			p.OnSlope = true
		}
	}

	// 2. Solid full tiles (floors, bricks, relic blocks).
	if !p.OnSlope {
		if p.VY >= 0 {
			if hit, rect := w.CollidesSolidIgnoreSlopes(p.Bounds()); hit {
				p.Y = rect.Y - p.H - 1
				p.VY = 0
				p.OnGround = true
			}
		} else {
			if hit, rect, col, row := w.CollidesCeilingTile(p.Bounds()); hit {
				// Ceiling corner nudge: if barely grazing a block corner (<= 4.5px), slide around cleanly!
				b := p.Bounds()
				nudged := false
				if b.Right()-rect.X <= 4.5 && b.X < rect.X {
					testX := rect.X - p.W - 2.1
					if ok, _ := w.CollidesSolidIgnoreSlopes(physics.Rect{X: testX + 2, Y: p.Y + 1, W: p.W, H: p.H}); !ok {
						p.X = testX
						nudged = true
					}
				} else if rect.Right()-b.X <= 4.5 && b.Right() > rect.Right() {
					testX := rect.Right() - 1.9
					if ok, _ := w.CollidesSolidIgnoreSlopes(physics.Rect{X: testX + 2, Y: p.Y + 1, W: p.W, H: p.H}); !ok {
						p.X = testX
						nudged = true
					}
				}
				if !nudged {
					p.Y = rect.Y + rect.H - 1
					p.VY = 0
					w.OnBlockHeadbutt(col, row)
				}
			}
		}
	}

	// 3. One-way platforms (respects DropThrough timer!).
	if !p.OnGround && p.VY >= 0 && p.DropThrough == 0 {
		if hit, topY := w.CollidesOneWay(p.Bounds(), prevBottom); hit {
			p.Y = topY - p.H - 1
			p.VY = 0
			p.OnGround = true
			p.OnOneWay = true
		}
	}

	// 4. Moving platforms (attach RidingPlat so next tick carries DX/DY seamlessly!).
	if !p.OnGround && p.VY >= 0 {
		if mp := w.CollidesMovingPlatform(p.Bounds(), prevBottom); mp != nil {
			p.Y = mp.Y - p.H - 1
			p.VY = 0
			p.OnGround = true
			p.RidingPlat = mp
		}
	}

	// ---- Recompute Wall-Slide state AFTER movement resolution ----
	// Only activate when falling downward AND pressing into a genuine tall vertical wall (not a 1-tile brick or ledge lip!).
	p.WallSlideDir = 0
	if !p.OnGround && p.VY > 0.6 && p.DashTimer == 0 {
		if in.Right && !in.Left && w.HasTallWall(p.Bounds(), 1) {
			p.WallSlideDir = 1
		} else if in.Left && !in.Right && w.HasTallWall(p.Bounds(), -1) {
			p.WallSlideDir = -1
		}
	}

	// Animation frame progression.
	if p.OnGround && math.Abs(p.VX) > 0.2 {
		if p.AnimTick%6 == 0 {
			p.WalkFrame = (p.WalkFrame + 1) % 4
		}
	} else {
		p.WalkFrame = 0
	}
}

func (p *Player) clampHorizontalBounds(w *World) {
	minX := 0.0
	maxX := float64(w.Stage.WidthCols*16) - p.W - 4
	if w.BossActive {
		minX = float64(w.Stage.BossArena.MinCol * 16)
		maxX = float64((w.Stage.BossArena.MaxCol-1)*16) - p.W - 4
	}
	if p.X < minX {
		p.X = minX
		if p.VX < 0 {
			p.VX = 0
		}
	}
	if p.X > maxX {
		p.X = maxX
		if p.VX > 0 {
			p.VX = 0
		}
	}
}

func (p *Player) Draw(screen *ebiten.Image, atlas *gfx.Atlas, camX, camY float64) {
	if p.Dead {
		return
	}
	if p.InvulnTimer > 0 && (p.InvulnTimer/4)%2 == 0 {
		return
	}
	if atlas == nil {
		return
	}

	var img *ebiten.Image
	switch {
	case p.DashTimer > 0:
		img = atlas.KnightDash
	case p.WallSlideDir != 0:
		img = atlas.KnightSlide
	case !p.OnGround && p.VY < 0:
		img = atlas.KnightJump
	case !p.OnGround:
		img = atlas.KnightFall
	case math.Abs(p.VX) > 0.2:
		img = atlas.KnightRun[p.WalkFrame%4]
	default:
		img = atlas.KnightIdle
	}
	if img == nil {
		return
	}

	op := &ebiten.DrawImageOptions{}
	if !p.FacingRight {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(img.Bounds().Dx()), 0)
	}
	op.GeoM.Translate(p.X-camX, p.Y-camY)
	if p.HasFlameRelic {
		op.ColorScale.Scale(1.25, 1.02, 0.82, 1)
	}
	screen.DrawImage(img, op)
}
