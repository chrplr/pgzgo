// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

//go:build js && wasm

package pgzgo

// audioSupported is true in the browser: SDL3_mixer, its OGG decoder and the
// Web Audio backend are all in the Emscripten build, and go-sdl3-wasm now has
// the js bindings for the mixer playback path. The AudioContext starts
// suspended and SDL's Emscripten backend resumes it on the first user gesture
// (the keypress that starts the game), so title music is silent until then.
func audioSupported() bool { return true }

// gamepadSupported is true in the browser: SDL's Emscripten joystick driver
// reads the HTML5 Gamepad API, and go-sdl3-wasm binds every gamepad call
// pgzgo makes. Browsers only expose a controller to the page after one of its
// buttons is pressed; SDL then reports it as hot-plugged (EVENT_GAMEPAD_ADDED).
func gamepadSupported() bool { return true }

// quitInputsCanQuit is false in the browser, for Escape and the gamepad Start
// button: ending the loop there exits the Go program and leaves a dead canvas,
// and a web page has nothing to quit to (the player closes the tab). So on js
// neither quits, whatever Config.QuitOnEscape and
// Config.QuitOnStart say, and games still see both as
// ordinary inputs.
func quitInputsCanQuit() bool { return false }

// displayOptionsSupported is false in the browser: the page lays out the canvas,
// browsers only grant fullscreen from a user gesture, and WebGL is the only API.
func displayOptionsSupported() bool { return false }

// frameSleep is a no-op in the browser. Emscripten drives the loop with
// requestAnimationFrame (see sdl.RunLoop), which already paces frames to the
// display; calling SDL_Delay here would block the single browser thread.
func frameSleep(ms uint64) {}
