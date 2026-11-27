package app

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/knight-odyssey-go/internal/audio"
	"github.com/KeatonSu/knight-odyssey-go/internal/config"
	"github.com/KeatonSu/knight-odyssey-go/internal/game"
	"github.com/KeatonSu/knight-odyssey-go/internal/gfx"
	"github.com/KeatonSu/knight-odyssey-go/internal/input"
	"github.com/KeatonSu/knight-odyssey-go/internal/level"
	"github.com/KeatonSu/knight-odyssey-go/internal/storage"
	"github.com/KeatonSu/knight-odyssey-go/internal/ui"
)

type Scene int

const (
	SceneTitle Scene = iota
	SceneWorldSelect
	ScenePlaying
	ScenePause
	SceneSaveSlots
	SceneSettings
	SceneStageClear
	SceneVictory
)

type App struct {
	atlas    *gfx.Atlas
	audio    *audio.Manager
	settings config.Settings
	bank     storage.SaveBank
	slotIdx  int // active save slot 0..2

	world *game.World

	scene       Scene
	returnScene Scene
	saveMode    bool // true=save current run into slot, false=load slot

	tick         int
	titleScroll  float64
	menuIdx      int
	cursorY      float32
	cursorSnap   bool
	overlayAnim  float64 // 0..1 smooth slide/alpha for pause/settings/slots
	worldIdx     int     // 0..3 selected world card
	clearStageID int
	clearStars   [3]bool
	clearScore   int
	clearTime    float64

	trans ui.Transition
	toast ui.Toast
}

func New() *App {
	cfg := config.Load()
	bank := storage.LoadBank()
	a := &App{
		atlas:      gfx.NewAtlas(),
		audio:      audio.NewManager(cfg.BGMVolume, cfg.SFXVolume),
		settings:   cfg,
		bank:       bank,
		slotIdx:    bank.LastSlot,
		scene:      SceneTitle,
		cursorSnap: true,
	}
	a.audio.PlayBGM("title")
	return a
}

func (a *App) activeSlot() *storage.Slot {
	return &a.bank.Slots[a.slotIdx]
}

func (a *App) hasAnySave() bool {
	for i := range a.bank.Slots {
		if !a.bank.Slots[i].Empty {
			return true
		}
	}
	return false
}

// bestContinueSlot returns LastSlot if non-empty, otherwise the first non-empty save slot.
func (a *App) bestContinueSlot() int {
	if !a.bank.Slots[a.bank.LastSlot].Empty {
		return a.bank.LastSlot
	}
	for i := range a.bank.Slots {
		if !a.bank.Slots[i].Empty {
			return i
		}
	}
	return a.bank.LastSlot
}

// firstEmptyOrActiveSlot prefers an unused slot for New Adventure so existing saves aren't silently overwritten.
func (a *App) firstEmptyOrActiveSlot() int {
	for i := range a.bank.Slots {
		if a.bank.Slots[i].Empty {
			return i
		}
	}
	return a.slotIdx
}

func (a *App) switchScene(next Scene, withTransition bool, bgm string) {
	apply := func() {
		a.scene = next
		a.menuIdx = 0
		a.cursorSnap = true
		a.overlayAnim = 0
		if bgm != "" {
			a.audio.PlayBGM(bgm)
		}
	}
	if withTransition {
		a.trans.Start(26, apply)
	} else {
		apply()
	}
}

func (a *App) launchStage(stageID int, restore *storage.ActiveRun) {
	st := level.GetStage(stageID)
	a.trans.Start(28, func() {
		a.world = game.NewWorld(st, a.atlas, a.audio, &a.settings)
		if restore != nil && restore.StageID == stageID {
			a.world.RestoreActiveRun(restore)
		}
		a.scene = ScenePlaying
		a.audio.PlayBGM(st.BGM)
	})
}

func (a *App) saveIntoSlot(idx int) {
	a.slotIdx = idx
	a.bank.LastSlot = idx
	sl := &a.bank.Slots[idx]
	if sl.Empty {
		*sl = storage.NewSlot()
	}
	if a.world != nil {
		sl.Active = a.world.ExportActiveRun()
		if a.world.Stage.ID > sl.UnlockedStage {
			sl.UnlockedStage = a.world.Stage.ID
		}
	}
	sl.Touch()
	_ = storage.SaveAll(a.bank)
	a.toast.Show(fmt.Sprintf("SAVED TO SLOT %d", idx+1), 95)
	a.audio.PlaySFX("menu_select")
}

func (a *App) loadFromSlot(idx int) {
	sl := &a.bank.Slots[idx]
	a.slotIdx = idx
	a.bank.LastSlot = idx
	if sl.Empty {
		*sl = storage.NewSlot()
		_ = storage.SaveAll(a.bank)
		a.launchStage(1, nil)
		return
	}
	_ = storage.SaveAll(a.bank)
	if sl.Active != nil {
		a.toast.Show(fmt.Sprintf("RESUMED SLOT %d", idx+1), 90)
		a.launchStage(sl.Active.StageID, sl.Active)
	} else {
		a.worldIdx = sl.UnlockedStage - 1
		if a.worldIdx < 0 {
			a.worldIdx = 0
		}
		a.switchScene(SceneWorldSelect, true, "title")
	}
}

func (a *App) recordStageClear() {
	if a.world == nil {
		return
	}
	id := a.world.Stage.ID
	a.clearStageID = id
	a.clearStars = a.world.StarsCollectedArray()
	a.clearScore = a.world.Score
	a.clearTime = a.world.Elapsed

	sl := a.activeSlot()
	if sl.Empty {
		*sl = storage.NewSlot()
	}
	idx := id - 1
	if idx >= 0 && idx < storage.TotalWorlds {
		prog := &sl.Stages[idx]
		prog.Cleared = true
		for i := 0; i < 3; i++ {
			if a.clearStars[i] {
				prog.Stars[i] = true
			}
		}
		if a.clearScore > prog.BestScore {
			prog.BestScore = a.clearScore
		}
		if prog.BestTime == 0 || a.clearTime < prog.BestTime {
			prog.BestTime = a.clearTime
		}
	}
	if id < level.TotalStages && sl.UnlockedStage < id+1 {
		sl.UnlockedStage = id + 1
	}
	sl.RecalcTotalScore()
	sl.TotalCoins += a.world.CoinsGot
	sl.Active = nil // cleared stage; next continue goes to World Select
	sl.Touch()
	a.bank.LastSlot = a.slotIdx
	_ = storage.SaveAll(a.bank)

	if id == level.TotalStages {
		a.switchScene(SceneVictory, true, "title")
	} else {
		a.audio.StopBGM()
		a.switchScene(SceneStageClear, true, "")
	}
}

// Update drives fixed 60 TPS scene transitions, smooth menu animations, and active gameplay.
func (a *App) Update() error {
	a.tick++
	a.titleScroll += 0.45
	a.toast.Update()
	a.trans.Update()

	if a.overlayAnim < 1.0 {
		a.overlayAnim += 0.12
		if a.overlayAnim > 1.0 {
			a.overlayAnim = 1.0
		}
	}

	if a.trans.Active() {
		return nil
	}

	in := input.Poll()
	switch a.scene {
	case SceneTitle:
		a.updateTitle(in)
	case SceneWorldSelect:
		a.updateWorldSelect(in)
	case ScenePlaying:
		a.updatePlaying(in)
	case ScenePause:
		a.updatePause(in)
	case SceneSaveSlots:
		a.updateSaveSlots(in)
	case SceneSettings:
		a.updateSettings(in)
	case SceneStageClear:
		a.updateStageClear(in)
	case SceneVictory:
		a.updateVictory(in)
	}
	return nil
}

func (a *App) titleItems() []string {
	if a.hasAnySave() {
		return []string{"CONTINUE", "WORLD SELECT", "SAVE / LOAD SLOTS", "SETTINGS", "NEW ADVENTURE"}
	}
	return []string{"START ADVENTURE", "WORLD SELECT", "SAVE / LOAD SLOTS", "SETTINGS"}
}

func (a *App) updateTitle(in input.State) {
	items := a.titleItems()
	if a.menuIdx >= len(items) {
		a.menuIdx = 0
	}
	if in.MenuUp {
		a.menuIdx = (a.menuIdx - 1 + len(items)) % len(items)
		a.audio.PlaySFX("menu_move")
	} else if in.MenuDown {
		a.menuIdx = (a.menuIdx + 1) % len(items)
		a.audio.PlaySFX("menu_move")
	}
	if in.Confirm {
		a.audio.PlaySFX("menu_select")
		choice := items[a.menuIdx]
		switch choice {
		case "CONTINUE":
			a.loadFromSlot(a.bestContinueSlot())
		case "START ADVENTURE", "NEW ADVENTURE":
			target := a.firstEmptyOrActiveSlot()
			a.slotIdx = target
			a.bank.LastSlot = target
			a.bank.Slots[target] = storage.NewSlot()
			_ = storage.SaveAll(a.bank)
			a.launchStage(1, nil)
		case "WORLD SELECT":
			a.switchScene(SceneWorldSelect, true, "title")
		case "SAVE / LOAD SLOTS":
			a.saveMode = false
			a.returnScene = SceneTitle
			a.scene = SceneSaveSlots
			a.menuIdx = a.slotIdx
			a.cursorSnap = true
			a.overlayAnim = 0
		case "SETTINGS":
			a.returnScene = SceneTitle
			a.scene = SceneSettings
			a.menuIdx = 0
			a.cursorSnap = true
			a.overlayAnim = 0
		}
	}
}

func (a *App) updateWorldSelect(in input.State) {
	if in.MenuLeft {
		a.worldIdx = (a.worldIdx - 1 + level.TotalStages) % level.TotalStages
		a.audio.PlaySFX("menu_move")
	} else if in.MenuRight {
		a.worldIdx = (a.worldIdx + 1) % level.TotalStages
		a.audio.PlaySFX("menu_move")
	} else if in.Cancel {
		a.audio.PlaySFX("menu_back")
		a.switchScene(SceneTitle, true, "title")
		return
	}
	if in.Confirm {
		sl := a.activeSlot()
		unlocked := sl.UnlockedStage
		if unlocked < 1 {
			unlocked = 1
		}
		target := a.worldIdx + 1
		if target > unlocked {
			a.audio.PlaySFX("menu_back")
			a.toast.Show(fmt.Sprintf("CLEAR WORLD %d TO UNLOCK!", target-1), 85)
			return
		}
		a.audio.PlaySFX("menu_select")
		a.launchStage(target, nil)
	}
}

func (a *App) updatePlaying(in input.State) {
	if a.world == nil {
		a.switchScene(SceneTitle, true, "title")
		return
	}
	if in.Pause {
		a.scene = ScenePause
		a.menuIdx = 0
		a.cursorSnap = true
		a.overlayAnim = 0
		a.audio.PlaySFX("menu_select")
		return
	}
	if in.QuickSave {
		a.saveIntoSlot(a.slotIdx)
	}
	if in.QuickLoad {
		sl := a.activeSlot()
		if sl.Active != nil {
			a.launchStage(sl.Active.StageID, sl.Active)
			a.toast.Show("QUICK LOADED", 80)
			return
		}
		a.toast.Show("NO QUICK SAVE YET", 80)
	}

	a.world.Update(in)
	if a.world.StageCleared {
		a.recordStageClear()
	}
}

var pauseItems = []string{"RESUME", "RESTART STAGE", "SAVE TO SLOT", "LOAD SLOT", "SETTINGS", "WORLD SELECT", "TITLE SCREEN"}

func (a *App) updatePause(in input.State) {
	if in.Pause || in.Cancel {
		a.scene = ScenePlaying
		a.audio.PlaySFX("menu_back")
		return
	}
	if in.MenuUp {
		a.menuIdx = (a.menuIdx - 1 + len(pauseItems)) % len(pauseItems)
		a.audio.PlaySFX("menu_move")
	} else if in.MenuDown {
		a.menuIdx = (a.menuIdx + 1) % len(pauseItems)
		a.audio.PlaySFX("menu_move")
	}
	if in.Confirm {
		a.audio.PlaySFX("menu_select")
		switch pauseItems[a.menuIdx] {
		case "RESUME":
			a.scene = ScenePlaying
		case "RESTART STAGE":
			a.launchStage(a.world.Stage.ID, nil)
		case "SAVE TO SLOT":
			a.saveMode = true
			a.returnScene = ScenePause
			a.scene = SceneSaveSlots
			a.menuIdx = a.slotIdx
			a.cursorSnap = true
			a.overlayAnim = 0
		case "LOAD SLOT":
			a.saveMode = false
			a.returnScene = ScenePause
			a.scene = SceneSaveSlots
			a.menuIdx = a.slotIdx
			a.cursorSnap = true
			a.overlayAnim = 0
		case "SETTINGS":
			a.returnScene = ScenePause
			a.scene = SceneSettings
			a.menuIdx = 0
			a.cursorSnap = true
			a.overlayAnim = 0
		case "WORLD SELECT":
			a.switchScene(SceneWorldSelect, true, "title")
		case "TITLE SCREEN":
			a.switchScene(SceneTitle, true, "title")
		}
	}
}

func (a *App) updateSaveSlots(in input.State) {
	if in.Cancel {
		a.audio.PlaySFX("menu_back")
		a.scene = a.returnScene
		a.menuIdx = 0
		a.cursorSnap = true
		a.overlayAnim = 0
		return
	}
	if in.MenuUp {
		a.menuIdx = (a.menuIdx - 1 + storage.NumSlots) % storage.NumSlots
		a.audio.PlaySFX("menu_move")
	} else if in.MenuDown {
		a.menuIdx = (a.menuIdx + 1) % storage.NumSlots
		a.audio.PlaySFX("menu_move")
	}
	if in.DeleteSlot && !a.saveMode {
		a.bank.Slots[a.menuIdx] = storage.EmptySlot()
		_ = storage.SaveAll(a.bank)
		a.toast.Show(fmt.Sprintf("CLEARED SLOT %d", a.menuIdx+1), 80)
		a.audio.PlaySFX("menu_back")
		return
	}
	if in.Confirm {
		if a.saveMode {
			a.saveIntoSlot(a.menuIdx)
			a.scene = ScenePause
			a.menuIdx = 0
		} else {
			a.audio.PlaySFX("menu_select")
			a.loadFromSlot(a.menuIdx)
		}
	}
}

const settingsRows = 7

func (a *App) stepCursor(target float32) float32 {
	if a.cursorSnap {
		a.cursorY = target
		a.cursorSnap = false
	} else {
		a.cursorY += (target - a.cursorY) * 0.34
	}
	return a.cursorY
}

func (a *App) updateSettings(in input.State) {
	if in.Cancel {
		_ = config.Save(a.settings)
		a.audio.PlaySFX("menu_back")
		a.scene = a.returnScene
		a.menuIdx = 0
		a.cursorSnap = true
		a.overlayAnim = 0
		return
	}
	if in.MenuUp {
		a.menuIdx = (a.menuIdx - 1 + settingsRows) % settingsRows
		a.audio.PlaySFX("menu_move")
	} else if in.MenuDown {
		a.menuIdx = (a.menuIdx + 1) % settingsRows
		a.audio.PlaySFX("menu_move")
	}

	changed := false
	switch a.menuIdx {
	case 0: // BGM Volume
		if in.MenuLeft {
			a.settings.BGMVolume -= 10
			changed = true
		} else if in.MenuRight {
			a.settings.BGMVolume += 10
			changed = true
		}
	case 1: // SFX Volume
		if in.MenuLeft {
			a.settings.SFXVolume -= 10
			changed = true
		} else if in.MenuRight {
			a.settings.SFXVolume += 10
			changed = true
		}
	case 2: // Screen Shake
		if in.MenuLeft || in.MenuRight || in.Confirm {
			a.settings.ScreenShake = !a.settings.ScreenShake
			changed = true
		}
	case 3: // Speedrun Timer
		if in.MenuLeft || in.MenuRight || in.Confirm {
			a.settings.ShowTimer = !a.settings.ShowTimer
			changed = true
		}
	case 4: // FPS Counter
		if in.MenuLeft || in.MenuRight || in.Confirm {
			a.settings.ShowFPS = !a.settings.ShowFPS
			changed = true
		}
	case 5: // Control Hints
		if in.MenuLeft || in.MenuRight || in.Confirm {
			a.settings.ControlPreset = (a.settings.ControlPreset + 1) % 2
			changed = true
		}
	case 6: // Back
		if in.Confirm {
			_ = config.Save(a.settings)
			a.audio.PlaySFX("menu_back")
			a.scene = a.returnScene
			a.menuIdx = 0
			a.cursorSnap = true
			a.overlayAnim = 0
			return
		}
	}

	if changed {
		a.settings.Clamp()
		a.audio.SetVolumes(a.settings.BGMVolume, a.settings.SFXVolume)
		_ = config.Save(a.settings)
		a.audio.PlaySFX("menu_move")
	}
}

func (a *App) updateStageClear(in input.State) {
	if in.MenuUp || in.MenuDown {
		a.menuIdx = 1 - a.menuIdx
		a.audio.PlaySFX("menu_move")
	}
	if in.Confirm {
		a.audio.PlaySFX("menu_select")
		if a.menuIdx == 0 && a.clearStageID < level.TotalStages {
			a.launchStage(a.clearStageID+1, nil)
		} else {
			a.switchScene(SceneWorldSelect, true, "title")
		}
	}
}

func (a *App) updateVictory(in input.State) {
	if in.Confirm || in.Cancel {
		a.audio.PlaySFX("menu_select")
		a.switchScene(SceneTitle, true, "title")
	}
}

// Draw renders the active scene, smooth overlay animations, toasts, and transitions.
func (a *App) Draw(screen *ebiten.Image) {
	switch a.scene {
	case SceneTitle:
		a.drawTitle(screen)
	case SceneWorldSelect:
		a.drawWorldSelect(screen)
	case ScenePlaying:
		a.world.Draw(screen)
		game.DrawHUD(screen, a.world)
	case ScenePause:
		a.world.Draw(screen)
		game.DrawHUD(screen, a.world)
		a.drawPauseOverlay(screen)
	case SceneSaveSlots:
		a.drawOverlayBackdrop(screen)
		a.drawSaveSlots(screen)
	case SceneSettings:
		a.drawOverlayBackdrop(screen)
		a.drawSettings(screen)
	case SceneStageClear:
		a.drawStageClear(screen)
	case SceneVictory:
		a.drawVictory(screen)
	}

	a.toast.Draw(screen, game.ScreenWidth)
	a.trans.Draw(screen, game.ScreenWidth, game.ScreenHeight)
}

func (a *App) drawOverlayBackdrop(screen *ebiten.Image) {
	if a.returnScene == ScenePause && a.world != nil {
		a.world.Draw(screen)
		game.DrawHUD(screen, a.world)
	} else {
		gfx.DrawParallax(screen, gfx.BiomeMeadow, a.titleScroll, game.ScreenWidth, game.ScreenHeight, a.tick)
	}
	alpha := uint8(165 * a.overlayAnim)
	vector.FillRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, color.RGBA{R: 8, G: 10, B: 18, A: alpha}, false)
}

func (a *App) drawTitle(screen *ebiten.Image) {
	gfx.DrawParallax(screen, gfx.BiomeMeadow, a.titleScroll, game.ScreenWidth, game.ScreenHeight, a.tick)

	// Scrolling meadow ground strip at bottom.
	bt := a.atlas.Tiles[gfx.BiomeMeadow]
	off := math.Mod(a.titleScroll*1.2, 16)
	for x := -off; x < game.ScreenWidth+16; x += 16 {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(x, game.ScreenHeight-32)
		screen.DrawImage(bt.GroundTop, op)
		op2 := &ebiten.DrawImageOptions{}
		op2.GeoM.Translate(x, game.ScreenHeight-16)
		screen.DrawImage(bt.GroundFill, op2)
	}

	// Animated running Knight hero & floating Flame Relic showcase.
	kImg := a.atlas.KnightRun[(a.tick/7)%4]
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(64, game.ScreenHeight-64)
	screen.DrawImage(kImg, op)

	bob := math.Sin(float64(a.tick)*0.08) * 3.0
	opStar := &ebiten.DrawImageOptions{}
	opStar.GeoM.Scale(1.6, 1.6)
	opStar.GeoM.Translate(392, game.ScreenHeight-62+bob)
	screen.DrawImage(a.atlas.Star, opStar)

	// Title emblem banner with gentle float.
	titleY := 24.0 + math.Sin(float64(a.tick)*0.05)*2.0
	ui.DrawPanel(screen, 72, float32(titleY), 336, 62)
	ui.DrawTextCentered(screen, "PIXEL KNIGHT ODYSSEY", game.ScreenWidth*0.5, titleY+14, 2, ui.ColGold)
	ui.DrawTextCentered(screen, "100% ORIGINAL GO + EBITENGINE PLATFORMER", game.ScreenWidth*0.5, titleY+40, 1, ui.ColCyan)

	// Smoothly interpolated menu panel.
	items := a.titleItems()
	panelH := float32(len(items)*18 + 16)
	panelY := float32(104)
	ui.DrawPanel(screen, 146, panelY, 188, panelH)

	targetCursor := panelY + 8 + float32(a.menuIdx*18)
	ui.DrawHighlightBar(screen, 154, a.stepCursor(targetCursor), 172, 15)

	for i, lbl := range items {
		col := ui.ColMuted
		if i == a.menuIdx {
			col = ui.ColWhite
		}
		ui.DrawTextCentered(screen, lbl, game.ScreenWidth*0.5, float64(panelY+12+float32(i*18)), 1, col)
	}

	// Bottom control hint strip.
	ui.DrawTextCentered(screen, a.settings.ControlPreset.Label()+"  |  DASH: SHIFT/C  |  PAUSE: ESC", game.ScreenWidth*0.5, game.ScreenHeight-12, 1, ui.ColWhite)
}

func (a *App) drawWorldSelect(screen *ebiten.Image) {
	metas := level.AllMeta()
	selectedMeta := metas[a.worldIdx]
	gfx.DrawParallax(screen, selectedMeta.Biome, a.titleScroll*0.7, game.ScreenWidth, game.ScreenHeight, a.tick)
	vector.FillRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, color.RGBA{R: 10, G: 12, B: 22, A: 110}, false)

	sl := a.activeSlot()
	unlocked := sl.UnlockedStage
	if unlocked < 1 {
		unlocked = 1
	}

	ui.DrawPanel(screen, 24, 14, 432, 30)
	ui.DrawText(screen, "WORLD MAP", 36, 23, 1.5, ui.ColGold)
	ui.DrawTextRight(screen, fmt.Sprintf("SLOT %d   STARS %d/12", a.slotIdx+1, sl.TotalStars()), 444, 25, 1, ui.ColCyan)

	// 4 World Cards in a crisp horizontal row!
	cardW := float32(102)
	gap := float32(10)
	startX := float32(21)
	for i, m := range metas {
		cx := startX + float32(i)*(cardW+gap)
		cy := float32(68)
		if i == a.worldIdx {
			cy -= 6 // selected card floats upward smoothly!
		}
		ui.DrawPanel(screen, cx, cy, cardW, 146)
		if i == a.worldIdx {
			vector.StrokeRect(screen, cx, cy, cardW, 146, 2, ui.ColGold, false)
		}

		// Biome preview color swatch.
		pal := gfx.Palettes[m.Biome]
		vector.FillRect(screen, cx+6, cy+6, cardW-12, 42, pal.SkyTop, false)
		vector.FillRect(screen, cx+6, cy+34, cardW-12, 14, pal.GroundTop, false)

		isLocked := (i + 1) > unlocked
		if isLocked {
			vector.FillRect(screen, cx+6, cy+6, cardW-12, 42, color.RGBA{R: 12, G: 14, B: 22, A: 170}, false)
			ui.DrawTextCentered(screen, "LOCKED", float64(cx+cardW/2), float64(cy+22), 1, ui.ColRed)
		} else {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(cx+cardW/2-8), float64(cy+18))
			screen.DrawImage(a.atlas.KnightIdle, op)
		}

		ui.DrawTextCentered(screen, m.Name, float64(cx+cardW/2), float64(cy+56), 1, ui.ColGold)
		ui.DrawTextCentered(screen, m.Subtitle, float64(cx+cardW/2), float64(cy+68), 1, ui.ColWhite)

		prog := sl.Stages[i]
		// 3 Stars row.
		for s := 0; s < 3; s++ {
			img := a.atlas.StarEmpty
			if prog.Stars[s] {
				img = a.atlas.Star
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(cx+22+float32(s*22)), float64(cy+86))
			screen.DrawImage(img, op)
		}

		if prog.Cleared {
			ui.DrawTextCentered(screen, "CLEARED", float64(cx+cardW/2), float64(cy+108), 1, ui.ColGreen)
			ui.DrawTextCentered(screen, fmt.Sprintf("BEST %05d", prog.BestScore), float64(cx+cardW/2), float64(cy+122), 1, ui.ColCyan)
			ui.DrawTextCentered(screen, fmt.Sprintf("%.1FS", prog.BestTime), float64(cx+cardW/2), float64(cy+133), 1, ui.ColMuted)
		} else if !isLocked {
			ui.DrawTextCentered(screen, "READY", float64(cx+cardW/2), float64(cy+116), 1, ui.ColCyan)
		}
	}

	ui.DrawPanel(screen, 52, 232, 376, 24)
	ui.DrawTextCentered(screen, "LEFT/RIGHT: SELECT WORLD   ENTER: PLAY   ESC: BACK", game.ScreenWidth*0.5, 240, 1, ui.ColWhite)
}

func (a *App) drawPauseOverlay(screen *ebiten.Image) {
	alpha := uint8(160 * a.overlayAnim)
	vector.FillRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, color.RGBA{R: 8, G: 10, B: 18, A: alpha}, false)

	slide := float32((1.0 - a.overlayAnim) * 28)
	panelY := float32(36) + slide
	ui.DrawPanel(screen, 136, panelY, 208, 192)
	ui.DrawTextCentered(screen, "GAME PAUSED", game.ScreenWidth*0.5, float64(panelY+14), 1.5, ui.ColGold)

	targetCursor := panelY + 38 + float32(a.menuIdx*20)
	ui.DrawHighlightBar(screen, 148, a.stepCursor(targetCursor), 184, 16)

	for i, lbl := range pauseItems {
		col := ui.ColMuted
		if i == a.menuIdx {
			col = ui.ColWhite
		}
		ui.DrawTextCentered(screen, lbl, game.ScreenWidth*0.5, float64(panelY+42+float32(i*20)), 1, col)
	}
}

func (a *App) drawSaveSlots(screen *ebiten.Image) {
	slide := float32((1.0 - a.overlayAnim) * 24)
	py := float32(28) + slide
	ui.DrawPanel(screen, 52, py, 376, 214)

	title := "LOAD ADVENTURE SLOT"
	hint := "ENTER: LOAD/START   DEL: CLEAR SLOT   ESC: BACK"
	if a.saveMode {
		title = "SAVE CURRENT RUN TO SLOT"
		hint = "ENTER: OVERWRITE SLOT   ESC: BACK"
	}
	ui.DrawTextCentered(screen, title, game.ScreenWidth*0.5, float64(py+12), 1.5, ui.ColGold)

	for i := 0; i < storage.NumSlots; i++ {
		sy := py + 40 + float32(i*48)
		sl := a.bank.Slots[i]
		if i == a.menuIdx {
			ui.DrawHighlightBar(screen, 64, sy, 352, 42)
		} else {
			vector.FillRect(screen, 64, sy, 352, 42, color.RGBA{R: 26, G: 32, B: 52, A: 210}, false)
			vector.StrokeRect(screen, 64, sy, 352, 42, 1, ui.ColBorder, false)
		}

		ui.DrawText(screen, fmt.Sprintf("SLOT %d", i+1), 74, float64(sy+7), 1.2, ui.ColGold)
		if sl.Empty {
			ui.DrawText(screen, "- EMPTY SLOT -", 160, float64(sy+16), 1, ui.ColMuted)
		} else {
			status := fmt.Sprintf("WORLDS: %d/4   STARS: %d/12   SCORE: %d", sl.ClearedCount(), sl.TotalStars(), sl.TotalScore)
			ui.DrawText(screen, status, 146, float64(sy+8), 1, ui.ColWhite)
			sub := "SAVED: " + sl.UpdatedAt
			if sl.Active != nil {
				sub += fmt.Sprintf("   [MID-STAGE W%d]", sl.Active.StageID)
			}
			ui.DrawText(screen, sub, 146, float64(sy+24), 1, ui.ColCyan)
		}
	}

	ui.DrawTextCentered(screen, hint, game.ScreenWidth*0.5, float64(py+196), 1, ui.ColMuted)
}

func (a *App) drawSettings(screen *ebiten.Image) {
	slide := float32((1.0 - a.overlayAnim) * 24)
	py := float32(28) + slide
	ui.DrawPanel(screen, 66, py, 348, 214)
	ui.DrawTextCentered(screen, "SETTINGS", game.ScreenWidth*0.5, float64(py+12), 1.5, ui.ColGold)

	labels := []string{
		"MUSIC VOLUME",
		"SFX VOLUME",
		"SCREEN SHAKE",
		"SPEEDRUN TIMER",
		"FPS COUNTER",
		"CONTROL HINTS",
		"SAVE & RETURN",
	}

	targetCursor := py + 38 + float32(a.menuIdx*23)
	ui.DrawHighlightBar(screen, 78, a.stepCursor(targetCursor), 324, 18)

	for i, lbl := range labels {
		ry := py + 43 + float32(i*23)
		col := ui.ColMuted
		focused := i == a.menuIdx
		if focused {
			col = ui.ColWhite
		}
		ui.DrawText(screen, lbl, 88, float64(ry), 1, col)

		switch i {
		case 0:
			ui.DrawSlider(screen, 232, ry-1, 118, 9, a.settings.BGMVolume, focused)
		case 1:
			ui.DrawSlider(screen, 232, ry-1, 118, 9, a.settings.SFXVolume, focused)
		case 2:
			ui.DrawToggle(screen, 344, ry, a.settings.ScreenShake, focused)
		case 3:
			ui.DrawToggle(screen, 344, ry, a.settings.ShowTimer, focused)
		case 4:
			ui.DrawToggle(screen, 344, ry, a.settings.ShowFPS, focused)
		case 5:
			ui.DrawTextRight(screen, a.settings.ControlPreset.Label(), 392, float64(ry), 1, ui.ColCyan)
		}
	}
	ui.DrawTextCentered(screen, "LEFT/RIGHT: ADJUST   ENTER: TOGGLE   ESC: BACK", game.ScreenWidth*0.5, float64(py+201), 1, ui.ColMuted)
}

func (a *App) drawStageClear(screen *ebiten.Image) {
	if a.world != nil {
		a.world.Draw(screen)
	}
	vector.FillRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, color.RGBA{R: 8, G: 12, B: 22, A: 180}, false)

	ui.DrawPanel(screen, 90, 42, 300, 186)
	ui.DrawTextCentered(screen, fmt.Sprintf("WORLD %d CLEARED!", a.clearStageID), game.ScreenWidth*0.5, 58, 1.8, ui.ColGold)

	for i := 0; i < 3; i++ {
		img := a.atlas.StarEmpty
		if a.clearStars[i] {
			img = a.atlas.Star
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(1.8, 1.8)
		op.GeoM.Translate(float64(182+i*46), 88)
		screen.DrawImage(img, op)
	}

	ui.DrawTextCentered(screen, fmt.Sprintf("SCORE: %06d    TIME: %.1FS", a.clearScore, a.clearTime), game.ScreenWidth*0.5, 130, 1, ui.ColCyan)

	opts := []string{"NEXT WORLD", "WORLD MAP"}
	for i, lbl := range opts {
		ry := float32(160 + i*24)
		if i == a.menuIdx {
			ui.DrawHighlightBar(screen, 150, ry-4, 180, 17)
		}
		col := ui.ColMuted
		if i == a.menuIdx {
			col = ui.ColWhite
		}
		ui.DrawTextCentered(screen, lbl, game.ScreenWidth*0.5, float64(ry), 1, col)
	}
}

func (a *App) drawVictory(screen *ebiten.Image) {
	gfx.DrawParallax(screen, gfx.BiomeSky, a.titleScroll*0.8, game.ScreenWidth, game.ScreenHeight, a.tick)
	vector.FillRect(screen, 0, 0, game.ScreenWidth, game.ScreenHeight, color.RGBA{R: 10, G: 12, B: 26, A: 140}, false)

	sl := a.activeSlot()
	ui.DrawPanel(screen, 56, 38, 368, 192)
	ui.DrawTextCentered(screen, "VICTORY!", game.ScreenWidth*0.5, 56, 2.2, ui.ColGold)
	ui.DrawTextCentered(screen, "THE OBSIDIAN GOLEM HAS FALLEN!", game.ScreenWidth*0.5, 86, 1, ui.ColCyan)
	ui.DrawTextCentered(screen, fmt.Sprintf("TOTAL STARS COLLECTED: %d / 12", sl.TotalStars()), game.ScreenWidth*0.5, 114, 1.2, ui.ColWhite)
	ui.DrawTextCentered(screen, fmt.Sprintf("TOTAL ADVENTURE SCORE: %06d", sl.TotalScore), game.ScreenWidth*0.5, 138, 1.2, ui.ColGold)
	ui.DrawTextCentered(screen, "THANK YOU FOR PLAYING PIXEL KNIGHT ODYSSEY!", game.ScreenWidth*0.5, 170, 1, ui.ColGreen)

	if (a.tick/26)%2 == 0 {
		ui.DrawTextCentered(screen, "PRESS ENTER TO RETURN TO TITLE", game.ScreenWidth*0.5, 202, 1, ui.ColWhite)
	}
}

func (a *App) Layout(_, _ int) (int, int) {
	return game.ScreenWidth, game.ScreenHeight
}
