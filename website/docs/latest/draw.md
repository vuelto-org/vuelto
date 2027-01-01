<!--markdownlint-disable md010-->
# 🎨 Draw module

A module for drawing UI elements, such as rects.

## 🔢 Types

```go
[4]int{R, G, B, A} // for colors
```

## ℹ️ Usage

!!! note
    For this you will need a [renderer](window-render.md) initialized.

For now this module is pretty basic. You can draw a rectangle using the `DrawRect()` function, passing X position, Y position, width & height, and an RGBA color (int array as described above). `DrawRect()` creates the rectangle and draws it immediately; it returns an `error` (not the created shape).

```go
if err := renderer.DrawRect(0, 0, 0.8, 0.8, [4]int{255, 255, 255, 255}); err != nil { // draws a white square
    log.Fatal(err)
}
```

You can also use `DrawLine()` to draw a line that goes from `x1`, `y1` to `x2`, `y2`, and again, with a color. Like `DrawRect()`, it draws immediately and only returns an `error`.

```go
if err := renderer.DrawLine(0.5, 0.5, -0.5, -0.5, [4]int{255, 255, 255, 255}); err != nil {
    log.Fatal(err)
}
```

You can also create them and render them later, using `NewRect()` / `NewLine()` with the same arguments. These return a `*Rect` / `*Line` and an error.

```go
myRect, err := renderer.NewRect(-0.4, -0.3, 0.4, 0.4, [4]int{67, 239, 189, 255})
if err != nil {
    log.Fatal(err)
}
myLine, err := renderer.NewLine(0.5, 0.5, -0.5, -0.5, [4]int{255, 255, 255, 255})
if err != nil {
    log.Fatal(err)
}

// then, when you feel like it, draw them
if err := myRect.Draw(); err != nil {
    log.Fatal(err)
}
if err := myLine.Draw(); err != nil {
    log.Fatal(err)
}
```

A `Rect` stores its `Renderer`, `Pos` (`*Vector2D`), `Width`, `Height`, and `Color`; a `Line` stores its `Renderer`, `Pos1`, `Pos2` (`*Vector2D`), and `Color`. Changing `Pos` / `Width` / `Height` (or `Pos1` / `Pos2` for a line) takes effect the next time you call `Draw()`. Colors are set when the shape is created.

If you want to "clear" the window, you can use `ClearColor()`, passing a color that'll be used as the background of the window.

```go
renderer.ClearColor([4]int{255, 255, 255, 255}) // flashbang!
```
