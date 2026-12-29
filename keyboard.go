// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package pgzgo

import "github.com/Zyko0/go-sdl3/sdl"

// Keyboard holds this frame's and the previous frame's keyboard snapshots, so it
// can answer both "held" and "just pressed" (rising-edge) queries.
//
// Two mechanisms feed it, chosen at build time. Native builds poll SDL's whole
// keyboard state each frame (refresh, in keyboard_notjs.go). The browser build has
// no SDL_GetKeyboardState binding, so it tracks state from key up/down events
// instead (beginFrame + handleEvent, in keyboard_js.go). App.Loop calls all three
// hooks every frame; the platform that doesn't use one implements it as a no-op.
type Keyboard struct {
	keys []bool
	prev []bool

	// Used by the event-driven browser build only: keys that went down since the
	// last beginEvents, and those among them that are already up again.
	fresh, released []bool
}

// beginEvents starts a frame of the event-driven keyboard: the releases held back
// by applyEvent happen, then the state becomes the previous one. In this order, a
// second tap in the very next frame still counts as a new press.
func (k *Keyboard) beginEvents() {
	if k.keys == nil {
		k.keys = make([]bool, sdl.SCANCODE_COUNT)
		k.prev = make([]bool, sdl.SCANCODE_COUNT)
		k.fresh = make([]bool, sdl.SCANCODE_COUNT)
		k.released = make([]bool, sdl.SCANCODE_COUNT)
	}
	for sc := range k.keys {
		if k.released[sc] {
			k.keys[sc] = false
		}
	}
	copy(k.prev, k.keys)
	clear(k.fresh)
	clear(k.released)
}

// applyEvent records a key going down or up. A key that goes down and up within
// one frame, as in a quick tap on a slow device, stays down until the next frame;
// otherwise the game would never see it.
func (k *Keyboard) applyEvent(sc sdl.Scancode, down bool) {
	if k.keys == nil || int(sc) >= len(k.keys) {
		return
	}
	switch {
	case down:
		if !k.keys[sc] {
			k.fresh[sc] = true
		}
		k.keys[sc] = true
		k.released[sc] = false
	case k.fresh[sc]:
		k.released[sc] = true
	default:
		k.keys[sc] = false
	}
}

// Held reports whether the key with the given scancode is currently down.
func (k *Keyboard) Held(sc sdl.Scancode) bool {
	return k.keys != nil && int(sc) < len(k.keys) && k.keys[sc]
}

// settle ends the rising edges of the current frame. App.Loop calls it between
// two updates of one frame, so that a single press is not seen by both.
func (k *Keyboard) settle() { copy(k.prev, k.keys) }

// Pressed reports the rising edge of a key: down this frame, up last frame.
func (k *Keyboard) Pressed(sc sdl.Scancode) bool {
	return k.Held(sc) && (k.prev == nil || int(sc) >= len(k.prev) || !k.prev[sc])
}
