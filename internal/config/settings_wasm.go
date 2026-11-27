//go:build js

package config

import (
	"encoding/json"
	"syscall/js"
)

const storageKey = "knight_odyssey_settings_v1"

func Load() Settings {
	def := Default()
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return def
	}
	v := ls.Call("getItem", storageKey)
	if v.IsUndefined() || v.IsNull() || v.Type() != js.TypeString {
		return def
	}
	var s Settings
	if err := json.Unmarshal([]byte(v.String()), &s); err != nil {
		return def
	}
	s.Clamp()
	return s
}

func Save(s Settings) error {
	s.Clamp()
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		ls.Call("setItem", storageKey, string(raw))
	}
	return nil
}
