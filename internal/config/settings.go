package config

// ControlPreset selects which keyboard layout hints are highlighted (both layouts remain playable).
type ControlPreset int

const (
	PresetArrowsZX ControlPreset = iota
	PresetWASDJK
)

func (p ControlPreset) Label() string {
	if p == PresetWASDJK {
		return "WASD + SPACE / J / K"
	}
	return "ARROWS + SPACE / Z / X"
}

// Settings holds persisted user preferences editable from the in-game Settings menu.
type Settings struct {
	BGMVolume     int           `json:"bgm_volume"`     // 0..100 in steps of 10
	SFXVolume     int           `json:"sfx_volume"`     // 0..100 in steps of 10
	ScreenShake   bool          `json:"screen_shake"`
	ShowTimer     bool          `json:"show_timer"`
	ShowFPS       bool          `json:"show_fps"`
	ControlPreset ControlPreset `json:"control_preset"`
}

func Default() Settings {
	return Settings{
		BGMVolume:     60,
		SFXVolume:     80,
		ScreenShake:   true,
		ShowTimer:     true,
		ShowFPS:       false,
		ControlPreset: PresetArrowsZX,
	}
}

func (s *Settings) Clamp() {
	if s.BGMVolume < 0 {
		s.BGMVolume = 0
	}
	if s.BGMVolume > 100 {
		s.BGMVolume = 100
	}
	if s.SFXVolume < 0 {
		s.SFXVolume = 0
	}
	if s.SFXVolume > 100 {
		s.SFXVolume = 100
	}
}
