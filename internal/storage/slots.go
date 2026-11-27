package storage

import "time"

const (
	NumSlots    = 3
	TotalWorlds = 4
)

// StageProgress stores best performance and collected star relics for one stage.
type StageProgress struct {
	Cleared   bool    `json:"cleared"`
	Stars     [3]bool `json:"stars"`
	BestScore int     `json:"best_score"`
	BestTime  float64 `json:"best_time"` // seconds; 0 = none
}

// ActiveRun captures an optional mid-stage snapshot so players can save & resume right at their position.
type ActiveRun struct {
	StageID       int      `json:"stage_id"`
	PlayerX       float64  `json:"player_x"`
	PlayerY       float64  `json:"player_y"`
	HP            int      `json:"hp"`
	HasFlameRelic bool     `json:"has_flame_relic"`
	Score         int      `json:"score"`
	Coins         int      `json:"coins"`
	Elapsed       float64  `json:"elapsed"`
	CheckpointX   float64  `json:"checkpoint_x"`
	CheckpointY   float64  `json:"checkpoint_y"`
	TakenCoins    []string `json:"taken_coins,omitempty"`
	TakenStars    []int    `json:"taken_stars,omitempty"`
	UsedBlocks    []string `json:"used_blocks,omitempty"`
	BossDefeated  bool     `json:"boss_defeated,omitempty"`
}

// Slot represents one of 3 full save slots.
type Slot struct {
	Empty         bool                       `json:"empty"`
	UpdatedAt     string                     `json:"updated_at"`
	UnlockedStage int                        `json:"unlocked_stage"` // 1..4
	TotalScore    int                        `json:"total_score"`
	TotalCoins    int                        `json:"total_coins"`
	Stages        [TotalWorlds]StageProgress `json:"stages"`
	Active        *ActiveRun                 `json:"active,omitempty"`
}

// SaveBank holds all 3 save slots and tracks the most recently played slot.
type SaveBank struct {
	LastSlot int            `json:"last_slot"`
	Slots    [NumSlots]Slot `json:"slots"`
}

func EmptyBank() SaveBank {
	var b SaveBank
	for i := range b.Slots {
		b.Slots[i] = EmptySlot()
	}
	return b
}

func EmptySlot() Slot {
	return Slot{
		Empty:         true,
		UnlockedStage: 1,
	}
}

func NewSlot() Slot {
	return Slot{
		Empty:         false,
		UpdatedAt:     time.Now().Format("2006-01-02 15:04"),
		UnlockedStage: 1,
	}
}

func (s Slot) TotalStars() int {
	n := 0
	for _, st := range s.Stages {
		for _, got := range st.Stars {
			if got {
				n++
			}
		}
	}
	return n
}

func (s Slot) ClearedCount() int {
	n := 0
	for _, st := range s.Stages {
		if st.Cleared {
			n++
		}
	}
	return n
}

// RecalcTotalScore computes TotalScore cleanly from the sum of each stage's best score.
func (s *Slot) RecalcTotalScore() {
	sum := 0
	for _, st := range s.Stages {
		sum += st.BestScore
	}
	s.TotalScore = sum
}

func (s *Slot) Touch() {
	s.Empty = false
	s.UpdatedAt = time.Now().Format("2006-01-02 15:04")
}
