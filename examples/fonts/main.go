// This works in the web too!
package main

import (
	"log"

	vuelto "vuelto.pp.ua/pkg"
	gui "vuelto.pp.ua/ui"
)

func main() {
	w, err := vuelto.NewWindow("hi", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	r := w.NewRenderer2D()

	uir := gui.NewUIContext(w, r)
	font, err := uir.LoadFont(gui.FontHTTP{
		Url: "https://raw.githubusercontent.com/blobject/agave/master/dist/Agave-Regular.ttf",
	},
		"Hello, world!", -0.1, -0.1, 30)

	if err != nil {
		log.Fatalln(err)
	}

	for !w.Close() {
		r.ClearColor([4]int{100, 100, 100, 255})

		font.Draw()

		w.Refresh()
	}
}
