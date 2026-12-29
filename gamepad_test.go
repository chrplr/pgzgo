// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

//go:build !(js && wasm)

package pgzgo

import (
	"runtime"
	"testing"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/sdl"
)

// TestGamepadMapping checks that a mapping reaches a joystick that is already
// present at startup and that SDL does not know as a gamepad.
func TestGamepadMapping(t *testing.T) {
	// Unlock at the end: a goroutine that ends locked takes its thread with it,
	// which crashes once SDL has been unloaded.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer binsdl.Load().Unload()
	if err := sdl.Init(sdl.INIT_JOYSTICK); err != nil {
		t.Skip("no joystick support: ", err)
	}
	defer sdl.Quit()

	id, err := sdl.AttachVirtualJoystick(&sdl.VirtualJoystickDesc{
		Version: 136, // sizeof(SDL_VirtualJoystickDesc) on 64-bit
		Naxes:   2, Nbuttons: 17, Name: "pgzgo test",
	})
	if err != nil {
		t.Fatal(err)
	}
	stick, err := id.OpenJoystick()
	if err != nil {
		t.Fatal(err)
	}
	defer stick.Close()

	g := newGamepad("00000000000000000000000000000000,test,a:b1,back:b12,start:b13,leftx:a0,lefty:a1,")
	defer g.close()
	if !id.IsGamepad() {
		t.Fatal("mapping not applied")
	}
	if g.id != id {
		t.Skip("another controller is connected and was opened first")
	}
	press := func(b int32) {
		if err := stick.SetVirtualButton(b, true); err != nil {
			t.Fatal(err)
		}
		sdl.UpdateJoysticks()
		g.refresh()
	}
	press(12)
	if !g.Select() || g.Start() {
		t.Error("button 12 should be Select only")
	}
	press(13)
	if !g.Start() || !g.StartPressed() {
		t.Error("button 13 should be Start")
	}
	g.refresh()
	if !g.Start() || g.StartPressed() {
		t.Error("Start should be held but no longer newly pressed")
	}
	press(1)
	if !g.Button0() {
		t.Error("button 1 should be A")
	}
}
