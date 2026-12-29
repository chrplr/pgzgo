// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

//go:build !(js && wasm)

package pgzgo

import (
	"testing"

	"github.com/Zyko0/go-sdl3/sdl"
)

func TestLookupDOMKey(t *testing.T) {
	for sc, want := range map[sdl.Scancode]domKey{
		sdl.SCANCODE_A:      {"a", "KeyA", 65},
		sdl.SCANCODE_Z:      {"z", "KeyZ", 90},
		sdl.SCANCODE_SPACE:  {" ", "Space", 32},
		sdl.SCANCODE_LSHIFT: {"Shift", "ShiftLeft", 16},
	} {
		if got, ok := lookupDOMKey(sc); !ok || got != want {
			t.Errorf("scancode %d: got %v, %v; want %v", sc, got, ok, want)
		}
	}
}

func TestTouchValidate(t *testing.T) {
	var none *TouchControls
	if err := none.validate(); err != nil {
		t.Error("nil controls:", err)
	}
	ok := &TouchControls{Left: sdl.SCANCODE_LEFT, Buttons: []TouchButton{{"Fire", sdl.SCANCODE_SPACE}}}
	if err := ok.validate(); err != nil {
		t.Error("valid controls:", err)
	}
	for _, bad := range []*TouchControls{
		{Up: sdl.SCANCODE_F1},
		{Buttons: []TouchButton{{"No key", sdl.SCANCODE_UNKNOWN}}},
	} {
		if bad.validate() == nil {
			t.Errorf("%+v: no error", bad)
		}
	}
}

// TestKeyboardEvents plays frames of key events through the browser's keyboard.
func TestKeyboardEvents(t *testing.T) {
	const sc = sdl.SCANCODE_SPACE
	type frame struct {
		events        []bool // true = down, false = up
		held, pressed bool
	}
	for name, frames := range map[string][]frame{
		"long press":          {{[]bool{true}, true, true}, {nil, true, false}, {[]bool{false}, false, false}},
		"tap in one frame":    {{[]bool{true, false}, true, true}, {nil, false, false}, {[]bool{true}, true, true}},
		"tap then hold":       {{[]bool{true, false, true}, true, true}, {nil, true, false}},
		"tap in each frame":   {{[]bool{true, false}, true, true}, {[]bool{true, false}, true, true}, {nil, false, false}},
		"auto-repeat then up": {{[]bool{true}, true, true}, {[]bool{true, false}, false, false}},
	} {
		k := &Keyboard{}
		for i, f := range frames {
			k.beginEvents()
			for _, down := range f.events {
				k.applyEvent(sc, down)
			}
			if k.Held(sc) != f.held || k.Pressed(sc) != f.pressed {
				t.Errorf("%s, frame %d: held %v pressed %v, want %v %v", name, i, k.Held(sc), k.Pressed(sc), f.held, f.pressed)
			}
		}
	}
}

// TestSettle checks that a press is new for the first update of a frame only.
func TestSettle(t *testing.T) {
	const sc, b = sdl.SCANCODE_SPACE, sdl.GAMEPAD_BUTTON_SOUTH
	k := &Keyboard{}
	k.beginEvents()
	k.applyEvent(sc, true)
	g := &Gamepad{cur: map[sdl.GamepadButton]bool{b: true}, prev: map[sdl.GamepadButton]bool{}}
	if !k.Pressed(sc) || !g.Button0Pressed() {
		t.Error("first update: press not seen")
	}
	k.settle()
	g.settle()
	if k.Pressed(sc) || g.Button0Pressed() {
		t.Error("second update: press seen again")
	}
	if !k.Held(sc) || !g.Button0() {
		t.Error("second update: no longer held")
	}
}
