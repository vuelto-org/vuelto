<!--markdownlint-disable md010-->
# 🔥 Events module

Features for detecting user events.

## 🔢 Types

```go
type Vector2D struct {
	X float32
	Y float32
}
```

!!! note
    Every event should be checked in the game loop, else it won't work.

Events include detecting keyboard keys, so here's the names Vuelto uses for identifying keys when asked.

```go
// letters
"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M",
"N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
// arrows
"Up", "Down", "Left", "Right",
// numeric pad
"Num0", "Num1", "Num2", "Num3", "Num4", "Num5", "Num6", "Num7", "Num8", "Num9",
// command keys
"Space", "Enter", "Escape", "Tab", "Shift", "Control", "Alt",
// function keys
"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12",
```

All of these keys are stored in a map:

```go
vuelto.Keys["<Key-here>"]
```

Mouse buttons are represented by the `MouseButton` type and these constants:

```go
type MouseButton = event.MouseButton

const (
	MouseLeft   = event.MouseLeft
	MouseRight  = event.MouseRight
	MouseMiddle = event.MouseMiddle
)
```

## ℹ️ Usage

For now you have the ability to detect key press and key release, with `KeyPressed()`, `KeyReleased()` and `KeyPressedOnce()`. All these functions take a key name (as shown above) as a unique argument, and return a boolean indicating the status.

```go
if window.KeyPressed(vuelto.Keys["E"]) {
    // This runs when I press the E key
}

if window.KeyPressedOnce(vuelto.Keys["G"]) {
		// This runs only once when I press the G key
}

if window.KeyReleased(vuelto.Keys["F"]) {
    // This runs when I release the F key
}
```

The return value of these functions is _reactive_, meaning their values changes immediately to reflect what the user's doing. With `if KeyPressed("E")`, the code inside the `if` statement will fire as many times as I press `E`.

For mouse position, you can use `MousePos()` with no args. It returns a `Vector2D`.

```go
// assume my mouse is at X 20 and Y 30
pos := win.MousePos() // { X: 20, Y: 30 }
pos.X // 20 (X)
pos.Y // 30 (Y)
pos.Pos() // 20, 30
```

!!! note
    pos.Pos() returns two values, X and Y.

Unlike key press events, this value does not constantly change, it gives the exact value for the moment of the call. Use loops if you constantly need the value.

For mouse buttons, you can use `MousePressed()`, `MouseReleased()`, and `MousePressedOnce()`, passing `vuelto.MouseLeft`, `vuelto.MouseRight`, or `vuelto.MouseMiddle`:

```go
if window.MousePressed(vuelto.MouseLeft) {
	// Runs while the left mouse button is held down
}

if window.MousePressedOnce(vuelto.MouseRight) {
	// Runs once when the right mouse button is pressed
}

if window.MouseReleased(vuelto.MouseMiddle) {
	// Runs while the middle mouse button is not pressed
}
```
