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
	"errors"

	vuelto "vuelto.pp.ua/pkg"
)

type Anchor uint8

const (
	AnchorNone Anchor = iota
	AnchorLeftTop
	AnchorRightTop
	AnchorLeftBottom
	AnchorRightBottom
)

type Coordinates struct {
	Coordinates vuelto.Vector2D
	Size        vuelto.Vector2D
	Anchor      Anchor
}

type Element struct {
	Type        any
	Coordinates Coordinates
	Draw        func()
}

func (c *Context) NewElement(elementType any, coordinates Coordinates) error {
	var element Element
	element.Coordinates = coordinates

	switch userElement := elementType.(type) {
	case Label:
		font := Font{
			size:        userElement.Size,
			coordinates: &coordinates.Coordinates,
			text:        userElement.Text,
			file:        userElement.Font,
			context:     c,
		}
		font.loadFont()

		element.Type = font
		element.Coordinates = coordinates
		element.Draw = font.draw
	default:
		return errors.New("Failed to detect font type")
	}

	c.Elements = append(c.Elements, element)
	return nil
}
