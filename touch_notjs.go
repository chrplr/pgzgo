// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

//go:build !(js && wasm)

package pgzgo

// prepareTouch and placeTouch do nothing on native builds: Config.Touch only
// concerns the browser.
func prepareTouch(cfg Config) {}
func placeTouch(cfg Config)   {}
