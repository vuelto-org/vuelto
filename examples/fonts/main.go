// This works in the web too!
package main

import (
	"log"

	vuelto "vuelto.pp.ua/pkg"
	gui "vuelto.pp.ua/ui"
)

func main() {
	w, err := vuelto.NewWindow("Font Example - Vuelto", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	r := w.NewRenderer2D()

	uic := gui.NewUIContext(w, r)

	err = uic.NewElement(gui.Label{
		Text: "Unanchored",
		Size: 55,
		Font: gui.FontHTTP{Url: "https://raw.githubusercontent.com/blobject/agave/master/dist/Agave-Regular.ttf"},
	}, gui.Coordinates{
		Coordinates: *vuelto.NewVector2D(-0.9, 0.9),
	})
	if err != nil {
		log.Fatalln(err)
	}

	err = uic.NewElement(gui.Label{
		Text: "Right anchored",
		Size: 55,
		Font: gui.FontHTTP{Url: "https://raw.githubusercontent.com/blobject/agave/master/dist/Agave-Regular.ttf"},
	}, gui.Coordinates{
		Coordinates: *vuelto.NewVector2D(0.1, 0.1),
		Anchor:      gui.AnchorRightTop,
	})
	if err != nil {
		log.Fatalln(err)
	}

	for !w.Close() {
		r.ClearColor([4]int{100, 100, 100, 255})

		uic.Draw()

		w.Refresh()
	}
}
