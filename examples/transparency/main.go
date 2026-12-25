// This does not work in the web, as it doest support transparency :(
package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Transparency Example - Vuelto", 800, 600, false, true) // The fifth argument enables transparency
	if err != nil {
		log.Fatalln(err)
	}
	w.SetIcon(exampleicon.Image())

	for !w.Close() {
		w.Refresh()
	}
}
