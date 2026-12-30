<!--markdownlint-disable md010-->
# 🎨 Pixelmap module

A module for drawing individual pixels directly onto the window.

## ℹ️ Usage

!!! note
    For this you will need a [renderer](window-render.md) initialized.

Create a pixelmap with `NewPixelmap()`. It returns a `*Pixelmap` and an error. The pixelmap is sized to the window at creation time.

```go
pixelmap, err := renderer.NewPixelmap()
if err != nil {
    log.Fatal(err)
}
```

Set individual pixels with `SetPixel(x, y, color)`, where `color` is an RGBA array (`[4]int`). Coordinates are in pixels and out-of-range coordinates are ignored.

```go
pixelmap.SetPixel(10, 20, [4]int{255, 0, 0, 255})
```

Then draw the pixelmap inside the game loop with `Draw()`, which returns an `error`:

```go
for !window.Close() {
    renderer.ClearColor([4]int{0, 0, 0, 255})
    if err := pixelmap.Draw(); err != nil {
        log.Fatal(err)
    }
    window.Refresh()
}
```

The `Pixelmap` struct exposes its `Texture` map, `Renderer`, `Width`, and `Height`.
