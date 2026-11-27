package game

import (
	"testing"

	"github.com/KeatonSu/knight-odyssey-go/internal/config"
	"github.com/KeatonSu/knight-odyssey-go/internal/input"
	"github.com/KeatonSu/knight-odyssey-go/internal/level"
	"github.com/KeatonSu/knight-odyssey-go/internal/physics"
)

func TestAllFourStagesValid(t *testing.T) {
	cfg := config.Default()
	for id := 1; id <= level.TotalStages; id++ {
		st := level.GetStage(id)
		if st == nil || st.ID != id {
			t.Fatalf("stage %d invalid", id)
		}
		if len(st.Stars) != 3 {
			t.Errorf("stage %d should have 3 Star Relics, got %d", id, len(st.Stars))
		}
		w := NewWorld(st, nil, nil, &cfg)
		for i := 0; i < 15; i++ {
			w.Update(input.State{})
		}
		if !w.Player.OnGround {
			t.Errorf("stage %d spawn did not settle onto ground (y=%.1f)", id, w.Player.Y)
		}
	}
}

func TestDoubleJumpDashAndSlopeWalk(t *testing.T) {
	cfg := config.Default()
	w := NewWorld(level.GetStage(1), nil, nil, &cfg)
	for i := 0; i < 10; i++ {
		w.Update(input.State{})
	}
	baseY := w.Player.Y

	// First jump.
	w.Update(input.State{JumpPressed: true, JumpHeld: true})
	for i := 0; i < 10; i++ {
		w.Update(input.State{JumpHeld: true})
	}
	firstJumpY := w.Player.Y
	if firstJumpY >= baseY-25 {
		t.Fatalf("first jump failed: baseY=%.1f now=%.1f", baseY, firstJumpY)
	}

	// Mid-air Double Jump!
	if w.Player.AirJumpsLeft != 1 {
		t.Fatalf("expected 1 air jump remaining, got %d", w.Player.AirJumpsLeft)
	}
	w.Update(input.State{JumpPressed: true, JumpHeld: true})
	if w.Player.AirJumpsLeft != 0 {
		t.Errorf("expected air jump consumed")
	}

	// Mid-air Dash!
	dashStartX := w.Player.X
	w.Update(input.State{DashPressed: true, Right: true})
	for i := 0; i < 8; i++ {
		w.Update(input.State{Right: true})
	}
	if w.Player.X < dashStartX+30 {
		t.Errorf("expected dash burst to move >=30px, moved %.1f", w.Player.X-dashStartX)
	}

	// Verify 45-degree slope math rises smoothly from left to right.
	yLeft := physics.SlopeSurfaceY(160, 192, 16, 160, true)
	yMid := physics.SlopeSurfaceY(160, 192, 16, 168, true)
	yRight := physics.SlopeSurfaceY(160, 192, 16, 176, true)
	if !(yLeft > yMid && yMid > yRight) {
		t.Errorf("slope right surface should decrease Y left-to-right: %.1f, %.1f, %.1f", yLeft, yMid, yRight)
	}
}

func TestMovingPlatformCarriesPlayer(t *testing.T) {
	cfg := config.Default()
	w := NewWorld(level.GetStage(1), nil, nil, &cfg)
	mp := w.MovingPlatforms[0]
	w.Player.X = mp.X + 12
	w.Player.Y = mp.Y - w.Player.H - 1
	w.Player.VY = 0.5

	startX := w.Player.X
	for i := 0; i < 20; i++ {
		w.Update(input.State{})
	}
	if w.Player.X <= startX+3 {
		t.Errorf("expected moving platform to carry player horizontally: start=%.2f now=%.2f", startX, w.Player.X)
	}
}

func TestBeetleShellKickAndBossDefeat(t *testing.T) {
	cfg := config.Default()
	w := NewWorld(level.GetStage(1), nil, nil, &cfg)
	beetle := NewEnemy("beetle", 10, 13)
	w.Enemies = []*Enemy{beetle}

	// Stomp beetle -> turns into stationary shell.
	w.Player.X = beetle.X
	w.Player.Y = beetle.Y - 14
	w.Player.VY = 3.5
	w.Update(input.State{})
	if beetle.State != EnemyShellIdle {
		t.Fatalf("expected stomped beetle to enter EnemyShellIdle, got %v", beetle.State)
	}

	// Clear stomp hit-stop, then touch shell from left -> kicks right at high speed!
	w.HitStop = 0
	w.Player.X = beetle.X - 6
	w.Player.Y = beetle.Y
	w.Player.VY = 0
	w.Update(input.State{})
	if beetle.State != EnemyShellSpin || beetle.VX <= 3.0 {
		t.Errorf("expected shell to spin rightward, got state=%v vx=%.2f", beetle.State, beetle.VX)
	}

	// Verify World 4 Boss takes damage & unlocks portal when HP reaches 0.
	w4 := NewWorld(level.GetStage(4), nil, nil, &cfg)
	w4.BossActive = true
	for w4.Boss.Alive {
		w4.Boss.HurtFlash = 0
		w4.Boss.TakeHit(w4, 2)
	}
	if w4.Boss.Alive || w4.Score < 5000 {
		t.Errorf("expected Boss defeated with +5000 score, alive=%v score=%d", w4.Boss.Alive, w4.Score)
	}
}

func TestActiveRunSaveAndRestore(t *testing.T) {
	cfg := config.Default()
	w := NewWorld(level.GetStage(2), nil, nil, &cfg)
	w.Player.X = 420
	w.Player.Y = 180
	w.Player.HP = 4
	w.Player.HasFlameRelic = true
	w.Score = 3250
	w.Stars[0].Collected = true
	snap := w.ExportActiveRun()

	w2 := NewWorld(level.GetStage(2), nil, nil, &cfg)
	w2.RestoreActiveRun(snap)
	if w2.Player.X != 420 || w2.Player.HP != 4 || !w2.Player.HasFlameRelic || !w2.Stars[0].Collected {
		t.Errorf("snapshot restore mismatch: x=%.1f hp=%d flame=%v star0=%v", w2.Player.X, w2.Player.HP, w2.Player.HasFlameRelic, w2.Stars[0].Collected)
	}
}
