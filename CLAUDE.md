# pgzgo — notes for Claude

A small Pygame-Zero-style harness over [go-sdl3](https://github.com/Zyko0/go-sdl3).
Games call `pgzgo.New(Config)` → get an `App` (Screen/Audio/Keyboard/Gamepad) →
`app.Loop(update, draw)` → `app.Close()`.

## Dual target: native and js/wasm

The package compiles for native **and** the browser (`GOOS=js GOARCH=wasm`). The
native path must stay behaviourally unchanged; browser differences live behind
build tags in paired files:

- `platform_notjs.go` / `platform_js.go` — `audioSupported()`, `gamepadSupported()`,
  `quitInputsCanQuit()`, `displayOptionsSupported()`, `frameSleep()`. On js: gamepad **on** (since v0.6.2), Escape
  and Start don't quit, `frameSleep` is a no-op (rAF paces the loop;
  `SDL_Delay` would freeze the single browser thread), audio **on** (since v0.3.0).
- `screen_notjs.go` / `screen_js.go` — `decodeTexture()`. Native decodes via
  SDL_image; js decodes with Go's own `image/png` and uploads pixels (SDL_image's
  js bindings are stubbed).
- `keyboard_notjs.go` / `keyboard_js.go` — native polls `GetKeyboardState` each
  frame; js is event-driven (`beginFrame`/`handleEvent`), since there is no
  `GetKeyboardState` binding on js. `app.go`'s loop calls all three hooks. The js
  state logic (`beginEvents`/`applyEvent`) is in `keyboard.go` so it can be tested natively.
- `touch_notjs.go` / `touch_js.go` + `touch_js.js` (embedded) — `Config.Touch`. The
  page script draws the controls in HTML and sends synthetic `KeyboardEvent`s to the
  canvas; it never calls into Go. The canvas is scaled with a CSS transform, set only
  **after** SDL creates the window, because SDL takes the canvas's measured size
  (transform and `max-width` included) as the window size.

Always verify both: `go build ./... && go vet ./... && GOOS=js GOARCH=wasm go build ./...`

## Assets & audio

- `//go:embed` can only reach files under the *importing* package, so **games own
  the `embed.FS`** and pass them via `Config.Images` / `Config.Audio`.
- `Config.Audio` non-nil → pgzgo runs the mixer (preloads `sounds/*.ogg` and
  looping `music/*.ogg`). `Config.Audio: nil` → opt out; a few games keep a bespoke
  `audio.go` instead.

## Running in the browser

pgzgo alone does **not** produce a browser build — go-sdl3's upstream js bindings
are incomplete. The games' Pages workflow points go-sdl3 at the
[chrplr/go-sdl3-wasm](https://github.com/chrplr/go-sdl3-wasm) fork (via a CI-only
`go mod edit -replace`, never committed) and bundles with the fork's `wasmsdl`
tool. Audio's `AudioContext` starts suspended and SDL's Emscripten backend resumes
it on the first user gesture (the keypress that starts the game), so title music is
silent until then.

## Versions

- `v0.2.0` — added the js/wasm target.
- `v0.3.0` — enabled audio on js/wasm (needs the fork's mixer bindings at build
  time).
- `v0.4.0` — fixed-timestep game loop: logic now advances at a fixed step via a
  time accumulator, decoupled from the callback rate, so js/wasm no longer runs
  too fast on high-refresh (120/144 Hz) displays where rAF outpaces 60 FPS. The
  native rate is unchanged. Tag a new version after changes; games pin an exact
  `pgzgo` version.
- `v0.6.0` — go-sdl3 `v0.1.4` (upstream; needs Go 1.26.5). Browser builds use
  the go-sdl3-wasm fork from `v0.1.5` on, which is based on the same upstream.
- `v0.6.1` — Escape no longer quits in the browser (it exited the Go program
  and left a dead canvas); native is unchanged.
- `v0.6.2` — gamepads in the browser (SDL's Emscripten joystick driver, HTML5
  Gamepad API); Start no longer quits there either.
- `v0.7.0` — optional `Config.QuitOnStart`, `Config.Fullscreen`,
  `Config.OpenGLES` and `Config.GamepadMapping`, plus `Gamepad.Start`/`Select`, for the R36S handheld
  port of Avenger. Defaults keep the previous behaviour.
- `v0.8.0` — optional `Config.Touch`: on-screen controls on phones and tablets. In the
  browser, a key tapped within a single frame is no longer lost.
- `v0.8.1` — when a frame runs several updates (displays slower than the logic rate),
  `Pressed` is true for the first one only; one tap used to advance two screens.

See [[TODO.md]] for the outstanding fork-upstreaming item.
