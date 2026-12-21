package exampleicon

import (
	"embed"
	"image"
	"image/png"
	"log"
)

//go:embed pfp.png
var assets embed.FS

var icon image.Image

func init() {
	file, err := assets.Open("pfp.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	icon, err = png.Decode(file)
	if err != nil {
		log.Fatal(err)
	}
}

// Image returns the Vuelto profile image used as the example window icon.
func Image() image.Image {
	return icon
}
