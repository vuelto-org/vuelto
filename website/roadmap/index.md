<!-- markdownlint-disable md007 -->
# 📅 Upcoming release

- [x] 1st Ring of the Window System
    - [x] Linux C Wrapper
        - [x] X11
        - [x] Wayland
    - [x] `Window.SetIcon` across GLFW, X11, Wayland, and Web
    - [x] Restructure `internal/event` into backend subpackages

- [x] Engine
    - [x] First frame signal (`OnFirstFrame` and `vuelto:first-frame` web event)
    - [x] Error handling improvements (error returns instead of `panic`/`log.Fatal` across `Draw()`, audio, GL, windowing, image, and font loaders)
    - [x] Generic vectors (`Number` constraint) and removal of `internal/trita`
    - [x] Frame pacing, pixelmap, audio, and WebGL/web backend fixes
    - [x] Mouse button events across GLFW, X11, Wayland, and Web

- [ ] GUI
    - [x] Buttons
    - [x] Text
    - [x] Dedicated `ui` package (`Context`, `Element`, `Label`, `Button`, font loaders)
    - [x] Layout anchors
    - [ ] Text inputs
    - [ ] Checkboxes and sliders
    - [ ] Containers and basic layouts (padding, row/column)
    - [ ] Styling and theming (borders, colors, text wrapping)
    - [ ] Dynamic updates and element removal

- [ ] Networking
    - [ ] WebSockets
    - [ ] WebTransport

- [x] Website & Docs
    - [x] Migrate from MkDocs to Zensical
    - [x] Unified web demo runner with loading screens and rebuilt demos
    - [x] Updated docs, tutorials, and changelog

- [x] Tooling, Examples & Tests
    - [x] Rebuilt test suites (`tests/rundown`, `tests/backend`, `internal/window/icon_test.go`)
    - [x] New and expanded examples (`audio`, `events`, `pixelmap`, `ui`, `vectors`, `window`)
    - [x] Updated `makefile`, `shell.nix`, and CI workflows (CGO-disabled, WASM, Linux/FreeBSD, X11/Wayland)
