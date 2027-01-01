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
	"fmt"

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

func (c Coordinates) position(size vuelto.Vector2D) vuelto.Vector2D {
	x, y := c.Coordinates.Pos()
	width, height := size.Pos()

	switch c.Anchor {
	case AnchorLeftTop:
		x, y = -1+x, 1-y
	case AnchorRightTop:
		x, y = 1-x-width, 1-y
	case AnchorLeftBottom:
		x, y = -1+x, -1+y+height
	case AnchorRightBottom:
		x, y = 1-x-width, -1+y+height
	}

	return vuelto.Vector2D{X: x, Y: y}
}

type Element struct {
	Type        any
	Coordinates Coordinates
	Draw        func()
}

func (c *Context) NewElement(elementType any, coordinates Coordinates) error {
	var stored any
	var draw func()

	switch el := elementType.(type) {
	case Label:
		el.coordinates = &coordinates.Coordinates
		el.anchor = coordinates.Anchor
		el.context = c
		if err := el.loadFont(); err != nil {
			return err
		}
		stored, draw = el, el.draw
	case *Label:
		if el == nil {
			return fmt.Errorf("ui.Context.NewElement: nil *ui.Label")
		}
		el.coordinates = &coordinates.Coordinates
		el.anchor = coordinates.Anchor
		el.context = c
		if err := el.loadFont(); err != nil {
			return err
		}
		stored, draw = el, el.draw
	case Button:
		el.coordinates = &coordinates.Coordinates
		el.anchor = coordinates.Anchor
		el.context = c
		if err := el.loadButton(coordinates.Size); err != nil {
			return err
		}
		stored, draw = &el, el.draw
	case *Button:
		if el == nil {
			return fmt.Errorf("ui.Context.NewElement: nil *ui.Button")
		}
		el.coordinates = &coordinates.Coordinates
		el.anchor = coordinates.Anchor
		el.context = c
		if err := el.loadButton(coordinates.Size); err != nil {
			return err
		}
		stored, draw = el, el.draw
	default:
		return fmt.Errorf("ui.Context.NewElement: unsupported UI element type %T (expected ui.Label or ui.Button)", elementType)
	}

	c.Elements = append(c.Elements, Element{
		Type:        stored,
		Coordinates: coordinates,
		Draw:        draw,
	})
	return nil
}
