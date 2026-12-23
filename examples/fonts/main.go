// This works in the web with embedded and HTTP fonts.
package main

import (
	"embed"
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
	gui "vuelto.pp.ua/ui"
)

//go:embed goregular.ttf
var fontAssets embed.FS

func main() {
	w, err := vuelto.NewWindow("Fonts Example - Vuelto", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	w.SetIcon(exampleicon.Image())
	r := w.NewRenderer2D()

	uic := gui.NewUIContext(w, r)

	labels := []struct {
		label       gui.Label
		coordinates gui.Coordinates
	}{
		{gui.Label{Text: "HTTP font", Size: 24, Font: gui.FontHTTP{Url: "https://raw.githubusercontent.com/blobject/agave/master/dist/Agave-Regular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(-0.9, 0.9)}},
		{gui.Label{Text: "Embedded font", Size: 24, Font: gui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(-0.9, 0.75)}},
		{gui.Label{Text: "Left top", Size: 24, Font: gui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorLeftTop}},
		{gui.Label{Text: "Right top", Size: 24, Font: gui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorRightTop}},
		{gui.Label{Text: "Left bottom", Size: 24, Font: gui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorLeftBottom}},
		{gui.Label{Text: "Right bottom", Size: 24, Font: gui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorRightBottom}},
	}

	for _, item := range labels {
		if err := uic.NewElement(item.label, item.coordinates); err != nil {
			log.Fatalln(err)
		}
	}

	for !w.Close() {
		r.ClearColor([4]int{100, 100, 100, 255})

		uic.Draw()

		w.Refresh()
	}
}
