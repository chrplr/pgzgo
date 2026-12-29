// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

//go:build !(js && wasm)

package pgzgo

import "github.com/Zyko0/go-sdl3/sdl"

// audioSupported reports whether SDL3_mixer can be initialised on this platform.
func audioSupported() bool { return true }

// gamepadSupported reports whether the SDL gamepad subsystem is available.
func gamepadSupported() bool { return true }

// quitInputsCanQuit reports whether Escape (see Config.QuitOnEscape) and the
// gamepad Start button (see Config.QuitOnStart) may end the loop.
func quitInputsCanQuit() bool { return true }

// displayOptionsSupported reports whether Config.Fullscreen and Config.OpenGLES
// are honoured.
func displayOptionsSupported() bool { return true }

// frameSleep caps the frame rate by sleeping the given number of milliseconds.
// On native builds this is SDL_Delay; the browser build paces frames via
// requestAnimationFrame instead, so there it is a no-op (see platform_js.go).
func frameSleep(ms uint64) { sdl.Delay(uint32(ms)) }
