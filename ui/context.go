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

import vuelto "vuelto.pp.ua/pkg"

type Context struct {
	Window   *vuelto.Window
	Renderer *vuelto.Renderer2D

	Elements []Element
}

func NewUIContext(w *vuelto.Window, r *vuelto.Renderer2D) *Context {
	return &Context{
		Window:   w,
		Renderer: r,
	}
}

func (c *Context) Draw() {
	for _, element := range c.Elements {
		element.Draw()
	}
}
