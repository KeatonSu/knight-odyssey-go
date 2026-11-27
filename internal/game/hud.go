package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/knight-odyssey-go/internal/ui"
)

// DrawHUD renders the sleek indie-game top HUD, dash readiness bar, stars, timer, and Boss HP bar.
func DrawHUD(screen *ebiten.Image, w *World) {
	if w == nil || w.Atlas == nil {
		return
	}

	// Top translucent strip for readability against bright skies.
	vector.FillRect(screen, 0, 0, ScreenWidth, 24, color.RGBA{R: 12, G: 15, B: 26, A: 170}, false)
	vector.FillRect(screen, 0, 24, ScreenWidth, 1, color.RGBA{R: 92, G: 112, B: 156, A: 120}, false)

	// 1. Hearts (HP)
	for i := 0; i < w.Player.MaxHP; i++ {
		if i >= 3 && i >= w.Player.HP {
			break
		}
		img := w.Atlas.HeartEmpty
		if i < w.Player.HP {
			img = w.Atlas.HeartFull
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(8+i*13), 7)
		screen.DrawImage(img, op)
	}

	// 2. Dash readiness mini-bar & Flame Relic icon
	dashX := float32(78)
	vector.FillRect(screen, dashX, 9, 28, 6, color.RGBA{R: 32, G: 38, B: 58, A: 255}, false)
	readyFrac := 1.0 - float32(w.Player.DashCD)/float32(dashCooldown)
	if readyFrac < 0 {
		readyFrac = 0
	}
	barCol := ui.ColCyan
	if readyFrac < 1.0 {
		barCol = ui.ColMuted
	}
	vector.FillRect(screen, dashX+1, 10, 26*readyFrac, 4, barCol, false)
	ui.DrawText(screen, "DASH", float64(dashX), 2, 1, ui.ColMuted)

	if w.Player.HasFlameRelic {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(0.9, 0.9)
		op.GeoM.Translate(112, 5)
		screen.DrawImage(w.Atlas.FlameRelic, op)
	}

	// 3. Stage Name + 3 Star Relics center-left
	ui.DrawTextCentered(screen, fmt.Sprintf("%s: %s", w.Stage.Name, w.Stage.Subtitle), ScreenWidth*0.5, 4, 1, ui.ColWhite)
	stars := w.StarsCollectedArray()
	for i := 0; i < 3; i++ {
		img := w.Atlas.StarEmpty
		if stars[i] {
			img = w.Atlas.Star
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(0.72, 0.72)
		op.GeoM.Translate(float64(ScreenWidth*0.5-18+i*13), 13)
		screen.DrawImage(img, op)
	}

	// 4. Score, Coins, & Optional Speedrun Timer / FPS
	ui.DrawTextRight(screen, fmt.Sprintf("SCORE %06d", w.Score), ScreenWidth-8, 4, 1, ui.ColGold)
	rightInfo := fmt.Sprintf("COINS %02d", w.CoinsGot)
	if w.Settings != nil && w.Settings.ShowTimer {
		mins := int(w.Elapsed) / 60
		secs := w.Elapsed - float64(mins*60)
		rightInfo = fmt.Sprintf("C:%02d  %02d:%04.1f", w.CoinsGot, mins, secs)
	}
	ui.DrawTextRight(screen, rightInfo, ScreenWidth-8, 14, 1, ui.ColCyan)

	if w.Settings != nil && w.Settings.ShowFPS {
		ui.DrawText(screen, fmt.Sprintf("FPS %2.0f", ebiten.ActualFPS()), 6, ScreenHeight-11, 1, ui.ColGreen)
	}

	// 5. Boss HP Bar at bottom center during World 4 Boss Fight!
	if w.BossActive && w.Boss != nil && w.Boss.Alive {
		bw := float32(220)
		bx := (ScreenWidth - bw) * 0.5
		by := float32(ScreenHeight - 24)
		ui.DrawPanel(screen, bx-6, by-10, bw+12, 24)
		ui.DrawTextCentered(screen, "OBSIDIAN GOLEM", ScreenWidth*0.5, float64(by-7), 1, ui.ColRed)
		vector.FillRect(screen, bx, by+3, bw, 7, color.RGBA{R: 38, G: 20, B: 28, A: 255}, false)
		hpFrac := float32(w.Boss.HP) / float32(w.Boss.MaxHP)
		vector.FillRect(screen, bx+1, by+4, (bw-2)*hpFrac, 5, color.RGBA{R: 244, G: 78, B: 56, A: 255}, false)
	}
}
