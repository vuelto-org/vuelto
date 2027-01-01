<!--markdownlint-disable md010-->
# 🖼️ Image module

Features for rendering images

## 🔢 Types

```go
type ImageEmbed struct {
	Filesystem embed.FS
	Image      string
}

type ImageHTTP struct {
	Url string
}

type ImageOptions struct {
	Blur     float64
	Contrast float64
	Sharpen  float64
	Invert   bool
}
```

## ℹ️ Usage

!!! note
    For this you will need a [renderer](window-render.md) initialized.

First, load an image using `LoadImage()`. It takes the image source, the X and Y position, the width and height, and an optional `*ImageOptions` argument (pass `nil` to skip image processing). It returns an `*Image` and an error.

The image source can be:

- A `string` file path.
- An `ImageEmbed` for images embedded with `embed.FS` (required for web builds).
- An `ImageHTTP` for loading an image from a URL.

```go
myImage, err := renderer.LoadImage("path/to/image.png", 10, 10, 50, 50, nil) // returns an *Image
if err != nil {
    log.Fatal(err)
}
```

Then, whenever you feel like it, draw it. Just make sure to do it inside the game loop. `Draw()` returns an `error`.

```go
if err := myImage.Draw(); err != nil { // renders your image
    log.Fatal(err)
}
```

We recommend using raw paths on desktop, however, **heads up as they won't work on the web.**

For supporting web, you'll need to use the same func, but passing an `ImageEmbed` instead of a raw path. See the `ImageEmbed` struct under here.

```go
var embeddedFiles embed.FS

imageEmbed := vuelto.ImageEmbed{
    Filesystem: embeddedFiles,
    Image:      "image.png",
}

myImage, err := renderer.LoadImage(imageEmbed, 0, 0, 1, 1, nil)
if err != nil {
    log.Fatal(err)
}
```

And then you can draw it as usual.

```go
if err := myImage.Draw(); err != nil {
    log.Fatal(err)
}
```

You can also load an image from a URL using `ImageHTTP`:

```go
myImage, err := renderer.LoadImage(vuelto.ImageHTTP{Url: "https://example.com/image.png"}, 0, 0, 1, 1, nil)
```

To apply simple image processing while loading, pass an `ImageOptions` struct instead of `nil`:

```go
myImage, err := renderer.LoadImage("path/to/image.png", 0, 0, 1, 1, &vuelto.ImageOptions{
    Blur:     0.5,
    Contrast: 3,
    Sharpen:  1,
    Invert:   true,
})
```

Only non-zero options are applied (`Invert` is applied when `true`). The `Image` struct stores its `Pos` (`*Vector2D`), `Width`, `Height`, and `Renderer`, which can be modified before calling `Draw()`.
