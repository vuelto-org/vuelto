// This works in the web too!
package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Shapes Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatalln(err)
	}
	w.SetIcon(exampleicon.Image())

	ren := w.NewRenderer2D()

	rect, err := ren.NewRect(0, 0, -1, -1, [4]int{10, 145, 245, 255})
	if err != nil {
		log.Fatalln(err)
	}

	rect2, err := ren.NewRect(0, 0, 1, 1, [4]int{245, 145, 10, 255})
	if err != nil {
		log.Fatalln(err)
	}

	line, err := ren.NewLine(0.5, 0.5, -0.5, -0.5, [4]int{10, 145, 245, 255})
	if err != nil {
		log.Fatalln(err)
	}

	for !w.Close() {
		ren.ClearColor([4]int{100, 100, 100, 255})
		if err := ren.DrawLine(-0.9, -0.9, 0.9, -0.9, [4]int{10, 145, 245, 255}); err != nil {
			log.Fatal(err)
		}

		if err := rect.Draw(); err != nil {
			log.Fatalln(err)
		}
		if err := rect2.Draw(); err != nil {
			log.Fatalln(err)
		}
		if err := line.Draw(); err != nil {
			log.Fatalln(err)
		}

		if err := ren.DrawRect(0.65, -0.65, 0.2, 0.2, [4]int{220, 80, 160, 255}); err != nil {
			log.Fatal(err)
		}

		w.Refresh()
	}
}
