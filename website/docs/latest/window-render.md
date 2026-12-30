# 🎥 Windowing and Rendering Module

The main modules of Vuelto: the main window and the main renderer. Your entire project depends on these.

## 🌆 Overview

This module allows you to manage the main window and rendering operations, essential for any Vuelto project.

## 🏠 Window

To create a window, initialize a new instance and store it in a variable. Pass the following arguments:

- **Title**: The title of your window.
- **Width**: The width of the window in pixels.
- **Height**: The height of the window in pixels.
- **Resizable**: A boolean indicating whether the window can be resized.
- **Transparent**: A boolean enabling a transparent window background.

### Example 1

```go
window, err := vuelto.NewWindow("My Game", 800, 600, true, false)
if err != nil {
    log.Fatal(err)
}
```

The renderer depends on this window to function.

### Window methods

- `SetTitle(title string)`: Changes the window title.
- `SetSize(width, height int)` / `GetSize() (int, int)`: Sets or reads the window size.
- `SetResizable(resizable bool)`: Enables or disables resizing.
- `SetIcon(icon image.Image)`: Sets the window icon. Pass `nil` to leave the current icon unchanged. Wayland requires a compositor that supports the optional `xdg_toplevel_icon_v1` protocol.
- `SetResizeCallback(func(window *Window, newWidth, newHeight int))`: Registers a callback that runs when the window is resized. It also updates the OpenGL viewport.
- `SetFPS(fps int)` / `GetFPS() int`: Sets or reads the target framerate. Values `<= 0` are ignored by `SetFPS`.
- `GetDeltaTime() float32`: Returns the time in seconds since the previous `Refresh()`.
- `SetCurrent()` / `UnsetCurrent()`: Sets or unsets the window's OpenGL context. Useful only with multiple windows.
- `Destroy()`: Destroys the window and cleans up its resources.

If the primary window runs slower than its target FPS, Vuelto logs a warning at most every 5 seconds. Set the `VUELTO_DISABLE_FRAMERATE_WARNINGS` environment variable to disable these warnings.

## 🌈 Renderer

The renderer is responsible for drawing content onto the screen. To use it, initialize it using the window instance and store it in a variable.

### Example 2

```go
renderer := window.NewRenderer2D()
```

All drawing and rendering operations rely on this renderer.

## ♻️ Game Loop

Rendering operations should be performed within the game loop. This ensures that the application continues to respond to user input and updates the display correctly.

### Structure of the Game Loop

```go
for !window.Close() {
    // Perform rendering and update logic here
}
```

- **`window.Close()`**: This function returns `true` when the window is closed and `false` when it is active. Use it to control the loop's execution.
- **`window.Refresh()`**: Handles window events, applies framerate pacing (for the primary window), presents the rendered frame, and updates delta time. Call it at the end of every loop iteration.

### Example Usage

```go
for !window.Close() {
	if err := image.Draw(); err != nil {
		log.Fatal(err)
	}

	// ...

	window.Refresh()
}
```

Ensure all rendering tasks are enclosed within this loop to maintain smooth operation.

### First frame signal

Use `OnFirstFrame` to run a callback once the first `Refresh` has presented a frame. Register it before the game loop; if it is registered after the first frame, the callback runs immediately. This indicates the window has presented a frame; it does not wait for app-specific assets to finish loading.

```go
window.OnFirstFrame(func(*vuelto.Window) {
    // The first frame has been presented.
})
```

In web pages, Vuelto also dispatches a one-time `vuelto:first-frame` event on `window` after the first frame. Listen for it before starting the WASM app:

```js
window.addEventListener("vuelto:first-frame", () => {
  document.querySelector("#loading-screen")?.remove();
}, { once: true });
```
