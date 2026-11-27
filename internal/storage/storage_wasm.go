//go:build js

package storage

import (
	"encoding/json"
	"syscall/js"
)

const bankKey = "knight_odyssey_saves_v1"

var memFallback []byte

func LoadBank() SaveBank {
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		v := ls.Call("getItem", bankKey)
		if !v.IsUndefined() && !v.IsNull() && v.Type() == js.TypeString {
			var b SaveBank
			if err := json.Unmarshal([]byte(v.String()), &b); err == nil {
				return b
			}
		}
	}
	if len(memFallback) > 0 {
		var b SaveBank
		if err := json.Unmarshal(memFallback, &b); err == nil {
			return b
		}
	}
	return EmptyBank()
}

func SaveAll(b SaveBank) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	memFallback = raw
	ls := js.Global().Get("localStorage")
	if !ls.IsUndefined() && !ls.IsNull() {
		ls.Call("setItem", bankKey, string(raw))
	}
	return nil
}
