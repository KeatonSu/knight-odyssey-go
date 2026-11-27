//go:build !js

package storage

import (
	"os"
	"testing"
)

func TestThreeSlotSaveBankPersistence(t *testing.T) {
	orig, _ := os.Getwd()
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	t.Cleanup(func() { _ = os.Chdir(orig) })

	bank := EmptyBank()
	bank.LastSlot = 1
	bank.Slots[1] = NewSlot()
	bank.Slots[1].UnlockedStage = 3
	bank.Slots[1].TotalScore = 8400
	bank.Slots[1].Stages[0] = StageProgress{Cleared: true, Stars: [3]bool{true, true, false}, BestScore: 4200, BestTime: 48.5}
	bank.Slots[1].Active = &ActiveRun{StageID: 2, PlayerX: 300, PlayerY: 180, HP: 4, HasFlameRelic: true}

	if err := SaveAll(bank); err != nil {
		t.Fatalf("SaveAll failed: %v", err)
	}
	loaded := LoadBank()
	if loaded.LastSlot != 1 || loaded.Slots[1].UnlockedStage != 3 || loaded.Slots[1].TotalStars() != 2 {
		t.Fatalf("loaded bank mismatch: %+v", loaded.Slots[1])
	}
	if loaded.Slots[1].Active == nil || !loaded.Slots[1].Active.HasFlameRelic {
		t.Fatalf("active run snapshot lost on reload")
	}
}
