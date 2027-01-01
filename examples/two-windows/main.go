// Warning: This example is not working in the web! This is due to the web not supporting multiple windows and due to the image loading.
package main

import (
	"embed"
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

//go:embed galaxy.png tree.png
var twoWindowAssets embed.FS

func main() {
	w1, err := vuelto.NewWindow("Two Windows Example - Vuelto", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	w1.SetIcon(exampleicon.Image())

	w2, err := vuelto.NewWindow("Two Windows Example - Vuelto", 800, 600, false, false)
	if err != nil {
		log.Fatalln(err)
	}
	w2.SetIcon(exampleicon.Image())

	ren1 := w1.NewRenderer2D()
	ren2 := w2.NewRenderer2D()

	image, err := ren1.LoadImage(vuelto.ImageEmbed{Filesystem: twoWindowAssets, Image: "galaxy.png"}, 0, 0, 0.5, 0.5, nil)
	if err != nil {
		log.Fatalln(err)
	}

	image1, err := ren2.LoadImage(vuelto.ImageEmbed{Filesystem: twoWindowAssets, Image: "tree.png"}, -0.5, -0.5, 0.5, 0.5, nil)
	if err != nil {
		log.Fatalln(err)
	}

	for !w1.Close() && !w2.Close() {
		ren1.ClearColor([4]int{100, 100, 100, 255})
		ren2.ClearColor([4]int{100, 100, 100, 255})

		if err := ren1.DrawRect(-0.7, 0.7, 0.7, 0.7, [4]int{10, 145, 245, 255}); err != nil {
			log.Fatal(err)
		}

		if err := image.Draw(); err != nil {
			log.Fatalln(err)
		}
		if err := image1.Draw(); err != nil {
			log.Fatalln(err)
		}

		w1.Refresh()
		w2.Refresh()
	}
}
