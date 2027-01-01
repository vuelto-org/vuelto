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
	w, err := vuelto.NewWindow("UI Example - Vuelto", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	w.SetIcon(exampleicon.Image())
	r := w.NewRenderer2D()

	uic := gui.NewUIContext(w, r)

	embedFont := gui.FontEmbed{Filesystem: fontAssets, Font: "goregular.ttf"}

	labels := []struct {
		label       gui.Label
		coordinates gui.Coordinates
	}{
		{gui.Label{Text: "HTTP font", Size: 24, File: gui.FontHTTP{Url: "https://raw.githubusercontent.com/blobject/agave/master/dist/Agave-Regular.ttf"}}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(-0.9, 0.9)}},
		{gui.Label{Text: "Embedded font", Size: 24, File: embedFont}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(-0.9, 0.75)}},
		{gui.Label{Text: "Left top", Size: 24, File: embedFont}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorLeftTop}},
		{gui.Label{Text: "Right top", Size: 24, File: embedFont}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorRightTop}},
		{gui.Label{Text: "Left bottom", Size: 24, File: embedFont}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorLeftBottom}},
		{gui.Label{Text: "Right bottom", Size: 24, File: embedFont}, gui.Coordinates{Coordinates: *vuelto.NewVector2D(0.04, 0.08), Anchor: gui.AnchorRightBottom}},
	}

	for _, item := range labels {
		if err := uic.NewElement(item.label, item.coordinates); err != nil {
			log.Fatalln(err)
		}
	}

	altBackground := false
	clicks := 0
	toggleButton := &gui.Button{
		Size:         vuelto.NewVector2D(0.55, 0.16),
		Color:        [4]int{65, 115, 175, 255},
		HoverColor:   [4]int{85, 140, 205, 255},
		PressedColor: [4]int{45, 85, 135, 255},
		Label: &gui.Label{
			Text: "Toggle Background",
			Size: 22,
			File: embedFont,
		},
		OnClick: func() {
			clicks++
			altBackground = !altBackground
			log.Printf("UI button clicked (%d)", clicks)
		},
	}
	if err := uic.NewElement(toggleButton, gui.Coordinates{
		Coordinates: *vuelto.NewVector2D(-0.275, 0.18),
	}); err != nil {
		log.Fatalln(err)
	}

	autoSizedButton := gui.Button{
		Label: &gui.Label{
			Text: "Auto-sized Button",
			Size: 20,
			File: embedFont,
		},
		OnClick: func() {
			log.Println("Auto-sized button clicked")
		},
	}
	if err := uic.NewElement(autoSizedButton, gui.Coordinates{
		Coordinates: *vuelto.NewVector2D(-0.25, -0.1),
	}); err != nil {
		log.Fatalln(err)
	}

	for !w.Close() {
		if altBackground {
			r.ClearColor([4]int{45, 65, 85, 255})
		} else {
			r.ClearColor([4]int{100, 100, 100, 255})
		}

		uic.Draw()

		w.Refresh()
	}
}
