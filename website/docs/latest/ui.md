<!--markdownlint-disable md010-->
# 🎛️ UI module

The `ui` package (`vuelto.pp.ua/ui`) provides retained UI elements such as labels and interactive buttons with anchor-based layout on top of a Vuelto window and 2D renderer.

## 🔢 Types

### Context & layout

```go
type Context struct {
	Window   *vuelto.Window
	Renderer *vuelto.Renderer2D
	Elements []Element
}

type Element struct {
	Type        any
	Coordinates Coordinates
	Draw        func()
}

type Anchor uint8

const (
	AnchorNone Anchor = iota
	AnchorLeftTop
	AnchorRightTop
	AnchorLeftBottom
	AnchorRightBottom
)

type Coordinates struct {
	Coordinates vuelto.Vector2D
	Size        vuelto.Vector2D
	Anchor      Anchor
}
```

### Fonts & Label

```go
type FontPath struct {
	Path string
}

type FontEmbed struct {
	Filesystem embed.FS
	Font       string
}

type FontHTTP struct {
	Url string
}

type Label struct {
	Size float32
	Text string
	File any
}
```

`Label.File` accepts a `string` (file path), `FontPath`, `FontEmbed`, or `FontHTTP`.

### Button

```go
type Button struct {
	Size         *vuelto.Vector2D
	Label        *Label
	Color        [4]int
	HoverColor   [4]int
	PressedColor [4]int
	OnClick      func()
}
```

## ℹ️ Usage

Create a UI context from an existing window and renderer, register elements with `NewElement`, and call `Draw()` each frame:

```go
uic := ui.NewUIContext(window, renderer)
```

`NewElement` accepts `ui.Label`, `*ui.Label`, `ui.Button`, and `*ui.Button`, returning an error on unsupported types, `nil` pointers, font/shader failures, or a zero-sized button without a label.

### Labels

```go
err := uic.NewElement(ui.Label{
	Text: "Hello Vuelto",
	Size: 24,
	File: ui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"},
}, ui.Coordinates{
	Coordinates: *vuelto.NewVector2D(0.04, 0.08),
	Anchor:      ui.AnchorLeftTop,
})
if err != nil {
	log.Fatal(err)
}
```

When `Anchor` is `AnchorNone`, `Coordinates` are normalized device coordinates (`-1` to `1`). With corner anchors (`AnchorLeftTop`, `AnchorRightTop`, `AnchorLeftBottom`, `AnchorRightBottom`), `Coordinates` acts as an inset offset from that corner.

### Buttons

```go
toggleButton := &ui.Button{
	Size:         vuelto.NewVector2D(0.55, 0.16),
	Color:        [4]int{65, 115, 175, 255},
	HoverColor:   [4]int{85, 140, 205, 255},
	PressedColor: [4]int{45, 85, 135, 255},
	Label: &ui.Label{
		Text: "Toggle Background",
		Size: 22,
		File: ui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"},
	},
	OnClick: func() {
		log.Println("Button clicked")
	},
}

if err := uic.NewElement(toggleButton, ui.Coordinates{
	Coordinates: *vuelto.NewVector2D(-0.275, 0.18),
}); err != nil {
	log.Fatal(err)
}
```

- If `Size` is `nil`, the button uses `Coordinates.Size` when positive, or auto-sizes around its `Label` with padding.
- If `Color`, `HoverColor`, or `PressedColor` are left as zero values, defaults are applied automatically (`HoverColor` and `PressedColor` are derived by brightening/darkening `Color`).
- Button state can also be polled directly via `Hovered()`, `Pressed()`, and `Clicked()`.

### Drawing

```go
for !window.Close() {
	renderer.ClearColor([4]int{100, 100, 100, 255})
	uic.Draw()
	window.Refresh()
}
```
