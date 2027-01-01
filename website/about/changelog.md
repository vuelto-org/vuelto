<!-- markdownlint-disable md024 -->
# Vuelto Changelog

## Vuelto 2.0.0 (Unreleased, all the changes to far)

### Breaking changes

- Moved UI/font rendering out of `pkg` into a new `ui` package (`UIRenderer` and `Window.NewUIRenderer()` were removed; fonts are now created through `ui.NewUIContext(...)` and `Context.NewElement(...)` with `ui.Label`, `ui.Coordinates`, and anchors).
- Renamed `ui.Label.Font` to `ui.Label.File` and removed `ui/components.go`.
- Replaced `examples/fonts` and the `fonts` web demo with `examples/ui` and the `ui` web demo.
- `AudioPlayer.Start()`, `AudioPlayer.Stop()`, and `AudioPlayer.Close()` now return an `error` to surface speaker initialization, stream rewind, and file close failures.
- `Image.Draw()`, `Line.Draw()`, `Rect.Draw()`, and `Pixelmap.Draw()` now return an `error` instead of silently ignoring OpenGL buffer or texture errors.

### Additions

- Added native PureGo X11 windowing, GLX, and event backend behind the `x11` build tag (Linux, FreeBSD, NetBSD).
- Added native PureGo Wayland windowing, EGL/XKB, and event backend behind the `wayland` build tag (Linux, FreeBSD, NetBSD).
- Added `Window.SetIcon(image.Image)` across GLFW, X11 (`_NET_WM_ICON`), Wayland (`xdg_toplevel_icon_v1`), and Web (PNG data-URL favicon).
- Added `Window.OnFirstFrame(func(*Window))` and the one-time browser `vuelto:first-frame` `CustomEvent` dispatched after the first presented frame.
- Added the initial `ui` package with `Context`, `Element`, `Label`, `FontPath`/`FontEmbed`/`FontHTTP`, and layout anchors (`AnchorNone`, `AnchorLeftTop`, `AnchorRightTop`, `AnchorLeftBottom`, `AnchorRightBottom`).
- Added mouse button input support across GLFW, X11, Wayland, and Web (`MouseButton`, `MouseLeft`, `MouseRight`, `MouseMiddle`, `Window.MousePressed`, `Window.MouseReleased`, `Window.MousePressedOnce`).
- Added `ui.Button` with `Size`, `Label`, `Color`, `HoverColor`, `PressedColor`, `OnClick`, `Hovered()`, `Pressed()`, `Clicked()`, auto-sizing, centered labels, and derived hover/pressed colors.
- Added pointer support (`*ui.Label`, `*ui.Button`) and validation in `ui.Context.NewElement` (rejecting `nil` pointers and zero-sized buttons without a label).
- Added `website/docs/latest/ui.md` user documentation for the `ui` package.
- Added new runnable examples (`audio`, `events`, `pixelmap`, `ui`, `vectors`, `window`), expanded existing examples, and added shared example icon assets.
- Added rebuilt `tests/rundown` and `tests/backend` tests plus `internal/window/icon_test.go`.
- Added `makefile` targets for `ci`, `build`, `wasm`, `demo`, `build-x11`, `build-wayland`, and `format`.
- Added loading screens and a unified responsive runner (`website/demo/runner.html`, `demo.css`, `demo.js`) for the web demos.

### Changes

- Made `NewVector2D` and `NewVector3D` generic over numeric types via the new `Number` constraint (`~int | ~int32 | ~int64 | ~float32 | ~float64`).
- Removed `internal/trita` and replaced reflection-based type checks with standard Go type switches in `pkg` and `internal/gl`.
- Restructured `internal/event` into backend subpackages (`glfw`, `web`, `x11`, `wayland`).
- Migrated documentation from MkDocs (`mkdocs.yml`) to Zensical (`zensical.toml`), added a UTC deploy timestamp in `.github/workflows/deploy.yml`, and updated `shell.nix` with X11, Wayland, and Zensical dependencies.
- Reworked `.github/workflows/builds.yml` for CGO-disabled builds, WebAssembly builds, Linux/FreeBSD cross-builds, tagged X11/Wayland builds, and FreeBSD VM builds, and bumped GitHub Actions versions across workflows.
- Replaced `website/docs/developers/framerate.md` with `frametime.md`, added `ui.md`, updated roadmap, window, drawing, image, pixelmap, audio, and tutorial docs for error handling, and rebuilt web demo `.wasm` files.
- Updated `internal/image` and `internal/font` loaders to return `error` instead of terminating with `log.Fatal` or `panic`, propagating load, network, and decode failures to `Renderer2D.LoadImage` and `ui.Context.NewElement`, and added dimension validation in `LoadPixelmap`.
- Removed `panic` and `log.Fatalln` error paths in `internal/gl/opengl/binding.go`, `internal/window/glfw/binding.go`, and `internal/window/web/canvas.go`, returning errors through `gl.Init()` and `windowing.InitWindow()` instead.
- Added WebGL shader compilation (`COMPILE_STATUS`), program linking (`LINK_STATUS`), and uniform lookup null-checks in `internal/gl/webgl.go`.
- Extracted shared shader compilation/linking into `compileProgram` in `pkg/renderer.go`, wrapped errors with `%w` across `pkg`, `ui`, `internal/image`, and `internal/font`, and normalized internal OpenGL/WebGL error messages.
- Updated `examples` and `tests` for error-returning `Draw()`, `AudioPlayer.Stop()`, `AudioPlayer.Close()`, and `font.Load()`.
- Cached element vertex arrays and last bounds on `ui.Label` and `ui.Button` to avoid unnecessary per-frame allocations and buffer uploads.
- Replaced Wayland mouse button map tracking with a bitmask and validated button indices before querying pointer state on X11.
- Updated `tests/backend` and `tests/rundown` to cover mouse button events and `ui.Button`, and updated website `events`, `ui`, navigation, roadmap, and changelog docs.
- Updated dependencies: `golang.org/x/image` (`0.48.0` -> `0.49.0`), `golang.org/x/sys` (`0.50.0` -> `0.51.0`), and `golang.org/x/text` (`0.44.0` -> `0.45.0`).
- Removed the legacy test files (`tests/backend/test.go`, `tests/backend2`, `tests/fps`, `tests/rundown/test.go`) to replace them with the new test suites.

### Fixes

- Fixed frame pacing, delta time tracking, and multi-window framerate warnings (paced once by the primary window, rate-limited to every 5 seconds, and ignoring non-positive `SetFPS` values).
- Fixed multiple WebGL and web backend bugs:
  - Added `Location.SetBool` / `Uniform1i` and updated `useTexture` uniforms to use integer booleans instead of floats.
  - Cleared the framebuffer in `ClearColor` and skipped clearing after present on WebGL so frames remain intact until browser compositing.
  - Removed the unsupported `gl.TEXTURE_2D` enable call in `NewWindow`.
  - Fixed `Texture.Configure` type switches to match `*image.Image` and `*font.Font`.
  - Used `js.CopyBytesToJS` in `webgl.NewUint8Array`.
  - Removed duplicate FPS sleeping from `internal/window/web.go`.
  - Fixed embedded container sizing, `ResizeObserver`-based resize tracking (with cleanup in `Destroy`), and canvas-relative mouse coordinates for web demos.
- Fixed `Pixelmap` quad vertices and reused its GPU texture and buffers across `Draw()` calls instead of recreating them every frame.
- Fixed `AudioPlayer` speaker initialization and replay handling (mutex-guarded one-time init, stream rewind on `Start()`, and buffered non-blocking `Done` channel).
- Fixed inverted `options.Invert` check in `LoadImage`.
- Fixed font texture bounds and baseline positioning in `internal/font/font_go.go` and `internal/font/font_web.go`.
- Fixed `ui.Context.NewElement` ignoring errors returned by `loadFont()`.
- Fixed missing `FontPath` handling in `ui/font.go`.
- Fixed unchecked shader compilation, program linking, uniform lookup/assignment (`location.Set`), buffer binding/unbinding, and texture configuration errors in `pkg` and `ui/font.go`, ensuring window contexts and allocated GPU/window resources (including `NewWindow` when `Create()` fails) are cleaned up on failure paths.
- Fixed potential slice out-of-bounds panics on short URLs in `internal/image` and `internal/font` HTTP loaders.
- Fixed web-incompatible asset paths in `examples/fonts` and `examples/images`, and added missing `ClearColor` in `examples/images`.

## Vuelto 1.3.0 (04/12/2026)

### Breaking changes

- Replaced generated/cgo-based OpenGL bindings with runtime-loaded PureGo bindings.
- Replaced direct GLFW usage with the internal PureGo GLFW binding layer.

### Additions

- Added BSD support paths across runtime and CI (FreeBSD, OpenBSD, NetBSD), including new build tags and BSD test/build jobs.
- Added `VUELTO_OPENGL_PATH` and `VUELTO_GFLW_PATH` to override default dynamic library locations.

### Changes

- Added OS-specific OpenGL/GLFW dynamic loader implementations for Unix and Windows.

### Fixes

- Updated build scripts for CGO-disabled builds with PureGo-specific flags.
- Updated Windows CI to install and wire GLFW binaries before running tests/examples.

## Vuelto 1.2.1 (21/07/2025)

### Fixes

- Updated release metadata/version plumbing in `makefile` and `shell.nix`.

## Vuelto 1.2.0 (21/07/2025)

### Breaking changes

- `LoadImage(...)` now requires an `*ImageOptions` argument and changed call sites accordingly.
- Constructors/loaders now return errors in core APIs (window, image, font, shapes, pixelmap, and audio paths).

### Additions

- Added image-processing options (`Blur`, `Contrast`, `Sharpen`, `Invert`) backed by `internal/image/processing`.
- Added RGBA-oriented image pipeline helpers (`RGBA` storage on images and `LoadRGBA` support).
- Added FPS-focused test coverage.

### Changes

- Moved frame pacing/delta tracking to package-level window refresh logic (`GetDeltaTime`, configurable FPS, and framerate-warning controls).
- Reworked PixelMap initialization/draw flow to reuse shader/program state instead of rebuilding setup every draw.

### Fixes

- Replaced many panic/fatal error paths with returned errors across GL, rendering, UI, windowing, and audio internals.
- Updated CI/workflow and dependency set, including bumps for `golang.org/x/image` and `golang.org/x/sys`.

## Vuelto 1.1.2 (25/01/2025)

### Fixes

- Fixed builds for older GPUs.
- Changed to the OpenGL Compatibility profile from the OpenGL Core profile.

## Vuelto 1.1.1 (05/01/2025)

### Fixes

- Fixed web builds not working.

## Vuelto 1.1.0 (05/01/2025)

### Breaking changes

- Updated to OpenGL 3.3 Core, breaking compatibility with unsupported hardware.
- `DrawLine()` now takes arguments in the order `x1 y1 x2 y2`, instead of `x1 x2 y1 y2`.
- `Image` now uses a `Pos` parameter with `Vector2D` type instead of `X, Y` `float32` parameters.
- `Line` now uses `Pos1` and `Pos2` parameters with `Vector2D` type instead of `X1, Y1, X2, Y2`.
- `Rect` now uses a `Pos` parameter with `Vector2D` type instead of `X, Y`.

### Additions

- Support for targeting the web with WASM and WebGL 2.0.
- Event system with keyboard and mouse support.
- `GetDeltaTime()`.
- Framerate management with `GetFPS()` and `SetFPS()`.

### Changes

- The changes above are breaking changes.
- `Vector2D` and `Vector3D` coordinates are now `float32` instead of `float64`.
- Improved performance.

Changes prior to 1.1.0 are not logged. Use GitHub's diff view for older changes.
