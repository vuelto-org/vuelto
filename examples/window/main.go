package main

import (
	"log"

	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Window Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatal(err)
	}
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
		r.ClearColor([4]int{35, 40, 55, 255})

		width, height := w.GetSize()
		_ = width
		_ = height
		_ = w.GetFPS()
		_ = w.GetDeltaTime()

		w.Refresh()
	}
}
