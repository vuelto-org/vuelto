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

package windowing

import (
	"image"
	"image/color"
)

// iconPixels returns a tightly packed, top-left-origin RGBA copy of icon.
func iconPixels(icon image.Image) (width, height int, pixels []byte) {
	if icon == nil {
		return 0, 0, nil
	}

	bounds := icon.Bounds()
	width, height = bounds.Dx(), bounds.Dy()
	maxInt := int(^uint(0) >> 1)
	maxInt32 := int(^uint32(0) >> 1)
	if width <= 0 || height <= 0 || width > maxInt32 || height > maxInt32 ||
		width > maxInt/4/height || width > (maxInt32-2)/height {
		return 0, 0, nil
	}

	pixels = make([]byte, width*height*4)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := color.NRGBAModel.Convert(icon.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			i := (y*width + x) * 4
			pixels[i+0] = c.R
			pixels[i+1] = c.G
			pixels[i+2] = c.B
			pixels[i+3] = c.A
		}
	}
	return width, height, pixels
}
