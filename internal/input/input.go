package input

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// State captures one frame of gameplay and menu input.
type State struct {
	Left        bool
	Right       bool
	Up          bool
	Down        bool
	JumpHeld    bool
	JumpPressed bool
	DashPressed bool
	AttackPress bool

	// Menu navigation (supports smooth key repeat).
	MenuUp     bool
	MenuDown   bool
	MenuLeft   bool
	MenuRight  bool
	Confirm    bool
	Cancel     bool
	Pause      bool
	QuickSave  bool
	QuickLoad  bool
	DeleteSlot bool
}

func keyRepeat(k ebiten.Key) bool {
	d := inpututil.KeyPressDuration(k)
	if d == 1 {
		return true
	}
	return d > 18 && (d-18)%6 == 0
}

// Poll reads current keyboard state for both Arrows+Z/X and WASD+J/K schemes simultaneously.
func Poll() State {
	left := ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA)
	right := ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD)
	up := ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW)
	down := ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS)

	jumpHeld := ebiten.IsKeyPressed(ebiten.KeySpace) ||
		ebiten.IsKeyPressed(ebiten.KeyZ) ||
		ebiten.IsKeyPressed(ebiten.KeyK) ||
		ebiten.IsKeyPressed(ebiten.KeyW) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowUp)

	jumpPressed := inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyZ) ||
		inpututil.IsKeyJustPressed(ebiten.KeyK) ||
		inpututil.IsKeyJustPressed(ebiten.KeyW) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp)

	dashPressed := inpututil.IsKeyJustPressed(ebiten.KeyShiftLeft) ||
		inpututil.IsKeyJustPressed(ebiten.KeyShiftRight) ||
		inpututil.IsKeyJustPressed(ebiten.KeyC) ||
		inpututil.IsKeyJustPressed(ebiten.KeyL)

	attackPressed := inpututil.IsKeyJustPressed(ebiten.KeyX) ||
		inpututil.IsKeyJustPressed(ebiten.KeyJ)

	return State{
		Left:        left,
		Right:       right,
		Up:          up,
		Down:        down,
		JumpHeld:    jumpHeld,
		JumpPressed: jumpPressed,
		DashPressed: dashPressed,
		AttackPress: attackPressed,

		MenuUp:     keyRepeat(ebiten.KeyArrowUp) || keyRepeat(ebiten.KeyW),
		MenuDown:   keyRepeat(ebiten.KeyArrowDown) || keyRepeat(ebiten.KeyS),
		MenuLeft:   keyRepeat(ebiten.KeyArrowLeft) || keyRepeat(ebiten.KeyA),
		MenuRight:  keyRepeat(ebiten.KeyArrowRight) || keyRepeat(ebiten.KeyD),
		Confirm:    inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyZ),
		Cancel:     inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.IsKeyJustPressed(ebiten.KeyX),
		Pause:      inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyP),
		QuickSave:  inpututil.IsKeyJustPressed(ebiten.KeyF5),
		QuickLoad:  inpututil.IsKeyJustPressed(ebiten.KeyF9),
		DeleteSlot: inpututil.IsKeyJustPressed(ebiten.KeyDelete),
	}
}
