// This works in the web too!
package main

import (
	"embed"
	"log"

	vuelto "vuelto.pp.ua/pkg"
	gui "vuelto.pp.ua/ui"
)

//go:embed font.ttf
var embeddedFiles embed.FS

func main() {
	w, err := vuelto.NewWindow("hi", 800, 600, true, false)
	if err != nil {
		log.Fatalln(err)
	}
	r := w.NewRenderer2D()

	uir := gui.NewUIContext(w, r)
	font, err := uir.LoadFont(gui.FontEmbed{Filesystem: embeddedFiles, Font: "font.ttf"}, "Hello, world!", -0.1, -0.1, 30)
	if err != nil {
		log.Fatalln(err)
	}

	for !w.Close() {
		r.ClearColor([4]int{100, 100, 100, 255})

		font.Draw()

		w.Refresh()
	}
}
