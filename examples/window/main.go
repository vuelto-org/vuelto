package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Window Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatal(err)
	}
	w.SetIcon(exampleicon.Image())
	defer w.Destroy()

	w.SetResizeCallback(func(resized *vuelto.Window, width, height int) {
		resized.Width, resized.Height = width, height
	})
	w.SetResizable(true)
	w.SetTitle("Window Example - Vuelto")
	w.SetSize(800, 600)
	w.SetFPS(60)

	r := w.NewRenderer2D()
	for !w.Close() {
		r.ClearColor([4]int{100, 100, 100, 255})

		width, height := w.GetSize()
		_ = width
		_ = height
		_ = w.GetFPS()
		_ = w.GetDeltaTime()

		w.Refresh()
	}
}
