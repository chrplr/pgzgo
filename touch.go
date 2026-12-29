// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package pgzgo

import (
	"fmt"
	"strings"

	"github.com/Zyko0/go-sdl3/sdl"
)

// TouchControls describes the on-screen controls that a browser build shows on
// phones and tablets: a direction pad for the left thumb and buttons for the
// right one, below the game in portrait and on each side of it in landscape.
// They act as the keys named here, so the game reads them through Keyboard.
type TouchControls struct {
	// Keys of the direction pad. Leave a direction at zero if the game does not
	// use it: with only Left and Right, the pad only looks at the horizontal
	// position of the thumb.
	// With all four, diagonals hold two keys.
	Left, Right, Up, Down sdl.Scancode

	// Buttons, the most used one first: it is the lowest and the largest.
	Buttons []TouchButton
}

// TouchButton is one on-screen button; it holds Key while it is touched.
type TouchButton struct {
	Label string
	Key   sdl.Scancode
}

// domKey holds the KeyboardEvent fields that make SDL's browser backend report
// a given scancode (it reads the scancode from code).
type domKey struct {
	key, code string
	keyCode   int
}

var namedDOMKeys = map[sdl.Scancode]domKey{
	sdl.SCANCODE_LEFT:   {"ArrowLeft", "ArrowLeft", 37},
	sdl.SCANCODE_UP:     {"ArrowUp", "ArrowUp", 38},
	sdl.SCANCODE_RIGHT:  {"ArrowRight", "ArrowRight", 39},
	sdl.SCANCODE_DOWN:   {"ArrowDown", "ArrowDown", 40},
	sdl.SCANCODE_SPACE:  {" ", "Space", 32},
	sdl.SCANCODE_RETURN: {"Enter", "Enter", 13},
	sdl.SCANCODE_LSHIFT: {"Shift", "ShiftLeft", 16},
	sdl.SCANCODE_LCTRL:  {"Control", "ControlLeft", 17},
}

// lookupDOMKey reports false for a key the touch controls cannot produce.
func lookupDOMKey(sc sdl.Scancode) (domKey, bool) {
	if k, ok := namedDOMKeys[sc]; ok {
		return k, true
	}
	if sc >= sdl.SCANCODE_A && sc <= sdl.SCANCODE_Z {
		upper := string(rune('A' + int(sc-sdl.SCANCODE_A)))
		return domKey{strings.ToLower(upper), "Key" + upper, int(upper[0])}, true
	}
	return domKey{}, false
}

// validate checks that every key can be produced. New calls it on all
// platforms, so that a mistake shows up in the native build too.
func (t *TouchControls) validate() error {
	if t == nil {
		return nil
	}
	for _, sc := range []sdl.Scancode{t.Left, t.Right, t.Up, t.Down} {
		if _, ok := lookupDOMKey(sc); !ok && sc != sdl.SCANCODE_UNKNOWN {
			return fmt.Errorf("pgzgo: Config.Touch: unsupported direction key (scancode %d)", sc)
		}
	}
	for _, b := range t.Buttons {
		if _, ok := lookupDOMKey(b.Key); !ok {
			return fmt.Errorf("pgzgo: Config.Touch: unsupported key for button %q (scancode %d)", b.Label, b.Key)
		}
	}
	return nil
}
