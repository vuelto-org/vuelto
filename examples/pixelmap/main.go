package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Pixelmap Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatal(err)
	}
	w.SetIcon(exampleicon.Image())

	r := w.NewRenderer2D()
	pixelmap, err := r.NewPixelmap()
	if err != nil {
		log.Fatal(err)
	}

	for y := 220; y < 380; y += 8 {
		for x := 280; x < 520; x += 8 {
			if (x/8+y/8)%2 == 0 {
				pixelmap.SetPixel(x, y, [4]int{60, 180, 150, 255})
			} else {
				pixelmap.SetPixel(x, y, [4]int{40, 90, 140, 255})
			}
		}
	}

	for !w.Close() {
		r.ClearColor([4]int{20, 25, 35, 255})
		if err := pixelmap.Draw(); err != nil {
			log.Fatal(err)
		}
		w.Refresh()
	}
}
