// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

//go:build js && wasm

package pgzgo

import (
	_ "embed"
	"syscall/js"

	"github.com/Zyko0/go-sdl3/sdl"
)

// touchJS is the page side of the touch controls: the layout of the canvas and
// the controls, which it draws in HTML. It never calls back into Go.
//
//go:embed touch_js.js
var touchJS string

// prepareTouch installs the controls and frees the canvas from the page's own
// layout. It must run before the window is created, because SDL then takes the
// measured size of the canvas as the window size.
func prepareTouch(cfg Config) {
	if cfg.Touch == nil {
		return
	}
	js.Global().Get("Function").New(touchJS).Invoke()

	key := func(sc sdl.Scancode) any {
		k, ok := lookupDOMKey(sc)
		if !ok {
			return nil
		}
		return map[string]any{"key": k.key, "code": k.code, "keyCode": k.keyCode}
	}
	var buttons []any
	for _, b := range cfg.Touch.Buttons {
		buttons = append(buttons, map[string]any{"label": b.Label, "key": key(b.Key)})
	}
	js.Global().Get("pgzgoTouch").Call("prepare", map[string]any{
		"left": key(cfg.Touch.Left), "right": key(cfg.Touch.Right),
		"up": key(cfg.Touch.Up), "down": key(cfg.Touch.Down),
		"buttons": buttons,
		"width":   cfg.Width, "height": cfg.Height,
		"pixelated": cfg.NearestScaling,
	})
}

// placeTouch scales the canvas into its place once SDL has sized it.
func placeTouch(cfg Config) {
	if cfg.Touch != nil {
		js.Global().Get("pgzgoTouch").Call("place")
	}
}
