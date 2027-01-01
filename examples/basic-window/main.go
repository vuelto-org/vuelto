// This works in the web too! Only it wouldn't be so fun :(
package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Basic Window Example - Vuelto", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	w.SetIcon(exampleicon.Image())
	w.OnFirstFrame(func(*vuelto.Window) {
		log.Println("Basic window's first frame was presented")
	})

	for !w.Close() {
		w.Refresh()
	}
}
