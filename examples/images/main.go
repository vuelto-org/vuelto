// This works in the web too! This is because of the images being embedded!
package main

import (
	"embed"
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

//go:embed tree.png galaxy.png
var embeddedFiles embed.FS

func main() {
	w, err := vuelto.NewWindow("Images Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatalln(err)
	}
	w.SetIcon(exampleicon.Image())
	ren := w.NewRenderer2D()

	imageEmbedOne := vuelto.ImageEmbed{
		Filesystem: embeddedFiles,
		Image:      "tree.png",
	}

	imageEmbedTwo := vuelto.ImageEmbed{
		Filesystem: embeddedFiles,
		Image:      "galaxy.png",
	}

	imageOne, err := ren.LoadImage(imageEmbedOne, 0.7, 0.3, -0.5, 0.5, nil)
	if err != nil {
		log.Fatalln(err)
	}

	imageTwo, err := ren.LoadImage(imageEmbedTwo, 0, 0, 1, 1, &vuelto.ImageOptions{
		Blur:     0.5,
		Contrast: 3,
		Sharpen:  1,
		Invert:   true,
	})
	if err != nil {
		log.Fatalln(err)
	}

	embeddedImage, err := ren.LoadImage(imageEmbedOne, -0.5, -0.5, 0.35, 0.35, nil)
	if err != nil {
		log.Fatalln(err)
	}

	embeddedGalaxy, err := ren.LoadImage(imageEmbedTwo, 0.5, -0.5, 0.35, 0.35, nil)
	if err != nil {
		log.Fatalln(err)
	}

	for !w.Close() {
		ren.ClearColor([4]int{35, 40, 55, 255})
		for _, img := range []*vuelto.Image{imageTwo, imageOne, embeddedImage, embeddedGalaxy} {
			if err := img.Draw(); err != nil {
				log.Fatalln(err)
			}
		}
		w.Refresh()
	}
}
