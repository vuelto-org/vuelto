//go:build windows || linux || darwin || freebsd || netbsd

/*
 * Copyright (C) 2026 vuelto-org
 *
 * This file is part of the Vuelto project, licensed under the VL-Cv1.1 License.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.1,
 * at which point the copyright no longer applies.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

package image

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"strings"
)

type Image struct {
	Path    string
	RGBA    *image.RGBA
	Texture []uint8

	Width  int
	Height int
}

func Load(imagePath string) (*Image, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		return nil, fmt.Errorf("open image %q: %w", imagePath, err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode image %q: %w", imagePath, err)
	}

	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Over)

	return &Image{
		Texture: rgba.Pix,
		RGBA:    rgba,
		Width:   rgba.Rect.Size().X,
		Height:  rgba.Rect.Size().Y,
	}, nil
}

func LoadAsEmbed(fs embed.FS, imagePath string) (*Image, error) {
	imgFile, err := fs.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("read embedded image %q: %w", imagePath, err)
	}

	return LoadImage(imgFile, imagePath)
}

func LoadAsHTTP(imageUrl string) (*Image, error) {
	if !strings.HasPrefix(imageUrl, "http://") && !strings.HasPrefix(imageUrl, "https://") {
		return nil, fmt.Errorf("load image %q: only http:// and https:// URLs are supported", imageUrl)
	}

	resp, err := http.Get(imageUrl)
	if err != nil {
		return nil, fmt.Errorf("fetch image %q: %w", imageUrl, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch image %q: unexpected status %s", imageUrl, resp.Status)
	}

	imgData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read image %q: %w", imageUrl, err)
	}

	return LoadImage(imgData, imageUrl)
}

func LoadImage(imgData []byte, imageUrl string) (*Image, error) {
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return nil, fmt.Errorf("decode image %q: %w", imageUrl, err)
	}

	rgbaImg, ok := img.(*image.RGBA)
	if !ok {
		bounds := img.Bounds()
		rgbaImg = image.NewRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				rgbaImg.Set(x, y, img.At(x, y))
			}
		}
	}

	return &Image{
		Path:    imageUrl,
		RGBA:    rgbaImg,
		Texture: rgbaImg.Pix,
		Width:   rgbaImg.Bounds().Dx(),
		Height:  rgbaImg.Bounds().Dy(),
	}, nil
}

func LoadPixelmap(pixels map[int]map[int][4]int, width, height int) (*Image, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("build pixelmap texture: invalid dimensions %dx%d", width, height)
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for x, col := range pixels {
		for y, c := range col {
			r := uint8(c[0])
			g := uint8(c[1])
			b := uint8(c[2])
			a := uint8(c[3])
			img.Set(x, y, color.RGBA{r, g, b, a})
		}
	}

	return &Image{
		Texture: img.Pix,
		Width:   img.Rect.Size().X,
		Height:  img.Rect.Size().Y,
	}, nil
}

func LoadRGBA(img *image.RGBA) *Image {
	return &Image{
		Texture: img.Pix,
		Width:   img.Rect.Size().X,
		Height:  img.Rect.Size().Y,
	}
}
