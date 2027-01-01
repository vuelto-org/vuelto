//go:build js || wasm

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

package font

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"
	"os"
	"strings"
	"syscall/js"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"vuelto.pp.ua/internal/gl/webgl"
)

type Font struct {
	Text                    string
	Vertices                []float32
	Texture                 js.Value
	Width, Height           float32
	Widthbound, Heightbound int
}

func Load(width, height int, fontPath string, text string, size float32) (*Font, error) {
	if os.Getenv("VUELTO_DISABLE_BUILD_ERRORS") == "" {
		return nil, fmt.Errorf("loading font %q from a file path is not supported on WebAssembly (use FontEmbed or FontHTTP)", fontPath)
	}
	return &Font{}, nil
}

func LoadAsEmbed(width, height int, fs embed.FS, fontPath string, text string, size float32) (*Font, error) {
	fontBytes, err := fs.ReadFile(fontPath)
	if err != nil {
		return nil, fmt.Errorf("read embedded font %q: %w", fontPath, err)
	}
	return createFontTexture(width, height, fontBytes, size, text)
}

func LoadAsHTTP(width, height int, fontUrl, text string, size float32) (*Font, error) {
	if !strings.HasPrefix(fontUrl, "http://") && !strings.HasPrefix(fontUrl, "https://") {
		return nil, fmt.Errorf("load font %q: only http:// and https:// URLs are supported", fontUrl)
	}

	resp, err := http.Get(fontUrl)
	if err != nil {
		return nil, fmt.Errorf("fetch font %q: %w", fontUrl, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch font %q: unexpected status %s", fontUrl, resp.Status)
	}

	fontBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read font %q: %w", fontUrl, err)
	}

	return createFontTexture(width, height, fontBytes, size, text)
}

func createFontTexture(w, h int, fontBytes []byte, fontSize float32, text string) (*Font, error) {
	tt, err := opentype.Parse(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("parse font: %w", err)
	}

	face, err := opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    float64(fontSize),
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, fmt.Errorf("create font face: %w", err)
	}

	fontBounds, _ := font.BoundString(face, text)
	const padding = 4
	widthBounds := (fontBounds.Max.X - fontBounds.Min.X).Ceil() + padding*2
	heightBounds := (fontBounds.Max.Y - fontBounds.Min.Y).Ceil() + padding*2

	img := image.NewRGBA(image.Rect(0, 0, widthBounds, heightBounds))

	drawer := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.RGBA{255, 255, 255, 255}),
		Face: face,
	}

	drawer.Dot = fixed.Point26_6{
		X: fixed.I(padding) - fontBounds.Min.X,
		Y: fixed.I(padding) - fontBounds.Min.Y,
	}

	drawer.DrawString(text)

	rgbaImg := image.NewRGBA(img.Bounds())
	for y := range heightBounds {
		for x := range widthBounds {
			rgbaImg.Set(x, heightBounds-1-y, img.At(x, y))
		}
	}

	width := (float32(widthBounds) / float32(w)) * 2.0
	height := (float32(heightBounds) / float32(h)) * 2.0

	return &Font{
		Text:    text,
		Texture: webgl.NewUint8Array(rgbaImg.Pix),

		Width:       width,
		Height:      height,
		Widthbound:  widthBounds,
		Heightbound: heightBounds,
	}, nil
}
