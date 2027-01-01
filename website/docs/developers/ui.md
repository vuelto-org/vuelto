# UI Library

The `ui` package (`vuelto.pp.ua/ui`) implements Vuelto's retained UI layer on top of the 2D renderer and window input system.

## 📦 Implemented Structure

### Context
- Stores the active `Window`, `Renderer`, and registered `Elements`
- Exposes `NewUIContext`, `NewElement`, and `Draw`

### Elements
- **Label**: Renders text quads from `string` paths, `FontPath`, `FontEmbed`, or `FontHTTP` via the `File` field
- **Button**: Interactive quad with optional centered `Label`, auto-sizing from `Coordinates.Size` or label bounds, default/derived hover and press colors, `OnClick` callback, and `Hovered()` / `Pressed()` / `Clicked()` state accessors
- Both value and pointer forms (`Label`, `*Label`, `Button`, `*Button`) are accepted by `Context.NewElement`, with validation for `nil` pointers and invalid sizes

### Positioning & Caching
- Uses normalized device coordinates (`-1` to `1`)
- Supports corner anchors (`AnchorNone`, `AnchorLeftTop`, `AnchorRightTop`, `AnchorLeftBottom`, `AnchorRightBottom`)
- Caches quad vertex arrays and last position/size on elements so static elements do not re-upload vertex buffers every frame

## 🚧 Planned Additions

See the [roadmap](../../roadmap/index.md) for the full list of upcoming UI goals, including:
- Nested element hierarchy, containers, and layout engines (Flexbox, Grid, padding/margins)
- Additional widgets (text inputs, checkboxes, sliders, dropdowns, scroll containers, modals, images/icons)
- Theming, styling (borders, rounded corners, text color, wrapping, alignment), and disabled/focused states
- Input polish (keyboard focus/Tab navigation, z-order hit-test occlusion, cursor shapes, drag-and-drop, DPI scaling)
- Dynamic element updates, removal, resource cleanup (`Destroy`), and font atlas batching
