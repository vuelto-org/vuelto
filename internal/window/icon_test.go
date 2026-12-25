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
	"testing"
)

func TestIconPixelsNormalizesBoundsAndChannels(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(4, 6, 6, 7))
	icon.SetNRGBA(4, 6, color.NRGBA{R: 10, G: 20, B: 30, A: 40})
	icon.SetNRGBA(5, 6, color.NRGBA{R: 50, G: 60, B: 70, A: 80})

	width, height, pixels := iconPixels(icon)
	if width != 2 || height != 1 {
		t.Fatalf("iconPixels() size = %dx%d, want 2x1", width, height)
	}
	want := []byte{10, 20, 30, 40, 50, 60, 70, 80}
	if len(pixels) != len(want) {
		t.Fatalf("iconPixels() returned %d bytes, want %d", len(pixels), len(want))
	}
	for i := range want {
		if pixels[i] != want[i] {
			t.Fatalf("pixel byte %d = %d, want %d", i, pixels[i], want[i])
		}
	}
}
