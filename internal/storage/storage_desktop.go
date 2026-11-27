//go:build !js

package storage

import (
	"encoding/json"
	"os"
)

const bankFile = "knight_odyssey_saves.json"

func LoadBank() SaveBank {
	raw, err := os.ReadFile(bankFile)
	if err != nil {
		return EmptyBank()
	}
	var b SaveBank
	if err := json.Unmarshal(raw, &b); err != nil {
		return EmptyBank()
	}
	if b.LastSlot < 0 || b.LastSlot >= NumSlots {
		b.LastSlot = 0
	}
	return b
}

func SaveAll(b SaveBank) error {
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(bankFile, raw, 0o644)
}
