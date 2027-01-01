package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Events Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatal(err)
	}
	w.SetIcon(exampleicon.Image())

	r := w.NewRenderer2D()
	marker, err := r.NewRect(0, 0, 0.05, 0.05, [4]int{245, 220, 80, 255})
	if err != nil {
		log.Fatal(err)
	}

	for !w.Close() {
		r.ClearColor([4]int{35, 40, 55, 255})

		mouse := w.MousePos()
		width, height := w.GetSize()
		marker.Pos = vuelto.NewVector2D(
			mouse.X/float32(width)*2-1,
			1-mouse.Y/float32(height)*2,
		)
		if err := marker.Draw(); err != nil {
			log.Fatal(err)
		}

		if w.KeyPressed(vuelto.Keys["Space"]) {
			marker.Width, marker.Height = 0.09, 0.09
		} else {
			marker.Width, marker.Height = 0.05, 0.05
		}

		if w.KeyPressedOnce(vuelto.Keys["Escape"]) {
			break
		}
		if w.KeyReleased(vuelto.Keys["Enter"]) {
			log.Println("Enter released")
		}

		w.Refresh()
	}
}
