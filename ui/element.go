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

package ui

import (
	"vuelto.pp.ua/pkg"
)

type Element struct {
	Type           any
	CoordinateBase any
}

type PresetCoordinates struct {
	// supports "full", "left-top", "right-top", "left-bottom" and "right-bottom"
	Preset string

	Coordinates *vuelto.Vector2D
	Size        *vuelto.Vector2D
	Offset      *vuelto.Vector2D
}

type DeviceCoordinates struct {
	Coordinates *vuelto.Vector2D
	Size        *vuelto.Vector2D
}

type PixelCoordinates struct {
	Coordinates *vuelto.Vector2D
	Size        *vuelto.Vector2D
}

func (c *Context) NewElement(elementType any, coordinateBase any) {}
