//go:build !js

package config

import (
	"encoding/json"
	"os"
)

const settingsFile = "knight_odyssey_settings.json"

func Load() Settings {
	def := Default()
	raw, err := os.ReadFile(settingsFile)
	if err != nil {
		return def
	}
	var s Settings
	if err := json.Unmarshal(raw, &s); err != nil {
		return def
	}
	s.Clamp()
	return s
}

func Save(s Settings) error {
	s.Clamp()
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(settingsFile, raw, 0o644)
}
